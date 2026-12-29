package main

import (
	"fmt"
	"io"

	"github.com/LeonNonnast/leno_plugin/cli/internal/changelog"
	"github.com/LeonNonnast/leno_plugin/cli/internal/gitx"
)

func init() {
	register(command{name: "changelog", order: 45, run: runChangelog, help: []string{
		"leno changelog [--json]\tChangelog-Einträge und was noch nicht im Changelog steht, je Intent",
	}})
}

func runChangelog(dir string, args []string, stdout, stderr io.Writer) int {
	asJSON := false
	for _, a := range args {
		if a != "--json" {
			return usageError(stderr, fmt.Sprintf("unbekannte Option %q", a))
		}
		asJSON = true
	}
	root, err := gitx.Root(dir)
	if err != nil {
		return abort(stderr, err)
	}
	isRepo := root != ""
	if !isRepo {
		if root, err = repoRoot(dir); err != nil {
			return abort(stderr, err)
		}
	}
	out, err := changelog.Read(root, isRepo)
	if err != nil {
		return abort(stderr, err)
	}
	if asJSON {
		if err := out.JSON(stdout); err != nil {
			return abort(stderr, err)
		}
		return 0
	}
	out.Text(stdout)
	return 0
}
