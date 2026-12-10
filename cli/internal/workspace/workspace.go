// Package workspace baut die Übersicht für einen Arbeitsordner mit mehreren
// Repos (Feature multi-repo): je Repo die Startseite nach overview-start und
// die Summe der Kennzahlen. Vertrag leno.workspace/1
// (smr/contract/README.md).
package workspace

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/LeonNonnast/my-plugins/cli/internal/objects"
	"github.com/LeonNonnast/my-plugins/cli/internal/overview"
)

// Format ist die Kennung des Vertrags.
const Format = "leno.workspace/1"

// NoRepos ist der Hinweis für einen Ordner, der weder Repo ist noch Repos enthält.
const NoRepos = "Dieser Ordner ist kein Repo und enthält keine Repos (direkte Unterordner mit Git)."

// Repo ist ein Repo des Arbeitsordners mit seiner Startseite oder dem Grund,
// warum es keine gibt.
type Repo struct {
	Name     string // Ordnername
	Path     string // relativ zum Arbeitsordner mit `/`; "." für den Ordner selbst
	Overview *overview.Overview
	Message  string // warum es keine Übersicht gibt; sonst leer
}

// Workspace ist die Übersicht über alle Repos.
type Workspace struct {
	Name        string // letzter Teil des Arbeitsordners
	IsWorkspace bool   // false: der Ordner ist selbst ein Repo
	Repos       []Repo
	Kpis        []overview.Kpi // Summe über die Repos mit Übersicht
	Missing     []string       // Repos, die in der Summe fehlen
	Message     string         // Hinweis zum ganzen Ordner, z. B. NoRepos
}

// build liest die Startseite eines Repos; im Test ersetzbar.
var build = func(root string) (o *overview.Overview, err error) {
	defer func() {
		if r := recover(); r != nil {
			o, err = nil, fmt.Errorf("Auslesen abgebrochen: %v", r)
		}
	}()
	if _, err := os.ReadDir(root); err != nil {
		return nil, fmt.Errorf("Ordner nicht lesbar")
	}
	return overview.Build(objects.Scan(root)), nil
}

