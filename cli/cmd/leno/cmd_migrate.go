package main

import (
	"fmt"
	"io"

	"github.com/LeonNonnast/leno_plugin/cli/internal/migrate"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
)

func init() {
	register(command{name: "migrate", order: 44, run: runMigrate, help: []string{
		"leno migrate feature-ids [--yes]\tFeatures auf Kennungen F-0001 … umstellen; ohne --yes nur zeigen, was sich ändert",
	}})
}

func runMigrate(dir string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "feature-ids" {
		return usageError(stderr, "migrate braucht, was umgestellt wird: feature-ids")
	}
	yes := false
	for _, a := range args[1:] {
		switch a {
		case "--yes", "-y":
			yes = true
		default:
			return usageError(stderr, fmt.Sprintf("unbekannte Option %q", a))
		}
	}
	root, err := repoRoot(dir)
	if err != nil {
		return abort(stderr, err)
	}
	plan, err := migrate.FeatureIDs(root)
	if err != nil {
		fmt.Fprintf(stderr, "leno migrate feature-ids: %s\n", err)
		return 1
	}
	if !yes || plan.Empty() {
		fmt.Fprint(stdout, plan.Text(false))
		return 0
	}
	if err := plan.Apply(root); err != nil {
		fmt.Fprintf(stderr, "leno migrate feature-ids: %s\n", err)
		return 1
	}
	fmt.Fprint(stdout, plan.Text(true))
	errs := 0
	for _, f := range objects.Scan(root).Findings {
		if f.Kind == objects.Error {
			errs++
		}
	}
	if errs > 0 {
		fmt.Fprintf(stdout, "Prüfung: %d Fehler; Liste: leno validate.\n", errs)
		return 1
	}
	fmt.Fprintln(stdout, "Prüfung: keine Fehler.")
	return 0
}
