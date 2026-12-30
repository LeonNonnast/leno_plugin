// Package adr ist der Objekttyp Entscheidung (`adr`). Ausgelesen wird, was
// Index und Darstellung brauchen: Ort, Titel, Status und Beziehungen
// (Feature object-model, „Weitere Typen“).
package adr

import (
	_ "embed"
	"path"
	"regexp"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
)

//go:embed template.md
var template string

// Type ist die Typ-ID.
const Type = "adr"

var (
	nameRE  = regexp.MustCompile(`^ADR-[0-9]+`)
	titleRE = regexp.MustCompile(`^(ADR-[0-9]+)\s*[–—:-]\s*(.*)$`)
	// lineRE zerlegt die Statuszeile: Anfang bis zum Wert, Wert, Rest ab „·“.
	lineRE = regexp.MustCompile(`^(\s*(?:Entscheidungsstatus|Status):[ \t]*)([^·]*?)([ \t]*·.*)?$`)
	// looseRE: Zeile, die eine Statuszeile sein will, aber nicht lesbar ist
	// (z. B. ohne Doppelpunkt). Zählt nur, wenn es keine lesbare gibt.
	looseRE = regexp.MustCompile(`^\s*(?:Entscheidungsstatus\b|Status\s*:)`)
)

// statusLine ist die eine Regel, nach der Leser und `leno adr accept` die
// Statuszeile finden: die erste Zeile ab dem Inhalt (Index body-1), die mit
// „Entscheidungsstatus:“ oder „Status:“ beginnt; Code-Blöcke und
// HTML-Kommentare zählen nicht (objects.Prose). at ist ihr Index (-1: keine),
// m die Zerlegung nach lineRE. Gibt es keine, ist near der Index der ersten
// Zeile, die eine Statuszeile sein will (-1: keine). lines sind ohne BOM und
// ohne „\r“.
func statusLine(lines []string, body int) (at int, m []string, near int) {
	near = -1
	var prose objects.Prose
	for i := body - 1; i >= 0 && i < len(lines); i++ {
		if prose.Skip(lines[i]) {
			continue
		}
		if m := lineRE.FindStringSubmatch(lines[i]); m != nil {
			return i, m, -1
		}
		if near < 0 && looseRE.MatchString(lines[i]) {
			near = i
		}
	}
	return -1, nil, near
}

const expected = "erwartet „Entscheidungsstatus: vorgeschlagen · Datum: …“"

func init() {
	objects.Register(&objects.Adapter{
		Type:       Type,
		Label:      "Entscheidungen",
		Configured: func(c *intent.Config, p string) bool { return objects.InDir(p, c.AdrDir, nameRE) },
		Convention: func(p string) bool { return objects.InDir(p, "docs/adr", nameRE) },
		ConfigKeys: []string{"adr_dir"},
		Read:       read,
		New:        &objects.NewSpec{Template: template, DirKey: "adr_dir", Prefix: "ADR", NeedsTitle: true},
	})
}

func read(_ *objects.Context, f objects.File) (*objects.Object, []objects.Finding) {
	d := objects.ParseDoc(f.Text)
	var out []objects.Finding
	id := nameRE.FindString(path.Base(f.Path))
	title, line := d.Title, d.TitleAt
	if m := titleRE.FindStringSubmatch(d.Title); m != nil {
		if id == "" {
			id = m[1]
		}
		title = strings.TrimSpace(m[2])
	}
	if id == "" {
		id = strings.TrimSuffix(path.Base(f.Path), ".md")
	}
	if title == "" {
		out = append(out, objects.Finding{Path: f.Path, Kind: objects.Hint, Message: "Titel fehlt (Zeile „# ADR-0001 – …“)."})
		title, line = id, 1
	}
	status := ""
	at, m, near := statusLine(d.Lines, d.Body)
	switch {
	case at >= 0:
		if status = Status(m[2]); status == "" {
			out = append(out, objects.Finding{Path: f.Path, Line: at + 1, Kind: objects.Hint, Message: "Statuszeile ohne Wert (" + expected + ")."})
		}
	case near >= 0:
		out = append(out, objects.Finding{Path: f.Path, Line: near + 1, Kind: objects.Hint,
			Message: "„" + strings.TrimSpace(d.Lines[near]) + "“ ist keine lesbare Statuszeile (" + expected + ")."})
	default:
		out = append(out, objects.Finding{Path: f.Path, Kind: objects.Hint, Message: "Status fehlt (Zeile „Entscheidungsstatus: …“)."})
	}
	return &objects.Object{ID: id, Title: title, Line: line, Status: status, Fields: Fields{Open: objects.OpenQuestions(d)}}, out
}

// Fields sind die Angaben eines ADRs im Vertrag über Status hinaus.
type Fields struct {
	// Open: ungeklärte Vorschläge (Kennzeichen „(Vorschlag, offen)“).
	Open []objects.OpenQuestion `json:"open"`
}

// Status liefert den Wortlaut des Status ohne Zusatz in Klammern und ohne
// weitere Angaben hinter „·“ (angenommen (von Leon entschieden) · Datum → angenommen).
func Status(s string) string {
	if i := strings.Index(s, "·"); i >= 0 {
		s = s[:i]
	}
	if i := strings.Index(s, "("); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}
