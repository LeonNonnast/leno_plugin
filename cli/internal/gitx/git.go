// Package gitx ruft git auf, wie die Python-Prüfung es tut (git(...) in
// leno_check.py). Jeder Aufruf läuft mit core.quotePath=false; Dateilisten
// werden NUL-getrennt gelesen (-z), damit Pfade mit Umlauten oder
// Sonderzeichen unverändert ankommen. Dazu läuft jeder Aufruf mit
// --no-optional-locks: leno liest nur, und git status soll nebenbei weder
// den Index schreiben noch index.lock nehmen, während andere Agenten im
// selben Worktree committen.
package gitx

import (
	"bytes"
	"errors"
	"os/exec"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/pytext"
)

// Error ist ein fehlgeschlagener git-Aufruf.
type Error struct{ Msg string }

func (e *Error) Error() string { return e.Msg }

// Repo führt git in einem Verzeichnis aus.
type Repo struct{ Dir string }

// Try liefert die Ausgabe oder ok=false, wenn git mit Fehler endet oder fehlt.
func (r Repo) Try(args ...string) (string, bool) {
	out, _, err := r.run(args...)
	if err != nil {
		return "", false
	}
	return out, true
}

// Must liefert die Ausgabe oder einen Fehler.
func (r Repo) Must(args ...string) (string, error) {
	out, stderr, err := r.run(args...)
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		return "", err
	}
	if err != nil {
		msg := strings.TrimSpace(stderr)
		if msg == "" {
			msg = "git " + strings.Join(args, " ") + " fehlgeschlagen"
		}
		return "", &Error{msg}
	}
	return out, nil
}

// Argv liefert die Argumente, mit denen git aufgerufen wird.
func Argv(args ...string) []string {
	return append([]string{"--no-optional-locks", "-c", "core.quotePath=false"}, args...)
}

func (r Repo) run(args ...string) (string, string, error) {
	cmd := exec.Command("git", Argv(args...)...)
	cmd.Dir = r.Dir
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	return pytext.UniversalNewlines(out.String()), pytext.UniversalNewlines(errOut.String()), err
}

// Files ruft einen Befehl mit -z auf und liefert die NUL-getrennten Pfade.
func (r Repo) Files(args ...string) (map[string]bool, error) {
	cmd := exec.Command("git", Argv(args...)...)
	cmd.Dir = r.Dir
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			return nil, err
		}
		msg := strings.TrimSpace(errOut.String())
		if msg == "" {
			msg = "git " + strings.Join(args, " ") + " fehlgeschlagen"
		}
		return nil, &Error{msg}
	}
	set := map[string]bool{}
	for _, p := range strings.Split(out.String(), "\x00") {
		if p != "" {
			set[p] = true
		}
	}
	return set, nil
}

// Root liefert die Wurzel des Repos, das dir enthält. Kein Repo: "", nil.
// Fehlt git selbst, kommt ein Fehler (wie OSError in der Python-Prüfung).
func Root(dir string) (string, error) {
	out, _, err := Repo{Dir: dir}.run("rev-parse", "--show-toplevel")
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// Lines teilt eine Ausgabe in nicht leere Zeilen.
func Lines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}
