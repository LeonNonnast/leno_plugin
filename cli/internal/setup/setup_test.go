package setup

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Der Hook behauptet keine CI-Prüfung, weil nicht jedes Repo eine CI hat.
func TestHookLinesNoCIClaim(t *testing.T) {
	if strings.Contains(HookLines, "CI") || !strings.Contains(HookLines, "--no-verify") {
		t.Errorf("HookLines: %q", HookLines)
	}
}

func TestUpdateHook(t *testing.T) {
	cases := []struct{ in, out string }{
		{"#!/bin/sh\necho a\n", "#!/bin/sh\n" + HookLines + "\necho a\n"},
		{"#!/bin/sh", "#!/bin/sh\n" + HookLines + "\n"},
		{"#!/usr/bin/env bash\necho a\n", "#!/usr/bin/env bash\n" + HookLines + "\necho a\n"},
		{"#!/bin/zsh -e\n", "#!/bin/zsh -e\n" + HookLines + "\n"},
		{"echo a\n", "#!/bin/sh\n" + HookLines + "\necho a\n"},
		{"#!/bin/sh\npython3 .leno/leno_check.py commit-msg \"$1\" || exit 1\necho a\n", "#!/bin/sh\n" + HookLines + "\necho a\n"},
		{"#!/bin/sh\n" + HookLines + "\n", "#!/bin/sh\n" + HookLines + "\n"},
	}
	for _, c := range cases {
		if got, _, err := updateHook(c.in); err != nil || got != c.out {
			t.Errorf("%q → %q %v, erwartet %q", c.in, got, err, c.out)
		}
	}
	for _, in := range []string{"#!/usr/bin/env python3\nprint(1)\n", "#!/usr/bin/node\n", "#!/usr/bin/env\n",
		"#!/usr/bin/python3\npython3 .leno/leno_check.py commit-msg \"$1\"\n"} {
		if _, _, err := updateHook(in); err == nil {
			t.Errorf("%q: Fehler erwartet", in)
		}
	}
}

func newRepo(t *testing.T) string {
	dir := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", "-b", "main", dir).CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	return dir
}

func withLeno(t *testing.T, found bool) {
	old := lookPath
	lookPath = func(string) (string, error) {
		if found {
			return "/bin/leno", nil
		}
		return "", errors.New("nicht gefunden")
	}
	t.Cleanup(func() { lookPath = old })
}

func TestRunRefusesForeignHooks(t *testing.T) {
	withLeno(t, true)
	dir := newRepo(t)
	hook := filepath.Join(dir, ".git", "hooks", "commit-msg")
	orig := "#!/usr/bin/env python3\nprint('eigener')\n"
	os.WriteFile(hook, []byte(orig), 0o755)
	var out, errOut bytes.Buffer
	if code := Run(dir, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "python3") ||
		!strings.Contains(errOut.String(), Marker) {
		t.Fatalf("code=%d %s", code, errOut.String())
	}
	if b, _ := os.ReadFile(hook); string(b) != orig {
		t.Fatalf("Hook verändert: %q", b)
	}
}

func TestRunRefusesSymlinkHook(t *testing.T) {
	withLeno(t, true)
	dir := newRepo(t)
	target := filepath.Join(dir, "mein-hook.sh")
	os.WriteFile(target, []byte("#!/bin/sh\necho x\n"), 0o755)
	hook := filepath.Join(dir, ".git", "hooks", "commit-msg")
	if err := os.Symlink(target, hook); err != nil {
		t.Skip(err)
	}
	var out, errOut bytes.Buffer
	if code := Run(dir, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "symbolischer Link") {
		t.Fatalf("code=%d %s", code, errOut.String())
	}
	if b, _ := os.ReadFile(target); string(b) != "#!/bin/sh\necho x\n" {
		t.Fatalf("Ziel verändert: %q", b)
	}
}

func TestRunWarnsWithoutLeno(t *testing.T) {
	withLeno(t, false)
	dir := newRepo(t)
	var out, errOut bytes.Buffer
	if code := Run(dir, &out, &errOut); code != 0 || !strings.Contains(errOut.String(), "nicht im PATH") {
		t.Fatalf("code=%d %s", code, errOut.String())
	}
	withLeno(t, true)
	errOut.Reset()
	Run(dir, &out, &errOut)
	if strings.Contains(errOut.String(), "PATH") {
		t.Fatalf("unnötige Warnung: %s", errOut.String())
	}
}

func TestHookWithoutLenoExplains(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh fehlt")
	}
	dir := t.TempDir()
	hook := filepath.Join(dir, "commit-msg")
	os.WriteFile(hook, []byte("#!/bin/sh\n"+HookLines+"\n"), 0o755)
	cmd := exec.Command(sh, hook, "msg")
	cmd.Env = []string{"PATH=" + dir}
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "leno nicht im PATH") {
		t.Fatalf("%v %s", err, out)
	}
}
