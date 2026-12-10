package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/LeonNonnast/my-plugins/cli/internal/objects"
	"github.com/LeonNonnast/my-plugins/cli/internal/report"
)

func init() {
	register(command{name: "validate", order: 41, run: runValidate, help: []string{
		"leno validate [pfad]\tPrüfmeldungen als Datei:Zeile: Meldung; Exit 1 bei Fehlern",
	}})
}

func runValidate(dir string, args []string, stdout, stderr io.Writer) int {
	if len(args) > 1 {
		return usageError(stderr, "validate erwartet höchstens einen Pfad")
	}
	root, err := repoRoot(dir)
	if err != nil {
		return report.Abort(stderr, err)
	}
	only := ""
	if len(args) == 1 {
		p := args[0]
		if !filepath.IsAbs(p) {
			p = filepath.Join(dir, p)
		}
		abs, _ := filepath.Abs(p)
		rel, err := filepath.Rel(root, abs)
		if err != nil || rel == ".." || filepath.IsAbs(rel) || len(rel) > 2 && rel[:3] == ".."+string(filepath.Separator) {
			fmt.Fprintf(stderr, "leno: %s liegt nicht im Repo.\n", args[0])
			return 2
		}
		if _, err := os.Stat(abs); err != nil {
			fmt.Fprintf(stderr, "leno: %s gibt es nicht.\n", args[0])
			return 2
		}
		only = filepath.ToSlash(rel)
	}
	ix := objects.Scan(root)
	errs := 0
	for _, f := range ix.Findings {
		if only != "" && only != "." && f.Path != only && !(len(f.Path) > len(only) && f.Path[:len(only)+1] == only+"/") {
			continue
		}
		fmt.Fprintln(stdout, f.String())
		if f.Kind == objects.Error {
			errs++
		}
	}
	if errs > 0 {
		return 1
	}
	return 0
}
