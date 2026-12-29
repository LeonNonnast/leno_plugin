package workflow

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/gitx"
	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
)

// GuardFormat ist die Kennung der JSON-Ausgabe von `leno intent guard`.
const GuardFormat = "leno.intent-guard/1"

// Decision ist die Antwort der Sperre auf eine geplante Änderung (AC-06, AC-07).
type Decision struct {
	Format string `json:"format"`
	// File ist der Pfad relativ zum Repo; leer außerhalb eines Repos.
	File string `json:"file"`
	// Allowed: Die Änderung darf geschrieben werden.
	Allowed bool `json:"allowed"`
	// Warn: erlaubt, aber nur weil leno.yaml mode: warn setzt.
	Warn   bool   `json:"warn"`
	Reason string `json:"reason"`
	Next   string `json:"next"`
	State  *State `json:"state"`
}

// Guard entscheidet, ob eine Datei geändert werden darf. file ist absolut
// oder relativ zu dir. Frei sind: Dateien außerhalb eines Repos mit
// leno.yaml, Planungsdateien und alles, solange ein Intent aktiv ist oder
// der Branch ausgenommen ist.
func Guard(dir, file string) (*Decision, error) {
	if !filepath.IsAbs(file) {
		file = filepath.Join(dir, file)
	}
	if abs, err := filepath.Abs(file); err == nil {
		file = abs
	}
	d := &Decision{Format: GuardFormat, Allowed: true}
	start := filepath.Dir(file)
	for {
		if fi, err := os.Stat(start); err == nil && fi.IsDir() {
			break
		}
		parent := filepath.Dir(start)
		if parent == start {
			d.Reason = "Kein Repo mit Leno – die Änderung ist frei."
			return d, nil
		}
		start = parent
	}
	root, err := gitx.Root(start)
	if err != nil {
		return nil, err
	}
	if root == "" {
		d.Reason = "Kein Git-Repository – die Änderung ist frei."
		return d, nil
	}
	rel, ok := relInside(root, file)
	if !ok {
		d.Reason = "Die Datei liegt nicht im Repo – die Änderung ist frei."
		return d, nil
	}
	d.File = rel
	st, err := current(root, false)
	if err != nil {
		return nil, err
	}
	d.State = st
	switch {
	case !st.Configured:
		d.Reason = "Hier ist Leno nicht eingerichtet (keine leno.yaml) – die Änderung ist frei."
		return d, nil
	case rel == ".git" || strings.HasPrefix(rel, ".git/"):
		d.Reason = "Git-Verwaltung – nicht Sache der Sperre."
		return d, nil
	case planning(rel, st.cfg) && planningResolved(root, file, st.cfg):
		d.Reason = fmt.Sprintf("%s ist eine Planungsdatei; sie ist immer frei.", rel)
		return d, nil
	case st.Free():
		d.Reason = st.Message
		return d, nil
	}
	d.Reason = fmt.Sprintf("%s ändern geht erst mit einem aktiven Intent. %s", rel, st.Message)
	d.Next = st.Next + " Planungsdateien (Intent, Feature, ADR, TRD, Eingang, Konzept) sind immer frei."
	if st.Mode == "warn" {
		d.Warn = true
		d.Reason += " (mode: warn – die Änderung geht trotzdem durch.)"
		return d, nil
	}
	d.Allowed = false
	return d, nil
}

// planningResolved meldet, ob file auch nach Auflösen aller Links eine
// Planungsdatei ist. Sonst gäbe ein Link im Planungsordner (z. B.
// docs/intents/link -> ../../cli) Dateien außerhalb frei.
func planningResolved(root, file string, cfg *intent.Config) bool {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return false
	}
	real, err := resolveExisting(file)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(realRoot, real)
	if err != nil || rel == "." || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return planning(filepath.ToSlash(rel), cfg)
}

// resolveExisting löst die Links im Pfad auf: die Datei selbst, wenn es sie
// gibt (auch ein Link auf eine Datei), sonst das nächste vorhandene
// Elternverzeichnis samt dem noch fehlenden Rest.
func resolveExisting(file string) (string, error) {
	dir, rest := file, ""
	for {
		if _, err := os.Lstat(dir); err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", os.ErrNotExist
		}
		rest = filepath.Join(filepath.Base(dir), rest)
		dir = parent
	}
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	return filepath.Join(real, rest), nil
}

// relInside liefert file relativ zu root (mit „/“), auch wenn einer der
// beiden über einen Link erreicht wird.
func relInside(root, file string) (string, bool) {
	try := func(r, f string) (string, bool) {
		rel, err := filepath.Rel(r, f)
		if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
			return "", false
		}
		return filepath.ToSlash(rel), true
	}
	if rel, ok := try(root, file); ok {
		return rel, true
	}
	realRoot, err1 := filepath.EvalSymlinks(root)
	dir := filepath.Dir(file)
	for {
		if _, err := os.Stat(dir); err == nil {
			break
		}
		dir = filepath.Dir(dir)
	}
	realDir, err2 := filepath.EvalSymlinks(dir)
	if err1 != nil || err2 != nil {
		return "", false
	}
	restRel, _ := filepath.Rel(dir, file)
	return try(realRoot, filepath.Join(realDir, restRel))
}
