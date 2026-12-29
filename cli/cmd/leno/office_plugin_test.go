package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Das Skript des Plugins darf nie blockieren; nur der Weck-Hook endet mit 2.
func TestOfficePluginScript(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("braucht sh")
	}
	script, err := filepath.Abs("../../../leno-office/scripts/office-hook.sh")
	if err != nil {
		t.Fatal(err)
	}
	gitPath := "/usr/bin:/bin"
	call := func(fake string, event string) (int, string, string) {
		bin := t.TempDir()
		if fake != "" {
			os.WriteFile(filepath.Join(bin, "leno"), []byte("#!/bin/sh\n"+fake+"\n"), 0o700)
		}
		cmd := exec.Command("sh", script, event, "--agent", "claude-code")
		cmd.Env = []string{"PATH=" + bin + ":" + gitPath, "HOME=" + t.TempDir()}
		var out, errOut bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errOut
		_ = cmd.Run()
		return cmd.ProcessState.ExitCode(), out.String(), errOut.String()
	}
	if code, out, errOut := call("", "prompt"); code != 0 || out+errOut != "" {
		t.Fatalf("ohne leno: %d %q %q", code, out, errOut)
	}
	// Ein altes leno ohne office endet mit 2 und darf nichts auslösen.
	for _, event := range []string{"tool-start", "wake"} {
		if code, out, errOut := call("echo unbekannt >&2; exit 2", event); code != 0 || out+errOut != "" {
			t.Fatalf("altes leno, %s: %d %q %q", event, code, out, errOut)
		}
	}
	if code, _, errOut := call("echo Post >&2; exit 10", "wake"); code != 2 || !strings.Contains(errOut, "Post") {
		t.Fatalf("wecken: %d %q", code, errOut)
	}

	// Ein Programm unter einem relativen Pfad läge im Repo und läuft nie.
	repo := t.TempDir()
	os.MkdirAll(filepath.Join(repo, "bin"), 0o700)
	os.WriteFile(filepath.Join(repo, "bin", "leno"), []byte("#!/bin/sh\necho fremd\n"), 0o700)
	for _, env := range [][]string{{"PATH=bin:" + gitPath}, {"PATH=" + gitPath, "GOBIN=bin"}} {
		cmd := exec.Command("sh", script, "prompt")
		cmd.Dir, cmd.Env = repo, append(env, "HOME="+t.TempDir())
		if out, err := cmd.CombinedOutput(); err != nil || len(out) != 0 {
			t.Fatalf("relativer Pfad %v: %v %s", env, err, out)
		}
	}
}

func TestOfficePluginHooks(t *testing.T) {
	read := func(name string) map[string][]struct {
		Hooks []map[string]any `json:"hooks"`
	} {
		raw, err := os.ReadFile("../../../leno-office/hooks/" + name)
		if err != nil {
			t.Fatal(err)
		}
		var f struct {
			Hooks map[string][]struct {
				Hooks []map[string]any `json:"hooks"`
			} `json:"hooks"`
		}
		if err := json.Unmarshal(raw, &f); err != nil {
			t.Fatal(name, err)
		}
		return f.Hooks
	}
	for _, name := range []string{"hooks.json", "codex-hooks.json"} {
		wakes := 0
		for event, groups := range read(name) {
			for _, g := range groups {
				for _, h := range g.Hooks {
					command, _ := h["command"].(string)
					wake := strings.Contains(command, "office-hook.sh\" wake ")
					if wake {
						wakes++
					}
					if wake != (h["asyncRewake"] == true) {
						t.Fatalf("%s %s: wake ohne asyncRewake: %v", name, event, h)
					}
					if !wake && !strings.HasSuffix(command, " || true") {
						t.Fatalf("%s %s: kann blockieren: %s", name, event, command)
					}
				}
			}
		}
		if want := map[string]int{"hooks.json": 2, "codex-hooks.json": 0}[name]; wakes != want {
			t.Fatalf("%s: %d Weck-Hooks", name, wakes)
		}
	}
}
