package workspace

// leno overview --workspace (Feature multi-repo, AC-01, AC-03): Repos sind
// nur direkte Unterordner mit Git; die Summe zählt nur Repos mit Übersicht
// und nennt die übrigen. Golden-Datei für einen Arbeitsordner aus zwei
// Beispiel-Repos. Neu schreiben: go test ./internal/workspace -update

import (
	"bytes"
	"encoding/json"
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	_ "github.com/LeonNonnast/leno_plugin/cli/internal/objects/all"
	"github.com/LeonNonnast/leno_plugin/cli/internal/overview"
)

var update = flag.Bool("update", false, "Golden-Dateien neu schreiben")

func copyDir(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// fixture baut einen Arbeitsordner „ws“: alpha ist das Beispiel-Repo der
// Objekte, beta ein kleines Repo mit einem Konzept und einem Feature.
func fixture(t *testing.T) string {
	t.Helper()
	ws := filepath.Join(t.TempDir(), "ws")
	copyDir(t, filepath.Join("..", "objects", "testdata", "repo"), filepath.Join(ws, "alpha"))
	os.MkdirAll(filepath.Join(ws, "alpha", ".git"), 0o755)
	write(t, filepath.Join(ws, "beta", ".git"), "gitdir: /anderswo/.git/worktrees/beta\n")
	write(t, filepath.Join(ws, "beta", "CONCEPT.md"), "# Beta – Konzept\n\n## Problem\n\nZu langsam.\n\n## Ziel\n\nSchnell.\n")
	write(t, filepath.Join(ws, "beta", "docs", "features", "speed.md"), "# Feature: Tempo\n\n## Verhalten und Nutzen\nAls Mensch will ich Tempo.\n\n## Akzeptanzkriterien\n- AC-01: Schnell.\n")
	return ws
}

func TestFindOnlyTopLevelRepos(t *testing.T) {
	ws := t.TempDir()
	os.MkdirAll(filepath.Join(ws, "a", ".git"), 0o755)
	os.MkdirAll(filepath.Join(ws, "a", "sub", ".git"), 0o755) // Submodul: zählt nicht extra
	write(t, filepath.Join(ws, "b", ".git"), "gitdir: x\n")   // Worktree oder Submodul-Ordner
	os.MkdirAll(filepath.Join(ws, "c", "docs"), 0o755)        // kein Repo
	os.MkdirAll(filepath.Join(ws, ".hidden", ".git"), 0o755)  // versteckt
	os.MkdirAll(filepath.Join(ws, "d", "e", ".git"), 0o755)   // zu tief
	write(t, filepath.Join(ws, "file.txt"), "x")
	got, err := Find(ws)
	if err != nil || !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("Find = %v, %v", got, err)
	}
}

func kpis(w *Workspace) map[string]int {
	m := map[string]int{}
	for _, k := range w.Kpis {
		m[k.Key] = k.Value
	}
	return m
}

func TestSumOverRepos(t *testing.T) {
	ws := fixture(t)
	w, err := Read(ws)
	if err != nil {
		t.Fatal(err)
	}
	if !w.IsWorkspace || w.Name != "ws" || len(w.Repos) != 2 || w.Repos[0].Name != "alpha" || w.Repos[1].Path != "beta" {
		t.Fatalf("%+v", w)
	}
	// Summe = alpha + beta, je Kennzahl (AC-03).
	want := map[string]int{}
	for _, r := range w.Repos {
		for _, k := range r.Overview.Kpis {
			want[k.Key] += k.Value
		}
	}
	if got := kpis(w); !reflect.DeepEqual(got, want) || got["concepts"] != 4+1 || got["features"] != 4+1 {
		t.Errorf("Summe %v, erwartet %v", got, want)
	}
	// Reihenfolge wie in einem einzelnen Repo.
	if w.Kpis[0].Key != w.Repos[0].Overview.Kpis[0].Key || len(w.Missing) != 0 {
		t.Errorf("%+v", w.Kpis)
	}
}

func TestRepoWithoutOverviewIsListedAndMissingFromSum(t *testing.T) {
	ws := fixture(t)
	os.RemoveAll(filepath.Join(ws, "alpha"))
	os.MkdirAll(filepath.Join(ws, "alpha", ".git"), 0o755)
	os.Chmod(filepath.Join(ws, "alpha"), 0o311) // betretbar, aber nicht lesbar
	defer os.Chmod(filepath.Join(ws, "alpha"), 0o755)
	if _, err := os.ReadDir(filepath.Join(ws, "alpha")); err == nil {
		t.Skip("Ordner bleibt lesbar (z. B. als root)")
	}
	w, err := Read(ws)
	if err != nil {
		t.Fatal(err)
	}
	if len(w.Repos) != 2 || w.Repos[0].Overview != nil || w.Repos[0].Message != "Keine lesbare Übersicht: Ordner nicht lesbar" {
		t.Fatalf("%+v", w.Repos)
	}
	if !reflect.DeepEqual(w.Missing, []string{"alpha"}) || kpis(w)["concepts"] != 1 {
		t.Errorf("missing=%v kpis=%v", w.Missing, kpis(w))
	}
	var b bytes.Buffer
	w.Text(&b)
	if !strings.Contains(b.String(), "Ohne alpha: keine lesbare Übersicht") || !strings.Contains(b.String(), "  Keine lesbare Übersicht: Ordner nicht lesbar") {
		t.Errorf("%s", b.String())
	}
	b.Reset()
	if err := w.JSON(&b); err != nil {
		t.Fatal(err)
	}
	var d struct {
		Missing []string `json:"missing"`
		Repos   []struct {
			Name, Message string
			Kpis          []any `json:"kpis"`
		} `json:"repos"`
	}
	if json.Unmarshal(b.Bytes(), &d) != nil || d.Repos[0].Kpis == nil || len(d.Repos[0].Kpis) != 0 || d.Missing[0] != "alpha" {
		t.Errorf("%s", b.String())
	}
}

