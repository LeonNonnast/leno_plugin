// Package workflow bündelt die Arbeit mit Intents über leno (Feature
// intent-workflow): Intent in einem Schritt anlegen, Stand des Branches,
// Sperre vor dem Schreiben und die Agenten-Hooks. Regeln wie Branch → Intent
// und Ausnahmen kommen aus der Commit-Prüfung (Paket check), das Lesen der
// Intents aus dem Objekttyp Intent; hier steht nur, was daraus folgt.
package workflow

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/LeonNonnast/my-plugins/cli/internal/check"
	"github.com/LeonNonnast/my-plugins/cli/internal/gitx"
	"github.com/LeonNonnast/my-plugins/cli/internal/intent"
	"github.com/LeonNonnast/my-plugins/cli/internal/objects"
	objintent "github.com/LeonNonnast/my-plugins/cli/internal/objects/intent"
	"github.com/LeonNonnast/my-plugins/cli/internal/pytext"
)

// CurrentFormat ist die Kennung der JSON-Ausgabe von `leno intent current`.
const CurrentFormat = "leno.intent-current/1"

// Zustände des Branches.
const (
	Active   = "active"   // Intent in_progress oder review
	Planned  = "planned"  // Intent geplant: nur Planungsdateien frei
	Closed   = "closed"   // Intent done oder cancelled
	None     = "none"     // Branch nennt keine Intent-ID
	Detached = "detached" // kein Branch ausgecheckt
	Missing  = "missing"  // Branch nennt eine ID, die Datei fehlt
	Invalid  = "invalid"  // Intent-Datei fehlerhaft oder mehrfach
	Exempt   = "exempt"   // Branch fällt unter exempt_branches
)

// NewHint ist der Befehl zum Anlegen eines Intents samt Branch.
const NewHint = `Intent anlegen: leno intent new "Titel" (legt Branch und Intent-Datei an).`

// Task ist ein offener Task mit Fundstelle.
type Task struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Line   int    `json:"line"`
}

// IntentInfo ist der Intent des Branches.
type IntentInfo struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	Status  string  `json:"status"`
	File    string  `json:"file"`
	Feature *string `json:"feature"`
	Done    int     `json:"tasksDone"`
	Total   int     `json:"tasksTotal"`
}

// Exemption ist eine genutzte Ausnahme mit ihrem Commit.
type Exemption struct {
	Commit  string `json:"commit"`
	Subject string `json:"subject"`
	Key     string `json:"key"`
	Reason  string `json:"reason"`
}

// State ist der Stand des Branches (AC-04, AC-10).
type State struct {
	Format string `json:"format"`
	// Branch ist nil bei losgelöstem Stand oder ohne Git.
	Branch *string `json:"branch"`
	State  string  `json:"state"`
	// Active: Ein Intent ist aktiv; Änderungen an allen Dateien sind frei.
	Active bool `json:"active"`
	// Configured: Es gibt eine leno.yaml. Ohne sie gilt die Standardablage
	// für den Stand, aber es gibt keine Sperre und keine Prüfung.
	Configured bool `json:"configured"`
	// Mode aus leno.yaml (strict, warn); leer ohne leno.yaml.
	Mode   string      `json:"mode"`
	Intent *IntentInfo `json:"intent"`
	// OpenTasks: Tasks mit Status open oder in_progress.
	OpenTasks []Task `json:"openTasks"`
	// ExemptBranch: Muster aus exempt_branches, unter das der Branch fällt.
	ExemptBranch *string `json:"exemptBranch"`
	// Exemptions: Leno-Exempt in den Commits seit der Basis.
	Exemptions []Exemption `json:"exemptions"`
	// NoBase: base_branch ist weder lokal noch auf origin zu finden; dann
	// sind die Ausnahmen nicht ermittelt (Exemptions bleibt leer).
	NoBase  bool   `json:"noBase"`
	Message string `json:"message"`
	Next    string `json:"next"`

	root string
	cfg  *intent.Config
}

