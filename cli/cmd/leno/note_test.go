package main

// leno note add (Feature inbox, AC-01, AC-02, AC-04): legt einen Eintrag an
// und nennt den Ort; Feedback zum Plugin landet außerhalb des Repos.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNoteAdd(t *testing.T) {
	dir := t.TempDir()
	code, out, errOut := call("--root", dir, "note", "add", "--kind", "idee", "--about=docs/x.md", "Export schneller")
	if code != 0 || errOut != "" || !strings.HasPrefix(out, "docs/inbox/N-0001-export-schneller.md\n") {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "docs", "inbox", "N-0001-export-schneller.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"id: N-0001\n", "kind: idee ", "from: mensch ", "about: 'docs/x.md'\n", "status: neu ", "\nExport schneller\n"} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("%q fehlt in\n%s", want, raw)
		}
	}
	code, out, _ = call("--root", dir, "note", "add", "--from", "agent", "--kind", "fehler", "--about", "README.md", "Zweiter")
	if code != 0 || !strings.HasPrefix(out, "docs/inbox/N-0002-zweiter.md") {
		t.Fatalf("code=%d out=%q", code, out)
	}
	raw, _ = os.ReadFile(filepath.Join(dir, "docs", "inbox", "N-0002-zweiter.md"))
	if !strings.Contains(string(raw), "from: agent ") {
		t.Errorf("Herkunft Agent fehlt:\n%s", raw)
	}
	code, out, _ = call("--root", dir, "objects", "--type", "note")
	if code != 0 || !strings.Contains(out, "Eingang (2)") {
		t.Errorf("objects: code=%d out=%q", code, out)
	}
}

func TestNoteAddPluginFeedbackNamesThePlace(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LENO_CONFIG", filepath.Join(home, "fehlt.yaml"))
	dir := t.TempDir()
	code, out, errOut := call("--root", dir, "note", "add", "--kind", "feedback", "--from", "agent", "--about", "leno validate", "Meldung ohne Zeile")
	want := filepath.Join(home, ".leno", "inbox", "N-0001-meldung-ohne-zeile.md")
	if code != 0 || errOut != "" || !strings.HasPrefix(out, want+"\n") || !strings.Contains(out, "nicht committet") {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(dir, "docs")); err == nil {
		t.Error("Feedback zum Plugin im Ausgangsrepo abgelegt")
	}
}

func TestNoteAddUsage(t *testing.T) {
	for _, args := range [][]string{
		{"note"},
		{"note", "add", "--kind", "idee", "--about", "mod"},
		{"note", "add", "--kind", "idee", "--about", "mod", "a", "b"},
		{"note", "add", "--gibts", "x", "Text"},
	} {
		if code, _, _ := call(append([]string{"--root", t.TempDir()}, args...)...); code != 2 {
			t.Errorf("%v: code=%d, erwartet 2", args, code)
		}
	}
	code, _, errOut := call("--root", t.TempDir(), "note", "add", "--kind", "wunsch", "--about", "README.md", "Text")
	if code != 1 || !strings.Contains(errOut, "--kind „wunsch“ ist unbekannt") {
		t.Errorf("code=%d err=%q", code, errOut)
	}
}
