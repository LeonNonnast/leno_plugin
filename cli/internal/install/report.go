package install

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

func sortedKeys(m map[string]installed) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// summarize setzt ok, Meldung und nächsten Schritt.
func (r *Report) summarize() {
	present, changes, problems := 0, false, false
	var parts []string
	for _, c := range r.Clients {
		if c.Present {
			present++
		}
		switch c.State {
		case Changes:
			changes = true
		case Blocked, Conflict, Failed:
			problems = true
		}
		parts = append(parts, c.Message)
	}
	r.OK = present > 0 && !problems
	if present == 0 {
		names := make([]string, 0, len(r.Clients))
		for _, c := range r.Clients {
			names = append(names, c.Name)
		}
		r.Message = fmt.Sprintf("Kein Client gefunden (%s) – nichts verändert.", strings.Join(names, ", "))
		r.Next = "Claude Code oder Codex installieren, dann leno install"
		return
	}
	var end string
	switch {
	case r.Command == Doctor && changes:
		end = "Nicht alles ist aktuell."
		r.Next = "leno install" + r.args + " zeigt, was sich ändern würde; leno install" + r.args + " --yes führt es aus"
	case r.Command == Doctor:
		end = "Das ist der Stand."
	case changes:
		end = "Vorschau – nichts geändert."
		r.Next = "leno " + r.Command + r.args + " --yes"
	case r.Applied && r.did():
		end = "Fertig."
	case r.Command == Uninstall:
		end = "Nichts zu entfernen, nichts geändert."
	default:
		end = "Alles aktuell, nichts geändert."
	}
	conflict := false
	for _, c := range r.Clients {
		if c.State == Conflict {
			r.Next = r.conflictNext(c)
			conflict = true
			break
		}
	}
	// Hängt ein Client, geht der Weg von Hand vor; ein nächster Schritt für
	// die übrigen Clients (etwa --yes) bleibt davor stehen.
	for _, c := range r.Clients {
		if len(c.Manual) == 0 || conflict {
			continue
		}
		what := "einrichten"
		if r.Command == Uninstall {
			what = "leeren"
		}
		yes := ""
		if r.Applied {
			yes = " --yes"
		}
		hand := fmt.Sprintf("%s von Hand %s (Befehle oben); länger warten: LENO_CLIENT_TIMEOUT=60 leno %s%s%s", c.Name, what, r.Command, r.args, yes)
		if r.Next != "" {
			hand = r.Next + ", dann " + hand
		}
		r.Next = hand
		break
	}
	if problems && r.Next == "" {
		r.Next = "die genannte Ursache beheben und leno " + r.Command + r.args + " erneut aufrufen"
	}
	r.end = end
	r.Message = strings.Join(append(parts, end), " ")
}

// conflictNext nennt den nächsten Schritt, wenn der Marketplace im Client
// aus einem anderen Ort eingetragen ist. --from nur für einen lokalen,
// absoluten Pfad, in Anführungszeichen für die Shell.
func (r *Report) conflictNext(c ClientReport) string {
	src := c.Marketplace.Source
	remove := fmt.Sprintf("leno uninstall --client %s --name %s --yes", c.Client, r.Marketplace.Name)
	var alt string
	if filepath.IsAbs(src) {
		alt = fmt.Sprintf("leno %s --from %s", r.Command, shellQuote(src))
		if r.Command == Install {
			alt += " --yes"
		}
	}
	switch r.Command {
	case Uninstall:
		if alt != "" {
			return alt + " --yes entfernt ihn aus dem eingetragenen Ort; ohne Ordner: " + remove
		}
		return remove + " entfernt ihn ohne Blick auf den Ort"
	case Doctor:
		if alt != "" {
			return alt + " zeigt den Stand des eingetragenen Orts"
		}
		return "leno doctor --client " + c.Client + " zeigt nur diesen Client"
	}
	if alt != "" {
		return alt + " nimmt den eingetragenen Ort; oder zuerst " + remove + ", dann leno install" + r.args + " --yes"
	}
	return "zuerst " + remove + ", dann leno install" + r.args + " --yes"
}

// shellQuote setzt s in einfache Anführungszeichen.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// did meldet, ob ein Schritt ausgeführt wurde.
func (r *Report) did() bool {
	for _, c := range r.Clients {
		if c.Marketplace.Done {
			return true
		}
		for _, p := range c.Plugins {
			if p.Done {
				return true
			}
		}
	}
	return false
}

