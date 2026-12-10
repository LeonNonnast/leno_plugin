package main

// leno overview (Feature overview-start): ein Aufruf liefert Kennzahlen und
// Konzepte (AC-05); in diesem Repo erscheinen die Konzepte der Clients (AC-09).

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestOverviewJSONMatchesGolden(t *testing.T) {
	dir := fixture(t, "repo")
	code, out, errOut := call("--root", dir, "overview", "--json")
	want, _ := os.ReadFile(filepath.Join("..", "..", "internal", "overview", "testdata", "repo.golden.json"))
	if code != 0 || errOut != "" || out != string(want) {
		t.Fatalf("code=%d err=%q\n%s", code, errOut, out)
	}
	if code, _, errOut := call("--root", dir, "overview", "--yaml"); code != 2 || !strings.Contains(errOut, "leno help") {
		t.Errorf("code=%d %s", code, errOut)
	}
	code, out, _ = call("--root", dir, "overview")
	if code != 0 || !strings.Contains(out, "4 Vorhaben · 4 Features") || !strings.Contains(out, "    Idee: Zu viel Handarbeit. → Die App erledigt die Arbeit, d. h. ohne Zutun.\n") {
		t.Errorf("lesbare Startseite:\n%s", out)
	}
}

func TestOverviewShowsClientConceptsInThisRepo(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "smr", "CONCEPT.md")); err != nil {
		t.Skip("nicht im Repo des Marketplace")
	}
	code, out, _ := call("--root", root, "overview", "--json")
	var d struct {
		Concepts []struct{ Title, Path string } `json:"concepts"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &d) != nil {
		t.Fatalf("code=%d\n%s", code, out)
	}
	got := map[string]string{}
	for _, c := range d.Concepts {
		got[c.Path] = c.Title
	}
	for p, title := range map[string]string{"smr/CONCEPT.md": "smr", "smr/claude-mod/CONCEPT.md": "Client Mod", "smr/vscode/CONCEPT.md": "Client VS Code", "cli/CONCEPT.md": "leno – Marketplace-CLI"} {
		if got[p] != title {
			t.Errorf("%s: %q, erwartet %q", p, got[p], title)
		}
	}
	if len(d.Concepts) == 0 || d.Concepts[0].Path != "CONCEPT.md" {
		t.Errorf("oberstes Konzept zuerst: %+v", d.Concepts)
	}
}

// leno overview --workspace (Feature multi-repo): je Repo und als Summe in
// einem Aufruf (AC-01, AC-03); im Repo selbst genau dieses Repo (AC-04).
func TestOverviewWorkspace(t *testing.T) {
	ws := filepath.Join(t.TempDir(), "ws")
	for _, name := range []string{"one", "two"} {
		repo := filepath.Join(ws, name)
		os.MkdirAll(filepath.Join(repo, ".git"), 0o755)
		os.WriteFile(filepath.Join(repo, "CONCEPT.md"), []byte("# "+name+" – Konzept\n"), 0o644)
	}
	os.MkdirAll(filepath.Join(ws, "notes"), 0o755)
	type doc struct {
		Format      string `json:"format"`
		IsWorkspace bool   `json:"isWorkspace"`
		Message     string `json:"message"`
		Kpis        []struct {
			Key   string `json:"key"`
			Value int    `json:"value"`
		} `json:"kpis"`
		Repos []struct{ Name, Path string } `json:"repos"`
	}
	read := func(args ...string) doc {
		t.Helper()
		code, out, errOut := call(args...)
		var d doc
		if code != 0 || errOut != "" || json.Unmarshal([]byte(out), &d) != nil {
			t.Fatalf("%v: code=%d err=%q\n%s", args, code, errOut, out)
		}
		return d
	}
	for _, args := range [][]string{{"--root", ws, "overview", "--workspace", "--json"}, {"--root", ws, "overview", "--json", "--workspace"}} {
		d := read(args...)
		if d.Format != "leno.workspace/1" || !d.IsWorkspace || len(d.Repos) != 2 || d.Repos[0].Path != "one" || d.Kpis[0].Key != "concepts" || d.Kpis[0].Value != 2 {
			t.Errorf("%+v", d)
		}
	}
	code, out, _ := call("--root", ws, "overview", "--workspace")
	if code != 0 || !strings.Contains(out, "Arbeitsordner ws · 2 Repos\nSumme: 2 Vorhaben") || !strings.Contains(out, "\none\n  1 Vorhaben") {
		t.Errorf("lesbar:\n%s", out)
	}

	// Ordner ohne Repo: Hinweis, keine Repos.
	empty := t.TempDir()
	if d := read("--root", empty, "overview", "--workspace", "--json"); d.Message == "" || len(d.Repos) != 0 {
		t.Errorf("%+v", d)
	}
	if code, out, _ := call("--root", empty, "overview", "--workspace"); code != 0 || !strings.Contains(out, "enthält keine Repos") {
		t.Errorf("code=%d %s", code, out)
	}

	// Im Repo selbst: kein Workspace, genau das Repo.
	repo := filepath.Join(t.TempDir(), "solo")
	os.MkdirAll(repo, 0o755)
	if err := exec.Command("git", "init", "-q", repo).Run(); err != nil {
		t.Skip("git fehlt")
	}
	os.WriteFile(filepath.Join(repo, "CONCEPT.md"), []byte("# Solo – Konzept\n"), 0o644)
	d := read("--root", repo, "overview", "--workspace", "--json")
	if d.IsWorkspace || len(d.Repos) != 1 || d.Repos[0].Path != "." || d.Repos[0].Name != "solo" || d.Kpis[0].Value != 1 {
		t.Errorf("%+v", d)
	}
	if code, out, _ := call("--root", repo, "overview", "--workspace"); code != 0 || !strings.Contains(out, "solo ist selbst ein Repo") {
		t.Errorf("code=%d %s", code, out)
	}
	if code, _, errOut := call("--root", ws, "overview", "--workspace", "--yaml"); code != 2 || !strings.Contains(errOut, "leno help") {
		t.Errorf("code=%d %s", code, errOut)
	}
}

// Ohne git liest `leno overview --workspace` den Ordner trotzdem: Die Suche
// nach Repos braucht git nicht; ein Ordner mit `.git` gilt als Repo.
func TestOverviewWorkspaceWithoutGit(t *testing.T) {
	ws := filepath.Join(t.TempDir(), "ws")
	repo := filepath.Join(ws, "one")
	os.MkdirAll(filepath.Join(repo, ".git"), 0o755)
	os.WriteFile(filepath.Join(repo, "CONCEPT.md"), []byte("# one – Konzept\n"), 0o644)
	t.Setenv("PATH", t.TempDir())
	code, out, errOut := call("--root", ws, "overview", "--workspace", "--json")
	if code != 0 || !strings.Contains(out, `"isWorkspace": true`) || !strings.Contains(out, `"path": "one"`) {
		t.Errorf("Arbeitsordner: code=%d err=%q\n%s", code, errOut, out)
	}
	code, out, errOut = call("--root", repo, "overview", "--workspace", "--json")
	if code != 0 || !strings.Contains(out, `"isWorkspace": false`) || !strings.Contains(out, `"path": "."`) {
		t.Errorf("Repo: code=%d err=%q\n%s", code, errOut, out)
	}
}
