package main

import (
	"path/filepath"

	"github.com/LeonNonnast/leno_plugin/cli/internal/gitx"
	_ "github.com/LeonNonnast/leno_plugin/cli/internal/objects/all" // alle Objekttypen
)

// repoRoot liefert die Wurzel des Git-Repos; ohne Git den Ordner selbst.
func repoRoot(dir string) (string, error) {
	root, err := gitx.Root(dir)
	if err == nil && root != "" {
		return root, nil
	}
	return filepath.Abs(dir)
}
