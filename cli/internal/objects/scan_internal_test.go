package objects

import (
	"os"
	"path/filepath"
	"testing"
)

// Im Worktree heißt das Repo wie der Haupt-Checkout (Titel eines Konzepts im Stamm).
func TestRepoName(t *testing.T) {
	base := t.TempDir()
	main := filepath.Join(base, "my_plugins")
	wt := filepath.Join(base, "my_plugins-I-0005")
	os.MkdirAll(filepath.Join(main, ".git", "worktrees", "my_plugins-I-0005"), 0o755)
	os.MkdirAll(wt, 0o755)
	os.WriteFile(filepath.Join(wt, ".git"), []byte("gitdir: "+filepath.Join(main, ".git", "worktrees", "my_plugins-I-0005")+"\n"), 0o644)
	if got := repoName(wt); got != "my_plugins" {
		t.Errorf("Worktree: %q", got)
	}
	if got := repoName(main); got != "my_plugins" {
		t.Errorf("Haupt-Checkout: %q", got)
	}
}

// Worktree eines Bare-Repos: Name ohne „.git“.
func TestRepoNameBare(t *testing.T) {
	base := t.TempDir()
	bare := filepath.Join(base, "my_plugins.git")
	wt := filepath.Join(base, "feature-x")
	os.MkdirAll(filepath.Join(bare, "worktrees", "feature-x"), 0o755)
	os.MkdirAll(wt, 0o755)
	os.WriteFile(filepath.Join(wt, ".git"), []byte("gitdir: "+filepath.Join(bare, "worktrees", "feature-x")+"\n"), 0o644)
	if got := repoName(wt); got != "my_plugins" {
		t.Errorf("Bare-Worktree: %q", got)
	}
	// Submodul: behält den eigenen Ordnernamen.
	sub := filepath.Join(base, "sub")
	os.MkdirAll(sub, 0o755)
	os.WriteFile(filepath.Join(sub, ".git"), []byte("gitdir: ../my_plugins/.git/modules/sub\n"), 0o644)
	if got := repoName(sub); got != "sub" {
		t.Errorf("Submodul: %q", got)
	}
}
