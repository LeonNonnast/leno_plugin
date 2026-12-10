package main

// git commit --amend (Feature intent-workflow, AC-14, Eingang N-0003): Die
// Commit-Prüfung zählt für die Pflichten eines Tasks den ganzen Commit, nicht
// nur die neu hinzugefügten Dateien.

import (
	"os"
	"strings"
	"testing"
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
