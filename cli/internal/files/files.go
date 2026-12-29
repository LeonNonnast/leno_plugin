// Package files liest die geänderten Dateien eines Repos aus git status
// (Feature files-view, Vertrag leno.files/1 in smr/contract/files.md).
//
// Quelle ist allein `git status`: was .gitignore ausschließt, erscheint
// nicht; eine Datei, die gestaged und danach weiter geändert wurde, erscheint
// einmal. Gleicher Stand ergibt Zeichen für Zeichen dieselbe Ausgabe: Pfade
// relativ zum Repo mit `/`, nach Pfad sortiert, keine Zeitstempel.
package files

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sort"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/gitx"
)

// Format ist die Fassung des Vertrags.
const Format = "leno.files/1"

// Arten einer Änderung.
const (
	Added    = "added"
	Modified = "modified"
	Deleted  = "deleted"
	Renamed  = "renamed"
)

// File ist eine geänderte Datei. From gibt es nur bei Renamed.
type File struct {
	Path   string `json:"path"`
	Change string `json:"change"`
	From   string `json:"from,omitempty"`
}

// List ist die Ausgabe von leno files.
type List struct {
	Format string `json:"format"`
	// IsRepo ist false, wenn der Ordner in keinem Git-Repo liegt.
	IsRepo bool `json:"isRepo"`
	// Count ist die Gesamtzahl, auch wenn Files gekürzt ist.
	Count int    `json:"count"`
	Files []File `json:"files"`
}

// Parse liest die Ausgabe von `git status --porcelain=v1 -z`.
func Parse(out []byte) []File {
	parts := strings.Split(string(out), "\x00")
	var list []File
	at := map[string]int{} // Pfad -> Position in list
	for i := 0; i < len(parts); i++ {
		e := parts[i]
		if len(e) < 4 || e[2] != ' ' {
			continue
		}
		x, y, path := e[0], e[1], e[3:]
		var from string
		// Umbenannt oder kopiert: der alte Pfad folgt als eigener Eintrag.
		if x == 'R' || x == 'C' || y == 'R' || y == 'C' {
			if i+1 < len(parts) {
				from = parts[i+1]
				i++
			}
		}
		if f, ok := classify(x, y, path, from); ok {
			list = add(list, at, f)
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Path < list[j].Path })
	return list
}

// add hängt f an oder fasst es mit einem Eintrag desselben Pfads zusammen,
// damit jede Datei einmal erscheint. Zwei verschiedene Arten für denselben
// Pfad (etwa `D  a` und `?? a` nach `git rm --cached a`) heißen gemessen am
// letzten Commit: die Datei gibt es noch, aber anders, also geändert.
// at führt die Position je Pfad, damit Parse auch bei sehr vielen Einträgen
// (etwa ein node_modules ohne .gitignore) linear bleibt.
func add(list []File, at map[string]int, f File) []File {
	if i, ok := at[f.Path]; ok {
		if list[i] != f {
			list[i] = File{Path: f.Path, Change: Modified}
		}
		return list
	}
	at[f.Path] = len(list)
	return append(list, f)
}

// classify bildet den Zustand in Index (x) und Arbeitsordner (y) auf eine
// Art ab, gemessen am letzten Commit.
func classify(x, y byte, path, from string) (File, bool) {
	switch {
	case x == '!' && y == '!':
		return File{}, false // ignoriert
	case x == '?' && y == '?':
		return File{Path: path, Change: Added}, true
	case x == 'A' && y == 'D':
		return File{}, false // angelegt und wieder gelöscht: gegenüber dem Commit unverändert
	case x == 'R' || y == 'R':
		if y == 'D' {
			return File{Path: from, Change: Deleted}, true // umbenannt, danach gelöscht
		}
		return File{Path: path, Change: Renamed, From: from}, true
	case x == 'C' || y == 'C':
		return File{Path: path, Change: Added}, true
	case x == 'D' && y == 'D', x == 'A' && y == 'A', x == 'U' || y == 'U':
		return File{Path: path, Change: Modified}, true // Konflikt beim Zusammenführen
	case x == 'D' || y == 'D':
		return File{Path: path, Change: Deleted}, true
	case x == 'A' || y == 'A': // ' A': mit `git add -N` vorgemerkt, also neu
		return File{Path: path, Change: Added}, true
	default:
		return File{Path: path, Change: Modified}, true
	}
}

