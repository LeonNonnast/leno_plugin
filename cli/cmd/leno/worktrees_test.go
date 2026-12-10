package main

// leno worktrees: Aufruf, Optionen und Fehler. Die Zustände prüft
// internal/worktrees mit echten Worktrees.

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorktreesJSON(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"commit", "-q", "--allow-empty", "-m", "x"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	os.MkdirAll(filepath.Join(dir, "sub"), 0o755)
	code, out, errOut := call("--root", filepath.Join(dir, "sub"), "worktrees", "--json")
	var d struct {
		Format    string
		Base      string
		Worktrees []struct {
			Branch string
			IsMain bool
			State  string
		}
	}
	if code != 0 || errOut != "" || json.Unmarshal([]byte(out), &d) != nil {
		t.Fatalf("code=%d err=%q\n%s", code, errOut, out)
	}
	if d.Format != "leno.worktrees/1" || d.Base != "main" || len(d.Worktrees) != 1 || !d.Worktrees[0].IsMain || d.Worktrees[0].Branch != "main" {
		t.Fatalf("%+v", d)
	}
	code, out, _ = call("--root", dir, "worktrees")
	if code != 0 || !strings.HasPrefix(out, "Basis: main · ") {
		t.Fatalf("Text: code=%d\n%s", code, out)
	}
}

func TestWorktreesErrors(t *testing.T) {
	if code, _, errOut := call("--root", t.TempDir(), "worktrees"); code != 1 || !strings.Contains(errOut, "kein Git-Repo") {
		t.Errorf("ohne Git: code=%d %q", code, errOut)
	}
	if code, _, errOut := call("worktrees", "--alle"); code != 2 || !strings.Contains(errOut, `unbekannte Option "--alle"`) {
		t.Errorf("unbekannte Option: code=%d %q", code, errOut)
	}
}
