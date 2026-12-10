package workflow

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/LeonNonnast/my-plugins/cli/internal/gitx"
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
	st, err := Current(root)
	if err != nil {
		return nil, err
	}
	d.State = st
	switch {
	case st.State == Unconfigured:
		d.Reason = st.Message
		return d, nil
	case rel == ".git" || strings.HasPrefix(rel, ".git/"):
		d.Reason = "Git-Verwaltung – nicht Sache der Sperre."
		return d, nil
	case planning(rel, st.cfg):
		d.Reason = fmt.Sprintf("%s ist eine Planungsdatei; sie ist immer frei.", rel)
		return d, nil
	case st.Free():
		d.Reason = st.Message
		return d, nil
	}
	d.Reason = fmt.Sprintf("%s ändern geht erst mit einem aktiven Intent. %s", rel, st.Message)
	d.Next = st.Next + " Planungsdateien (Intent, Feature, ADR, TRD, Konzept) sind immer frei."
	if st.Mode == "warn" {
		d.Warn = true
		d.Reason += " (mode: warn – die Änderung geht trotzdem durch.)"
		return d, nil
	}
	d.Allowed = false
	return d, nil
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
