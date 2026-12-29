package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/LeonNonnast/leno_plugin/cli/internal/gitx"
	"github.com/LeonNonnast/leno_plugin/cli/internal/worktrees"
)

func init() {
	register(command{name: "worktrees", order: 45, run: runWorktrees, help: []string{
		"leno worktrees [--json]\tWorktrees mit Abstand zur Basis, offenen Dateien und Zustand",
	}})
}

func runWorktrees(dir string, args []string, stdout, stderr io.Writer) int {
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
	if root == "" {
		return abort(stderr, errors.New("kein Git-Repo; Worktrees gibt es nur in Git-Repos"))
	}
	l, err := worktrees.Read(root, worktrees.Options{})
	if err != nil {
		return abort(stderr, err)
	}
	if asJSON {
		if err := l.JSON(stdout); err != nil {
			return abort(stderr, err)
		}
		return 0
	}
	l.Text(stdout)
	return 0
}
