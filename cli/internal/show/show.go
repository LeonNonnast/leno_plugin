// Package show liefert die Details eines Objekts für `leno show <kennung>`
// (Feature feature-tree): einer Entscheidung (ADR-…), eines Intents (I-…)
// oder eines Features (F-…). Die Abschnitte folgen den ##-Überschriften der
// Vorlage des Typs, ohne Kommentare, Platzhalter und Hervorhebungen; dazu die
// Angaben aus dem Kopf und beim Intent die Tasks und Branches. Die Ausgabe
// folgt dem Vertrag leno.show/1 (smr/contract/README.md) und hängt nur von
// den Dateien und den Branchnamen ab.
package show

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/LeonNonnast/my-plugins/cli/internal/gitx"
	lenointent "github.com/LeonNonnast/my-plugins/cli/internal/intent"
	"github.com/LeonNonnast/my-plugins/cli/internal/objects"
	"github.com/LeonNonnast/my-plugins/cli/internal/objects/concept"
	objintent "github.com/LeonNonnast/my-plugins/cli/internal/objects/intent"
	"github.com/LeonNonnast/my-plugins/cli/internal/pytext"
	"github.com/LeonNonnast/my-plugins/cli/internal/yamlsubset"
)

// Format ist die Kennung des Vertrags.
const Format = "leno.show/1"

