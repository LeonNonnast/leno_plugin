package main

import (
	"fmt"
	"io"

	"github.com/LeonNonnast/my-plugins/cli/internal/intent"
)

func init() {
	register(command{name: "intent", order: 30, run: runIntent, help: []string{
		"leno intent status [--json]\tÜbersicht der Intents",
		"leno intent next-id\tnächste freie Intent-ID über alle Branches",
	}})
}

func runIntent(dir string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return usageError(stderr, "intent braucht status oder next-id")
	}
	switch args[0] {
	case "status":
		asJSON := false
		for _, a := range args[1:] {
			if a != "--json" {
				return usageError(stderr, fmt.Sprintf("unbekannte Option %q", a))
			}
			asJSON = true
		}
		return intent.Status(dir, asJSON, stdout, stderr)
	case "next-id":
		if len(args) != 1 {
			return usageError(stderr, "next-id erwartet keine Argumente")
		}
		return intent.NextID(dir, stdout, stderr)
	default:
		return usageError(stderr, fmt.Sprintf("unbekannter Intent-Befehl %q", args[0]))
	}
}
