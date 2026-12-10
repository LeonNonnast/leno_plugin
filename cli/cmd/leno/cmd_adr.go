package main

import (
	"fmt"
	"io"

	"github.com/LeonNonnast/my-plugins/cli/internal/objects"
	"github.com/LeonNonnast/my-plugins/cli/internal/objects/adr"
)

func init() {
	register(command{name: "adr", order: 43, run: runAdr, help: []string{
		"leno adr accept <id>\tEntscheidung annehmen: nur die Statuszeile auf „angenommen“, danach prüfen",
	}})
}

func runAdr(dir string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "accept" {
		return usageError(stderr, "adr braucht accept <id>")
	}
	if len(args) != 2 {
		return usageError(stderr, "adr accept erwartet genau eine Kennung, z. B. ADR-0003")
	}
	root, err := repoRoot(dir)
	if err != nil {
		return abort(stderr, err)
	}
	res, err := adr.Accept(root, args[1])
	if err != nil {
		fmt.Fprintf(stderr, "leno adr accept: %s\n", err)
		return 1
	}
	if res.Changed {
		fmt.Fprintf(stdout, "%s angenommen: Statuszeile %s:%d von „%s“ auf „%s“ gesetzt, sonst nichts geändert.\n",
			res.ID, res.Path, res.Line, res.From, adr.Accepted)
	} else {
		fmt.Fprintf(stdout, "%s ist schon angenommen; nichts geändert.\n", res.ID)
	}
	errs := 0
	for _, f := range res.Findings {
		if f.Kind == objects.Error {
			errs++
		}
	}
	if len(res.Findings) == 0 {
		fmt.Fprintln(stdout, "Prüfung: keine Meldungen.")
		return 0
	}
	fmt.Fprintf(stdout, "Prüfung: %d Meldung(en).\n", len(res.Findings))
	for _, f := range res.Findings {
		fmt.Fprintln(stdout, f.String())
	}
	if errs > 0 {
		return 1
	}
	return 0
}
