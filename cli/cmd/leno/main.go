// Command leno ist die CLI des Marketplace (ADR-0001).
//
// Jeder Befehl steht in einer eigenen Datei cmd_<name>.go und trägt sich mit
// register ein; Hilfe und Verteilung ergeben sich daraus. Die Prüfung der
// Arbeitsweise Intent → Task → Commit liegt hier (ADR-0004), das Erzeugen
// aus Vorlagen ebenso (ADR-0005).
package main

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"unicode/utf8"
)

// version wird beim Release per -ldflags "-X main.version=…" gesetzt.
var version = "dev"

// command ist ein Befehl der CLI.
type command struct {
	name  string
	order int      // Reihenfolge in der Hilfe
	help  []string // Zeilen der Hilfe: "aufruf\tbeschreibung"
	run   func(dir string, args []string, stdout, stderr io.Writer) int
}

var commands = map[string]command{}

// register trägt einen Befehl ein (aus init() der Befehlsdatei).
func register(c command) {
	if _, dup := commands[c.name]; dup {
		panic("leno: Befehl doppelt: " + c.name)
	}
	commands[c.name] = c
}

func init() {
	register(command{name: "help", order: 0, help: []string{"leno help\tdiese Hilfe"},
		run: func(_ string, _ []string, stdout, _ io.Writer) int { fmt.Fprint(stdout, usage()); return 0 }})
	register(command{name: "version", order: 1, help: []string{"leno version\tVersion ausgeben"},
		run: func(_ string, _ []string, stdout, _ io.Writer) int {
			fmt.Fprintf(stdout, "leno %s\n", version)
			return 0
		}})
}

// usage baut die Hilfe aus den eingetragenen Befehlen.
func usage() string {
	list := make([]command, 0, len(commands))
	for _, c := range commands {
		list = append(list, c)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].order != list[j].order {
			return list[i].order < list[j].order
		}
		return list[i].name < list[j].name
	})
	var b strings.Builder
	b.WriteString("leno – CLI des Marketplace\n\nAufruf:\n  leno [--root <ordner>] <befehl>\n\n")
	// Die Befehlsspalte ist so breit wie der längste Befehl, damit jede
	// Beschreibung mit Abstand beginnt.
	width := 0
	for _, c := range list {
		for _, h := range c.help {
			if call, desc, _ := strings.Cut(h, "\t"); desc != "" && utf8.RuneCountInString(call) > width {
				width = utf8.RuneCountInString(call)
			}
		}
	}
	for _, c := range list {
		for _, h := range c.help {
			call, desc, _ := strings.Cut(h, "\t")
			if desc == "" {
				fmt.Fprintf(&b, "        %s\n", call)
				continue
			}
			fmt.Fprintf(&b, "  %-*s  %s\n", width, call, desc)
		}
	}
	b.WriteString("\n--root wählt das Repo (Standard: aktueller Ordner).\n")
	return b.String()
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func usageError(stderr io.Writer, msg string) int {
	fmt.Fprintf(stderr, "leno: %s\n\n%s", msg, usage())
	return 2
}

// run verteilt auf die Befehle und liefert den Exit-Code.
func run(args []string, stdout, stderr io.Writer) int {
	dir := "."
	for len(args) > 0 {
		if args[0] == "--root" {
			if len(args) < 2 {
				return usageError(stderr, "--root braucht einen Ordner")
			}
			dir, args = args[1], args[2:]
		} else if strings.HasPrefix(args[0], "--root=") {
			dir, args = args[0][7:], args[1:]
		} else {
			break
		}
	}
	if len(args) == 0 {
		fmt.Fprint(stdout, usage())
		return 0
	}
	name := args[0]
	switch name {
	case "-h", "--help":
		name = "help"
	case "--version":
		name = "version"
	}
	c, ok := commands[name]
	if !ok {
		return usageError(stderr, fmt.Sprintf("unbekannter Befehl %q", args[0]))
	}
	return c.run(dir, args[1:], stdout, stderr)
}
