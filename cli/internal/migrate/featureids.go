// Package migrate stellt ein bestehendes Repo auf neue Regeln um. Erste
// Umstellung: Feature-Kennungen (Feature feature-ids, AC-05, AC-06).
//
// `leno migrate feature-ids` vergibt jedem Feature ohne Kennung die nächste
// freie (F-0001 …), benennt die Datei in F-xxxx-<slug>.md um, setzt id: im
// Kopf und passt alle Verweise an: feature: in Intents, Links in
// Markdown-Dateien (auch außerhalb der Ablage, Anker bleiben) und die
// Erwähnung des Pfads relativ zum Repo in anderen Textdateien. Code-Blöcke
// bleiben unverändert. Ohne Bestätigung zeigt es nur, was es ändern würde.
package migrate

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/gitx"
	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects/feature"
	"github.com/LeonNonnast/leno_plugin/cli/internal/pytext"
)

// Rename ist ein Feature, das eine Kennung bekommt.
type Rename struct {
	From, To string // Pfade relativ zum Repo; gleich, wenn nur der Kopf fehlt
	ID       string
}

// Change ist eine geänderte Stelle.
type Change struct {
	Path     string
	Line     int
	Old, New string
}

// Plan ist, was die Umstellung tut.
type Plan struct {
	Renames []Rename
	Changes []Change
	// Dirty nennt offene Änderungen im Repo (git status); dann bricht die
	// Umstellung ab, die Vorschau zeigt sie als Hinweis.
	Dirty []string

	texts map[string]string // neuer Inhalt je Datei (alter Pfad)
}

// Empty meldet, ob es nichts zu tun gibt.
func (p *Plan) Empty() bool { return len(p.Renames) == 0 && len(p.Changes) == 0 }

type feat struct {
	path, slug, id string
	needsHead      bool
	at             int64 // erster Commit (Unix-Zeit), MaxInt64 ohne Commit
}

// FeatureIDs plant die Umstellung eines Repos.
func FeatureIDs(root string) (*Plan, error) {
	ix := objects.Scan(root)
	cfg := ix.Ctx.Config
	g := gitx.Repo{Dir: root}
	var feats []*feat
	taken := map[string]string{}
	for _, o := range ix.OfType(feature.Type) {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(o.Path)))
		if err != nil {
			return nil, fmt.Errorf("%s nicht lesbar: %s", objects.Clean(o.Path), objects.Clean(err.Error()))
		}
		text := normalize(string(raw))
		r := feature.Identify(o.Path, text)
		f := &feat{path: o.Path, slug: r.Slug}
		headID := headOf(text)
		if r.HasID {
			f.id = r.ID
			if prev, dup := taken[r.ID]; dup {
				return nil, fmt.Errorf("Kennung %s gibt es doppelt (%s, %s); erst eine davon ändern.", r.ID, objects.Clean(prev), objects.Clean(o.Path))
			}
			taken[r.ID] = o.Path
		}
		f.needsHead = headID != f.id || f.id == ""
		f.at = firstCommit(g, o.Path)
		feats = append(feats, f)
	}
	// Reihenfolge der neuen Kennungen: erster Commit der Datei, bei gleichem
	// Zeitpunkt alphabetisch (Vorschlag, offen).
	sort.SliceStable(feats, func(i, j int) bool {
		if feats[i].at != feats[j].at {
			return feats[i].at < feats[j].at
		}
		return feats[i].path < feats[j].path
	})
	next, err := feature.NextFree(root, cfg)
	if err != nil {
		next = fmt.Sprintf("F-%04d", feature.Highest(root, cfg.FeaturesDir)+1)
	}
	n, _ := strconv.Atoi(strings.TrimPrefix(next, "F-"))
	for _, f := range feats {
		if f.id != "" {
			continue
		}
		for {
			id := fmt.Sprintf("F-%04d", n)
			n++
			if _, dup := taken[id]; !dup {
				f.id = id
				taken[id] = f.path
				break
			}
		}
	}

	p := &Plan{texts: map[string]string{}}
	moved := map[string]string{} // alter Pfad → neuer Pfad
	slugs := map[string]string{} // Name → Kennung (für feature: in Intents)
	for _, f := range feats {
		if prev, dup := slugs[f.slug]; dup && prev != f.id {
			slugs[f.slug] = "" // mehrdeutig: feature: bleibt, validate meldet es
		} else {
			slugs[f.slug] = f.id
		}
		to := path.Join(path.Dir(f.path), f.id+"-"+f.slug+".md")
		if path.Base(f.path) == f.id+"-"+f.slug+".md" {
			to = f.path
		}
		if to != f.path {
			if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(to))); err == nil {
				return nil, fmt.Errorf("%s gibt es schon; %s lässt sich nicht umbenennen.", objects.Clean(to), objects.Clean(f.path))
			}
			moved[f.path] = to
		}
		if to != f.path || f.needsHead {
			p.Renames = append(p.Renames, Rename{From: f.path, To: to, ID: f.id})
		}
	}
	sort.Slice(p.Renames, func(i, j int) bool { return p.Renames[i].ID < p.Renames[j].ID })

	// Inhalte: Kopf der Features, feature: in Intents, Links und Pfade.
	intents := map[string]bool{}
	for _, o := range ix.OfType("intent") {
		intents[o.Path] = true
	}
	heads := map[string]string{}
	for _, f := range feats {
		if f.needsHead {
			heads[f.path] = f.id
		}
	}
	files, err := textFiles(root)
	if err != nil {
		return nil, err
	}
	for _, rel := range files {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil || bytes.IndexByte(raw, 0) >= 0 {
			continue
		}
		old := string(raw)
		text := old
		var changes []Change
		if strings.HasSuffix(rel, ".md") {
			text, changes = markdown(rel, text, moved)
		} else {
			text, changes = plain(rel, text, moved)
		}
		if intents[rel] {
			var c *Change
			text, c = featureLine(rel, text, slugs)
			if c != nil {
				changes = append(changes, *c)
			}
		}
		if id, ok := heads[rel]; ok {
			text = feature.SetHead(text, id)
		}
		if text != old {
			p.texts[rel] = text
			p.Changes = append(p.Changes, changes...)
		}
	}
	sort.SliceStable(p.Changes, func(i, j int) bool {
		if p.Changes[i].Path != p.Changes[j].Path {
			return p.Changes[i].Path < p.Changes[j].Path
		}
		return p.Changes[i].Line < p.Changes[j].Line
	})
	if out, ok := g.Try("status", "--porcelain"); ok {
		p.Dirty = gitx.Lines(out)
	}
	return p, nil
}

