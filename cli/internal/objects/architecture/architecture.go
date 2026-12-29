// Package architecture ist der Objekttyp Architektur (`architecture`,
// Feature design-phases, ADR-0008): ARCHITECTURE.md hält nur, was sich nicht
// ableiten lässt – Leitideen und Qualitätsziele, dazu optional Verweise auf
// ADRs. Komponenten leitet leno ab (Typ component); ein Abschnitt, der sie
// aufzählt, ergibt eine eigene Meldung.
//
// Erkennen nach ADR-0003 ohne Kopf: die Datei aus leno.yaml `architecture:`
// (Standard ARCHITECTURE.md im Stamm), sonst exakt ARCHITECTURE.md in einem
// Ordner; liegt sie weder im Stamm noch neben einem CONCEPT.md oder Manifest,
// gibt es einen Hinweis.
package architecture

import (
	_ "embed"
	"fmt"
	"path"
	"regexp"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects/component"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects/concept"
)

//go:embed template.md
var template string

// Type ist die Typ-ID.
const Type = "architecture"

// FileName ist der Name nach Konvention (Groß- und Kleinschreibung zählen).
const FileName = "ARCHITECTURE.md"

// Abschnitte mit eigener Bedeutung.
const (
	Principles = "Leitideen"
	Qualities  = "Qualitätsziele"
	Decisions  = "Entscheidungen"
)

var required = []string{Principles, Qualities}

var (
	// componentsRE: Überschrift eines Abschnitts, der Komponenten aufzählt
	// (Vorschlag, offen: welche Wörter zählen).
	componentsRE = regexp.MustCompile(`(?i)komponente|baustein|modul|component|building block`)
	adrRE        = regexp.MustCompile(`\bADR-[0-9]+\b`)
	suffixRE     = regexp.MustCompile(`(?:^|\s+)[–—-]\s*Architektur\s*$`)
	itemRE       = regexp.MustCompile(`^\s*(?:[-*]|[0-9]+\.)\s+(.*)$`)
	// placeholderRE: Zeile oder Listenpunkt, der nur ein Platzhalter der Vorlage ist.
	placeholderRE = regexp.MustCompile(`^\[[^\]]*\]$`)
)

func init() {
	objects.Register(&objects.Adapter{
		Type:       Type,
		Label:      "Architektur",
		Configured: func(c *intent.Config, p string) bool { return c.Architecture != "" && p == c.Architecture },
		Convention: func(p string) bool { return path.Base(p) == FileName },
		ConfigKeys: []string{"architecture"},
		Read:       read,
		New:        &objects.NewSpec{Template: template, FileKey: "architecture", CheckDir: checkDir},
	})
}

// checkDir: Eine ARCHITECTURE.md außerhalb des Stamms gehört neben das
// CONCEPT.md oder Manifest einer Komponente; sonst fände leno sie zwar,
// meldete sie aber.
func checkDir(root, dir string) error {
	if dir == "." || component.IsComponentDir(root, dir) {
		return nil
	}
	return fmt.Errorf("--dir %s ist keine Komponente: Der Ordner hat weder ein CONCEPT.md noch ein Manifest. Erst das Konzept anlegen (leno new concept --dir %s), dann die Architektur.", dir, dir)
}

