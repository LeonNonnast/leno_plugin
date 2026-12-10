package install

import (
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// Format ist die Fassung der JSON-Ausgabe von install, uninstall und doctor.
const Format = "leno.install/1"

// Befehle.
const (
	Install   = "install"
	Uninstall = "uninstall"
	Doctor    = "doctor"
)

// Zustände eines Clients.
const (
	Ready    = "ready"    // nichts zu tun bzw. alles erledigt
	Changes  = "changes"  // Vorschau: es gäbe etwas zu tun
	Missing  = "missing"  // Client nicht installiert
	Blocked  = "blocked"  // keine Schreibrechte im Einstellungsordner
	Conflict = "conflict" // Marketplace gleichen Namens aus anderem Ort
	Failed   = "failed"   // Client hat einen Schritt nicht ausgeführt
)

// Schritte.
const (
	AddMarketplace    = "add"
	KeepMarketplace   = "keep"
	RemoveMarketplace = "remove"
	DoInstall         = "install"
	DoUpdate          = "update"
	DoKeep            = "keep"
	DoSkip            = "skip"
	DoRemove          = "remove"
	DoNothing         = "none"
)

// Options steuern einen Aufruf.
type Options struct {
	Command string   // install, uninstall, doctor
	From    string   // Ordner des Marketplace (--from)
	Name    string   // nur uninstall: Name des Marketplace, ohne dessen Ordner (--name)
	Root    string   // Repo des Aufrufs
	Clients []string // nur diese Clients (IDs); leer: alle
	Apply   bool     // ändern statt nur zeigen (--yes)
}

// Report ist das Ergebnis, als Text und als JSON (leno.install/1).
type Report struct {
	Format      string         `json:"format"`
	Command     string         `json:"command"`
	Applied     bool           `json:"applied"`
	OK          bool           `json:"ok"`
	Marketplace *Marketplace   `json:"marketplace"`
	Clients     []ClientReport `json:"clients"`
	Message     string         `json:"message"`
	Next        string         `json:"next"`
	end         string         // Schlusssatz für den Text
	args        string         // Optionen, die ein Folgeaufruf wiederholen muss (--from, --name, --client)
}

// ClientReport ist der Stand eines Clients.
type ClientReport struct {
	Client      string         `json:"client"`
	Name        string         `json:"name"`
	Present     bool           `json:"present"`
	ConfigDir   string         `json:"configDir"`
	State       string         `json:"state"`
	Message     string         `json:"message"`
	Marketplace MarketStep     `json:"marketplace"`
	Plugins     []PluginReport `json:"plugins"`
	Unverified  string         `json:"unverified"` // Stand nach dem Ausführen nicht lesbar: warum; sonst leer
	Manual      []string       `json:"manual"`     // Befehle zum Einrichten bzw. Entfernen von Hand, wenn der Client nicht antwortet; sonst leer
}

// did meldet, ob im Client ein Schritt ausgeführt wurde.
func (cr *ClientReport) did() bool {
	if cr.Marketplace.Done {
		return true
	}
	for _, p := range cr.Plugins {
		if p.Done {
			return true
		}
	}
	return false
}

// MarketStep ist der Schritt für den Marketplace im Client.
type MarketStep struct {
	Source string `json:"source"` // Ort, aus dem er eingetragen ist; leer: nicht eingetragen
	Action string `json:"action"` // add, keep, remove, none
	Done   bool   `json:"done"`
	Error  string `json:"error"`
}

// PluginReport ist ein Plugin im Client.
type PluginReport struct {
	Name      string `json:"name"`
	Installed string `json:"installed"` // installierte Version; leer: nicht installiert
	Before    string `json:"before"`    // installierte Version vor dem Aufruf
	Available string `json:"available"` // Version im Marketplace; leer: unbekannt oder nicht mehr darin
	Enabled   bool   `json:"enabled"`
	Action    string `json:"action"` // install, update, keep, skip, remove, none
	Note      string `json:"note"`
	Done      bool   `json:"done"`
	Error     string `json:"error"`
}

// Run plant und führt, mit Apply, einen Befehl aus. Ein Fehler kommt nur,
// wenn sich der Marketplace nicht bestimmen lässt (*Problem).
func Run(o Options, env Env) (*Report, error) {
	var mp *Marketplace
	var err error
	if o.Command == Uninstall && o.Name != "" && o.From == "" {
		if !ValidName(o.Name) {
			return nil, &Problem{Text: fmt.Sprintf("%q ist kein zulässiger Name eines Marketplace.", o.Name), Next: "leno uninstall --name <name> mit dem Namen, den leno doctor oder der Client nennt"}
		}
		mp = &Marketplace{Name: o.Name, From: "name"}
	} else if mp, err = FindMarketplace(o.From, o.Root, env.Getenv); err != nil {
		var p *Problem
		if o.Command == Uninstall && errors.As(err, &p) {
			p.Text += registered(env, o.Clients)
			p.Next = "leno uninstall --name <name> entfernt ihn ohne seinen Ordner; oder " + p.Next
		}
		return nil, err
	}
	r := &Report{Format: Format, Command: o.Command, Applied: o.Apply && o.Command != Doctor, Marketplace: mp, Clients: []ClientReport{}, args: followArgs(mp, o.Clients)}
	for _, c := range Clients {
		if !wanted(o.Clients, c.ID) {
			continue
		}
		r.Clients = append(r.Clients, runClient(c, mp, o, r.Applied, env))
	}
	r.summarize()
	return r, nil
}

// followArgs nennt die Optionen, die ein vorgeschlagener Folgeaufruf
// braucht, damit er denselben Marketplace und dieselben Clients trifft.
func followArgs(mp *Marketplace, clients []string) string {
	var a string
	switch {
	case mp.From == "name":
		a = " --name " + mp.Name
	case mp.From == "option" && filepath.IsAbs(mp.Path):
		a = " --from " + shellQuote(mp.Path)
	}
	if len(clients) > 0 {
		a += " --client " + strings.Join(clients, ",")
	}
	return a
}

// registered nennt die in den Clients eingetragenen Marketplaces, damit
// uninstall ohne Ordner den Namen findet.
func registered(env Env, ids []string) string {
	seen := map[string]bool{}
	var names []string
	for _, c := range Clients {
		if !wanted(ids, c.ID) {
			continue
		}
		prog, err := env.LookPath(c.Program)
		if err != nil {
			continue
		}
		ms, err := c.markets(env, prog)
		if err != nil {
			continue
		}
		for n := range ms {
			if !seen[n] {
				seen[n] = true
				names = append(names, n)
			}
		}
	}
	if len(names) == 0 {
		return ""
	}
	sort.Strings(names)
	return " Eingetragen sind: " + strings.Join(names, ", ") + "."
}

// KnownClient meldet, ob id ein unterstützter Client ist.
func KnownClient(id string) bool {
	for _, c := range Clients {
		if c.ID == id {
			return true
		}
	}
	return false
}

func wanted(list []string, id string) bool {
	if len(list) == 0 {
		return true
	}
	for _, x := range list {
		if x == id {
			return true
		}
	}
	return false
}

func runClient(c Client, mp *Marketplace, o Options, apply bool, env Env) ClientReport {
	cr := ClientReport{Client: c.ID, Name: c.Name, ConfigDir: c.ConfigDir(env.Getenv), Plugins: []PluginReport{}, Manual: []string{}, Marketplace: MarketStep{Action: DoNothing}}
	prog, err := env.LookPath(c.Program)
	if err != nil {
		cr.State = Missing
		cr.Message = fmt.Sprintf("%s ist auf diesem Rechner nicht installiert (Programm %s nicht gefunden) – übersprungen.", c.Name, c.Program)
		return cr
	}
	cr.Present = true
	if o.Command != Doctor && cr.ConfigDir != "" {
		if err := env.Writable(cr.ConfigDir); err != nil {
			cr.State = Blocked
			cr.Message = fmt.Sprintf("Keine Schreibrechte im Ordner %s – %s übersprungen.", cr.ConfigDir, c.Name)
			return cr
		}
	}
	st, err := c.read(env, prog, mp.Name)
	if err != nil {
		cr.State = Failed
		cr.Message = fmt.Sprintf("%s: %v.", c.Name, strings.TrimSuffix(err.Error(), "."))
		var te *TimeoutError
		if errors.As(err, &te) {
			cr.Marketplace.Source = st.Source
			if st.Known {
				cr.Marketplace.Action = KeepMarketplace
			}
			hang := fmt.Sprintf("%s antwortet nicht auf `%s` (nach %s abgebrochen) – Stand nicht lesbar", c.Name, strings.TrimSuffix(te.Cmd, " --json"), seconds(te.After))
			if st.Known && mp.Path != "" && !samePlace(st.Source, mp.Path) {
				// Befehle von Hand träfen den Marketplace aus dem anderen Ort.
				cr.State = Conflict
				cr.Message = fmt.Sprintf("%s; der Marketplace %s ist dort aus %s eingetragen, nicht aus %s – %s bleibt unverändert.", hang, mp.Name, st.Source, mp.Path, c.Name)
				return cr
			}
			cr.Manual = manual(c, mp, o.Command, st)
			what := "Einrichten von Hand"
			if o.Command == Uninstall {
				what = "Entfernen von Hand"
			}
			if len(cr.Manual) == 0 {
				// uninstall --name ohne eingetragenen Marketplace: welche
				// Plugins noch da sind, kann nur der Client selbst zeigen.
				cr.Manual = []string{c.Program + " plugin list"}
				what = "nachsehen, ob noch Plugins aus " + mp.Name + " installiert sind"
			}
			cr.Message = fmt.Sprintf("%s; %s: %s.", hang, what, "`"+strings.Join(cr.Manual, "` und `")+"`")
		}
		return cr
	}
	cr.Marketplace.Source = st.Source
	plan(c, mp, o.Command, st, &cr)
	for i := range cr.Plugins {
		cr.Plugins[i].Before = cr.Plugins[i].Installed
	}
	if cr.State == Conflict {
		return cr
	}
	if apply && cr.State == Changes {
		execute(c, prog, mp, env, &cr)
		if after, err := c.read(env, prog, mp.Name); err == nil {
			verify(o.Command, after, &cr)
		} else if cr.did() {
			cr.Unverified = err.Error()
		}
	}
	cr.State, cr.Message = clientState(c, o.Command, apply, &cr)
	return cr
}

// manual nennt die Befehle, mit denen der Mensch den Client selbst
// einrichtet bzw. leert, wenn leno den Stand nicht lesen kann.
// Ist die Liste der Marketplaces gelesen, entfällt der Schritt für den
// Marketplace, wenn er schon (bzw. nicht mehr) eingetragen ist.
func manual(c Client, mp *Marketplace, command string, st state) []string {
	l := []string{}
	if command == Uninstall {
		for _, p := range mp.Plugins {
			if p.Problem == "" && (c.Mods || !p.Mod) {
				l = append(l, strings.Join(append([]string{c.Program}, c.removePlugin(p.Name + "@" + mp.Name)[:3]...), " "))
			}
		}
		if !st.Read || st.Known {
			l = append(l, strings.Join(append([]string{c.Program}, c.removeMarketplace(mp.Name)[:4]...), " "))
		}
		return l
	}
	if !st.Read || !st.Known {
		l = append(l, fmt.Sprintf("%s plugin marketplace add %s", c.Program, shellQuote(mp.Path)))
	}
	for _, p := range mp.Plugins {
		if p.Problem == "" && (c.Mods || !p.Mod) {
			l = append(l, strings.Join(append([]string{c.Program}, c.installPlugin(p.Name + "@" + mp.Name)[:3]...), " "))
		}
	}
	return l
}

// plan legt die Schritte fest.
func plan(c Client, mp *Marketplace, command string, st state, cr *ClientReport) {
	if command == Uninstall && st.Known && mp.Path != "" && !samePlace(st.Source, mp.Path) {
		cr.State = Conflict
		cr.Message = fmt.Sprintf("Der Marketplace %s ist in %s aus %s eingetragen, nicht aus %s – %s bleibt unverändert.", mp.Name, c.Name, st.Source, mp.Path, c.Name)
		return
	}
	if command == Uninstall {
		for _, name := range sortedKeys(st.Plugins) {
			in := st.Plugins[name]
			cr.Plugins = append(cr.Plugins, PluginReport{Name: name, Installed: in.Version, Enabled: in.Enabled, Action: DoRemove, Available: available(mp, name)})
		}
		if st.Known {
			cr.Marketplace.Action = RemoveMarketplace
		}
		cr.State = Changes
		if !st.Known && len(cr.Plugins) == 0 {
			cr.State = Ready
		}
		return
	}
	if st.Known && !samePlace(st.Source, mp.Path) {
		cr.State = Conflict
		cr.Message = fmt.Sprintf("Der Marketplace %s ist in %s schon aus %s eingetragen, nicht aus %s – %s bleibt unverändert.", mp.Name, c.Name, st.Source, mp.Path, c.Name)
	}
	cr.Marketplace.Action = AddMarketplace
	if st.Known {
		cr.Marketplace.Action = KeepMarketplace
	}
	seen := map[string]bool{}
	for _, p := range mp.Plugins {
		seen[p.Name] = true
		in, has := st.Plugins[p.Name]
		pr := PluginReport{Name: p.Name, Available: p.Version, Installed: in.Version, Enabled: in.Enabled}
		switch {
		case p.Problem != "":
			pr.Action, pr.Note = DoSkip, p.Problem
		case p.Mod && !c.Mods && !has:
			pr.Action, pr.Note = DoSkip, "Mod, gibt es nur für Claude Code"
		case p.Mod && !c.Mods:
			pr.Action, pr.Note = DoKeep, "Mod, gibt es nur für Claude Code; trotzdem installiert"
		case !has:
			pr.Action = DoInstall
		case p.Version != "" && in.Version != p.Version:
			pr.Action = DoUpdate
		default:
			pr.Action = DoKeep
		}
		if has && pr.Action == DoKeep && pr.Note == "" && p.Problem == "" && p.Version == "" {
			pr.Note = "ohne Version – Aktualisierung nicht erkennbar"
		}
		if has && !in.Enabled && pr.Action == DoKeep {
			pr.Note = joinNote(pr.Note, "ausgeschaltet")
		}
		cr.Plugins = append(cr.Plugins, pr)
	}
	for _, name := range sortedKeys(st.Plugins) {
		if !seen[name] {
			in := st.Plugins[name]
			cr.Plugins = append(cr.Plugins, PluginReport{Name: name, Installed: in.Version, Enabled: in.Enabled, Action: DoKeep, Note: "nicht mehr im Marketplace"})
		}
	}
	if cr.State == Conflict {
		return
	}
	cr.State = Ready
	if cr.Marketplace.Action == AddMarketplace {
		cr.State = Changes
	}
	for _, p := range cr.Plugins {
		if p.Action == DoInstall || p.Action == DoUpdate {
			cr.State = Changes
		}
	}
}

func joinNote(a, b string) string {
	if a == "" {
		return b
	}
	return a + "; " + b
}

func available(mp *Marketplace, name string) string {
	for _, p := range mp.Plugins {
		if p.Name == name {
			return p.Version
		}
	}
	return ""
}

// execute führt die Schritte über die Befehle des Clients aus.
func execute(c Client, prog string, mp *Marketplace, env Env, cr *ClientReport) {
	id := func(name string) string { return name + "@" + mp.Name }
	if cr.Marketplace.Action == AddMarketplace {
		if _, err := env.Run(prog, c.addMarketplace(mp.Path)...); err != nil {
			cr.Marketplace.Error = err.Error()
			for i := range cr.Plugins {
				if cr.Plugins[i].Action == DoInstall || cr.Plugins[i].Action == DoUpdate {
					cr.Plugins[i].Error = "nicht versucht, weil der Marketplace nicht eingetragen werden konnte"
				}
			}
			return
		}
		cr.Marketplace.Done = true
	}
	for i := range cr.Plugins {
		p := &cr.Plugins[i]
		var args []string
		switch p.Action {
		case DoInstall:
			args = c.installPlugin(id(p.Name))
		case DoUpdate:
			args = c.updatePlugin(id(p.Name))
		case DoRemove:
			args = c.removePlugin(id(p.Name))
		default:
			continue
		}
		if _, err := env.Run(prog, args...); err != nil {
			p.Error = err.Error()
			continue
		}
		p.Done = true
	}
	if cr.Marketplace.Action == RemoveMarketplace {
		for _, p := range cr.Plugins {
			if p.Action == DoRemove && !p.Done {
				cr.Marketplace.Error = "nicht ausgetragen, weil noch Plugins daraus installiert sind"
				return
			}
		}
		if _, err := env.Run(prog, c.removeMarketplace(mp.Name)...); err != nil {
			cr.Marketplace.Error = err.Error()
			return
		}
		cr.Marketplace.Done = true
	}
}

// verify gleicht das Ergebnis mit dem Stand nach dem Ausführen ab: Erledigt
// ist, was der Client danach auch so meldet.
func verify(command string, after state, cr *ClientReport) {
	cr.Marketplace.Source = after.Source
	for i := range cr.Plugins {
		p := &cr.Plugins[i]
		in, has := after.Plugins[p.Name]
		if !p.Done {
			continue
		}
		switch p.Action {
		case DoInstall, DoUpdate:
			if !has {
				p.Done, p.Error = false, "danach nicht installiert"
				continue
			}
			p.Installed, p.Enabled = in.Version, in.Enabled
			if p.Available != "" && in.Version != p.Available {
				p.Done, p.Error = false, fmt.Sprintf("danach in Version %s statt %s", in.Version, p.Available)
			}
		case DoRemove:
			if has {
				p.Done, p.Error = false, "danach noch installiert"
				continue
			}
			p.Installed = ""
		}
	}
	if cr.Marketplace.Done {
		if (cr.Marketplace.Action == AddMarketplace) != after.Known {
			cr.Marketplace.Done = false
			cr.Marketplace.Error = "danach nicht wie erwartet eingetragen"
		}
	}
}

func clientState(c Client, command string, apply bool, cr *ClientReport) (string, string) {
	failed := cr.Marketplace.Error != ""
	for _, p := range cr.Plugins {
		if p.Error != "" {
			failed = true
		}
	}
	did := summary(cr, true)
	if !failed && cr.Unverified != "" {
		return Failed, fmt.Sprintf("%s: %s, aber der Stand danach ist nicht prüfbar (%s); leno doctor zeigt ihn.", c.Name, did, strings.TrimSuffix(cr.Unverified, "."))
	}
	if failed {
		msg := fmt.Sprintf("%s: nicht alles ging, Einzelheiten stehen bei den Schritten; ein erneuter Aufruf setzt fort.", c.Name)
		if did != "" {
			msg = fmt.Sprintf("%s: %s; nicht alles ging, Einzelheiten stehen bei den Schritten; ein erneuter Aufruf setzt fort.", c.Name, did)
		}
		return Failed, msg
	}
	switch {
	case cr.State == Changes && apply:
		return Ready, fmt.Sprintf("%s: %s.", c.Name, did)
	case cr.State == Changes && command == Doctor:
		return Changes, fmt.Sprintf("%s ist nicht auf dem aktuellen Stand.", c.Name)
	case cr.State == Changes:
		return Changes, fmt.Sprintf("%s: %s.", c.Name, summary(cr, false))
	case cr.State == Ready && command == Uninstall:
		return Ready, fmt.Sprintf("%s: nichts zu entfernen.", c.Name)
	case cr.State == Ready:
		return Ready, fmt.Sprintf("%s ist aktuell.", c.Name)
	}
	return cr.State, cr.Message
}

// summary fasst die Schritte in Alltagssprache zusammen: erledigte (done)
// oder anstehende.
func summary(cr *ClientReport, done bool) string {
	var parts []string
	m := cr.Marketplace
	if m.Done == done && m.Error == "" {
		switch m.Action {
		case AddMarketplace:
			parts = append(parts, pick(done, "Marketplace eingetragen", "Marketplace eintragen"))
		case RemoveMarketplace:
			parts = append(parts, pick(done, "Marketplace ausgetragen", "Marketplace austragen"))
		}
	}
	count := map[string]int{}
	for _, p := range cr.Plugins {
		if p.Done == done && p.Error == "" {
			count[p.Action]++
		}
	}
	for _, a := range []struct{ action, did, todo string }{
		{DoInstall, "installiert", "installieren"},
		{DoUpdate, "aktualisiert", "aktualisieren"},
		{DoRemove, "entfernt", "entfernen"},
	} {
		if n := count[a.action]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s %s", plugins(n), pick(done, a.did, a.todo)))
		}
	}
	return strings.Join(parts, ", ")
}

func plugins(n int) string {
	if n == 1 {
		return "1 Plugin"
	}
	return fmt.Sprintf("%d Plugins", n)
}

func pick(b bool, yes, no string) string {
	if b {
		return yes
	}
	return no
}
