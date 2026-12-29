// Package intent ist der Objekttyp Intent (`intent`). Ausgelesen wird, was
// Index und Darstellung brauchen: Ort, Titel, Status, Tasks und die
// Beziehungen Intent → Feature (feature:) und Task → Akzeptanzkriterium
// (covers:). Das Schema des Intents prüft internal/intent.
package intent

import (
	_ "embed"
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"

	lenointent "github.com/LeonNonnast/leno_plugin/cli/internal/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	"github.com/LeonNonnast/leno_plugin/cli/internal/yamlsubset"
)

//go:embed template.md
var template string

// Type ist die Typ-ID.
const Type = "intent"

var (
	nameRE    = regexp.MustCompile(`^I-[0-9]+.*\.md$`)
	taskRE    = regexp.MustCompile(`^\s*-\s+id:\s*["']?(T[0-9]+)`)
	coversRE  = regexp.MustCompile(`^\s+covers\s*:`)
	featureRE = regexp.MustCompile(`^feature\s*:`)
)

func init() {
	objects.Register(&objects.Adapter{
		Type:       Type,
		Label:      "Intents",
		Configured: func(c *lenointent.Config, p string) bool { return objects.InDir(p, c.IntentsDir, nameRE) },
		Convention: func(p string) bool { return objects.InDir(p, "docs/intents", nameRE) },
		ConfigKeys: []string{"intents_dir"},
		Read:       read,
		Link:       link,
		New: &objects.NewSpec{Template: template, DirKey: "intents_dir", Prefix: "I", NeedsTitle: true,
			NextID: lenointent.NextFree, Check: check},
	})
}

// Task ist ein Task mit Fundstelle.
type Task struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Line   int    `json:"line"`
}

// Fields sind die Angaben eines Intents im Vertrag.
type Fields struct {
	Kind    string  `json:"kind"`    // feature, bugfix, refactoring, docs, patch
	Feature *string `json:"feature"` // Wortlaut aus feature:, auch wenn es das Feature nicht gibt
	Tasks   []Task  `json:"tasks"`

	featureLine int
	covers      []Cover
	refProblems []RefProblem
	featureBad  bool // feature: ist kein einzelner Name
}

// RefProblem ist ein Formfehler in feature: oder covers: mit Zeile.
type RefProblem struct {
	Line    int
	Message string
}

// RefProblems liefert die Formfehler in feature: und covers: mit Zeile;
// die Commit-Prüfung meldet sie als L7, `leno validate` als Fehler.
func (f Fields) RefProblems() []RefProblem { return f.refProblems }

// FeatureBad meldet, ob feature: kein einzelner Name ist; dann prüft
// niemand Feature und covers: weiter (der Formfehler ist schon gemeldet).
func (f Fields) FeatureBad() bool { return f.featureBad }

// Cover ist ein Eintrag aus covers: mit Fundstelle.
type Cover struct {
	Task, Criterion string
	Line            int
}

// FeatureLine ist die Zeile von feature: (1, wenn es sie nicht gibt).
func (f Fields) FeatureLine() int { return line(f.featureLine) }

// Covers liefert die Einträge aus covers: aller Tasks.
func (f Fields) Covers() []Cover { return f.covers }

// ReadText liest eine Intent-Datei ohne Scan, z. B. aus einem Commit
// (Commit-Prüfung, Stand des Branches). Wie im Index: Bei unlesbarem Kopf
// ist das Objekt nil.
func ReadText(path, text string) (*objects.Object, []objects.Finding) {
	return read(nil, objects.File{Path: path, Text: text})
}

