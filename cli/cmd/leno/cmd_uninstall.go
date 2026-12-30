package main

import (
	"io"

	"github.com/LeonNonnast/leno_plugin/cli/internal/install"
)

func init() {
	register(command{name: "uninstall", order: 61, run: func(dir string, args []string, stdout, stderr io.Writer) int {
		return runInstall(install.Uninstall, dir, args, stdout, stderr)
	}, help: []string{
		"leno uninstall [--from <ordner> | --name <marketplace>] [--client claude|codex] [--yes] [--json]\tPlugins und Marketplace aus den Clients entfernen; ohne --yes nur zeigen",
	}})
}
