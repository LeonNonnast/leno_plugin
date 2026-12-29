// Package changelog ist der Objekttyp Changelog-Eintrag (`changelog`,
// Feature changelog-view). Quelle ist eine einzige Datei: CHANGELOG.md im
// Stamm oder der Ort aus `changelog:` in leno.yaml. Jeder „## “-Abschnitt
// ist ein Eintrag, neueste oben wie in der Datei. Weil die Einträge keine
// eigenen Dateien sind, findet der Adapter sie selbst (Discover); Link
// knüpft die genannten Intents und meldet solche, die es nicht gibt.
//
// Erzeugen entfällt: Einträge schreibt der Agent im Rahmen eines Tasks mit
// der Pflicht `changelog` (Skill leno-intent).
package changelog

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	"github.com/LeonNonnast/leno_plugin/cli/internal/pytext"
)

// Type ist die Typ-ID.
const Type = "changelog"

var (
	// itemRE: Listenpunkt („- “, „* “, „+ “, „1. “, „1) “).
	itemRE = regexp.MustCompile(`^\s*(?:[-*+]|[0-9]+[.)])\s+(.*)$`)
	// subRE: Unterabschnitt im Eintrag, z. B. „### Added“ (Keep a Changelog).
	subRE = regexp.MustCompile(`^#{3,6}\s+(.*?)[\s#]*$`)
	// IntentRE erkennt einen genannten Intent im Text eines Punkts.
	IntentRE = regexp.MustCompile(`\bI-[0-9]+\b`)
	// versionRE: Version am Anfang der Überschrift, z. B. „0.3.0“, „[1.2]“, „v2.0.0-rc.1“.
	versionRE = regexp.MustCompile(`^\[?v?([0-9]+\.[0-9]+(?:\.[0-9]+)?(?:[-+][0-9A-Za-z.-]+)?)\]?(?:\s|$)`)
	// dateRE: Datum in der Überschrift (JJJJ-MM-TT).
	dateRE = regexp.MustCompile(`\b([0-9]{4}-[0-9]{2}-[0-9]{2})\b`)
)

func init() {
	objects.Register(&objects.Adapter{
		Type:       Type,
		Label:      "Changelog-Einträge",
		ConfigKeys: []string{"changelog"},
		Discover:   discover,
		Link:       link,
	})
}

// Item ist ein Punkt eines Eintrags.
type Item struct {
	Text string `json:"text"`
	Line int    `json:"line"`
	// Section ist der Unterabschnitt („### Added“), leer ohne.
	Section string `json:"section"`
	// Intents nennt die Kennungen der Intents im Text, jede einmal.
	Intents []string `json:"intents"`
}

// Fields sind die Angaben eines Eintrags im Vertrag.
type Fields struct {
	Version *string `json:"version"` // aus der Überschrift, sonst null
	Date    *string `json:"date"`    // JJJJ-MM-TT aus der Überschrift, sonst null
	Items   []Item  `json:"items"`
	// Intents: alle genannten Intents des Eintrags, jeder einmal, in der Reihenfolge der Punkte.
	Intents []string `json:"intents"`
}

// Entry ist ein ausgelesener Eintrag samt Angaben.
type Entry struct {
	ID, Title string
	Line      int
	Fields    Fields
}

// Parse zerlegt den Text eines Changelogs (Pfad nur für Meldungen) in
// Einträge. Hat die Datei keine „## “-Abschnitte, ist der ganze Text ein
// Eintrag, dazu gibt es einen Hinweis.
func Parse(path, text string) ([]Entry, []objects.Finding) {
	d := objects.ParseDoc(text)
	var out []objects.Finding
	var entries []Entry
	if len(d.Sections) == 0 {
		title, line := d.Title, d.TitleAt
		if title == "" {
			title, line = "Changelog", 1
		}
		start := d.Body
		if d.TitleAt > 0 {
			start = d.TitleAt + 1
		}
		var lines []string
		if start-1 < len(d.Lines) {
			lines = d.Lines[start-1:]
		}
		entries = append(entries, entry(title, line, start, lines))
		out = append(out, objects.Finding{Path: path, Line: line, Kind: objects.Hint,
			Message: "Keine Abschnitte „## …“; der ganze Text gilt als ein Eintrag."})
	}
	for _, s := range d.Sections {
		entries = append(entries, entry(s.Name, s.Line, s.Start, s.Lines))
	}
	// Gleiche Kennung (z. B. zweimal dasselbe Datum): ab der zweiten mit Zähler („2026-12-10 (2)“).
	seen := map[string]int{}
	for i := range entries {
		e := &entries[i]
		seen[e.ID]++
		if n := seen[e.ID]; n > 1 {
			e.ID = fmt.Sprintf("%s (%d)", e.ID, n)
		}
		if len(e.Fields.Items) == 0 {
			out = append(out, objects.Finding{Path: path, Line: e.Line, Kind: objects.Hint,
				Message: fmt.Sprintf("Eintrag „%s“ hat keine Punkte.", e.Title)})
		}
	}
	return entries, out
}

