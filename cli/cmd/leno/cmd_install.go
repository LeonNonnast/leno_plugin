package main

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/install"
	"github.com/LeonNonnast/leno_plugin/cli/internal/textsafe"
)

// installEnv ist austauschbar, damit Tests nie echte Clients aufrufen.
var installEnv = install.DefaultEnv

func init() {
	register(command{name: "install", order: 60, run: func(dir string, args []string, stdout, stderr io.Writer) int {
		return runInstall(install.Install, dir, args, stdout, stderr)
	}, help: []string{
		"leno install [--from <ordner>] [--client claude|codex] [--yes] [--json]\tMarketplace und Plugins in Claude Code und Codex einrichten; ohne --yes nur zeigen",
	}})
}

// runInstall ist der gemeinsame Ablauf von install, uninstall und doctor.
func runInstall(cmd, dir string, args []string, stdout, stderr io.Writer) int {
	o := install.Options{Command: cmd}
	asJSON := false
	for i := 0; i < len(args); i++ {
		name, val, hasVal := strings.Cut(args[i], "=")
		switch name {
		case "--json":
			asJSON = true
			continue
		case "--yes", "-y":
			if cmd == install.Doctor {
				return usageError(stderr, "doctor ändert nichts und kennt kein --yes")
			}
			o.Apply = true
			continue
		case "--from", "--client", "--name":
			if !hasVal {
				if i+1 >= len(args) {
					return usageError(stderr, fmt.Sprintf("%s braucht einen Wert", name))
				}
				val = args[i+1]
				i++
			}
			switch name {
			case "--from":
				o.From = val
				continue
			case "--name":
				if cmd != install.Uninstall {
					return usageError(stderr, "--name gibt es nur bei uninstall")
				}
				o.Name = val
				continue
			}
			for _, c := range strings.Split(val, ",") {
				c = strings.TrimSpace(c)
				if !install.KnownClient(c) {
					return usageError(stderr, fmt.Sprintf("unbekannter Client %q (claude oder codex)", c))
				}
				o.Clients = append(o.Clients, c)
			}
			continue
		}
		return usageError(stderr, fmt.Sprintf("unbekannte Option %q", args[i]))
	}
	if o.From != "" && o.Name != "" {
		return usageError(stderr, "--from und --name schließen sich aus")
	}
	root, err := repoRoot(dir)
	if err != nil {
		return abort(stderr, err)
	}
	o.Root = root
	r, err := install.Run(o, installEnv())
	var p *install.Problem
	if errors.As(err, &p) {
		if asJSON {
			writeJSONTo(stdout, map[string]any{"format": install.Format, "command": cmd, "ok": false, "message": p.Text, "next": p.Next})
		}
		fmt.Fprintf(stderr, "LENO · %s\n  → Weiter: %s\n", textsafe.Clean(p.Text), textsafe.Clean(p.Next))
		return 1
	}
	if err != nil {
		return abort(stderr, err)
	}
	if asJSON {
		writeJSONTo(stdout, r)
	} else {
		fmt.Fprint(stdout, textsafe.CleanLines(r.Text()))
	}
	if !r.OK {
		return 1
	}
	return 0
}