// Apply führt den Plan aus: erst Inhalte schreiben, dann umbenennen.
func (p *Plan) Apply(root string) error {
	if len(p.Dirty) > 0 {
		return errors.New("Im Repo gibt es offene Änderungen; erst committen oder beiseitelegen, dann erneut aufrufen.")
	}
	for rel, text := range p.texts {
		full := filepath.Join(root, filepath.FromSlash(rel))
		info, err := os.Stat(full)
		if err != nil {
			return err
		}
		if err := os.WriteFile(full, []byte(text), info.Mode().Perm()); err != nil {
			return err
		}
	}
	for _, r := range p.Renames {
		if r.From == r.To {
			continue
		}
		if err := os.Rename(filepath.Join(root, filepath.FromSlash(r.From)), filepath.Join(root, filepath.FromSlash(r.To))); err != nil {
			return err
		}
	}
	return nil
}

func normalize(s string) string { return pytext.UniversalNewlines(pytext.TrimBOM(s)) }

func headOf(text string) string {
	r := feature.Identify("x.md", text)
	if r.HasID {
		return r.ID
	}
	return ""
}

// firstCommit liefert die Zeit des ersten Commits einer Datei.
func firstCommit(g gitx.Repo, rel string) int64 {
	out, ok := g.Try("log", "--format=%at", "--", rel)
	if !ok {
		return math.MaxInt64
	}
	lines := gitx.Lines(out)
	if len(lines) == 0 {
		return math.MaxInt64
	}
	t, err := strconv.ParseInt(strings.TrimSpace(lines[len(lines)-1]), 10, 64)
	if err != nil {
		return math.MaxInt64
	}
	return t
}

// skip sind Ordner, deren Dateien die Umstellung nie ändert: Git, fremde
// Pakete und Testdaten (Beispiel-Repos der Tests).
var skip = map[string]bool{".git": true, "node_modules": true, "vendor": true, "testdata": true}

