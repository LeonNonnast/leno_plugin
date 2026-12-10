// Package adr ist der Objekttyp Entscheidung (`adr`). Ausgelesen wird, was
// Index und Darstellung brauchen: Ort, Titel, Status und Beziehungen
// (Feature object-model, „Weitere Typen“).
package adr

import (
	_ "embed"
	"path"
	"regexp"
	"strings"

	"github.com/LeonNonnast/my-plugins/cli/internal/intent"
	"github.com/LeonNonnast/my-plugins/cli/internal/objects"
)

//go:embed template.md
var template string

// Type ist die Typ-ID.
const Type = "adr"

var (
	nameRE   = regexp.MustCompile(`^ADR-[0-9]+`)
	titleRE  = regexp.MustCompile(`^(ADR-[0-9]+)\s*[–—:-]\s*(.*)$`)
	statusRE = regexp.MustCompile(`^(?:Entscheidungsstatus|Status):\s*(.+)$`)
)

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
	for i := d.Body - 1; i < len(d.Lines); i++ {
		if m := statusRE.FindStringSubmatch(strings.TrimSpace(d.Lines[i])); m != nil {
			status = Status(m[1])
			break
		}
	}
	if status == "" {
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