// Section ist ein Abschnitt; Line 0 und Text leer: Er fehlt in der Datei.
type Section struct {
	Name string `json:"name"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

// Task ist ein Task eines Intents mit Pflichten und abgedeckten Kriterien.
type Task struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Status string   `json:"status"`
	Line   int      `json:"line"`
	Covers []string `json:"covers"`
	Duties []string `json:"duties"`
}

// Intent sind die Angaben, die nur ein Intent hat.
type Intent struct {
	Kind    string  `json:"kind"`
	Feature *string `json:"feature"`
	// Branches: lokale Branches, deren Name die Kennung nennt (wie die
	// Commit-Prüfung und `leno intent current`), sortiert; leer: kein Branch.
	Branches []string `json:"branches"`
	Done     int      `json:"done"`
	Total    int      `json:"total"`
	Tasks    []Task   `json:"tasks"`
}

// Details ist die Ausgabe von `leno show`.
type Details struct {
	Format string `json:"format"`
	// Found: Es gibt ein Objekt mit dieser Kennung; sonst sagt Message warum nicht.
	Found    bool      `json:"found"`
	Message  string    `json:"message"`
	Type     string    `json:"type"`
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	Path     string    `json:"path"`
	Line     int       `json:"line"`
	Status   string    `json:"status"`
	Sections []Section `json:"sections"`
	Intent   *Intent   `json:"intent"`
}

var (
	adrID     = regexp.MustCompile(`^ADR-[0-9]+$`)
	intentID  = regexp.MustCompile(`^I-[0-9]+$`)
	featureID = regexp.MustCompile(`^F-[0-9]+$`)
	// slugRE: Name eines Features in einem Repo ohne Kennungen.
	slugRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
)

// typeOf liefert Typ und Kennung aus der Eingabe; leer, wenn sie keine ist.
func typeOf(raw string) (typ, id string) {
	s := strings.TrimSpace(raw)
	u := strings.ToUpper(s)
	switch {
	case adrID.MatchString(u):
		return "adr", u
	case intentID.MatchString(u):
		return "intent", u
	case featureID.MatchString(u):
		return "feature", u
	case slugRE.MatchString(s):
		return "feature", s
	}
	return "", s
}

// Read liefert die Details zur Kennung im Repo root. Gibt es das Objekt
// nicht, ist Found false und Message nennt den Grund.
func Read(root, raw string) *Details {
	d := &Details{Format: Format, Sections: []Section{}}
	typ, id := typeOf(raw)
	d.ID = id
	if typ == "" {
		d.Message = fmt.Sprintf("„%s“ ist keine Kennung einer Entscheidung (ADR-0003), eines Intents (I-0001) oder eines Features (F-0001).", id)
		return d
	}
	ix := objects.Scan(root)
	o := ix.Get(typ, id)
	if o == nil {
		d.Type = typ
		d.Message = fmt.Sprintf("%s gibt es nicht.", id)
		return d
	}
	d.Found, d.Type, d.ID, d.Title, d.Path, d.Line, d.Status = true, o.Type, o.ID, o.Title, o.Path, o.Line, o.Status
	doc := ix.Doc(o.Path)
	if doc != nil {
		d.Sections = sections(ix.Ctx, typ, doc)
	}
	if typ == "intent" {
		d.Intent = intentOf(root, o)
	}
	return d
}

// sections: zuerst die Abschnitte der Vorlage in ihrer Reihenfolge (auch
// fehlende, dann mit Zeile 0 und leerem Text), danach weitere Abschnitte der
// Datei in ihrer Reihenfolge.
func sections(ctx *objects.Context, typ string, doc *objects.Doc) []Section {
	var names []string
	if ctx != nil {
		if text, _, err := ctx.Template(typ); err == nil {
			names = objects.Headings(text)
		}
	}
	out := []Section{}
	seen := map[string]bool{}
	for _, n := range names {
		if seen[n] {
			continue
		}
		seen[n] = true
		s, ok := doc.Section(n)
		if !ok {
			out = append(out, Section{Name: n})
			continue
		}
		out = append(out, Section{Name: n, Line: s.Line, Text: body(s)})
	}
	for _, s := range doc.Sections {
		if seen[s.Name] {
			continue
		}
		seen[s.Name] = true
		out = append(out, Section{Name: s.Name, Line: s.Line, Text: body(s)})
	}
	return out
}

var blankRuns = regexp.MustCompile(`\n{3,}`)

// body ist der Text des Abschnitts wie beim Konzept (concept.Body), aber
// mehrere Leerzeilen hintereinander werden eine: Absätze bleiben, Lücken aus
// entfernten Kommentaren nicht.
func body(s objects.Section) string { return blankRuns.ReplaceAllString(concept.Body(s), "\n\n") }

func intentOf(root string, o *objects.Object) *Intent {
	in := &Intent{Branches: branches(root, o.ID), Tasks: []Task{}}
	f, _ := o.Fields.(objintent.Fields)
	in.Kind, in.Feature = f.Kind, f.Feature
	lines := map[string]int{}
	for _, t := range f.Tasks {
		lines[t.ID] = t.Line
	}
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(o.Path)))
	if err != nil {
		return in
	}
	parsed, _ := lenointent.Parse(pytext.UniversalNewlines(pytext.TrimBOM(string(raw))))
	if parsed == nil {
		return in
	}
	for _, t := range parsed.Tasks {
		status := yamlsubset.Str(t.Status)
		task := Task{ID: t.ID, Title: yamlsubset.Str(t.Title), Status: status, Line: lines[t.ID],
			Covers: append([]string{}, t.Covers...), Duties: append([]string{}, t.Duties...)}
		if task.Line == 0 {
			task.Line = 1
		}
		in.Tasks = append(in.Tasks, task)
		in.Total++
		if status == "done" {
			in.Done++
		}
	}
	return in
}

// branches liefert die lokalen Branches, deren Name die Kennung nennt; ohne
// Git keine.
func branches(root, id string) []string {
	out := []string{}
	refs, ok := gitx.Repo{Dir: root}.Try("for-each-ref", "--format=%(refname:short)", "refs/heads")
	if !ok {
		return out
	}
	for _, b := range gitx.Lines(refs) {
		if lenointent.BranchID(b) == id {
			out = append(out, b)
		}
	}
	sort.Strings(out)
	return out
}

// JSON schreibt die Details im Format leno.show/1.
func (d *Details) JSON(w io.Writer) error {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(d); err != nil {
		return err
	}
	_, err := w.Write(b.Bytes())
	return err
}

var statusWords = map[string]string{
	"open": "offen", "in_progress": "in Arbeit", "done": "erledigt", "cancelled": "abgebrochen",
	"planned": "geplant", "review": "im Review",
}

func word(s string) string {
	if w, ok := statusWords[s]; ok {
		return w
	}
	return s
}

// Text schreibt die Details lesbar; Steuerzeichen sind entfernt.
func (d *Details) Text(w io.Writer) {
	c := objects.Clean
	if !d.Found {
		fmt.Fprintln(w, c(d.Message))
		return
	}
	head := fmt.Sprintf("%s – %s", d.ID, d.Title)
	if d.Status != "" {
		head += fmt.Sprintf(" (%s)", word(d.Status))
	}
	fmt.Fprintln(w, c(head))
	fmt.Fprintln(w, c(d.Path))
	if in := d.Intent; in != nil {
		branch := "kein Branch"
		if len(in.Branches) > 0 {
			branch = strings.Join(in.Branches, ", ")
		}
		fmt.Fprintf(w, "Branch: %s\n", c(branch))
		fmt.Fprintf(w, "Stand: %s, %d von %d Tasks erledigt\n", c(word(d.Status)), in.Done, in.Total)
		for _, t := range in.Tasks {
			line := fmt.Sprintf("  %-4s %-11s %s", t.ID, word(t.Status), t.Title)
			if len(t.Covers) > 0 {
				line += " · deckt " + strings.Join(t.Covers, ", ")
			}
			if len(t.Duties) > 0 {
				line += " · Pflichten: " + strings.Join(t.Duties, ", ")
			}
			fmt.Fprintln(w, c(line))
		}
	}
	for _, s := range d.Sections {
		fmt.Fprintf(w, "\n## %s\n", c(s.Name))
		if strings.TrimSpace(s.Text) == "" {
			fmt.Fprintln(w, "(nicht beschrieben)")
			continue
		}
		for _, l := range strings.Split(s.Text, "\n") {
			fmt.Fprintln(w, c(l))
		}
	}
}
