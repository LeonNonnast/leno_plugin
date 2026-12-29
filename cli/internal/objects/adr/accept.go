package adr

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
)

// Wortlaut der Status, die `leno adr accept` kennt.
const (
	Proposed = "vorgeschlagen"
	Accepted = "angenommen"
)

var idRE = regexp.MustCompile(`^ADR-[0-9]+$`)

// AcceptResult beschreibt, was Accept getan hat.
type AcceptResult struct {
	ID      string
	Path    string // relativ zum Repo
	Line    int    // Zeile der Statuszeile
	From    string // Status vorher (Wortlaut ohne Zusatz)
	Changed bool   // false: war schon angenommen
	// Findings sind die Prüfmeldungen zur Datei nach der Änderung.
	Findings []objects.Finding
}

// Accept setzt den Status eines ADRs von „vorgeschlagen“ auf „angenommen“
// (Feature work-progress, AC-04 und AC-06). Geändert wird nur der Wert der
// Statuszeile; Zusatz in Klammern entfällt, alles ab „·“ (z. B. das Datum)
// bleibt. Danach wird das ADR geprüft. Bei einem Fehler bleibt die Datei
// unverändert.
func Accept(root, id string) (*AcceptResult, error) {
	id = strings.ToUpper(strings.TrimSpace(id))
	if !idRE.MatchString(id) {
		return nil, fmt.Errorf("„%s“ ist keine ADR-Kennung (z. B. ADR-0003).", id)
	}
	ix := objects.Scan(root)
	o := ix.Get(Type, id)
	if o == nil {
		return nil, fmt.Errorf("%s gibt es nicht.", id)
	}
	abs := filepath.Join(root, filepath.FromSlash(o.Path))
	raw, err := os.ReadFile(abs)
	if err != nil {
		return nil, fmt.Errorf("%s ist nicht lesbar.", o.Path)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("%s ist nicht lesbar.", o.Path)
	}
	lines := strings.Split(string(raw), "\n")
	d := ix.Doc(o.Path)
	if d == nil || len(d.Lines) != len(lines) {
		// Einzelne „\r“ als Zeilenende: Zeilennummern wären nicht eindeutig.
		return nil, fmt.Errorf("%s hat uneinheitliche Zeilenenden; Datei unverändert.", o.Path)
	}
	// Dieselbe Regel wie beim Lesen, auf denselben Zeilen (ohne BOM und „\r“).
	at, m, near := statusLine(d.Lines, d.Body)
	switch {
	case at < 0 && near >= 0:
		return nil, fmt.Errorf("%s:%d: „%s“ ist keine lesbare Statuszeile (%s); Datei unverändert.",
			o.Path, near+1, strings.TrimSpace(d.Lines[near]), expected)
	case at < 0:
		return nil, fmt.Errorf("%s: keine Statuszeile gefunden (%s); Datei unverändert.", o.Path, expected)
	case strings.TrimSpace(m[2]) == "":
		return nil, fmt.Errorf("%s:%d: „%s“ ist keine lesbare Statuszeile (%s); Datei unverändert.",
			o.Path, at+1, strings.TrimSpace(d.Lines[at]), expected)
	}
	// BOM und „\r“ der Originalzeile bleiben beim Zurückschreiben erhalten.
	l := lines[at]
	cr := strings.HasSuffix(l, "\r")
	bom := ""
	if at == 0 && strings.HasPrefix(l, "\ufeff") {
		bom = "\ufeff"
	}
	res := &AcceptResult{ID: id, Path: o.Path, Line: at + 1, From: Status(m[2])}
	switch res.From {
	case Accepted:
		res.Findings = fileFindings(ix, o.Path)
		return res, nil
	case Proposed:
	default:
		return nil, fmt.Errorf("%s:%d: %s ist „%s“; annehmen geht nur bei „%s“. Datei unverändert.", o.Path, at+1, id, res.From, Proposed)
	}
	l = bom + m[1] + Accepted + m[3]
	if cr {
		l += "\r"
	}
	lines[at] = l
	if err := writeKeepingMode(abs, []byte(strings.Join(lines, "\n")), info.Mode().Perm()); err != nil {
		return nil, fmt.Errorf("%s ließ sich nicht schreiben: %v", o.Path, err)
	}
	res.Changed = true
	res.Findings = fileFindings(objects.Scan(root), o.Path)
	return res, nil
}

func fileFindings(ix *objects.Index, p string) []objects.Finding {
	var out []objects.Finding
	for _, f := range ix.Findings {
		if f.Path == p {
			out = append(out, f)
		}
	}
	return out
}

// writeKeepingMode schreibt über eine Datei daneben und benennt sie um, damit
// ein Abbruch die alte Datei nicht halb überschreibt.
func writeKeepingMode(p string, b []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(p), ".leno-accept-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	_, werr := tmp.Write(b)
	cerr := tmp.Close()
	if err := errors.Join(werr, cerr, os.Chmod(name, mode)); err != nil {
		os.Remove(name)
		return err
	}
	if err := os.Rename(name, p); err != nil {
		os.Remove(name)
		return err
	}
	return nil
}
