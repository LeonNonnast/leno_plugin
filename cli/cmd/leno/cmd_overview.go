package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/LeonNonnast/leno_plugin/cli/internal/gitx"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	"github.com/LeonNonnast/leno_plugin/cli/internal/overview"
	"github.com/LeonNonnast/leno_plugin/cli/internal/workspace"
)

func init() {
	register(command{name: "overview", order: 39, run: runOverview, help: []string{
		"leno overview [--json]\tStartseite: Kennzahlen und Vorhaben in einem Aufruf",
		"leno overview --workspace [--json]\tje Repo eines Arbeitsordners und als Summe",
	}})
}

func runOverview(dir string, args []string, stdout, stderr io.Writer) int {
	asJSON, isWorkspace := false, false
	for _, a := range args {
		switch a {
		case "--json":
			asJSON = true
		case "--workspace":
			isWorkspace = true
		default:
			return usageError(stderr, fmt.Sprintf("unbekannte Option %q", a))
		}
	}
	if isWorkspace {
		return runWorkspace(dir, asJSON, stdout, stderr)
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

// runWorkspace liefert die Übersicht je Repo und als Summe (Feature
// multi-repo). Ist der Ordner selbst ein Repo, gibt es genau dieses (AC-04).
// Fehlt git oder startet es nicht, entscheidet `.git` im Ordner selbst; die
// Suche nach Repos braucht git nicht.
func runWorkspace(dir string, asJSON bool, stdout, stderr io.Writer) int {
	root, err := gitx.Root(dir)
	if err != nil {
		root = ""
		if _, statErr := os.Lstat(filepath.Join(dir, ".git")); statErr == nil {
			root, _ = filepath.Abs(dir)
		}
	}
	var w *workspace.Workspace
	if root != "" {
		w, err = workspace.Single(root)
	} else {
		w, err = workspace.Read(dir)
	}
	if err != nil {
		return abort(stderr, err)
	}
	w.Details(stderr)
	if asJSON {
		if err := w.JSON(stdout); err != nil {
			return abort(stderr, err)
		}
		return 0
	}
	w.Text(stdout)
	return 0
}
