// Package changelog liefert den Reiter „Changelog“ in einem Aufruf
// (Feature changelog-view): die Einträge aus dem Changelog (Objekttyp
// `changelog`) und was seit dem letzten Eintrag passiert ist, aber noch
// nicht im Changelog steht, je Intent zusammengefasst. Die Ausgabe folgt dem
// Vertrag leno.changelog/1 (smr/contract/README.md).
//
// „Noch nicht im Changelog“ sind die Commits c..HEAD ohne Merge-Commits,
// wobei c der jüngste Commit ist, der die Changelog-Datei geändert hat
// (git log -1 -- <datei>). Ohne einen solchen Commit zählen die Commits seit
// Beginn, höchstens die letzten Limit. Einem Intent ordnet ein Commit sich
// über seine Task-Zeilen zu, nach derselben Regel wie die Commit-Prüfung.
package changelog

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/check"
	"github.com/LeonNonnast/leno_plugin/cli/internal/gitx"
	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	entry "github.com/LeonNonnast/leno_plugin/cli/internal/objects/changelog"
	"github.com/LeonNonnast/leno_plugin/cli/internal/textsafe"
)

// Format ist die Fassung des Vertrags.
const Format = "leno.changelog/1"

// Limit: höchstens so viele Commits zählen als „noch nicht im Changelog“
// (Vorschlag, offen).
const Limit = 200

// Commit ist ein Commit mit Kennung und erster Zeile.
type Commit struct {
	Hash    string `json:"hash"`
	Subject string `json:"subject"`
}

// Group fasst die Commits eines Intents zusammen; Intent ist null für die
// Gruppe „ohne Intent“.
type Group struct {
	Intent  *string  `json:"intent"`
	Title   string   `json:"title"`
	Path    *string  `json:"path"`
	Line    int      `json:"line"`
	Status  *string  `json:"status"`
	IsKnown bool     `json:"isKnown"`
	Count   int      `json:"count"`
	Commits []Commit `json:"commits"`
}

// Pending ist „Noch nicht im Changelog“.
type Pending struct {
	// Since ist der jüngste Commit, der das Changelog geändert hat; null, wenn es keinen gibt.
	Since     *Commit  `json:"since"`
	Count     int      `json:"count"`
	Limit     int      `json:"limit"`
	IsLimited bool     `json:"isLimited"`
	IsShallow bool     `json:"isShallow"`
	Groups    []Group  `json:"groups"`
	Notes     []string `json:"notes"`
}

// Output ist die Ausgabe von leno changelog.
type Output struct {
	Format   string            `json:"format"`
	Path     string            `json:"path"`
	Exists   bool              `json:"exists"`
	Entries  []*objects.Object `json:"entries"`
	Pending  Pending           `json:"pending"`
	Findings []objects.Finding `json:"findings"`
}

// Read liest Changelog und Commits des Repos unter root. isRepo sagt, ob
// root die Wurzel eines Git-Repos ist; sonst gibt es nur die Einträge.
func Read(root string, isRepo bool) (*Output, error) {
	ix := objects.Scan(root)
	path := entry.Path(ix.Ctx)
	out := &Output{
		Format:   Format,
		Path:     path,
		Entries:  ix.OfType(entry.Type),
		Findings: ix.Filter(entry.Type).Findings,
		Pending:  Pending{Limit: Limit, Groups: []Group{}, Notes: []string{}},
	}
	if out.Entries == nil {
		out.Entries = []*objects.Object{}
	}
	if out.Findings == nil {
		out.Findings = []objects.Finding{}
	}
	isDir := false
	if st, err := os.Stat(filepath.Join(root, filepath.FromSlash(path))); err == nil {
		out.Exists, isDir = !st.IsDir(), st.IsDir()
	}
	switch {
	case isDir:
		// Ein Ordner ist kein Changelog; seine Historie sagte nichts über Einträge.
		out.Pending.Notes = append(out.Pending.Notes, fmt.Sprintf("%s ist ein Ordner, keine Datei: Was noch nicht im Changelog steht, lässt sich nicht ermitteln. changelog in leno.yaml auf eine Datei zeigen lassen.", path))
		return out, nil
	case !isRepo:
		out.Pending.Notes = append(out.Pending.Notes, "Kein Git-Repo: Was noch nicht im Changelog steht, lässt sich nicht ermitteln.")
		return out, nil
	}
	if err := pending(gitx.Repo{Dir: root}, ix, path, &out.Pending); err != nil {
		return out, err
	}
	if out.Exists && out.Pending.Since == nil && out.Pending.Count > 0 {
		out.Pending.Notes = append(out.Pending.Notes, fmt.Sprintf("%s ist noch in keinem Commit: Gezählt wird seit Beginn.", path))
	}
	return out, nil
}

