// Package overview baut die Startseite der Projektübersicht (Feature
// overview-start): Kennzahlen und Konzepte in einem Aufruf, dazu die
// Objekte, damit eine Oberfläche nur einen Befehl braucht. Vertrag
// leno.overview/1 (smr/contract/README.md).
package overview

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects/concept"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects/feature"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects/note"
)

// Format ist die Kennung des Vertrags.
const Format = "leno.overview/1"

// Kpi ist eine Kennzahl. Eine Kennzahl, deren Quelle es noch nicht gibt,
// fehlt, statt 0 zu zeigen (AC-01).
type Kpi struct {
	Key   string `json:"key"`
	Label string `json:"label"`    // Mehrzahl, z. B. „offene Tasks“
	One   string `json:"labelOne"` // Einzahl für den Wert 1, z. B. „offener Task“
	Value int    `json:"value"`
}

// Text ist Wert und Bezeichnung, bei 1 in der Einzahl.
func (k Kpi) Text() string {
	if k.Value == 1 && k.One != "" {
		return fmt.Sprintf("%d %s", k.Value, k.One)
	}
	return fmt.Sprintf("%d %s", k.Value, k.Label)
}

// Overview ist die Startseite.
type Overview struct {
	Kpis     []Kpi
	Concepts []*objects.Object // nach Ordnertiefe, dann Ordner
	Index    *objects.Index
}

// Build liest Kennzahlen und Konzepte aus dem Index.
func Build(ix *objects.Index) *Overview {
	has := map[string]bool{}
	for _, t := range ix.Types {
		has[t] = true
	}
	var kpis []Kpi
	add := func(typ, key, label, one string, value int) {
		if typ == "" || has[typ] {
			kpis = append(kpis, Kpi{Key: key, Label: label, One: one, Value: value})
		}
	}
	concepts := Concepts(ix)
	add(concept.Type, "concepts", "Vorhaben", "Vorhaben", len(concepts))

	features := ix.OfType(feature.Type)
	criteria, covered := 0, 0
	for _, f := range features {
		if fs, ok := f.Fields.(feature.Fields); ok {
			criteria += len(fs.Criteria)
			if fs.Progress != nil {
				covered += len(fs.Progress.Covered)
			}
		}
	}
	add(feature.Type, "features", "Features", "Feature", len(features))
	// Erledigt: Kriterien, die ein erledigter Task abdeckt (work-progress).
	add(feature.Type, "criteria_done", "erledigte Akzeptanzkriterien", "erledigtes Akzeptanzkriterium", covered)
	add(feature.Type, "criteria", "Akzeptanzkriterien", "Akzeptanzkriterium", criteria)

	proposed := 0
	for _, a := range ix.OfType("adr") {
		if a.Status == "vorgeschlagen" {
			proposed++
		}
	}
	add("adr", "decisions", "offene Entscheidungen", "offene Entscheidung", proposed)

	running, open := 0, 0
	for _, i := range ix.OfType(intent.Type) {
		if i.Status == "in_progress" || i.Status == "review" {
			running++
		}
		if i.Status == "done" || i.Status == "cancelled" {
			continue
		}
		if fs, ok := i.Fields.(intent.Fields); ok {
			for _, t := range fs.Tasks {
				if t.Status == "open" || t.Status == "in_progress" {
					open++
				}
			}
		}
	}
	add(intent.Type, "intents", "Intents in Arbeit", "Intent in Arbeit", running)
	add(intent.Type, "tasks", "offene Tasks", "offener Task", open)
	add("", "findings", "Prüfmeldungen", "Prüfmeldung", len(ix.Findings))
	// Eingang: neue Einträge (Feature inbox); der Mod zeigt „Eingang: n neu“.
	fresh := 0
	for _, n := range ix.OfType(note.Type) {
		if n.Status == "neu" {
			fresh++
		}
	}
	add(note.Type, "inbox", "neue Einträge im Eingang", "neuer Eintrag im Eingang", fresh)
	// Geänderte Dateien und aktive Worktrees hängen vom Arbeitsstand ab, nicht
	// von den Dateien; sie ergänzt die Oberfläche aus leno files und leno
	// worktrees (Vertrag leno.overview/1).
	return &Overview{Kpis: kpis, Concepts: concepts, Index: ix}
}

// Concepts liefert die Konzepte nach Ordnertiefe, bei gleicher Tiefe
// alphabetisch nach Ordner (AC-02).
func Concepts(ix *objects.Index) []*objects.Object {
	out := append([]*objects.Object(nil), ix.OfType(concept.Type)...)
	key := func(o *objects.Object) (int, string) {
		if f, ok := o.Fields.(concept.Fields); ok {
			return f.Depth, f.Folder
		}
		return 0, o.Path
	}
	sort.SliceStable(out, func(i, j int) bool {
		di, fi := key(out[i])
		dj, fj := key(out[j])
		if di != dj {
			return di < dj
		}
		return fi < fj
	})
	return out
}

// JSON schreibt die Startseite im Vertrag leno.overview/1; objects ist die
// vollständige Ausgabe von `leno objects --json` (leno.objects/2).
func (o *Overview) JSON(w io.Writer) error {
	var objs bytes.Buffer
	if err := o.Index.JSON(&objs); err != nil {
		return err
	}
	kpis := o.Kpis
	if kpis == nil {
		kpis = []Kpi{}
	}
	concepts := o.Concepts
	if concepts == nil {
		concepts = []*objects.Object{}
	}
	doc := struct {
		Format   string            `json:"format"`
		Kpis     []Kpi             `json:"kpis"`
		Concepts []*objects.Object `json:"concepts"`
		Objects  json.RawMessage   `json:"objects"`
	}{Format, kpis, concepts, json.RawMessage(objs.Bytes())}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return err
	}
	_, err := w.Write(b.Bytes())
	return err
}

// Text schreibt die Startseite lesbar: Kennzahlen, dann je Konzept Titel,
// Ort und Idee.
func (o *Overview) Text(w io.Writer) {
	parts := make([]string, len(o.Kpis))
	for i, k := range o.Kpis {
		parts[i] = k.Text()
	}
	fmt.Fprintln(w, strings.Join(parts, " · "))
	fmt.Fprintln(w)
	fmt.Fprintf(w, "Vorhaben (%d)\n", len(o.Concepts))
	if len(o.Concepts) == 0 {
		fmt.Fprintln(w, "  keine – anlegen mit „leno new concept“")
	}
	for _, c := range o.Concepts {
		fmt.Fprintf(w, "  %s  %s\n", objects.Clean(c.Title), objects.Clean(c.Path))
		f, ok := c.Fields.(concept.Fields)
		if ok && f.Message != "" {
			fmt.Fprintf(w, "    %s\n", objects.Clean(f.Message))
		} else if ok && f.Idea.Text != "" {
			fmt.Fprintf(w, "    Idee: %s\n", objects.Clean(f.Idea.Text))
		}
	}
}
