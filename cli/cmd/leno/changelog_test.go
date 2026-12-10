package main

// leno changelog: Aufruf, Optionen und Ausgabe. Die Gruppen prüft
// internal/changelog mit echten Repos.

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestChangelogJSONAndText(t *testing.T) {
	dir := t.TempDir()
	gitIn := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.invalid",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.invalid", "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	gitIn("init", "-q", "-b", "main")
	os.WriteFile(filepath.Join(dir, "CHANGELOG.md"), []byte("# Changelog\n\n## 1.0 – 2026-12-10\n- Start (I-0001)\n"), 0o644)
	gitIn("add", "-A")
	gitIn("commit", "-q", "-m", "docs: Changelog")
	gitIn("commit", "-q", "--allow-empty", "-m", "feat: x\n\nTask: I-0001/T1")
	os.MkdirAll(filepath.Join(dir, "sub"), 0o755)

	code, out, errOut := call("--root", filepath.Join(dir, "sub"), "changelog", "--json")
	var d struct {
		Format  string
		Path    string
		Exists  bool
		Entries []struct{ ID, Title string }
		Pending struct {
			Count  int
			Groups []struct {
				Intent  *string
				IsKnown bool
				Count   int
			}
		}
		Findings []struct{ Message string }
	}
	if code != 0 || errOut != "" || json.Unmarshal([]byte(out), &d) != nil {
		t.Fatalf("code=%d err=%q\n%s", code, errOut, out)
	}
	if d.Format != "leno.changelog/1" || d.Path != "CHANGELOG.md" || !d.Exists || len(d.Entries) != 1 || d.Entries[0].ID != "1.0" ||
		d.Pending.Count != 1 || len(d.Pending.Groups) != 1 || *d.Pending.Groups[0].Intent != "I-0001" || d.Pending.Groups[0].IsKnown {
		t.Fatalf("%+v", d)
	}
	// Den genannten Intent gibt es nicht: Hinweis in findings.
	if len(d.Findings) != 1 || d.Findings[0].Message != "Intent I-0001 gibt es nicht." {
		t.Errorf("Meldungen: %+v", d.Findings)
	}
	code, out, _ = call("--root", dir, "changelog")
	if code != 0 || !strings.HasPrefix(out, "Changelog: CHANGELOG.md\n") || !strings.Contains(out, "  I-0001  Intent nicht gefunden  1 Commit\n") {
		t.Fatalf("Text: code=%d\n%s", code, out)
	}
}

func TestChangelogWithoutGitAndErrors(t *testing.T) {
	dir := t.TempDir()
	code, out, _ := call("--root", dir, "changelog")
	if code != 0 || !strings.Contains(out, "Kein Changelog") || !strings.Contains(out, "Kein Git-Repo") {
		t.Errorf("ohne Git: code=%d\n%s", code, out)
	}
	if code, _, errOut := call("changelog", "--alle"); code != 2 || !strings.Contains(errOut, `unbekannte Option "--alle"`) {
		t.Errorf("unbekannte Option: code=%d %q", code, errOut)
	}
}