func read(_ *objects.Context, f objects.File) (*objects.Object, []objects.Finding) {
	in, errs := lenointent.Parse(f.Text)
	var out []objects.Finding
	for _, e := range errs {
		out = append(out, objects.Finding{Path: f.Path, Line: 1, Kind: objects.Error, Message: e})
	}
	if in == nil {
		return nil, out
	}
	lines := strings.Split(f.Text, "\n")
	taskLine := map[string]int{}
	coversLine := map[string]int{}
	fields := Fields{Kind: in.Str("type"), Tasks: []Task{}}
	cur := ""
	for i, l := range lines {
		if i > 0 && strings.TrimRight(l, " \t") == "---" {
			break
		}
		if m := taskRE.FindStringSubmatch(l); m != nil {
			cur = m[1]
			if _, ok := taskLine[cur]; !ok {
				taskLine[cur] = i + 1
			}
		} else if coversRE.MatchString(l) && cur != "" {
			coversLine[cur] = i + 1
		} else if featureRE.MatchString(l) {
			fields.featureLine = i + 1
		}
	}
	for _, p := range in.RefProblems {
		at := fields.featureLine
		if p.Task != "" {
			at = coversLine[p.Task]
		} else {
			fields.featureBad = true
		}
		fields.refProblems = append(fields.refProblems, RefProblem{Line: line(at), Message: p.Message})
		out = append(out, objects.Finding{Path: f.Path, Line: line(at), Kind: objects.Error, Message: p.Message})
	}
	if v, ok := in.Get("feature").(string); ok {
		if s := strings.TrimSpace(v); s != "" {
			fields.Feature = &s
		}
	}
	for _, t := range in.Tasks {
		fields.Tasks = append(fields.Tasks, Task{ID: t.ID, Title: yamlsubset.Str(t.Title), Status: yamlsubset.Str(t.Status), Line: line(taskLine[t.ID])})
	}
	for _, t := range in.Tasks {
		for _, c := range t.Covers {
			fields.covers = append(fields.covers, Cover{Task: t.ID, Criterion: c, Line: line(coversLine[t.ID])})
		}
	}
	id := in.Str("id")
	if id == "" || in.Get("id") == nil {
		id = strings.TrimSuffix(path.Base(f.Path), ".md")
		if m := regexp.MustCompile(`^I-[0-9]+`).FindString(id); m != "" {
			id = m
		}
	}
	title := yamlsubset.Str(in.Get("title"))
	if in.Get("title") == nil || title == "" {
		title = id
	}
	status := ""
	if s, ok := in.Get("status").(string); ok {
		status = s
	}
	return &objects.Object{ID: id, Title: title, Line: 1, Status: status, Fields: fields}, out
}

func line(n int) int {
	if n < 1 {
		return 1
	}
	return n
}

// link verbindet Intents mit Features und Tasks mit Akzeptanzkriterien.
// Fehlt das Ziel, gibt es eine Meldung und keinen Bezug im Index.
// feature: nennt die Kennung (F-0003); solange kein Feature des Repos eine
// hat, gilt der Name (Übergang, Feature feature-ids). covers: nennt ein
// Kriterium des eigenen Features (AC-01) oder eines anderen (F-0005/AC-01).
func link(ix *objects.Index) ([]objects.Relation, []objects.Finding) {
	var rels []objects.Relation
	var out []objects.Finding
	_, hasFeatures := objects.Lookup("feature")
	features := Features(ix)
	for _, o := range ix.OfType(Type) {
		f, ok := o.Fields.(Fields)
		if !ok {
			continue
		}
		var target *objects.Object
		if f.Feature != nil && hasFeatures {
			var msg string
			target, msg = features.Resolve(*f.Feature)
			if msg != "" {
				out = append(out, objects.Finding{Path: o.Path, Line: line(f.featureLine), Kind: objects.Error, Message: msg})
			}
			if target != nil {
				rels = append(rels, objects.Relation{Kind: objects.Implements, From: o.Key(), To: target.Key()})
			}
		}
		for _, c := range f.covers {
			fid, ac := lenointent.SplitCriterion(c.Criterion)
			t := target
			switch {
			case fid != "" && hasFeatures:
				t = ix.Get("feature", fid)
				if t == nil {
					out = append(out, objects.Finding{Path: o.Path, Line: c.Line, Kind: objects.Error,
						Message: fmt.Sprintf("Task %s nennt %s; das Feature %s gibt es nicht.", c.Task, c.Criterion, fid)})
					continue
				}
			case fid != "":
				continue
			case f.featureBad:
				continue // schon gemeldet: feature: ist kein einzelner Name
			case f.Feature == nil:
				out = append(out, objects.Finding{Path: o.Path, Line: c.Line, Kind: objects.Error,
					Message: NoFeatureMessage(c)})
				continue
			case target == nil:
				continue // schon gemeldet: Feature fehlt
			}
			if !hasCriterion(t, ac) {
				out = append(out, objects.Finding{Path: o.Path, Line: c.Line, Kind: objects.Error,
					Message: MissingCriterionMessage(c, t.ID)})
				continue
			}
			rels = append(rels, objects.Relation{Kind: objects.Covers, From: o.Key() + "#" + c.Task, To: t.Key() + "#" + ac})
		}
	}
	return rels, out
}

