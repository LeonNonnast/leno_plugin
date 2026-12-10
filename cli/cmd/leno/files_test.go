package main

// leno files in einem echten Git-Repo (Feature files-view, AC-01, AC-05).

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gitIn führt git im Test-Repo aus, mit einer Test-Identität nur für dieses Repo.
func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.invalid",
		"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.invalid",
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, dir, rel, text string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

type filesOut struct {
	Format string
	IsRepo bool
	Count  int
	Files  []struct{ Path, Change, From string }
}

func filesJSON(t *testing.T, args ...string) filesOut {
	t.Helper()
	code, out, errOut := call(args...)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	var d filesOut
	if err := json.Unmarshal([]byte(out), &d); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return d
}

func TestFilesFromGitStatus(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git fehlt")
	}
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	write(t, dir, ".gitignore", "*.log\n")
	write(t, dir, "bleibt.md", "a\n")
	write(t, dir, "aendern.md", "a\n")
	write(t, dir, "loeschen.md", "a\n")
	write(t, dir, "alt.md", "eine längere Zeile, damit git die Umbenennung erkennt\n")
	write(t, dir, "gestaged.md", "a\n")
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "start")

	write(t, dir, "aendern.md", "b\n")
	os.Remove(filepath.Join(dir, "loeschen.md"))
	gitIn(t, dir, "mv", "alt.md", "neu.md")
	write(t, dir, "gestaged.md", "b\n")
	gitIn(t, dir, "add", "gestaged.md")
	write(t, dir, "gestaged.md", "c\n")
	write(t, dir, "ordner/tief/datei.md", "x\n")
	write(t, dir, "Ü mit Leerzeichen.md", "x\n")
	write(t, dir, "fehler.log", "x\n")

	d := filesJSON(t, "--root", filepath.Join(dir, "ordner"), "files", "--json")
	if d.Format != "leno.files/1" || !d.IsRepo || d.Count != 6 {
		t.Fatalf("%+v", d)
	}
	var got []string
	for _, f := range d.Files {
		s := f.Change + " " + f.Path
		if f.From != "" {
			s += " <- " + f.From
		}
		got = append(got, s)
	}
	want := []string{
		"modified aendern.md",
		"modified gestaged.md",
		"deleted loeschen.md",
		"renamed neu.md <- alt.md",
		"added ordner/tief/datei.md",
		"added Ü mit Leerzeichen.md",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("\n%s", strings.Join(got, "\n"))
	}

	// Gekürzt: Count bleibt die Gesamtzahl.
	if d := filesJSON(t, "--root", dir, "files", "--json", "--limit=2"); d.Count != 6 || len(d.Files) != 2 {
		t.Fatalf("%+v", d)
	}
	code, out, _ := call("--root", dir, "files", "--limit", "1")
	if code != 0 || out != "Geänderte Dateien (6)\n  M aendern.md\n  … und 5 weitere\n" {
		t.Fatalf("code=%d\n%s", code, out)
	}

	// Alles committet: keine Änderungen.
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "weiter")
	if d := filesJSON(t, "--root", dir, "files", "--json"); d.Count != 0 || len(d.Files) != 0 || !d.IsRepo {
		t.Fatalf("%+v", d)
	}
	if code, out, _ := call("--root", dir, "files"); code != 0 || !strings.Contains(out, "keine Änderungen") {
		t.Fatalf("code=%d\n%s", code, out)
	}
}

func TestFilesOutsideRepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git fehlt")
	}
	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	d := filesJSON(t, "--root", dir, "files", "--json")
	if d.IsRepo || d.Count != 0 || d.Files == nil {
		t.Fatalf("%+v", d)
	}
	if code, out, _ := call("--root", dir, "files"); code != 0 || !strings.HasPrefix(out, "Kein Git-Repo") {
		t.Fatalf("code=%d\n%s", code, out)
	}
}

func TestFilesUsage(t *testing.T) {
	for _, args := range [][]string{{"files", "--yaml"}, {"files", "--limit", "x"}, {"files", "--limit=-1"}, {"files", "--limit"}} {
		if code, _, errOut := call(args...); code != 2 || !strings.Contains(errOut, "leno help") || strings.Contains(errOut, "unbekannte Option \"--limit") {
			t.Errorf("%v: code=%d %s", args, code, errOut)
		}
	}
}