// Free meldet, ob Änderungen an jeder Datei frei sind (aktiver Intent,
// ausgenommener Branch oder keine leno.yaml).
func (s *State) Free() bool { return s.State == Active || s.State == Exempt || !s.Configured }

// ErrNoRepo: kein Git-Repository.
var ErrNoRepo = fmt.Errorf("Kein Git-Repository – hier gibt es keinen Stand eines Branches.")

var statusWords = map[string]string{
	"open": "offen", "in_progress": "in Arbeit", "done": "erledigt", "cancelled": "abgebrochen",
	"planned": "geplant", "review": "in Prüfung",
}

// Word liefert einen Status in Alltagssprache; die einzige Wortliste der
// CLI (leno intent current, leno show), gleichlautend mit dem Mod.
func Word(status string) string {
	if w, ok := statusWords[status]; ok {
		return w
	}
	return status
}

// Current ermittelt den Stand des Branches im Repo, das dir enthält.
func Current(dir string) (*State, error) { return current(dir, true) }

// current ermittelt den Stand; withExemptions false spart das Lesen der
// Commits seit der Basis (die Sperre braucht die Ausnahmen nicht).
func current(dir string, withExemptions bool) (*State, error) {
	root, err := gitx.Root(dir)
	if err != nil {
		return nil, err
	}
	if root == "" {
		return nil, ErrNoRepo
	}
	st := &State{Format: CurrentFormat, OpenTasks: []Task{}, Exemptions: []Exemption{}, root: root}
	cfg, err := intent.LoadConfig(root)
	if err != nil {
		return nil, err
	}
	if cfg == nil {
		// Ohne leno.yaml gilt die Standardablage: Ein mit `leno intent new`
		// angelegter Intent erscheint im Stand (AC-01); Sperre und Prüfung
		// gibt es erst mit leno.yaml.
		if cfg, err = intent.ParseConfig(""); err != nil {
			return nil, err
		}
		defer st.unconfigured()
	} else {
		st.Configured, st.Mode = true, cfg.Mode
	}
	st.cfg = cfg
	g := gitx.Repo{Dir: root}
	branch := check.CurrentBranch(g)
	if branch == "" {
		st.State = Detached
		st.Message = "Kein Intent aktiv: Es ist kein Branch ausgecheckt (losgelöster Stand)."
		st.Next = NewHint
		return st, nil
	}
	st.Branch = &branch
	if withExemptions {
		if err := st.exemptions(g, cfg); err != nil {
			return nil, err
		}
	}
	if p := check.ExemptBranch(branch, cfg); p != "" {
		st.ExemptBranch = &p
		st.State = Exempt
		st.Message = fmt.Sprintf("Der Branch „%s“ ist ausgenommen (exempt_branches: %s): keine Sperre, keine Prüfung.", branch, p)
		st.Next = "Nichts zu tun; Ausnahmen klein halten und für neue Arbeit einen Intent anlegen."
		return st, nil
	}
	iid := check.BranchIntent(branch)
	if iid == "" {
		st.State = None
		st.Message = fmt.Sprintf("Kein Intent aktiv: Der Branch „%s“ nennt keine Intent-ID.", branch)
		st.Next = NewHint
		return st, nil
	}
	files, err := intentFiles(root, cfg, iid)
	if err != nil {
		return nil, err
	}
	switch {
	case len(files) == 0:
		st.State = Missing
		st.Message = fmt.Sprintf("Der Branch nennt %s, die Intent-Datei fehlt in %s/.", iid, cfg.IntentsDir)
		st.Next = fmt.Sprintf(`Intent-Datei anlegen: leno new intent --id %s --title "Titel".`, iid)
		return st, nil
	case len(files) > 1:
		st.State = Invalid
		st.Message = fmt.Sprintf("Die Intent-ID %s ist mehrfach vergeben: %s.", iid, strings.Join(files, ", "))
		st.Next = "Eine Datei umbenennen; freie ID: leno intent next-id."
		return st, nil
	}
	st.read(files[0], iid)
	return st, nil
}

