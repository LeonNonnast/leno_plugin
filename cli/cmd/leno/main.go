// Command leno ist die CLI des Marketplace (ADR-0001).
//
// Die Prüfung der Arbeitsweise Intent → Task → Commit liegt hier (ADR-0004);
// Regeln und Meldungen entsprechen der bisherigen Python-Prüfung.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/LeonNonnast/my-plugins/cli/internal/check"
	"github.com/LeonNonnast/my-plugins/cli/internal/intent"
	"github.com/LeonNonnast/my-plugins/cli/internal/setup"
)

// version wird beim Release per -ldflags "-X main.version=…" gesetzt.
var version = "dev"

const usage = `leno – CLI des Marketplace

Aufruf:
  leno [--root <ordner>] <befehl>

  leno help                          diese Hilfe
  leno version                       Version ausgeben
  leno setup                         leno.yaml, Intent-Ordner und commit-msg-Hook einrichten
  leno check commit-msg <datei>      Git-Hook: prüft den entstehenden Commit
  leno check range <basis>..<kopf>   CI: prüft alle Commits eines PRs
        (auch: <basis> [<kopf>]; --branch <name>, sonst aus der CI-Umgebung)
  leno intent status [--json]        Übersicht der Intents
  leno intent next-id                nächste freie Intent-ID über alle Branches

--root wählt das Repo (Standard: aktueller Ordner).
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func usageError(stderr io.Writer, msg string) int {
	fmt.Fprintf(stderr, "leno: %s\n\n%s", msg, usage)
	return 2
}

// run verteilt auf die Unterbefehle und liefert den Exit-Code.
func run(args []string, stdout, stderr io.Writer) int {
	dir := "."
	for len(args) > 0 {
		if args[0] == "--root" {
			if len(args) < 2 {
				return usageError(stderr, "--root braucht einen Ordner")
			}
			dir, args = args[1], args[2:]
		} else if len(args[0]) > 7 && args[0][:7] == "--root=" {
			dir, args = args[0][7:], args[1:]
		} else {
			break
		}
	}
	if len(args) == 0 {
		fmt.Fprint(stdout, usage)
		return 0
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	case "version", "--version":
		fmt.Fprintf(stdout, "leno %s\n", version)
		return 0
	case "setup":
		if len(args) != 1 {
			return usageError(stderr, "setup erwartet keine Argumente")
		}
		return setup.Run(dir, stdout, stderr)
	case "check":
		return runCheck(dir, args[1:], stderr)
	case "intent":
		return runIntent(dir, args[1:], stdout, stderr)
	default:
		return usageError(stderr, fmt.Sprintf("unbekannter Befehl %q", args[0]))
	}
}

func runCheck(dir string, args []string, stderr io.Writer) int {
	if len(args) == 0 {
		return usageError(stderr, "check braucht commit-msg oder range")
	}
	switch args[0] {
	case "commit-msg":
		if len(args) != 2 {
			return usageError(stderr, "Aufruf: leno check commit-msg <datei>")
		}
		return check.CommitMsg(dir, args[1], stderr)
	case "range":
		base, head, branch, err := check.ParseRange(args[1:])
		if err != nil {
			return usageError(stderr, err.Error())
		}
		return check.Range(dir, base, head, branch, os.Getenv, stderr)
	default:
		return usageError(stderr, fmt.Sprintf("unbekannte Prüfung %q", args[0]))
	}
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
