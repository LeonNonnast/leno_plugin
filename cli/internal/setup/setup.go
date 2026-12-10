// Package setup richtet die Leno-Prüfung in einem Repo ein: leno.yaml,
// Intent-Ordner und commit-msg-Hook, der `leno check commit-msg` aufruft.
package setup

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"github.com/LeonNonnast/my-plugins/cli/internal/gitx"
	"github.com/LeonNonnast/my-plugins/cli/internal/intent"
	"github.com/LeonNonnast/my-plugins/cli/internal/report"
)

// Marker kennzeichnet den Leno-Aufruf im Hook.
const Marker = "leno check commit-msg"

// HookLines sind die Zeilen im commit-msg-Hook: Fehlt leno, erklärt der Hook,
// was zu tun ist, statt mit „leno: not found“ abzubrechen.
const HookLines = `command -v leno >/dev/null || { echo "LENO: leno nicht im PATH – installieren oder 'git commit --no-verify'; die CI prüft nach." >&2; exit 1; }
leno check commit-msg "$1" || exit 1`

// legacyMarker ist der Aufruf der früheren Python-Prüfung.
const legacyMarker = "leno_check.py commit-msg"

// lookPath ist für Tests austauschbar.
var lookPath = exec.LookPath

// shells sind die Interpreter, in deren Hooks setup die Zeilen einfügen darf.
var shells = map[string]bool{"sh": true, "bash": true, "dash": true, "zsh": true}

// manualError bricht ab und nennt die Zeilen zum manuellen Einbau.
type manualError struct{ reason string }

func (e *manualError) Error() string { return e.reason }

// Run richtet die Prüfung im Repo ein, das dir enthält. Wiederholbar.
func Run(dir string, stdout, stderr io.Writer) int {
	root, err := gitx.Root(dir)
	if err != nil {
		return report.Abort(stderr, err)
	}
	if root == "" {
		fmt.Fprintln(stderr, "Kein Git-Repository.")
		return 1
	}
	done, err := run(root)
	for _, d := range done {
		fmt.Fprintf(stdout, "✓ %s\n", d)
	}
	var manual *manualError
	if errors.As(err, &manual) {
		fmt.Fprintf(stderr, "LENO · Hook nicht geändert: %s\n  → Weiter: diese Zeilen selbst in den Hook einbauen:\n%s\n", manual.reason, HookLines)
		return 1
	}
	if err != nil {
		fmt.Fprintf(stderr, "LENO · Einrichtung abgebrochen: %s\n", err)
		return 1
	}
	if len(done) == 0 {
		fmt.Fprintln(stdout, "✓ Bereits eingerichtet.")
	}
	fmt.Fprint(stdout, "\nIns Repo gehören: leno.yaml und der Intent-Ordner. Der Hook gilt nur lokal und braucht "+
		"leno im PATH; jede Person führt 'leno setup' einmal aus. Die CI prüft zusätzlich jeden PR mit 'leno check range'.\n")
	if _, err := lookPath("leno"); err != nil {
		fmt.Fprintln(stderr, "LENO · Warnung: leno ist nicht im PATH – der Hook lässt so keinen Commit zu.\n  → Weiter: leno installieren und den Ordner in den PATH aufnehmen.")
	}
	return 0
}

