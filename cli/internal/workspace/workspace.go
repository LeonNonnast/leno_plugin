// Package workspace baut die Übersicht für einen Arbeitsordner mit mehreren
// Repos (Feature multi-repo): je Repo die Startseite nach overview-start und
// die Summe der Kennzahlen. Vertrag leno.workspace/1
// (smr/contract/README.md).
package workspace

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	"github.com/LeonNonnast/leno_plugin/cli/internal/overview"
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
	Detail   string // technische Ursache zu Message, nur für stderr
	// WorktreeOf ist der Name des Repos im selben Arbeitsordner, zu dem
	// dieser Ordner als weiterer Worktree gehört; sonst leer. Solche Repos
	// zählen nicht in der Summe, damit kein Projekt doppelt zählt.
	WorktreeOf string
}

// Workspace ist die Übersicht über alle Repos.
type Workspace struct {
	Name        string // letzter Teil des Arbeitsordners
	IsWorkspace bool   // false: der Ordner ist selbst ein Repo
	Repos       []Repo
	Kpis        []overview.Kpi // Summe über die Repos mit Übersicht, ohne weitere Worktrees
	Missing     []string       // Repos, die in der Summe fehlen, weil sie keine Übersicht haben
	Message     string         // Hinweis zum ganzen Ordner, z. B. NoRepos
}

// Broken meldet, dass das Auslesen eines Repos abgebrochen ist. Error()
// ist für Menschen; die technische Ursache steht in Cause.
type Broken struct{ Cause string }

func (b *Broken) Error() string { return "Auslesen ist abgebrochen; bitte melden." }

// scan liest die Startseite eines Repos; im Test ersetzbar.
var scan = func(root string) *overview.Overview { return overview.Build(objects.Scan(root)) }

// build liest die Startseite eines Repos. Bricht das Auslesen ab, wird
// daraus ein Broken statt eines Absturzes des ganzen Aufrufs.
func build(root string) (o *overview.Overview, err error) {
	defer func() {
		if r := recover(); r != nil {
			o, err = nil, &Broken{Cause: fmt.Sprint(r)}
		}
	}()
	if _, err := os.ReadDir(root); err != nil {
		return nil, fmt.Errorf("Ordner nicht lesbar")
	}
	return scan(root), nil
}

// mainOf liefert für einen weiteren (verknüpften) Worktree den Ordner des
// Haupt-Worktrees, sonst "". Erkannt ohne git: `.git` ist eine Datei mit
// `gitdir: <ordner>`, und dieser Ordner enthält `commondir` (so legt git
// Worktrees an; Submodule haben keins). Der Haupt-Worktree ist der Ordner
// über dem gemeinsamen `.git`.
func mainOf(repo string) string {
	b, err := os.ReadFile(filepath.Join(repo, ".git"))
	if err != nil {
		return ""
	}
	line := strings.TrimSpace(strings.SplitN(string(b), "\n", 2)[0])
	if !strings.HasPrefix(line, "gitdir:") {
		return ""
	}
	gitdir := strings.TrimSpace(strings.TrimPrefix(line, "gitdir:"))
	if !filepath.IsAbs(gitdir) {
		gitdir = filepath.Join(repo, gitdir)
	}
	c, err := os.ReadFile(filepath.Join(gitdir, "commondir"))
	if err != nil {
		return ""
	}
	common := strings.TrimSpace(string(c))
	if !filepath.IsAbs(common) {
		common = filepath.Join(gitdir, common)
	}
	common = filepath.Clean(common)
	if filepath.Base(common) != ".git" {
		return "" // Bare-Repo: kein Haupt-Worktree
	}
	return filepath.Dir(common)
}

// sameDir sagt, ob a und b derselbe Ordner sind, auch über Verweise.
func sameDir(a, b string) bool {
	if ra, err := filepath.EvalSymlinks(a); err == nil {
		a = ra
	}
	if rb, err := filepath.EvalSymlinks(b); err == nil {
		b = rb
	}
	return filepath.Clean(a) == filepath.Clean(b)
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
	isRepo := map[string]bool{}
	for _, n := range names {
		isRepo[n] = true
	}
	for _, n := range names {
		r := Repo{Name: n, Path: n}
		// Weiterer Worktree eines Repos, das selbst hier liegt (Vorschlag, offen).
		if m := mainOf(filepath.Join(abs, n)); m != "" && sameDir(filepath.Dir(m), abs) && isRepo[filepath.Base(m)] && filepath.Base(m) != n {
			r.WorktreeOf = filepath.Base(m)
		}
		o, err := build(filepath.Join(abs, n))
		if err != nil {
			r.Message = "Keine lesbare Übersicht: " + err.Error()
			var b *Broken
			if errors.As(err, &b) {
				r.Detail = b.Cause
			}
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
// Reihenfolge ihres ersten Auftretens (AC-03). Weitere Worktrees eines Repos
// im selben Ordner zählen nicht, sonst stünde dasselbe Projekt mehrfach in
// der Summe.
func (w *Workspace) sum() {
	at := map[string]int{}
	w.Kpis, w.Missing = nil, nil
	for _, r := range w.Repos {
		if r.WorktreeOf != "" {
			continue
		}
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
	Name       string         `json:"name"`
	Path       string         `json:"path"`
	Message    string         `json:"message"`
	WorktreeOf string         `json:"worktreeOf"`
	Kpis       []overview.Kpi `json:"kpis"`
}

// JSON schreibt die Übersicht im Vertrag leno.workspace/1. Je Repo stehen
// nur die Kennzahlen wie in leno.overview/1, damit die Ausgabe auch bei
// vielen Repos klein bleibt: Konzepte und Objekte eines Repos liefert
// `leno overview --json` in dessen Ordner.
func (w *Workspace) JSON(out io.Writer) error {
	repos := make([]repoJSON, 0, len(w.Repos))
	for _, r := range w.Repos {
		j := repoJSON{Name: r.Name, Path: r.Path, Message: r.Message, WorktreeOf: r.WorktreeOf, Kpis: []overview.Kpi{}}
		if r.Overview != nil && r.Overview.Kpis != nil {
			j.Kpis = r.Overview.Kpis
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
		names := make([]string, len(w.Missing))
		for i, m := range w.Missing {
			names[i] = objects.Clean(m)
		}
		fmt.Fprintf(out, "Ohne %s: keine lesbare Übersicht\n", strings.Join(names, ", "))
	}
	fmt.Fprintln(out)
	for _, r := range w.Repos {
		fmt.Fprintf(out, "%s\n", objects.Clean(r.Name))
		if r.WorktreeOf != "" {
			fmt.Fprintf(out, "  Worktree von %s, nicht in der Summe\n", objects.Clean(r.WorktreeOf))
		}
		if r.Overview == nil {
			fmt.Fprintf(out, "  %s\n", objects.Clean(r.Message))
			continue
		}
		fmt.Fprintf(out, "  %s\n", kpiLine(r.Overview.Kpis))
	}
}

// Details schreibt die technischen Ursachen abgebrochener Repos, z. B. nach
// stderr; leer, wenn es keine gibt.
func (w *Workspace) Details(out io.Writer) {
	for _, r := range w.Repos {
		if r.Detail != "" {
			fmt.Fprintf(out, "leno overview --workspace: %s: %s\n", objects.Clean(r.Name), objects.Clean(r.Detail))
		}
	}
}
