package main

// git commit --amend (Feature intent-workflow, AC-14, Eingang N-0003): Die
// Commit-Prüfung zählt für die Pflichten eines Tasks den ganzen Commit, nicht
// nur die neu hinzugefügten Dateien.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeonNonnast/leno_plugin/cli/internal/check"
	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
)

func TestAmendCountsWholeCommit(t *testing.T) {
	if _, err := os.Stat("/proc/self/cmdline"); err != nil {
		t.Skip("kein /proc: Amend nicht erkennbar")
	}
	r := newRepo(t, goFlavor)
	r.git("switch", "-q", "-c", "feature/I-0001-x")
	r.write("docs/intents/I-0001-x.md", feat("in_progress", tk{"T1", "in_progress", "[]"}, tk{"T2", "open", "[test]"}))
	if code, err := r.commit("docs: Intent\n\nTask: I-0001/T1", true); code != 0 {
		t.Fatal(err)
	}
	// Erster Commit: Code und Test, Task-Zeile nur zu T1.
	r.write("src/a.go", "package a\n")
	r.write("src/a_test.go", "package a\n")
	if code, err := r.commit("feat: a\n\nTask: I-0001/T1", true); code != 0 {
		t.Fatal(err)
	}
	// Amend: T2 abschließen und die Task-Zeile ergänzen; neu im Index ist nur die Intent-Datei.
	r.write("docs/intents/I-0001-x.md", feat("in_progress", tk{"T1", "in_progress", "[]"}, tk{"T2", "done", "[test]"}))
	_, errOut, code := r.git("commit", "-q", "--amend", "-m", "feat: a\n\nTask: I-0001/T1\nTask: I-0001/T2")
	if code != 0 {
		t.Fatalf("Amend abgelehnt: %s", errOut)
	}
	// Ohne Amend fehlt der Test weiter: eigener Commit, der nur T2 abschließt, ohne Testdatei.
	r.write("docs/intents/I-0001-x.md", feat("in_progress", tk{"T1", "in_progress", "[]"}, tk{"T2", "done", "[test]"}, tk{"T3", "done", "[test]"}))
	code, errOut = r.commit("feat: b\n\nTask: I-0001/T3", true)
	if code == 0 || !strings.Contains(errOut, "LENO L3 · Task I-0001/T3 abgeschlossen, Pflicht test: keine Testdatei geändert.") {
		t.Fatalf("code=%d %s", code, errOut)
	}
	// Die CI sieht denselben Stand wie der Hook.
	if code, _, errOut := r.leno("check", "range", "main..HEAD", "--branch", "feature/I-0001-x"); code != 0 {
		t.Errorf("CI: %s", errOut)
	}
}

// commitMsg prüft den entstehenden Commit im selben Prozess, damit der
// Ersatz für check.Amend gilt.
func commitMsg(t *testing.T, dir, msg string) (int, string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "MSG")
	if err := os.WriteFile(p, []byte(msg), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ := call("--root", dir, "check", "commit-msg", p, "--json")
	return code, out
}

func stubAmend(t *testing.T, amend, known bool) {
	old := check.Amend
	check.Amend = func() (bool, bool) { return amend, known }
	t.Cleanup(func() { check.Amend = old })
}

// amendRepo: Intent-Branch, HEAD ändert Code und Test mit Task-Zeile zu T1;
// im Index nur noch T2 auf done (Pflicht test).
func amendRepo(t *testing.T) string {
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	write(t, dir, "leno.yaml", intent.DefaultConfigText)
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "start")
	gitIn(t, dir, "switch", "-q", "-c", "feature/I-0001-x")
	write(t, dir, "docs/intents/I-0001-x.md", feat("in_progress", tk{"T1", "in_progress", "[]"}, tk{"T2", "open", "[test]"}))
	write(t, dir, "src/a_test.go", "package a\n")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "feat: a\n\nTask: I-0001/T1")
	write(t, dir, "docs/intents/I-0001-x.md", feat("in_progress", tk{"T1", "in_progress", "[]"}, tk{"T2", "done", "[test]"}))
	gitIn(t, dir, "add", ".")
	return dir
}

func TestAmendStub(t *testing.T) {
	msg := "feat: a\n\nTask: I-0001/T1\nTask: I-0001/T2\n"
	t.Run("Amend erkannt", func(t *testing.T) {
		stubAmend(t, true, true)
		if code, out := commitMsg(t, amendRepo(t), msg); code != 0 {
			t.Errorf("%s", out)
		}
	})
	t.Run("kein Amend", func(t *testing.T) {
		stubAmend(t, false, true)
		code, out := commitMsg(t, amendRepo(t), msg)
		if code != 1 || !strings.Contains(out, "keine Testdatei geändert") || strings.Contains(out, "--amend") {
			t.Errorf("code=%d %s", code, out)
		}
	})
	t.Run("unbekannt: Ausweg, weil HEAD den Test enthält", func(t *testing.T) {
		stubAmend(t, false, false)
		code, out := commitMsg(t, amendRepo(t), msg)
		if code != 1 || !strings.Contains(out, "git commit --amend") {
			t.Errorf("code=%d %s", code, out)
		}
	})
	t.Run("Amend des ersten Commits", func(t *testing.T) {
		stubAmend(t, true, true)
		dir := t.TempDir()
		gitIn(t, dir, "init", "-q", "-b", "feature/I-0001-x")
		write(t, dir, "leno.yaml", intent.DefaultConfigText)
		write(t, dir, "docs/intents/I-0001-x.md", feat("in_progress", tk{"T1", "in_progress", "[test]"}))
		write(t, dir, "src/a_test.go", "package a\n")
		gitIn(t, dir, "add", ".")
		gitIn(t, dir, "commit", "-q", "-m", "start")
		write(t, dir, "docs/intents/I-0001-x.md", feat("in_progress", tk{"T1", "done", "[test]"}))
		gitIn(t, dir, "add", ".")
		if code, out := commitMsg(t, dir, "feat: a\n\nTask: I-0001/T1\n"); code != 0 {
			t.Errorf("%s", out)
		}
		// Ohne Amend zählt der Test aus dem ersten Commit nicht für T1.
		stubAmend(t, false, true)
		if code, _ := commitMsg(t, dir, "feat: a\n\nTask: I-0001/T1\n"); code != 1 {
			t.Errorf("ohne Amend durchgelassen")
		}
	})
}
