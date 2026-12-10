package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/LeonNonnast/my-plugins/cli/internal/intent"
	"github.com/LeonNonnast/my-plugins/cli/internal/workflow"
)

// stdin ist für Tests austauschbar (Eingabe der Agenten-Hooks).
var stdin io.Reader = os.Stdin

func init() {
	register(command{name: "intent", order: 30, run: runIntent, help: []string{
		"leno intent new \"Titel\" [--json]\tIntent mit nächster ID, Branch und Datei anlegen",
		"(--type <art>, --feature <name>, --slug <name>; --no-branch: nur die Datei, Branch als Vorschlag)",
		"leno intent current [--json]\tStand des Branches: aktiver Intent, offene Tasks, Ausnahmen",
		"leno intent guard <pfad> [--json]\tDarf die Datei jetzt geändert werden? Exit 1: gesperrt",
		"leno intent hook session-start|pre-write\tfür Agenten-Hooks: liest Hook-JSON von stdin",
		"leno intent status [--json]\tÜbersicht der Intents",
		"leno intent next-id\tnächste freie Intent-ID über alle Branches",
	}})
}

func runIntent(dir string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return usageError(stderr, "intent braucht new, current, guard, hook, status oder next-id")
	}
	switch args[0] {
	case "new":
		return runIntentNew(dir, args[1:], stdout, stderr)
	case "current":
		asJSON, rest, ok := jsonFlag(args[1:])
		if !ok || len(rest) > 0 {
			return usageError(stderr, "Aufruf: leno intent current [--json]")
		}
		st, err := workflow.Current(dir)
		if errors.Is(err, workflow.ErrNoRepo) {
			fmt.Fprintf(stderr, "LENO · %s\n  → Weiter: leno im Ordner eines Git-Repos aufrufen oder --root <ordner> angeben.\n", err)
			return 1
		}
		if err != nil {
			return abort(stderr, err)
		}
		if asJSON {
			if err := st.JSON(stdout); err != nil {
				return abort(stderr, err)
			}
			return 0
		}
		st.Text(stdout)
		return 0
	case "guard":
		asJSON, rest, ok := jsonFlag(args[1:])
		if !ok || len(rest) != 1 {
			return usageError(stderr, "Aufruf: leno intent guard <pfad> [--json]")
		}
		d, err := workflow.Guard(dir, rest[0])
		if err != nil {
			return abort(stderr, err)
		}
		switch {
		case asJSON:
			if err := writeJSONTo(stdout, d); err != nil {
				return abort(stderr, err)
			}
		case d.Allowed && d.Warn:
			fmt.Fprintf(stdout, "frei (nur Warnung): %s\n  → Weiter: %s\n", d.Reason, d.Next)
		case d.Allowed:
			fmt.Fprintf(stdout, "frei: %s\n", d.Reason)
		default:
			fmt.Fprintf(stdout, "gesperrt: %s\n  → Weiter: %s\n", d.Reason, d.Next)
		}
		if !d.Allowed {
			return 1
		}
		return 0
	case "hook":
		if len(args) != 2 {
			return usageError(stderr, "Aufruf: leno intent hook session-start|pre-write")
		}
		var err error
		switch args[1] {
		case "session-start":
			err = workflow.SessionStart(dir, stdin, stdout)
		case "pre-write":
			err = workflow.PreWrite(dir, stdin, stdout)
		default:
			return usageError(stderr, fmt.Sprintf("unbekannter Hook %q", args[1]))
		}
		if err != nil {
			// Exit 1: Claude Code zeigt die Meldung und lässt die Änderung durch.
			fmt.Fprintf(stderr, "LENO · Hook abgebrochen, die Änderung geht ohne Prüfung durch: %s\n  → Weiter: leno intent current von Hand aufrufen; Commit- und CI-Prüfung greifen weiter.\n", err)
			return 1
		}
		return 0
	case "status":
		asJSON, rest, ok := jsonFlag(args[1:])
		if !ok || len(rest) > 0 {
			return usageError(stderr, fmt.Sprintf("unbekannte Option %q", strings.Join(args[1:], " ")))
		}
		return intent.Status(dir, asJSON, stdout, stderr)
	case "next-id":
		if len(args) != 1 {
			return usageError(stderr, "next-id erwartet keine Argumente")
		}
		return intent.NextID(dir, stdout, stderr)
	default:
		return usageError(stderr, fmt.Sprintf("unbekannter Intent-Befehl %q", args[0]))
	}
}

// jsonFlag trennt --json von den übrigen Argumenten; andere Optionen sind falsch.
func jsonFlag(args []string) (asJSON bool, rest []string, ok bool) {
	for _, a := range args {
		switch {
		case a == "--json":
			asJSON = true
		case strings.HasPrefix(a, "-"):
			return false, nil, false
		default:
			rest = append(rest, a)
		}
	}
	return asJSON, rest, true
}

func writeJSONTo(w io.Writer, v any) error {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	_, err := w.Write(b.Bytes())
	return err
}

func runIntentNew(dir string, args []string, stdout, stderr io.Writer) int {
	var o workflow.NewOptions
	asJSON := false
	var titles []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, val, hasVal := strings.Cut(a, "=")
		switch name {
		case "--json":
			asJSON = true
			continue
		case "--no-branch":
			o.NoBranch = true
			continue
		case "--type", "--feature", "--slug", "--title":
			if !hasVal {
				if i+1 >= len(args) {
					return usageError(stderr, fmt.Sprintf("%s braucht einen Wert", name))
				}
				val = args[i+1]
				i++
			}
			switch name {
			case "--type":
				o.Type = val
			case "--feature":
				o.Feature = val
			case "--slug":
				o.Slug = val
			case "--title":
				titles = append(titles, val)
			}
			continue
		}
		if strings.HasPrefix(a, "-") {
			return usageError(stderr, fmt.Sprintf("unbekannte Option %q", a))
		}
		titles = append(titles, a)
	}
	if len(titles) != 1 {
		return usageError(stderr, `Aufruf: leno intent new "Titel" [--type <art>] [--feature <name>] [--slug <name>] [--no-branch] [--json]`)
	}
	o.Title = titles[0]
	c, err := workflow.NewIntent(dir, o)
	var p *workflow.Problem
	if errors.As(err, &p) {
		if asJSON {
			writeJSONTo(stdout, map[string]any{"format": workflow.NewFormat, "ok": false, "message": p.Text, "next": p.Next})
		}
		fmt.Fprintf(stderr, "LENO · %s\n  → Weiter: %s\n", p.Text, p.Next)
		return 1
	}
	if err != nil {
		return abort(stderr, err)
	}
	if asJSON {
		if err := writeJSONTo(stdout, c); err != nil {
			return abort(stderr, err)
		}
		return 0
	}
	fmt.Fprintf(stdout, "%s\n→ Weiter: %s\n", c.Message, c.Next)
	return 0
}