// FeatureSet sind die Features eines Repos, nach Kennung und nach Namen.
type FeatureSet struct {
	byID, bySlug map[string]*objects.Object
	// Migrated: Ein Feature hat eine Kennung; dann gilt der Name nicht mehr.
	Migrated bool
}

// Features sammelt die Features des Index.
func Features(ix *objects.Index) FeatureSet {
	s := FeatureSet{byID: map[string]*objects.Object{}, bySlug: map[string]*objects.Object{}}
	for _, o := range ix.OfType("feature") {
		s.byID[o.ID] = o
		slug := o.ID
		if n, ok := o.Fields.(interface{ Slug() string }); ok && n.Slug() != "" {
			slug = n.Slug()
		}
		if _, dup := s.bySlug[slug]; !dup {
			s.bySlug[slug] = o
		}
		if lenointent.IsFeatureID(o.ID) {
			s.Migrated = true
		}
	}
	return s
}

// Resolve findet das Feature zu feature:. Nennt die Angabe in einem
// umgestellten Repo noch den Namen, kommt das Feature samt Meldung mit der
// passenden Kennung zurück.
//
// Im umgestellten Repo ist ein Name nie gültig, auch wenn ein Feature ohne
// Kennung ihn als ID trägt (Datei ohne Kopf und ohne Nummer).
func (s FeatureSet) Resolve(ref string) (*objects.Object, string) {
	if s.Migrated && !lenointent.IsFeatureID(ref) {
		o := s.byID[ref]
		if o == nil {
			o = s.bySlug[ref]
		}
		if o != nil {
			return o, OldNameMessage(ref, o.ID)
		}
		return nil, MissingFeatureMessage(ref)
	}
	if o := s.byID[ref]; o != nil {
		return o, ""
	}
	return nil, MissingFeatureMessage(ref)
}

// Meldungen zu Bezügen; dieselben in `leno validate` und in der Commit-Prüfung.

// MissingFeatureMessage: feature: nennt ein Feature, das es nicht gibt.
func MissingFeatureMessage(name string) string {
	return fmt.Sprintf("Feature „%s“ gibt es nicht.", name)
}

// OldNameMessage: feature: nennt den Namen statt der Kennung. Hat das
// Feature selbst noch keine Kennung (id ist keine), heißt es das.
func OldNameMessage(name, id string) string {
	if !lenointent.IsFeatureID(id) {
		return fmt.Sprintf("feature: nennt den Namen „%s“; Features heißen jetzt nach ihrer Kennung, und dieses Feature hat noch keine: erst id: in seinen Kopf eintragen.", name)
	}
	return fmt.Sprintf("feature: nennt den Namen „%s“; Features heißen jetzt nach ihrer Kennung: feature: %s.", name, id)
}

// NoFeatureMessage: Ein Task nennt Kriterien, der Intent aber kein Feature.
func NoFeatureMessage(c Cover) string {
	return fmt.Sprintf("Task %s nennt %s, der Intent aber kein Feature (feature:).", c.Task, c.Criterion)
}

// MissingCriterionMessage: Das Kriterium gibt es im Feature nicht.
func MissingCriterionMessage(c Cover, feature string) string {
	_, ac := lenointent.SplitCriterion(c.Criterion)
	return fmt.Sprintf("Task %s nennt %s; das gibt es im Feature „%s“ nicht.", c.Task, ac, feature)
}

// TaskStatus liefert den Status eines Tasks („“, wenn es ihn nicht gibt).
func (f Fields) TaskStatus(id string) string {
	for _, t := range f.Tasks {
		if t.ID == id {
			return t.Status
		}
	}
	return ""
}

func hasCriterion(o *objects.Object, id string) bool {
	c, ok := o.Fields.(objects.CriteriaHolder)
	if !ok {
		return false
	}
	for _, x := range c.CriterionIDs() {
		if x == id {
			return true
		}
	}
	return false
}

// check prüft einen erzeugten Intent: gültig und status: planned.
func check(text string) error {
	in, errs := lenointent.Parse(text)
	if len(errs) > 0 {
		return errors.New("Die Intent-Vorlage ergibt keinen gültigen Intent: " + strings.Join(errs, "; "))
	}
	if !in.Is("status", "planned") {
		return errors.New("Die Intent-Vorlage muss mit status: planned beginnen.")
	}
	return nil
}
