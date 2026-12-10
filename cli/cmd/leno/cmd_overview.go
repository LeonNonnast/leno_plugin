package main

import (
	"fmt"
	"io"

	"github.com/LeonNonnast/my-plugins/cli/internal/objects"
	"github.com/LeonNonnast/my-plugins/cli/internal/overview"
)

func init() {
	register(command{name: "overview", order: 39, run: runOverview, help: []string{
		"leno overview [--json]\tStartseite: Kennzahlen und Vorhaben in einem Aufruf",
	}})
}

func runOverview(dir string, args []string, stdout, stderr io.Writer) int {
	asJSON := false
	for _, a := range args {
		if a != "--json" {
			return usageError(stderr, fmt.Sprintf("unbekannte Option %q", a))
		}
		asJSON = true
	}
	root, err := repoRoot(dir)
	if err != nil {
		return abort(stderr, err)
	}
	o := overview.Build(objects.Scan(root))
	if asJSON {
		if err := o.JSON(stdout); err != nil {
			return abort(stderr, err)
		}
		return 0
	}
	o.Text(stdout)
	return 0
}
