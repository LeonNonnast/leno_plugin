package main

// leno overview (Feature overview-start): ein Aufruf liefert Kennzahlen und
// Konzepte (AC-05); in diesem Repo erscheinen die Konzepte der Clients (AC-09).

import (
	"encoding/json"
	"os"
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
