// Command leno ist die CLI des Marketplace (ADR-0001).
//
// Umgesetzt sind "help" und "version"; weitere Befehle folgen mit den
// Features unter cli/docs/features/.
package main

import (
	"fmt"
	"io"
	"os"
)

// version wird beim Release per -ldflags "-X main.version=…" gesetzt.
var version = "dev"

const usage = `leno – CLI des Marketplace

Aufruf:
  leno help       diese Hilfe
  leno version    Version ausgeben
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run verteilt auf die Unterbefehle und liefert den Exit-Code.
func run(args []string, stdout, stderr io.Writer) int {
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
	default:
		fmt.Fprintf(stderr, "leno: unbekannter Befehl %q\n\n%s", args[0], usage)
		return 2
	}
}
