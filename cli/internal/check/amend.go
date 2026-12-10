package check

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Amend sagt, ob der entstehende Commit mit `git commit --amend` entsteht.
// Git teilt das dem commit-msg-Hook nicht mit; leno sucht deshalb den Aufruf
// von git unter seinen Vorfahren im Prozessbaum (Linux: /proc). known ist
// false, wenn sich das nicht feststellen lässt (anderes System, kein /proc,
// kein git-Aufruf gefunden); dann gilt kein Amend (Feature intent-workflow,
// AC-14). Für Tests austauschbar.
var Amend = amendFromProc

// amendFromProc geht von leno aus bis zu sechs Vorfahren hinauf (Hook-Shell,
// git, …) und prüft den ersten Aufruf `git … commit …`.
func amendFromProc() (amend, known bool) {
	pid := os.Getppid()
	for i := 0; i < 6 && pid > 1; i++ {
		raw, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "cmdline"))
		if err != nil {
			return false, false
		}
		args := strings.Split(strings.TrimRight(string(raw), "\x00"), "\x00")
		if isGit(args) {
			if a, ok := commitAmends(args[1:]); ok {
				return a, true
			}
		}
		if pid = parentOf(pid); pid <= 0 {
			return false, false
		}
	}
	return false, false
}

func isGit(args []string) bool {
	if len(args) == 0 {
		return false
	}
	b := filepath.Base(args[0])
	return b == "git" || b == "git.exe"
}

// valued sind Optionen von git und git commit, deren Wert im nächsten
// Argument steht; der Wert ist kein Optionsname (z. B. -m --amend).
var valued = map[string]bool{
	"-c": true, "-C": true, "--config-env": true, "--git-dir": true, "--work-tree": true, "--namespace": true, "--exec-path": true,
	"-m": true, "-F": true, "-t": true, "--author": true, "--date": true, "--cleanup": true, "--fixup": true, "--squash": true,
	"--reuse-message": true, "--reedit-message": true, "--file": true, "--message": true, "--template": true, "--trailer": true,
	"--pathspec-from-file": true,
}

// commitAmends liest die Argumente nach „git“: ok, wenn es „commit“ ist;
// amend, wenn vor „--“ --amend (auch abgekürzt, ab --am) steht und kein
// späteres --no-amend es aufhebt; wie bei git gilt die letzte Angabe.
func commitAmends(args []string) (amend, ok bool) {
	i := 0
	for i < len(args) && strings.HasPrefix(args[i], "-") { // Optionen von git selbst
		if valued[args[i]] {
			i++
		}
		i++
	}
	if i >= len(args) || args[i] != "commit" {
		return false, false
	}
	for j := i + 1; j < len(args); j++ {
		a := args[j]
		switch {
		case a == "--":
			return amend, true
		case valued[a]:
			j++
		case len(a) >= 4 && strings.HasPrefix("--amend", a):
			amend = true
		case len(a) >= 7 && strings.HasPrefix("--no-amend", a):
			amend = false
		}
	}
	return amend, true
}

// parentOf liest die Elternprozess-ID aus /proc/<pid>/stat (4. Feld nach
// dem Namen in Klammern); 0, wenn das nicht geht.
func parentOf(pid int) int {
	raw, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "stat"))
	if err != nil {
		return 0
	}
	s := string(raw)
	if i := strings.LastIndex(s, ")"); i >= 0 {
		f := strings.Fields(s[i+1:])
		if len(f) >= 2 {
			if p, err := strconv.Atoi(f[1]); err == nil {
				return p
			}
		}
	}
	return 0
}