// statusArgs ruft git status ohne optionale Sperren auf: Sonst frischt git den
// Index auf und legt kurz .git/index.lock an, und ein gleichzeitiges `git add`
// oder `git commit` des Agenten oder Nutzers scheitert.
var statusArgs = []string{"--no-optional-locks", "status", "--porcelain=v1", "-z", "--untracked-files=all"}

// ErrNoGit heißt: git fehlt oder startet nicht.
var ErrNoGit = errors.New("git fehlt oder startet nicht")

// Read liest die geänderten Dateien des Repos, das dir enthält. Liegt dir in
// keinem Repo, ist IsRepo false.
func Read(dir string) (List, error) {
	empty := List{Format: Format, Files: []File{}}
	root, err := gitx.Root(dir)
	if err != nil {
		return empty, ErrNoGit
	}
	if root == "" {
		return empty, nil
	}
	cmd := exec.Command("git", statusArgs...)
	cmd.Dir = root
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			return empty, ErrNoGit
		}
		msg := strings.TrimSpace(errOut.String())
		if msg == "" {
			msg = "git status fehlgeschlagen"
		}
		return empty, &gitx.Error{Msg: msg}
	}
	list := Parse(out.Bytes())
	if list == nil {
		list = []File{}
	}
	return List{Format: Format, IsRepo: true, Count: len(list), Files: list}, nil
}

// Limit kürzt die Liste auf höchstens n Einträge; Count bleibt die Gesamtzahl.
// n < 0 heißt: nicht kürzen.
func (l List) Limit(n int) List {
	if n >= 0 && len(l.Files) > n {
		l.Files = l.Files[:n]
	}
	return l
}

// JSON schreibt die Liste nach dem Vertrag leno.files/1.
func (l List) JSON(w io.Writer) error {
	if l.Files == nil {
		l.Files = []File{}
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(l); err != nil {
		return err
	}
	_, err := w.Write(b.Bytes())
	return err
}

// Symbol ist das Zeichen einer Art in der Anzeige (Vorschlag, offen; dieselben
// Zeichen wie im Mod).
func Symbol(change string) string {
	switch change {
	case Added:
		return "+"
	case Deleted:
		return "−"
	case Renamed:
		return "R"
	default:
		return "M"
	}
}

// Text schreibt die Liste lesbar.
func (l List) Text(w io.Writer) {
	if !l.IsRepo {
		fmt.Fprintln(w, "Kein Git-Repo: Geänderte Dateien gibt es nur in einem Repo.")
		return
	}
	fmt.Fprintf(w, "Geänderte Dateien (%d)\n", l.Count)
	if l.Count == 0 {
		fmt.Fprintln(w, "  keine Änderungen")
		return
	}
	for _, f := range l.Files {
		if f.Change == Renamed {
			fmt.Fprintf(w, "  %s %s → %s\n", Symbol(f.Change), clean(f.From), clean(f.Path))
			continue
		}
		fmt.Fprintf(w, "  %s %s\n", Symbol(f.Change), clean(f.Path))
	}
	if rest := l.Count - len(l.Files); rest > 0 {
		fmt.Fprintf(w, "  … und %d weitere\n", rest)
	}
}

// clean ersetzt Steuer-, Zeilentrenn- und Richtungszeichen in Pfaden für die
// lesbare Ausgabe (dieselbe Zeichenklasse wie in internal/objects).
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r <= 0x1f || (r >= 0x7f && r <= 0x9f) || r == 0x200e || r == 0x200f || r == 0x2028 || r == 0x2029 ||
			(r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) {
			return ' '
		}
		return r
	}, s)
}