// key liefert die Kennung eines Eintrags: Version, sonst Datum, sonst die Überschrift.
func key(title string, f Fields) string {
	switch {
	case f.Version != nil:
		return *f.Version
	case f.Date != nil:
		return *f.Date
	}
	return title
}

// entry liest einen Abschnitt; start ist die Zeile seines ersten Inhalts.
func entry(title string, line, start int, lines []string) Entry {
	f := Fields{Items: []Item{}, Intents: []string{}}
	if m := versionRE.FindStringSubmatch(title); m != nil {
		v := m[1]
		f.Version = &v
	}
	if m := dateRE.FindStringSubmatch(title); m != nil {
		d := m[1]
		f.Date = &d
	}
	section := ""
	cur := -1 // Index des Punkts, den eine folgende Zeile fortsetzt; -1: keiner
	var prose objects.Prose
	for i, l := range lines {
		if prose.Skip(l) {
			cur = -1
			continue
		}
		t := pytext.Strip(l)
		m := itemRE.FindStringSubmatch(l)
		switch {
		case t == "":
			cur = -1
		case subRE.MatchString(l):
			section = subRE.FindStringSubmatch(l)[1]
			cur = -1
		case m != nil:
			// Auch ein eingerückter Punkt unter einem anderen ist ein eigener Punkt.
			f.Items = append(f.Items, Item{Text: pytext.Strip(m[1]), Line: start + i, Section: section})
			cur = len(f.Items) - 1
		case cur >= 0:
			// Fortsetzung des Punkts in der nächsten Zeile.
			f.Items[cur].Text += " " + t
		default:
			// Freier Absatz ohne Listenzeichen: ebenfalls ein Punkt.
			f.Items = append(f.Items, Item{Text: t, Line: start + i, Section: section})
			cur = len(f.Items) - 1
		}
	}
	seen := map[string]bool{}
	for i := range f.Items {
		it := &f.Items[i]
		it.Intents = []string{}
		for _, id := range IntentRE.FindAllString(it.Text, -1) {
			if !contains(it.Intents, id) {
				it.Intents = append(it.Intents, id)
			}
			if !seen[id] {
				seen[id] = true
				f.Intents = append(f.Intents, id)
			}
		}
	}
	return Entry{ID: key(title, f), Title: title, Line: line, Fields: f}
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// Path liefert den Ort des Changelogs: `changelog:` aus leno.yaml, Standard CHANGELOG.md.
func Path(ctx *objects.Context) string {
	if p := ctx.Config.Changelog; p != "" {
		return p
	}
	return "CHANGELOG.md"
}

func discover(ctx *objects.Context) ([]*objects.Object, []objects.Relation, []objects.Finding) {
	rel := Path(ctx)
	raw, err := os.ReadFile(filepath.Join(ctx.Root, filepath.FromSlash(rel)))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil, nil // kein Changelog: zeigt der Reiter; die Meldung zu leno.yaml kommt aus dem Scan
	}
	if err != nil {
		return nil, nil, []objects.Finding{{Path: rel, Kind: objects.Error, Message: "Datei nicht lesbar."}}
	}
	entries, fs := Parse(rel, pytext.UniversalNewlines(pytext.TrimBOM(string(raw))))
	objs := make([]*objects.Object, 0, len(entries))
	for _, e := range entries {
		objs = append(objs, &objects.Object{ID: e.ID, Title: e.Title, Path: rel, Line: e.Line, Fields: e.Fields})
	}
	return objs, nil, fs
}

// link knüpft Einträge an die genannten Intents; einen Intent, den es nicht
// gibt, meldet es als Hinweis an der Zeile des Punkts.
func link(ix *objects.Index) ([]objects.Relation, []objects.Finding) {
	var rels []objects.Relation
	var out []objects.Finding
	_, hasIntents := objects.Lookup("intent")
	for _, o := range ix.OfType(Type) {
		f, ok := o.Fields.(Fields)
		if !ok {
			continue
		}
		linked := map[string]bool{}
		for _, it := range f.Items {
			for _, id := range it.Intents {
				if !hasIntents {
					continue
				}
				if ix.Get("intent", id) == nil {
					out = append(out, objects.Finding{Path: o.Path, Line: it.Line, Kind: objects.Hint,
						Message: fmt.Sprintf("Intent %s gibt es nicht.", id)})
					continue
				}
				if !linked[id] {
					linked[id] = true
					rels = append(rels, objects.Relation{Kind: objects.References, From: o.Key(), To: "intent:" + id})
				}
			}
		}
	}
	return rels, out
}