func run(root string) ([]string, error) {
	var done []string
	cfgPath := filepath.Join(root, "leno.yaml")
	if _, err := os.Stat(cfgPath); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(cfgPath, []byte(intent.DefaultConfigText), 0o644); err != nil {
			return nil, err
		}
		done = append(done, "leno.yaml angelegt – Pfade prüfen")
	}
	cfg, err := intent.LoadConfig(root)
	if err != nil {
		return done, err
	}
	intents := filepath.Join(root, filepath.FromSlash(cfg.IntentsDir))
	if _, err := os.Stat(intents); errors.Is(err, os.ErrNotExist) {
		if err := os.MkdirAll(intents, 0o755); err != nil {
			return done, err
		}
		if err := os.WriteFile(filepath.Join(intents, ".gitkeep"), nil, 0o644); err != nil {
			return done, err
		}
		done = append(done, cfg.IntentsDir+"/ angelegt")
	}
	hooksOut, err := gitx.Repo{Dir: root}.Must("rev-parse", "--git-path", "hooks")
	if err != nil {
		return done, err
	}
	hooks := strings.TrimSpace(hooksOut)
	if !filepath.IsAbs(hooks) {
		hooks = filepath.Join(root, hooks)
	}
	if err := os.MkdirAll(hooks, 0o755); err != nil {
		return done, err
	}
	hook := filepath.Join(hooks, "commit-msg")
	fi, err := os.Lstat(hook)
	switch {
	case errors.Is(err, os.ErrNotExist):
		if err := os.WriteFile(hook, []byte("#!/bin/sh\n"+HookLines+"\n"), 0o755); err != nil {
			return done, err
		}
		done = append(done, "Hook "+hook+" angelegt")
	case err != nil:
		return done, err
	case fi.Mode()&os.ModeSymlink != 0:
		return done, &manualError{"Der Hook " + hook + " ist ein symbolischer Link; setup folgt ihm nicht."}
	case !fi.Mode().IsRegular():
		return done, &manualError{"Der Hook " + hook + " ist keine normale Datei."}
	default:
		raw, err := os.ReadFile(hook)
		if err != nil {
			return done, err
		}
		text, msg, err := updateHook(string(raw))
		if err != nil {
			return done, &manualError{"Der Hook " + hook + " " + err.Error()}
		}
		if msg != "" {
			if err := os.WriteFile(hook, []byte(text), fi.Mode().Perm()|0o755); err != nil {
				return done, err
			}
			done = append(done, msg+" "+hook)
		}
	}
	return done, os.Chmod(hook, 0o755)
}

// interpreter liefert den Programmnamen aus einer Shebang-Zeile
// („#!/bin/sh“, „#!/usr/bin/env bash“).
func interpreter(shebang string) string {
	fields := strings.Fields(strings.TrimPrefix(shebang, "#!"))
	if len(fields) == 0 {
		return ""
	}
	name := path.Base(fields[0])
	if name == "env" {
		for _, f := range fields[1:] {
			if !strings.HasPrefix(f, "-") && !strings.Contains(f, "=") {
				return path.Base(f)
			}
		}
		return ""
	}
	return name
}

// updateHook fügt den Leno-Aufruf in einen bestehenden Hook ein oder ersetzt
// den Aufruf der Python-Prüfung. Leere Meldung: nichts zu tun. Ein Fehler
// heißt: Hook ist kein Shell-Skript, die Zeilen gehören manuell hinein.
func updateHook(text string) (string, string, error) {
	if strings.Contains(text, Marker) {
		return text, "", nil
	}
	first, rest, hasRest := strings.Cut(text, "\n")
	shebang := strings.HasPrefix(first, "#!")
	if shebang && !shells[interpreter(first)] {
		return "", "", fmt.Errorf("läuft mit „%s“, nicht mit sh, bash, dash oder zsh.", strings.TrimSpace(strings.TrimPrefix(first, "#!")))
	}
	if strings.Contains(text, legacyMarker) {
		lines := strings.Split(text, "\n")
		for i, l := range lines {
			if strings.Contains(l, legacyMarker) {
				lines[i] = HookLines
			}
		}
		return strings.Join(lines, "\n"), "Python-Prüfung durch leno ersetzt in Hook", nil
	}
	if shebang {
		if !hasRest {
			rest = ""
		}
		return first + "\n" + HookLines + "\n" + rest, "Leno-Aufruf eingefügt in bestehenden Hook", nil
	}
	return "#!/bin/sh\n" + HookLines + "\n" + text, "Leno-Aufruf eingefügt in bestehenden Hook", nil
}
