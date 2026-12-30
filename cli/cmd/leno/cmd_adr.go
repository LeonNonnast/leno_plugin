package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects/adr"
	"github.com/LeonNonnast/leno_plugin/cli/internal/workflow"
)

// AcceptFormat ist die Kennung der JSON-Ausgabe von `leno adr accept --json`.
const AcceptFormat = "leno.adr-accept/1"

// acceptOut ist die JSON-Ausgabe von `leno adr accept --json`.
type acceptOut struct {
	Format   string            `json:"format"`
	ID       string            `json:"id"`
	Changed  bool              `json:"changed"`
	Path     string            `json:"path"`
	Line     int               `json:"line"`
	From     string            `json:"from"`
	Message  string            `json:"message"`
	Findings []objects.Finding `json:"findings"`
	// Next: nächster Schritt; null, wenn nichts geändert wurde.
	Next *workflow.Step `json:"next"`
}

func writeAccept(w io.Writer, o acceptOut) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(o)
	_, _ = w.Write(b.Bytes())
}

func init() {
	register(command{name: "adr", order: 43, run: runAdr, help: []string{
		"leno adr accept <id> [--json]\tEntscheidung annehmen: nur die Statuszeile auf „angenommen“, prüfen, nächsten Schritt nennen",
	}})
}

func runAdr(dir string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "accept" {
		return usageError(stderr, "adr braucht accept <id>")
	}
	asJSON := false
	var rest []string
	for _, a := range args[1:] {
		if a == "--json" {
			asJSON = true
			continue
		}
		rest = append(rest, a)
	}
	if len(rest) != 1 {
		return usageError(stderr, "adr accept erwartet genau eine Kennung, z. B. ADR-0003")
	}
	root, err := repoRoot(dir)
	if err != nil {
		return abort(stderr, err)
	}
	res, err := adr.Accept(root, rest[0])
	if err != nil {
		if asJSON {
			writeAccept(stdout, acceptOut{Format: AcceptFormat, ID: rest[0], Message: err.Error(), Findings: []objects.Finding{}})
			return 1
		}
		fmt.Fprintf(stderr, "leno adr accept: %s\n", err)
		return 1
	}
	// leno committet nie selbst; es nennt nur den nächsten Schritt (Feature feature-tree, AC-12).
	var next *workflow.Step
	if res.Changed {
		s := workflow.AfterAccept(root, res.ID, res.Path)
		next = &s
	}
	errs := 0
	for _, f := range res.Findings {
		if f.Kind == objects.Error {
			errs++
		}
	}
	code := 0
	if errs > 0 {
		code = 1
	}
	if asJSON {
		o := acceptOut{Format: AcceptFormat, ID: res.ID, Changed: res.Changed, Path: res.Path, Line: res.Line, From: res.From,
			Findings: append([]objects.Finding{}, res.Findings...), Next: next}
		if res.Changed {
			o.Message = fmt.Sprintf("%s angenommen: Statuszeile %s:%d von „%s“ auf „%s“ gesetzt, sonst nichts geändert.", res.ID, res.Path, res.Line, res.From, adr.Accepted)
		} else {
			o.Message = fmt.Sprintf("%s ist schon angenommen; nichts geändert.", res.ID)
		}
		writeAccept(stdout, o)
		return code
	}
	if res.Changed {
		fmt.Fprintf(stdout, "%s angenommen: Statuszeile %s:%d von „%s“ auf „%s“ gesetzt, sonst nichts geändert.\n",
			res.ID, res.Path, res.Line, res.From, adr.Accepted)
	} else {
		fmt.Fprintf(stdout, "%s ist schon angenommen; nichts geändert.\n", res.ID)
	}
	if len(res.Findings) == 0 {
		fmt.Fprintln(stdout, "Prüfung: keine Meldungen.")
	} else {
		fmt.Fprintf(stdout, "Prüfung: %d Meldung(en).\n", len(res.Findings))
		for _, f := range res.Findings {
			fmt.Fprintln(stdout, f.String())
		}
	}
	if next != nil {
		fmt.Fprintf(stdout, "→ Weiter: %s\n", objects.Clean(next.Text))
	}
	return code
}