func pending(g gitx.Repo, ix *objects.Index, path string, p *Pending) error {
	if _, ok := g.Try("rev-parse", "--verify", "-q", "HEAD"); !ok {
		p.Notes = append(p.Notes, "Das Repo hat noch keine Commits.")
		return nil
	}
	if s, ok := g.Try("rev-parse", "--is-shallow-repository"); ok && strings.TrimSpace(s) == "true" {
		p.IsShallow = true
		p.Notes = append(p.Notes, "Flacher Klon: Ältere Commits fehlen; gezeigt wird, was da ist.")
	}
	// --literal-pathspecs: der Pfad aus leno.yaml gilt wörtlich, ohne Muster wie * oder :(glob).
	last, err := g.Must("--literal-pathspecs", "log", "-1", "--format=%H%x1f%s", "--", path)
	if err != nil {
		return err
	}
	rng := "HEAD"
	if h, s, ok := strings.Cut(strings.TrimSpace(last), "\x1f"); ok && h != "" {
		p.Since = &Commit{Hash: h, Subject: s}
		rng = h + "..HEAD"
	}
	log, err := g.Must("log", "--no-merges", "-z", "--format=%H%x1f%s%x1f%B", fmt.Sprintf("-n%d", Limit+1), rng, "--")
	if err != nil {
		return err
	}
	type rec struct {
		c       Commit
		intents []string
	}
	var recs []rec
	for _, raw := range strings.Split(log, "\x00") {
		parts := strings.SplitN(strings.TrimLeft(raw, "\n"), "\x1f", 3)
		if len(parts) < 3 || parts[0] == "" {
			continue
		}
		recs = append(recs, rec{Commit{parts[0], parts[1]}, check.TaskIntents(parts[2])})
	}
	if len(recs) > Limit {
		recs, p.IsLimited = recs[:Limit], true
		p.Notes = append(p.Notes, fmt.Sprintf("Gezählt sind nur die letzten %d Commits.", Limit))
	}
	p.Count = len(recs)
	at := map[string]int{}
	var none *Group
	for _, r := range recs {
		if len(r.intents) == 0 {
			if none == nil {
				none = &Group{Title: "ohne Intent", Commits: []Commit{}}
			}
			none.Count++
			none.Commits = append(none.Commits, r.c)
			continue
		}
		for _, id := range r.intents {
			i, ok := at[id]
			if !ok {
				i = len(p.Groups)
				at[id] = i
				p.Groups = append(p.Groups, groupOf(ix, id))
			}
			p.Groups[i].Count++
			p.Groups[i].Commits = append(p.Groups[i].Commits, r.c)
		}
	}
	if none != nil {
		p.Groups = append(p.Groups, *none)
	}
	return nil
}

// groupOf legt die Gruppe eines Intents an, mit Titel, Datei und Status,
// wenn es ihn gibt.
func groupOf(ix *objects.Index, id string) Group {
	g := Group{Intent: &id, Commits: []Commit{}}
	if o := ix.Get("intent", id); o != nil {
		path, status := o.Path, o.Status
		g.Title, g.Path, g.Line, g.IsKnown = o.Title, &path, o.Line, true
		if status != "" {
			g.Status = &status
		}
	}
	return g
}

// JSON schreibt die Ausgabe im Vertrag leno.changelog/1.
func (o *Output) JSON(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(o)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// head nennt die Zahl der Commits; ist sie begrenzt, sind es mehr.
func head(p Pending) string {
	if p.IsLimited {
		return fmt.Sprintf("mehr als %d Commits", p.Count)
	}
	return plural(p.Count, "Commit", "Commits")
}

func short(h string) string {
	if len(h) > 7 {
		return h[:7]
	}
	return h
}

// Text schreibt dasselbe lesbar: erst was fehlt, dann die Einträge.
func (o *Output) Text(w io.Writer) {
	c := textsafe.Clean
	if o.Exists {
		fmt.Fprintf(w, "Changelog: %s\n", c(o.Path))
	} else {
		fmt.Fprintf(w, "Kein Changelog: %s gibt es noch nicht.\n", c(o.Path))
	}
	p := o.Pending
	fmt.Fprintln(w)
	switch {
	case p.Since != nil:
		fmt.Fprintf(w, "Noch nicht im Changelog (%s seit %s „%s“)\n", head(p), short(p.Since.Hash), c(p.Since.Subject))
	default:
		fmt.Fprintf(w, "Noch nicht im Changelog (%s seit Beginn)\n", head(p))
	}
	if len(p.Groups) == 0 && len(p.Notes) == 0 {
		fmt.Fprintln(w, "  nichts – alles steht im Changelog")
	}
	for _, g := range p.Groups {
		name := "ohne Intent"
		title := ""
		if g.Intent != nil {
			name = c(*g.Intent)
			title = "  " + c(g.Title)
			if !g.IsKnown {
				title = "  Intent nicht gefunden"
			}
			if g.Status != nil {
				title += "  [" + c(intent.StatusWord(*g.Status)) + "]"
			}
		}
		fmt.Fprintf(w, "  %s%s  %s\n", name, title, plural(g.Count, "Commit", "Commits"))
	}
	for _, n := range p.Notes {
		fmt.Fprintf(w, "  Hinweis: %s\n", c(n))
	}
	fmt.Fprintf(w, "\nEinträge (%d)\n", len(o.Entries))
	if len(o.Entries) == 0 {
		fmt.Fprintln(w, "  keine")
	}
	for _, e := range o.Entries {
		fmt.Fprintf(w, "  %s  (Zeile %d)\n", c(e.Title), e.Line)
		if f, ok := e.Fields.(entry.Fields); ok {
			for _, it := range f.Items {
				fmt.Fprintf(w, "    - %s\n", c(it.Text))
			}
		}
	}
	if len(o.Findings) > 0 {
		fmt.Fprintf(w, "\nPrüfmeldungen (%d)\n", len(o.Findings))
		for _, f := range o.Findings {
			fmt.Fprintf(w, "  %s\n", f.String())
		}
	}
}
