package gitx

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestArgvWithoutOptionalLocks(t *testing.T) {
	got := Argv("status", "--porcelain")
	want := []string{"--no-optional-locks", "-c", "core.quotePath=false", "status", "--porcelain"}
	if len(got) != len(want) {
		t.Fatalf("%q", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%q, erwartet %q", got, want)
		}
	}
}

// Ein Lese-Aufruf schreibt den Index nicht, auch wenn git status ihn sonst
// nebenbei auffrischen würde (geänderte Dateizeit bei gleichem Inhalt).
func TestStatusLeavesIndexAlone(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.invalid", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.invalid")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	file := filepath.Join(dir, "a.txt")
	os.WriteFile(file, []byte("a\n"), 0o644)
	run("add", ".")
	run("commit", "-q", "-m", "a")
	touch := func() []byte {
		later := time.Now().Add(time.Hour)
		if err := os.Chtimes(file, later, later); err != nil {
			t.Fatal(err)
		}
		idx, err := os.ReadFile(filepath.Join(dir, ".git", "index"))
		if err != nil {
			t.Fatal(err)
		}
		return idx
	}
	before := touch()
	if _, err := (Repo{Dir: dir}).Must("status", "--porcelain"); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(filepath.Join(dir, ".git", "index"))
	if !bytes.Equal(before, after) {
		t.Fatal("git status über gitx hat den Index geschrieben")
	}
	// Gegenprobe: ohne die Option frischt git status den Index auf.
	run("status", "--porcelain")
	if again, _ := os.ReadFile(filepath.Join(dir, ".git", "index")); bytes.Equal(before, again) {
		t.Skip("git frischt den Index hier nicht auf; Gegenprobe nicht möglich")
	}
}