// Find liefert die Repos unter dir: direkte Unterordner mit `.git` (Ordner
// oder Datei, also auch Worktrees und Submodule als oberste Ebene), sortiert
// nach Namen. Versteckte Ordner und Verweise (Symlinks) zählen nicht
// (Vorschlag, offen). Tiefer wird nicht gesucht: Ein Repo in einem Repo
// (Submodul) gehört zu dessen Übersicht.
func Find(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if _, err := os.Lstat(filepath.Join(dir, e.Name(), ".git")); err == nil {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out, nil
}

// Read baut die Übersicht für den Arbeitsordner dir, der selbst kein Repo ist.
func Read(dir string) (*Workspace, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	names, err := Find(abs)
	if err != nil {
		return nil, err
	}
	w := &Workspace{Name: filepath.Base(abs), IsWorkspace: true}
	for _, n := range names {
		r := Repo{Name: n, Path: n}
		o, err := build(filepath.Join(abs, n))
		if err != nil {
			r.Message = "Keine lesbare Übersicht: " + err.Error()
		} else {
			r.Overview = o
		}
		w.Repos = append(w.Repos, r)
	}
	if len(w.Repos) == 0 {
		w.Message = NoRepos
	}
	w.sum()
	return w, nil
}

// Single ist die Übersicht für einen Ordner, der selbst ein Repo ist: genau
// ein Repo "." und dessen Kennzahlen als Summe (AC-04).
func Single(root string) (*Workspace, error) {
	o, err := build(root)
	if err != nil {
		return nil, err
	}
	name := filepath.Base(root)
	w := &Workspace{Name: name, Repos: []Repo{{Name: name, Path: ".", Overview: o}}}
	w.sum()
	return w, nil
}

// sum zählt die Kennzahlen der Repos mit Übersicht zusammen, in der
// Reihenfolge ihres ersten Auftretens (AC-03).
func (w *Workspace) sum() {
	at := map[string]int{}
	w.Kpis, w.Missing = nil, nil
	for _, r := range w.Repos {
		if r.Overview == nil {
			w.Missing = append(w.Missing, r.Name)
			continue
		}
		for _, k := range r.Overview.Kpis {
			if i, ok := at[k.Key]; ok {
				w.Kpis[i].Value += k.Value
				continue
			}
			at[k.Key] = len(w.Kpis)
			w.Kpis = append(w.Kpis, k)
		}
	}
}

type repoJSON struct {
	Name     string            `json:"name"`
	Path     string            `json:"path"`
	Message  string            `json:"message"`
	Kpis     []overview.Kpi    `json:"kpis"`
	Concepts []*objects.Object `json:"concepts"`
}

// JSON schreibt die Übersicht im Vertrag leno.workspace/1. Je Repo stehen
// Kennzahlen und Konzepte wie in leno.overview/1, aber ohne `objects`: Die
// Objekte eines Repos liefert `leno overview --json` in dessen Ordner.
func (w *Workspace) JSON(out io.Writer) error {
	repos := make([]repoJSON, 0, len(w.Repos))
	for _, r := range w.Repos {
		j := repoJSON{Name: r.Name, Path: r.Path, Message: r.Message, Kpis: []overview.Kpi{}, Concepts: []*objects.Object{}}
		if r.Overview != nil {
			if r.Overview.Kpis != nil {
				j.Kpis = r.Overview.Kpis
			}
			if r.Overview.Concepts != nil {
				j.Concepts = r.Overview.Concepts
			}
		}
		repos = append(repos, j)
	}
	kpis, missing := w.Kpis, w.Missing
	if kpis == nil {
		kpis = []overview.Kpi{}
	}
	if missing == nil {
		missing = []string{}
	}
	doc := struct {
		Format      string         `json:"format"`
		Name        string         `json:"name"`
		IsWorkspace bool           `json:"isWorkspace"`
		Message     string         `json:"message"`
		Kpis        []overview.Kpi `json:"kpis"`
		Missing     []string       `json:"missing"`
		Repos       []repoJSON     `json:"repos"`
	}{Format, w.Name, w.IsWorkspace, w.Message, kpis, missing, repos}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return err
	}
	_, err := out.Write(b.Bytes())
	return err
}

func kpiLine(kpis []overview.Kpi) string {
	parts := make([]string, len(kpis))
	for i, k := range kpis {
		parts[i] = k.Text()
	}
	return strings.Join(parts, " · ")
}

// Text schreibt die Übersicht lesbar: Summe, dann je Repo seine Kennzahlen.
func (w *Workspace) Text(out io.Writer) {
	if !w.IsWorkspace {
		fmt.Fprintf(out, "%s ist selbst ein Repo; die Übersicht: leno overview\n", objects.Clean(w.Name))
		fmt.Fprintln(out, kpiLine(w.Kpis))
		return
	}
	if w.Message != "" {
		fmt.Fprintln(out, w.Message)
		return
	}
	n := len(w.Repos)
	word := "Repos"
	if n == 1 {
		word = "Repo"
	}
	fmt.Fprintf(out, "Arbeitsordner %s · %d %s\n", objects.Clean(w.Name), n, word)
	fmt.Fprintf(out, "Summe: %s\n", kpiLine(w.Kpis))
	if len(w.Missing) > 0 {
		fmt.Fprintf(out, "Ohne %s: keine lesbare Übersicht\n", strings.Join(w.Missing, ", "))
	}
	fmt.Fprintln(out)
	for _, r := range w.Repos {
		fmt.Fprintf(out, "%s\n", objects.Clean(r.Name))
		if r.Overview == nil {
			fmt.Fprintf(out, "  %s\n", objects.Clean(r.Message))
			continue
		}
		fmt.Fprintf(out, "  %s\n", kpiLine(r.Overview.Kpis))
	}
}
