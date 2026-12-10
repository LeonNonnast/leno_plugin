package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/LeonNonnast/my-plugins/cli/internal/objects/note"
)

func init() {
	register(command{name: "note", order: 44, run: runNote, help: []string{
		"leno note add --kind idee|feedback|fehler --about <ziel> [--from agent] \"Text\"\tIdee oder Feedback im Eingang festhalten, Pfad ausgeben",
	}})
}

const noteUsage = `note add --kind idee|feedback|fehler --about <ziel> [--from agent] "Text"`

func runNote(dir string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "add" {
		return usageError(stderr, noteUsage)
	}
	var o note.AddOptions
	var texts []string
	// Als Option gilt nur --kind, --about oder --from (mit Wert dahinter oder
	// nach =); alles andere ist Text, auch „--json fehlt …“ oder „---“.
	opts := map[string]*string{"--kind": &o.Kind, "--about": &o.About, "--from": &o.From}
	for i := 1; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			texts = append(texts, args[i+1:]...)
			break
		}
		name, val, hasVal := strings.Cut(a, "=")
		dst, ok := opts[name]
		if !ok {
			texts = append(texts, a)
			continue
		}
		if !hasVal {
			if i+1 >= len(args) {
				return usageError(stderr, fmt.Sprintf("%s braucht einen Wert", name))
			}
			val = args[i+1]
			i++
		}
		*dst = val
	}
	if len(texts) != 1 {
		msg := "note add erwartet den Text als ein Argument in Anführungszeichen: " + noteUsage
		for _, t := range texts {
			if strings.HasPrefix(t, "-") {
				msg += fmt.Sprintf("; „%s“ ist keine Option (bekannt: --kind, --about, --from)", firstLine(t))
				break
			}
		}
		return usageError(stderr, msg)
	}
	o.Text = texts[0]
	root, err := repoRoot(dir)
	if err != nil {
		return abort(stderr, err)
	}
	added, err := note.Add(root, o)
	if err != nil {
		fmt.Fprintf(stderr, "leno note add: %s\n", err)
		return 1
	}
	fmt.Fprintln(stdout, added.Path)
	switch added.Where {
	case note.InMarketplace:
		fmt.Fprintf(stdout, "Feedback zum Plugin: im Eingang des Marketplace-Repos abgelegt (%s), nur als Datei, nicht committet; committet wird beim Abarbeiten dort.\n", added.Dir)
	case note.InHome:
		fmt.Fprintf(stdout, "Feedback zum Plugin: unter %s abgelegt, weil kein lokaler Klon des Marketplace-Repos bekannt ist (marketplace: in ~/.leno/config.yaml); nicht committet.\n", added.Dir)
	}
	return 0
}

// firstLine kürzt einen Text für eine Meldung auf seine erste Zeile.
func firstLine(s string) string {
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		return s[:i] + " …"
	}
	return s
}
