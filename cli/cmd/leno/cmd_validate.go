package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
)

func init() {
	register(command{name: "validate", order: 41, run: runValidate, help: []string{
		"leno validate [pfad] [--json]\tPrüfmeldungen als Datei:Zeile: Meldung; Exit 1 bei Fehlern",
	}})
}

// ValidateFormat ist die Kennung der JSON-Ausgabe von `leno validate --json`.
const ValidateFormat = "leno.validate/1"

func runValidate(dir string, args []string, stdout, stderr io.Writer) int {
	asJSON, args, ok := jsonFlag(args)
	if !ok || len(args) > 1 {
		return usageError(stderr, "Aufruf: leno validate [pfad] [--json]")
	}
	root, err := repoRoot(dir)
	if err != nil {
		return abort(stderr, err)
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
	found := []objects.Finding{}
	for _, f := range ix.Findings {
		if only != "" && only != "." && f.Path != only && !(len(f.Path) > len(only) && f.Path[:len(only)+1] == only+"/") {
			continue
		}
		found = append(found, f)
		if f.Kind == objects.Error {
			errs++
		}
	}
	if asJSON {
		next := "Nichts zu tun."
		if errs > 0 {
			next = "Die Fehler in den genannten Dateien und Zeilen beheben, danach erneut leno validate."
		}
		if err := writeJSONTo(stdout, map[string]any{"format": ValidateFormat, "ok": errs == 0, "errors": errs, "findings": found, "next": next}); err != nil {
			return abort(stderr, err)
		}
	} else {
		for _, f := range found {
			fmt.Fprintln(stdout, f.String())
		}
	}
	if errs > 0 {
		return 1
	}
	return 0
}
