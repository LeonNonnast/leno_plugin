package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects/note"
	"github.com/LeonNonnast/leno_plugin/cli/internal/workflow"
)

func init() {
	register(command{name: "note", order: 44, run: runNote, help: []string{
		"leno note add --kind idee|feedback|fehler --about <ziel> [--from agent] \"Text\"\tIdee oder Feedback im Eingang festhalten, Pfad und nächsten Schritt ausgeben",
		"leno note next [--json]\tnächster Schritt für Einträge im Eingang, die noch nicht committet sind",
	}})
}

const noteUsage = `note add --kind idee|feedback|fehler --about <ziel> [--from agent] "Text"`

func runNote(dir string, args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "next" {
		return runNoteNext(dir, args[1:], stdout, stderr)
	}
	if len(args) == 0 || args[0] != "add" {
		return usageError(stderr, noteUsage+" | note next [--json]")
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
	if added.Where == note.InRepo {
		// leno committet nie selbst; es nennt den nächsten Schritt (Feature inbox, AC-12).
		next, _, _ := noteStep(root, added)
		fmt.Fprintf(stdout, "→ Weiter: %s\n", objects.Clean(next.Text))
	}
	switch added.Where {
	case note.InMarketplace:
		fmt.Fprintf(stdout, "Feedback zum Plugin: im Eingang des Marketplace-Repos abgelegt (%s), nur als Datei, nicht committet; committet wird beim Abarbeiten dort.\n", added.Dir)
	case note.InHome:
		fmt.Fprintf(stdout, "Feedback zum Plugin: unter %s abgelegt, weil kein lokaler Klon des Marketplace-Repos bekannt ist (marketplace: in ~/.leno/config.yaml); nicht committet.\n", added.Dir)
	}
	return 0
}

// NoteNextFormat ist die Kennung der JSON-Ausgabe von `leno note next --json`.
const NoteNextFormat = "leno.note-next/1"

// noteNextOut ist die JSON-Ausgabe von `leno note next --json`.
type noteNextOut struct {
	Format string `json:"format"`
	// Notes sind die neuen, noch nicht committeten Einträge, nach Kennung.
	Notes   []note.Pending `json:"notes"`
	Message string         `json:"message"`
	// Next ist der nächste Schritt; null, wenn nichts zu committen ist.
	Next *workflow.Step `json:"next"`
}

// noteStep: nächster Schritt für alle noch nicht committeten Einträge,
// mindestens für den gerade angelegten (added kann nil sein). Lässt sich
// nicht ermitteln, was noch nicht committet ist, kommt der Fehler mit; der
// Schritt gilt dann nur für added.
func noteStep(root string, added *note.Added) (workflow.Step, []note.Pending, error) {
	pending, err := note.PendingIn(root)
	if err != nil {
		pending = nil
	}
	if added != nil {
		known := false
		for _, p := range pending {
			known = known || p.Path == added.Path
		}
		if !known {
			pending = append(pending, note.Pending{ID: added.ID, Path: added.Path})
		}
	}
	var ids, files []string
	for _, p := range pending {
		ids, files = append(ids, p.ID), append(files, p.Path)
	}
	if pending == nil {
		pending = []note.Pending{}
	}
	return workflow.AfterNotes(root, ids, files), pending, err
}

func runNoteNext(dir string, args []string, stdout, stderr io.Writer) int {
	asJSON := false
	for _, a := range args {
		if a != "--json" {
			return usageError(stderr, "Aufruf: leno note next [--json]")
		}
		asJSON = true
	}
	root, err := repoRoot(dir)
	if err != nil {
		return abort(stderr, err)
	}
	o := noteNextOut{Format: NoteNextFormat, Notes: []note.Pending{}}
	step, pending, err := noteStep(root, nil)
	if err != nil {
		o.Message = objects.Clean(err.Error())
		if asJSON {
			writeNoteNext(stdout, o)
		} else {
			fmt.Fprintf(stderr, "leno note next: %s\n", o.Message)
		}
		return 1
	}
	o.Notes = pending
	if len(pending) == 0 {
		o.Message = "Keine neuen Einträge im Eingang, die noch nicht committet sind."
	} else {
		ids := make([]string, len(pending))
		for i, p := range pending {
			ids[i] = p.ID
		}
		o.Message = fmt.Sprintf("Noch nicht committet: %s.", strings.Join(ids, ", "))
		o.Next = &step
	}
	if asJSON {
		writeNoteNext(stdout, o)
		return 0
	}
	fmt.Fprintln(stdout, o.Message)
	if o.Next != nil {
		fmt.Fprintf(stdout, "→ Weiter: %s\n", objects.Clean(o.Next.Text))
	}
	return 0
}

func writeNoteNext(w io.Writer, o noteNextOut) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(o)
	_, _ = w.Write(b.Bytes())
}

// firstLine kürzt einen Text für eine Meldung auf seine erste Zeile.
func firstLine(s string) string {
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		return s[:i] + " …"
	}
	return s
}