// Section ist ein Abschnitt mit Fundstelle und Text (wie beim Konzept: ohne
// Kommentare, Platzhalter und Hervorhebungen).
type Section struct {
	Name string `json:"name"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

// Fields sind die Angaben einer Architektur im Vertrag.
type Fields struct {
	Folder   string    `json:"folder"` // Ordner relativ zum Repo, „.“ im Stamm
	Sections []Section `json:"sections"`
	// Decisions: Kennungen der ADRs aus „Entscheidungen“, jede einmal.
	Decisions []string `json:"decisions"`
}

// Title ist die erste „#“-Überschrift ohne „– Architektur“; fehlt sie, der
// Ordnername, im Stamm der Name des Repos.
func Title(heading, folder, repo string) string {
	t := strings.TrimSpace(suffixRE.ReplaceAllString(heading, ""))
	if t != "" && t != "Architektur" {
		return t
	}
	if folder == "." || folder == "" {
		if repo != "" {
			return repo
		}
		return "Architektur"
	}
	return path.Base(folder)
}

func read(ctx *objects.Context, f objects.File) (*objects.Object, []objects.Finding) {
	d := objects.ParseDoc(f.Text)
	var out []objects.Finding
	add := func(line int, kind, msg string) {
		out = append(out, objects.Finding{Path: f.Path, Line: line, Kind: kind, Message: msg})
	}
	folder := path.Dir(f.Path)
	title, line := Title(d.Title, folder, ctx.RepoName), d.TitleAt
	if d.Title == "" {
		add(0, objects.Hint, "Titel fehlt (Zeile „# … – Architektur“).")
		line = 1
	}
	if f.Path != ctx.Config.Architecture && folder != "." && !component.IsComponentDir(ctx.Root, folder) {
		add(0, objects.Hint, "ARCHITECTURE.md liegt weder im Stamm noch neben einem CONCEPT.md oder Manifest einer Komponente.")
	}

	tpl, _, err := ctx.Template(Type)
	if err != nil {
		add(0, objects.Error, err.Error())
	}
	inSchema := map[string]bool{}
	for _, h := range objects.Headings(tpl) {
		inSchema[h] = true
	}
	fields := Fields{Folder: folder, Sections: []Section{}, Decisions: []string{}}
	seen := map[string]int{}
	for _, s := range d.Sections {
		if first, dup := seen[s.Name]; dup {
			add(s.Line, objects.Error, fmt.Sprintf("Abschnitt „%s“ steht doppelt (zuerst in Zeile %d).", s.Name, first))
			continue
		}
		seen[s.Name] = s.Line
		body := concept.Body(s)
		fields.Sections = append(fields.Sections, Section{Name: s.Name, Line: s.Line, Text: body})
		switch {
		case inSchema[s.Name]:
		case componentsRE.MatchString(s.Name):
			add(s.Line, objects.Hint, fmt.Sprintf("Abschnitt „%s“ zählt Komponenten auf; die leitet leno ab (leno objects --type component). Abschnitt entfernen, Leitideen und Qualitätsziele bleiben.", s.Name))
			continue
		case len(inSchema) > 0:
			add(s.Line, objects.Hint, fmt.Sprintf("Abschnitt „%s“ gehört nicht zum Schema der Vorlage (Leitideen, Qualitätsziele, Entscheidungen).", s.Name))
		}
		if body == "" {
			add(s.Line, objects.Hint, fmt.Sprintf("Abschnitt „%s“ ist leer.", s.Name))
		}
	}
	for _, name := range required {
		if _, ok := seen[name]; !ok {
			add(0, objects.Hint, fmt.Sprintf("Abschnitt „%s“ fehlt.", name))
		}
	}
	if s, ok := d.Section(Decisions); ok {
		fields.Decisions = decisions(s, add)
	}
	return &objects.Object{ID: folder, Title: title, Line: line, Fields: fields}, out
}

// decisions liest die Kennungen der ADRs aus „Entscheidungen“; eine Zeile
// ohne ADR ergibt einen Hinweis, denn Entscheidungen selbst stehen im ADR.
func decisions(s objects.Section, add func(int, string, string)) []string {
	out := []string{}
	seen := map[string]bool{}
	var prose objects.Prose
	for i, l := range s.Lines {
		if prose.Skip(l) {
			continue
		}
		t := strings.TrimSpace(l)
		if m := itemRE.FindStringSubmatch(l); m != nil {
			t = strings.TrimSpace(m[1])
		}
		if t == "" || placeholderRE.MatchString(t) {
			continue
		}
		ids := adrRE.FindAllString(t, -1)
		if len(ids) == 0 {
			add(s.Start+i, objects.Hint, "„Entscheidungen“ nennt nur Verweise auf ADRs; diese Zeile nennt keines (Entscheidung als ADR festhalten: leno new adr).")
			continue
		}
		for _, id := range ids {
			if !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	return out
}