// Text ist die Ausgabe in Alltagssprache.
func (r *Report) Text() string {
	var b strings.Builder
	if r.Marketplace.Path == "" {
		fmt.Fprintf(&b, "Marketplace %s (nur der Name, ohne Ordner)\n", r.Marketplace.Name)
	} else {
		origin := map[string]string{"option": "aus --from", "config": "aus der Nutzereinstellung", "repo": "aus diesem Repo"}[r.Marketplace.From]
		fmt.Fprintf(&b, "Marketplace %s · %s (%s)\n", r.Marketplace.Name, r.Marketplace.Path, origin)
	}
	for _, c := range r.Clients {
		b.WriteString("\n")
		if !c.Present {
			fmt.Fprintf(&b, "%s – nicht gefunden\n", c.Name)
			continue
		}
		fmt.Fprintf(&b, "%s · %s\n", c.Name, c.ConfigDir)
		if len(c.Manual) > 0 {
			if c.Marketplace.Action == KeepMarketplace {
				fmt.Fprintf(&b, "  Marketplace: %s\n", r.marketLine(c))
			}
			b.WriteString("  Stand nicht lesbar (siehe unten)\n")
			continue
		}
		if c.State == Blocked || (c.State == Failed && c.Marketplace.Action == DoNothing && len(c.Plugins) == 0) {
			b.WriteString("  übersprungen (siehe unten)\n")
			continue
		}
		fmt.Fprintf(&b, "  Marketplace: %s\n", r.marketLine(c))
		for _, p := range c.Plugins {
			fmt.Fprintf(&b, "  %s: %s\n", p.Name, r.pluginLine(p))
		}
		if c.Unverified != "" {
			fmt.Fprintf(&b, "  Stand danach nicht prüfbar: %s\n", c.Unverified)
		}
	}
	b.WriteString("\n")
	if r.end == "" {
		b.WriteString(r.Message + "\n")
	}
	for _, c := range r.Clients {
		if r.end != "" {
			b.WriteString(c.Message + "\n")
		}
	}
	if r.end != "" {
		b.WriteString(r.end + "\n")
	}
	if r.Next != "" {
		fmt.Fprintf(&b, "→ Weiter: %s\n", r.Next)
	}
	return b.String()
}

func (r *Report) marketLine(c ClientReport) string {
	m := c.Marketplace
	switch {
	case m.Error != "" && m.Action == AddMarketplace:
		return "nicht eingetragen: " + m.Error
	case m.Error != "":
		return "nicht ausgetragen: " + m.Error
	}
	switch m.Action {
	case AddMarketplace:
		switch {
		case r.Command == Doctor:
			return "nicht eingetragen"
		case m.Done:
			return "eingetragen"
		}
		return "wird eingetragen"
	case RemoveMarketplace:
		if m.Done {
			return "ausgetragen"
		}
		return "wird ausgetragen"
	case KeepMarketplace:
		return "eingetragen aus " + m.Source
	}
	return "nicht eingetragen"
}

func (r *Report) pluginLine(p PluginReport) string {
	v := func(s string) string {
		if s == "" {
			return "ohne Versionsangabe"
		}
		return s
	}
	note := ""
	if p.Note != "" {
		note = "; " + p.Note
	}
	if p.Error != "" {
		what := map[string]string{DoInstall: "nicht installiert", DoUpdate: "nicht aktualisiert", DoRemove: "nicht entfernt"}[p.Action]
		return what + ": " + p.Error
	}
	if r.Command == Doctor {
		switch p.Action {
		case DoInstall:
			return "nicht installiert, verfügbar: " + v(p.Available)
		case DoUpdate:
			return v(p.Installed) + " installiert, verfügbar: " + v(p.Available)
		case DoSkip:
			return "übersprungen: " + p.Note
		}
		if p.Available == "" {
			return v(p.Installed) + " installiert" + note
		}
		return v(p.Installed) + " installiert, aktuell" + note
	}
	switch p.Action {
	case DoInstall:
		if p.Done {
			return "installiert (" + v(p.Installed) + ")"
		}
		return "wird installiert (" + v(p.Available) + ")"
	case DoUpdate:
		if p.Done {
			return "von " + v(p.Before) + " auf " + v(p.Installed) + " aktualisiert"
		}
		return "wird von " + v(p.Installed) + " auf " + v(p.Available) + " aktualisiert"
	case DoRemove:
		if p.Done {
			return "entfernt"
		}
		return "wird entfernt (" + v(p.Installed) + ")"
	case DoSkip:
		return "übersprungen: " + p.Note
	}
	if p.Available == "" {
		return "installiert (" + v(p.Installed) + ")" + note
	}
	return "aktuell (" + v(p.Installed) + ")" + note
}