func TestPanicInRepoBecomesMessage(t *testing.T) {
	ws := fixture(t)
	old := scan
	defer func() { scan = old }()
	scan = func(root string) *overview.Overview {
		if filepath.Base(root) == "beta" {
			var a []int
			_ = a[3] // runtime error: index out of range
		}
		return old(root)
	}
	w, _ := Read(ws)
	r := w.Repos[1]
	// Für Menschen eine feste Meldung, die Ursache nur auf stderr.
	if r.Overview != nil || r.Message != "Keine lesbare Übersicht: Auslesen ist abgebrochen; bitte melden." || !strings.Contains(r.Detail, "index out of range") {
		t.Errorf("%+v", r)
	}
	var out, errOut bytes.Buffer
	w.Text(&out)
	w.JSON(&out)
	w.Details(&errOut)
	if strings.Contains(out.String(), "runtime error") || !strings.Contains(errOut.String(), "beta: runtime error") {
		t.Errorf("stdout:\n%s\nstderr:\n%s", out.String(), errOut.String())
	}
	// Der echte Leser meldet einen fehlenden Ordner als Fehler statt abzubrechen.
	if _, err := build(filepath.Join(ws, "fehlt")); err == nil {
		t.Error("fehlender Ordner ohne Fehler")
	}
}

func TestMissingNamesAreCleaned(t *testing.T) {
	w := &Workspace{Name: "ws", IsWorkspace: true, Repos: []Repo{{Name: "a\x1b[31m", Path: "x", Message: "kaputt"}}}
	w.sum()
	var b bytes.Buffer
	w.Text(&b)
	if strings.Contains(b.String(), "\x1b") {
		t.Errorf("Steuerzeichen in der Ausgabe: %q", b.String())
	}
}

// Ein weiterer Worktree eines Repos im selben Ordner erscheint, zählt aber
// nicht in der Summe; ein Submodul-Ordner (gitdir ohne commondir) und ein
// Worktree eines Repos von anderswo zählen normal.
func TestLinkedWorktreeCountsOnce(t *testing.T) {
	ws := fixture(t)
	main := filepath.Join(ws, "alpha")
	gitdir := filepath.Join(main, ".git", "worktrees", "alpha-x")
	write(t, filepath.Join(gitdir, "commondir"), "../..\n")
	copyDir(t, filepath.Join("..", "objects", "testdata", "repo"), filepath.Join(ws, "alpha-x"))
	write(t, filepath.Join(ws, "alpha-x", ".git"), "gitdir: "+gitdir+"\n")
	// Relativer gitdir wie bei `git worktree add --relative-paths`.
	rel := filepath.Join(main, ".git", "worktrees", "alpha-y")
	write(t, filepath.Join(rel, "commondir"), "../..\n")
	write(t, filepath.Join(ws, "alpha-y", ".git"), "gitdir: ../alpha/.git/worktrees/alpha-y\n")
	// Worktree eines Repos, das nicht in diesem Ordner liegt.
	other := filepath.Join(t.TempDir(), "elsewhere", ".git", "worktrees", "gamma")
	write(t, filepath.Join(other, "commondir"), "../..\n")
	write(t, filepath.Join(ws, "gamma", ".git"), "gitdir: "+other+"\n")

	w, err := Read(ws)
	if err != nil {
		t.Fatal(err)
	}
	of := map[string]string{}
	for _, r := range w.Repos {
		of[r.Name] = r.WorktreeOf
	}
	if !reflect.DeepEqual(of, map[string]string{"alpha": "", "alpha-x": "alpha", "alpha-y": "alpha", "beta": "", "gamma": ""}) {
		t.Fatalf("WorktreeOf = %v", of)
	}
	if got := kpis(w); got["concepts"] != 4+1 || got["features"] != 4+1 {
		t.Errorf("Summe zählt Worktrees mit: %v", got)
	}
	var b bytes.Buffer
	w.Text(&b)
	if !strings.Contains(b.String(), "alpha-x\n  Worktree von alpha, nicht in der Summe") {
		t.Errorf("%s", b.String())
	}
}

func TestNoRepos(t *testing.T) {
	ws := t.TempDir()
	os.MkdirAll(filepath.Join(ws, "docs"), 0o755)
	w, err := Read(ws)
	if err != nil || w.Message != NoRepos || len(w.Repos) != 0 || len(w.Kpis) != 0 {
		t.Fatalf("%+v %v", w, err)
	}
	var b bytes.Buffer
	w.JSON(&b)
	if !strings.Contains(b.String(), `"repos": []`) || !strings.Contains(b.String(), `"kpis": []`) {
		t.Errorf("%s", b.String())
	}
}

func TestGolden(t *testing.T) {
	w, err := Read(fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := w.JSON(&b); err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "workspace.golden.json")
	if *update {
		os.MkdirAll("testdata", 0o755)
		if err := os.WriteFile(golden, b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil || !bytes.Equal(b.Bytes(), want) {
		t.Fatalf("Ausgabe weicht von %s ab (%v):\n%s", golden, err, b.String())
	}
	var d struct {
		Format string `json:"format"`
		Repos  []struct {
			Objects any `json:"objects"`
		} `json:"repos"`
	}
	if json.Unmarshal(want, &d) != nil || d.Format != Format || len(d.Repos) != 2 || d.Repos[0].Objects != nil {
		t.Errorf("Vertrag: %+v", d)
	}
}