// textFiles liefert die Dateien, die die Umstellung ändern darf, sortiert:
// im Git-Repo nur die verfolgten (git ls-files; ohne ignorierte Dateien,
// eingebettete fremde Repos und Submodule), ohne Git nur Markdown-Dateien.
// Ordner aus skip fallen weg; versteckte Ordner wie .agents zählen mit
// (Skills verweisen auf Features).
func textFiles(root string) ([]string, error) {
	var cand []string
	if set, err := (gitx.Repo{Dir: root}).Files("ls-files", "-z", "--cached"); err == nil {
		for p := range set {
			cand = append(cand, p)
		}
	} else {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if p != root && skip[d.Name()] {
					return fs.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(d.Name(), ".md") {
				rel, _ := filepath.Rel(root, p)
				cand = append(cand, filepath.ToSlash(rel))
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	var out []string
	for _, rel := range cand {
		if skipped(rel) {
			continue
		}
		info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil || !info.Mode().IsRegular() || info.Size() > 2<<20 {
			continue
		}
		out = append(out, rel)
	}
	sort.Strings(out)
	return out, nil
}

func skipped(rel string) bool {
	for _, part := range strings.Split(path.Dir(rel), "/") {
		if skip[part] {
			return true
		}
	}
	return false
}

var (
	inlineLink = regexp.MustCompile(`\]\(([^)\s]+)((?:\s+"[^"]*")?\))`)
	refLink    = regexp.MustCompile(`^(\s{0,3}\[[^\]]+\]:\s*)(\S+)(.*)$`)
	fenceRE    = regexp.MustCompile("^\\s*(```|~~~)")
	featureKey = regexp.MustCompile(`^(feature\s*:\s*)(["']?)([^"'#\s]+)(["']?)(.*)$`)
)

// markdown passt Links und Pfade in einer Markdown-Datei an; Code-Blöcke
// bleiben, wie sie sind.
func markdown(rel, text string, moved map[string]string) (string, []Change) {
	lines := strings.Split(text, "\n")
	var out []Change
	inFence := false
	for i, l := range lines {
		if fenceRE.MatchString(l) {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		n := inlineLink.ReplaceAllStringFunc(l, func(m string) string {
			s := inlineLink.FindStringSubmatch(m)
			if t, ok := retarget(rel, s[1], moved); ok {
				return "](" + t + s[2]
			}
			return m
		})
		if s := refLink.FindStringSubmatch(n); s != nil {
			if t, ok := retarget(rel, s[2], moved); ok {
				n = s[1] + t + s[3]
			}
		}
		n = mentions(n, moved)
		if n != l {
			out = append(out, Change{Path: rel, Line: i + 1, Old: strings.TrimSpace(l), New: strings.TrimSpace(n)})
			lines[i] = n
		}
	}
	return strings.Join(lines, "\n"), out
}

// plain passt Erwähnungen des Pfads relativ zum Repo in anderen Dateien an.
func plain(rel, text string, moved map[string]string) (string, []Change) {
	if len(moved) == 0 {
		return text, nil
	}
	lines := strings.Split(text, "\n")
	var out []Change
	for i, l := range lines {
		if n := mentions(l, moved); n != l {
			out = append(out, Change{Path: rel, Line: i + 1, Old: strings.TrimSpace(l), New: strings.TrimSpace(n)})
			lines[i] = n
		}
	}
	return strings.Join(lines, "\n"), out
}

// retarget liefert das neue Linkziel, wenn target (relativ zur Datei rel
// oder mit „/“ zum Repo) auf ein umbenanntes Feature zeigt; der Anker bleibt.
func retarget(rel, target string, moved map[string]string) (string, bool) {
	if strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") || strings.HasPrefix(target, "#") {
		return "", false
	}
	file, anchor, _ := strings.Cut(target, "#")
	var abs string
	if strings.HasPrefix(file, "/") {
		abs = path.Clean(strings.TrimPrefix(file, "/"))
	} else {
		abs = path.Clean(path.Join(path.Dir(rel), file))
	}
	to, ok := moved[abs]
	if !ok {
		return "", false
	}
	n := strings.TrimSuffix(file, path.Base(file)) + path.Base(to)
	if anchor != "" || strings.HasSuffix(target, "#") {
		n += "#" + anchor
	}
	return n, true
}

// mentions ersetzt den Pfad relativ zum Repo, wo er als Ganzes dasteht
// (nicht Teil eines längeren Pfads oder Namens).
func mentions(l string, moved map[string]string) string {
	if !strings.Contains(l, ".md") {
		return l
	}
	keys := make([]string, 0, len(moved))
	for k := range moved {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, from := range keys {
		to := moved[from]
		var b strings.Builder
		rest := l
		for {
			i := strings.Index(rest, from)
			if i < 0 {
				b.WriteString(rest)
				break
			}
			before := byte(' ')
			if i > 0 {
				before = rest[i-1]
			} else if b.Len() > 0 {
				s := b.String()
				before = s[len(s)-1]
			}
			after := byte(' ')
			if j := i + len(from); j < len(rest) {
				after = rest[j]
				// „x.md.bak“ ist ein anderer Name, „x.md.“ am Satzende nicht.
				if after == '.' && j+1 < len(rest) && pathChar(rest[j+1]) {
					after = 'a'
				}
			}
			if pathChar(before) || before == '/' || before == '.' || pathChar(after) {
				b.WriteString(rest[:i+len(from)])
			} else {
				b.WriteString(rest[:i] + to)
			}
			rest = rest[i+len(from):]
		}
		l = b.String()
	}
	return l
}

func pathChar(c byte) bool {
	return c == '_' || c == '-' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

// featureLine setzt in einem Intent feature: <name> auf die Kennung; der
// Kommentar dahinter bleibt.
func featureLine(rel, text string, slugs map[string]string) (string, *Change) {
	lines := strings.Split(text, "\n")
	if len(lines) == 0 || strings.TrimRight(lines[0], " \t\r") != "---" {
		return text, nil
	}
	for i := 1; i < len(lines); i++ {
		l := lines[i]
		if strings.TrimRight(l, " \t\r") == "---" {
			break
		}
		m := featureKey.FindStringSubmatch(l)
		if m == nil || intent.IsFeatureID(m[3]) {
			continue
		}
		id := slugs[m[3]]
		if id == "" {
			return text, nil
		}
		n := m[1] + id + m[5]
		lines[i] = n
		return strings.Join(lines, "\n"), &Change{Path: rel, Line: i + 1, Old: strings.TrimSpace(l), New: strings.TrimSpace(n)}
	}
	return text, nil
}

// Text schreibt den Plan lesbar.
func (p *Plan) Text(applied bool) string {
	var b strings.Builder
	if p.Empty() {
		b.WriteString("Nichts zu tun: Alle Features haben eine Kennung, und kein Verweis nennt einen alten Namen.\n")
		return b.String()
	}
	if applied {
		b.WriteString("Umgestellt.\n\n")
	} else {
		b.WriteString("Vorschau – noch nichts geändert.\n\n")
	}
	fmt.Fprintf(&b, "Features mit Kennung (%d):\n", len(p.Renames))
	for _, r := range p.Renames {
		if r.From == r.To {
			fmt.Fprintf(&b, "  %s  %s  (Kopf ergänzt)\n", r.ID, objects.Clean(r.From))
		} else {
			fmt.Fprintf(&b, "  %s  %s → %s\n", r.ID, objects.Clean(r.From), path.Base(objects.Clean(r.To)))
		}
	}
	files := map[string]bool{}
	for _, c := range p.Changes {
		files[c.Path] = true
	}
	fmt.Fprintf(&b, "\nVerweise (%d Stellen in %d Dateien):\n", len(p.Changes), len(files))
	for _, c := range p.Changes {
		fmt.Fprintf(&b, "  %s:%d\n    - %s\n    + %s\n", objects.Clean(c.Path), c.Line, objects.Clean(short(c.Old)), objects.Clean(short(c.New)))
	}
	if applied {
		b.WriteString("\nWeiter: leno validate, dann committen.\n")
		return b.String()
	}
	if len(p.Dirty) > 0 {
		fmt.Fprintf(&b, "\nHinweis: %d offene Änderungen im Repo; vor dem Umstellen committen.\n", len(p.Dirty))
	}
	b.WriteString("\nUmstellen: leno migrate feature-ids --yes\n")
	return b.String()
}

func short(s string) string {
	r := []rune(s)
	if len(r) > 160 {
		return string(r[:157]) + "…"
	}
	return s
}