// unconfigured ergänzt die Meldung ohne leno.yaml.
func (st *State) unconfigured() {
	st.Message += " Leno ist hier nicht eingerichtet (keine leno.yaml): Es gilt die Standardablage, es gibt keine Sperre und keine Prüfung."
	if !st.Active {
		st.Next += " Sperre und Commit-Prüfung einrichten: leno setup."
	}
}

// intentFiles liefert die Intent-Dateien einer ID im Arbeitsordner.
func intentFiles(root string, cfg *intent.Config, iid string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(cfg.IntentsDir)))
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	set := map[string]bool{}
	for _, e := range entries {
		if !e.IsDir() {
			set[cfg.IntentsDir+"/"+e.Name()] = true
		}
	}
	return check.IntentFiles(set, cfg, iid), nil
}

// read liest die Intent-Datei und setzt Zustand, Meldung und nächsten Schritt.
func (st *State) read(rel, iid string) {
	raw, err := os.ReadFile(filepath.Join(st.root, filepath.FromSlash(rel)))
	if err != nil {
		st.State = Invalid
		st.Message = fmt.Sprintf("Die Intent-Datei %s ist nicht lesbar.", rel)
		st.Next = "Datei prüfen: leno validate " + rel + "."
		return
	}
	text := pytext.UniversalNewlines(pytext.TrimBOM(string(raw)))
	o, findings := objintent.ReadText(rel, text)
	var errs []string
	for _, f := range findings {
		if f.Kind == objects.Error {
			errs = append(errs, f.Message)
		}
	}
	if o == nil || len(errs) > 0 {
		st.State = Invalid
		st.Message = fmt.Sprintf("Die Intent-Datei %s ist fehlerhaft: %s", rel, strings.Join(errs, " "))
		st.Next = "Nach der Vorlage korrigieren (leno template intent); prüfen mit leno validate " + rel + "."
		return
	}
	f, _ := o.Fields.(objintent.Fields)
	info := &IntentInfo{ID: o.ID, Title: o.Title, Status: o.Status, File: rel, Feature: f.Feature, Total: len(f.Tasks)}
	var next *objintent.Task
	for i, t := range f.Tasks {
		if t.Status == "done" {
			info.Done++
		}
		if t.Status == "open" || t.Status == "in_progress" {
			st.OpenTasks = append(st.OpenTasks, Task{ID: t.ID, Title: t.Title, Status: t.Status, Line: t.Line})
			if next == nil || (next.Status != "in_progress" && t.Status == "in_progress") {
				next = &f.Tasks[i]
			}
		}
	}
	st.Intent = info
	if o.ID != iid {
		st.State = Invalid
		st.Message = fmt.Sprintf("In %s steht id %s, der Branch nennt %s.", rel, o.ID, iid)
		st.Next = "id im Intent oder den Branchnamen angleichen."
		return
	}
	name := fmt.Sprintf("%s „%s“", o.ID, o.Title)
	progress := fmt.Sprintf("%d von %d Tasks erledigt", info.Done, info.Total)
	switch o.Status {
	case "in_progress":
		st.State, st.Active = Active, true
		st.Message = fmt.Sprintf("%s ist in Arbeit; %s.", name, progress)
		if next != nil {
			st.Next = fmt.Sprintf("Weiter mit %s „%s“; jeder Commit trägt die Zeile 'Task: %s/%s'.", next.ID, next.Title, o.ID, next.ID)
		} else {
			st.Next = "Alle Tasks sind erledigt: im Intent status: review setzen und prüfen lassen."
		}
	case "review":
		st.State, st.Active = Active, true
		st.Message = fmt.Sprintf("%s ist in Prüfung; %s.", name, progress)
		st.Next = "Befunde als Commits zu einem Task oder als neuer Task; danach status: done."
	case "planned":
		st.State = Planned
		st.Message = fmt.Sprintf("%s ist geplant; bis zum Start sind nur Planungsdateien frei (Intent, Feature, ADR, TRD, Konzept).", name)
		st.Next = "Tasks schneiden und mit covers: an Akzeptanzkriterien knüpfen, dann im Intent status: in_progress setzen."
	default: // done, cancelled
		st.State = Closed
		st.Message = fmt.Sprintf("%s ist bereits %s; neue Änderungen brauchen einen neuen Intent.", name, Word(o.Status))
		st.Next = NewHint
	}
}

