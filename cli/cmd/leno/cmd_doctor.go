package main

import (
	"io"

	"github.com/LeonNonnast/leno_plugin/cli/internal/install"
)

func init() {
	register(command{name: "doctor", order: 62, run: func(dir string, args []string, stdout, stderr io.Writer) int {
		return runInstall(install.Doctor, dir, args, stdout, stderr)
	}, help: []string{
		"leno doctor [--from <ordner>] [--client claude|codex] [--json]\tje Client: Marketplace und Plugins mit installierter und verfügbarer Version",
	}})
}
