package main

import (
	"fmt"
	"io"

	"github.com/LeonNonnast/leno_plugin/cli/internal/phase"
)

func init() {
	register(command{name: "phase", order: 42, run: runPhase, help: []string{
		"leno phase [kennung] [--json]\tPhase eines Vorhabens (F-…, D-…, I-…, ADR-…) mit Grund; ohne Kennung alle offenen",
	}})
}

// runPhase leitet die Phase ab (Feature design-phases, AC-07; Regeln in
// ADR-0008). Exit 1, wenn es die Kennung nicht gibt; die Ausgabe sagt warum.
func runPhase(dir string, args []string, stdout, stderr io.Writer) int {
	asJSON, id := false, ""
	for _, a := range args {
		switch {
		case a == "--json":
			asJSON = true
		case len(a) > 1 && a[0] == '-':
			return usageError(stderr, fmt.Sprintf("unbekannte Option %q", a))
		case id != "":
			return usageError(stderr, "phase erwartet höchstens eine Kennung, z. B. F-0001, D-0001, I-0001 oder ADR-0001")
		default:
			id = a
		}
	}
	root, err := repoRoot(dir)
	if err != nil {
		return abort(stderr, err)
	}
	r := phase.Read(root, id)
	if asJSON {
		if err := r.JSON(stdout); err != nil {
			return abort(stderr, err)
		}
	} else {
		r.Text(stdout)
	}
	if !r.Found {
		return 1
	}
	return 0
}