// exemptions sammelt Leno-Exempt aus den Commits seit der Basis (AC-10).
func (st *State) exemptions(g gitx.Repo, cfg *intent.Config) error {
	if _, ok := g.Try("rev-parse", "--verify", "-q", "HEAD"); !ok {
		return nil // noch kein Commit
	}
	b := check.ResolveBase(g, cfg)
	if b == "" {
		// Ohne Basis ließe sich nur die ganze Historie lesen; die Ausnahmen
		// gehörten dann nicht zu diesem Branch.
		st.NoBase = true
		return nil
	}
	out, err := g.Must("log", "--no-merges", "--reverse", "--format=%h%x1f%s%x1f%B%x1e", b+"..HEAD")
	if err != nil {
		return err
	}
	for _, rec := range strings.Split(out, "\x1e") {
		parts := strings.SplitN(strings.TrimLeft(rec, "\n"), "\x1f", 3)
		if len(parts) != 3 {
			continue
		}
		for _, e := range check.ExemptionsIn(parts[2]) {
			st.Exemptions = append(st.Exemptions, Exemption{Commit: parts[0], Subject: parts[1], Key: e.Key, Reason: e.Reason})
		}
	}
	return nil
}

// JSON schreibt den Stand im Format leno.intent-current/1.
func (st *State) JSON(w io.Writer) error { return writeJSON(w, st) }

func writeJSON(w io.Writer, v any) error {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	_, err := w.Write(b.Bytes())
	return err
}

// Text schreibt den Stand lesbar.
func (st *State) Text(w io.Writer) {
	if st.Branch != nil {
		fmt.Fprintf(w, "Branch: %s\n", objects.Clean(*st.Branch))
	}
	fmt.Fprintln(w, objects.Clean(st.Message))
	if st.Intent != nil {
		fmt.Fprintf(w, "  %s\n", objects.Clean(st.Intent.File))
	}
	if len(st.OpenTasks) > 0 {
		fmt.Fprintf(w, "Offene Tasks (%d):\n", len(st.OpenTasks))
		for _, t := range st.OpenTasks {
			fmt.Fprintf(w, "  %-4s %-10s %s\n", t.ID, Word(t.Status), objects.Clean(t.Title))
		}
	}
	if len(st.Exemptions) > 0 {
		fmt.Fprintf(w, "Genutzte Ausnahmen (Leno-Exempt) auf diesem Branch (%d):\n", len(st.Exemptions))
		for _, e := range st.Exemptions {
			fmt.Fprintf(w, "  %s  %s – %s  (%s)\n", e.Commit, objects.Clean(e.Key), objects.Clean(e.Reason), objects.Clean(e.Subject))
		}
	}
	if st.NoBase {
		fmt.Fprintf(w, "Ausnahmen (Leno-Exempt) nicht ermittelt: Die Basis „%s“ gibt es weder lokal noch auf origin.\n", objects.Clean(st.cfg.BaseBranch))
	}
	fmt.Fprintf(w, "→ Weiter: %s\n", objects.Clean(st.Next))
}

// Short ist der Stand in einer Zeile, z. B. für den Sitzungshinweis;
// Steuerzeichen aus Titeln und Branchnamen sind entfernt.
func (st *State) Short() string {
	s := st.Message
	if n := len(st.Exemptions); n > 0 {
		s += fmt.Sprintf(" %d Ausnahme(n) per Leno-Exempt auf diesem Branch.", n)
	}
	return objects.Clean(s + " → " + st.Next)
}

// planning meldet, ob rel eine Planungsdatei ist; dieselbe Menge, die L1
// für planned erlaubt (check.Planning).
func planning(rel string, cfg *intent.Config) bool { return check.Planning(rel, cfg) }
