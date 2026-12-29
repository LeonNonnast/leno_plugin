package main

import (
	"fmt"
	"io"

	"github.com/LeonNonnast/leno_plugin/cli/internal/show"
)

func init() {
	register(command{name: "show", order: 42, run: runShow, help: []string{
		"leno show <kennung> [--json]\tDetails einer Entscheidung, eines Intents oder eines Features",
	}})
}

// runShow liefert die Details (Feature feature-tree, AC-11). Exit 1, wenn es
// die Kennung nicht gibt; die Ausgabe sagt dann warum.
func runShow(dir string, args []string, stdout, stderr io.Writer) int {
	asJSON, id := false, ""
	for _, a := range args {
		switch {
		case a == "--json":
			asJSON = true
		case len(a) > 1 && a[0] == '-':
			return usageError(stderr, fmt.Sprintf("unbekannte Option %q", a))
		case id != "":
			return usageError(stderr, "show erwartet genau eine Kennung, z. B. ADR-0003, I-0001 oder F-0001")
		default:
			id = a
		}
	}
	if id == "" {
		return usageError(stderr, "show braucht eine Kennung, z. B. ADR-0003, I-0001 oder F-0001")
	}
	root, err := repoRoot(dir)
	if err != nil {
		return abort(stderr, err)
	}
	d := show.Read(root, id)
	if asJSON {
		if err := d.JSON(stdout); err != nil {
			return abort(stderr, err)
		}
	} else {
		d.Text(stdout)
	}
	if !d.Found {
		return 1
	}
	return 0
}
