package main

import (
	"io"

	"github.com/LeonNonnast/leno_plugin/cli/internal/setup"
)

func init() {
	register(command{name: "setup", order: 10,
		help: []string{"leno setup\tleno.yaml, Intent-Ordner und commit-msg-Hook einrichten"},
		run: func(dir string, args []string, stdout, stderr io.Writer) int {
			if len(args) != 0 {
				return usageError(stderr, "setup erwartet keine Argumente")
			}
			return setup.Run(dir, stdout, stderr)
		}})
}
