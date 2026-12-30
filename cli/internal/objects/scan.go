package objects

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/pytext"
	"github.com/LeonNonnast/leno_plugin/cli/internal/yamlsubset"
)

// HeaderKey ist das Feld im YAML-Kopf, das den Objekttyp einer Datei
// festlegt (ADR-0003, Rangfolge 1). „none“ schließt die Datei aus.
// (Vorschlag, offen: Name des Feldes)
const HeaderKey = "object"

// Context ist der Rahmen eines Scans.
type Context struct {
	Root   string
	Config *intent.Config
	// ConfigText ist der Inhalt von leno.yaml; leer, wenn es keine gibt.
	ConfigText string
	// RepoName ist der Name des Repos: der Ordner des Haupt-Checkouts, auch
	// in einem Worktree (Titel eines Konzepts im Stamm, Feature overview-start).
	RepoName string
}

// repoName liefert den Ordnernamen des Haupt-Checkouts. In einem Worktree
// ist .git eine Datei „gitdir: <haupt>/.git/worktrees/<name>“; dann gilt der
// Ordner über diesem .git, bei einem Bare-Repo („<repo>.git/worktrees/<name>“)
// dessen Name ohne „.git“. Sonst der Name der Wurzel selbst.
func repoName(root string) string {
	abs, err := filepath.Abs(root)
	if err != nil {
		abs = root
	}
	name := filepath.Base(abs)
	raw, err := os.ReadFile(filepath.Join(abs, ".git"))
	if err != nil {
		return name
	}
	line := strings.TrimSpace(strings.SplitN(string(raw), "\n", 2)[0])
	dir, ok := strings.CutPrefix(line, "gitdir:")
	if !ok {
		return name
	}
	dir = filepath.Clean(strings.TrimSpace(dir))
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(abs, dir)
	}
	// <haupt>/.git/worktrees/<name> oder, bei einem Bare-Repo,
	// <repo>.git/worktrees/<name>. Andere Formen (Submodul: .git/modules/…)
	// behalten den Namen der Wurzel.
	if parent := filepath.Dir(dir); filepath.Base(parent) == "worktrees" {
		gitDir := filepath.Dir(parent)
		if filepath.Base(gitDir) == ".git" {
			return filepath.Base(filepath.Dir(gitDir))
		}
		if n := strings.TrimSuffix(filepath.Base(gitDir), ".git"); n != "" && n != "." && n != string(filepath.Separator) {
			return n
		}
	}
	return name
}

// ConfigLine liefert die Zeile eines Schlüssels der obersten Ebene in leno.yaml (0: fehlt).
func (c *Context) ConfigLine(key string) int {
	re := regexp.MustCompile(`^` + regexp.QuoteMeta(key) + `\s*:`)
	for i, l := range strings.Split(c.ConfigText, "\n") {
		if re.MatchString(l) {
			return i + 1
		}
	}
	return 0
}

// Template liefert die Vorlage eines Typs: eine Projektvorlage aus
// leno.yaml (files.<typ>.template) geht der eingebetteten vor.
func (c *Context) Template(typ string) (text, source string, err error) {
	a, ok := Lookup(typ)
	if !ok || a.New == nil {
		return "", "", fmt.Errorf("Für „%s“ gibt es keine Vorlage.", typ)
	}
	if p := c.projectTemplate(typ); p != "" {
		rel, ok := cleanRel(p)
		if !ok {
			return "", "", fmt.Errorf("leno.yaml: files.%s.template „%s“ muss relativ im Repo liegen.", typ, p)
		}
		raw, err := os.ReadFile(filepath.Join(c.Root, filepath.FromSlash(rel)))
		if err != nil {
			return "", "", fmt.Errorf("leno.yaml: Vorlage files.%s.template „%s“ nicht lesbar.", typ, rel)
		}
		return normalize(string(raw)), rel, nil
	}
	return a.New.Template, "", nil
}

// Files liefert den Abschnitt files aus leno.yaml (nil, wenn er fehlt).
func (c *Context) Files() (*yamlsubset.Map, error) {
	if c.ConfigText == "" {
		return nil, nil
	}
	data, err := yamlsubset.Parse(c.ConfigText)
	if err != nil {
		return nil, err
	}
	m, ok := data.(*yamlsubset.Map)
	if !ok || m.Get("files") == nil {
		return nil, nil
	}
	f, ok := m.Get("files").(*yamlsubset.Map)
	if !ok {
		return nil, errors.New("leno.yaml: files muss aus Schlüssel/Wert-Paaren bestehen.")
	}
	return f, nil
}

func (c *Context) projectTemplate(typ string) string {
	f, _ := c.Files()
	if f == nil {
		return ""
	}
	spec, ok := f.Get(typ).(*yamlsubset.Map)
	if !ok {
		return ""
	}
	if s, ok := spec.Get("template").(string); ok {
		return s
	}
	return ""
}

func cleanRel(p string) (string, bool) {
	if p == "" || path.IsAbs(p) || (len(p) >= 2 && p[1] == ':') {
		return "", false
	}
	c := path.Clean(p)
	if c == "." || c == ".." || strings.HasPrefix(c, "../") {
		return "", false
	}
	return c, true
}

func normalize(s string) string { return pytext.UniversalNewlines(pytext.TrimBOM(s)) }

// Open liest Wurzel und leno.yaml. Ohne leno.yaml gelten die Standardwerte;
// eine fehlerhafte leno.yaml ergibt eine Meldung und ebenfalls die Standardwerte.
func Open(root string) (*Context, []Finding) {
	ctx := &Context{Root: root, RepoName: repoName(root)}
	raw, err := os.ReadFile(filepath.Join(root, "leno.yaml"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return withDefaults(ctx), []Finding{{Path: "leno.yaml", Kind: Error, Message: "leno.yaml nicht lesbar: " + err.Error()}}
	}
	ctx.ConfigText = normalize(string(raw))
	cfg, err := intent.ParseConfig(ctx.ConfigText)
	if err != nil {
		return withDefaults(ctx), []Finding{{Path: "leno.yaml", Kind: Error, Message: err.Error()}}
	}
	ctx.Config = cfg
	return ctx, nil
}

func withDefaults(ctx *Context) *Context {
	ctx.Config, _ = intent.ParseConfig("")
	return ctx
}

// Index ist das Ergebnis eines Scans.
type Index struct {
	Ctx       *Context
	Types     []string // Typen mit Adapter zum Auslesen
	Objects   []*Object
	Relations []Relation
	Findings  []Finding
	byKey     map[string]*Object
	byPath    map[string]*Object
	docs      map[string]*Doc
	// claimed: Typen, denen eine Datei zugeordnet ist (bei einem
	// Widerspruch alle passenden); Grundlage für Filter.
	claimed map[string][]string
	// dups: weitere Dateien mit derselben Kennung (<typ>:<id> → Pfade).
	dups map[string][]string
}

// Paths liefert alle Dateien mit dieser Kennung: zuerst die gelesene, dann
// weitere mit derselben Kennung (dafür gibt es je eine Meldung). Leer, wenn
// es das Objekt nicht gibt.
func (ix *Index) Paths(typ, id string) []string {
	o := ix.Get(typ, id)
	if o == nil {
		return nil
	}
	return append([]string{o.Path}, ix.dups[o.Key()]...)
}

// Get liefert ein Objekt nach Typ und ID.
func (ix *Index) Get(typ, id string) *Object { return ix.byKey[typ+":"+id] }

// At liefert das Objekt einer Datei.
func (ix *Index) At(p string) *Object { return ix.byPath[p] }

// Doc liefert die zerlegte Datei eines Objekts.
func (ix *Index) Doc(p string) *Doc { return ix.docs[p] }

// OfType liefert die Objekte eines Typs in Ausgabereihenfolge.
func (ix *Index) OfType(t string) []*Object {
	var out []*Object
	for _, o := range ix.Objects {
		if o.Type == t {
			out = append(out, o)
		}
	}
	return out
}

var skipDirs = map[string]bool{"node_modules": true, "testdata": true, "vendor": true}

// SkipDir meldet, ob ein Ordner beim Durchsuchen ausgelassen wird: versteckte
// Ordner, node_modules, vendor und testdata.
func SkipDir(name string) bool { return strings.HasPrefix(name, ".") || skipDirs[name] }

// markdown liefert alle Markdown-Dateien unter root, sortiert. Versteckte
// Ordner, node_modules, vendor und testdata zählen nicht.
func markdown(root string) ([]string, []Finding) {
	var files []string
	var findings []Finding
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if err != nil {
			findings = append(findings, Finding{Path: rel, Kind: Error, Message: "nicht lesbar: " + err.Error()})
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if p != root && SkipDir(d.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() && strings.HasSuffix(d.Name(), ".md") {
			files = append(files, rel)
		}
		return nil
	})
	sort.Strings(files)
	return files, findings
}

// header liest die Typangabe aus dem YAML-Kopf („“, wenn es keine gibt).
func header(text string) string {
	if !strings.HasPrefix(text, "---\n") {
		return ""
	}
	fm, err := yamlsubset.Frontmatter(text)
	if err != nil {
		return ""
	}
	if v, ok := fm.Get(HeaderKey).(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}

// claim ordnet eine Datei nach der Rangfolge aus ADR-0003 einem Typ zu:
// Kopf, dann leno.yaml, dann Konvention. Passt sie auf einer Stufe zu
// mehreren Typen, wird sie keinem zugeordnet und es gibt eine Meldung.
// names nennt die Typen, zu denen die Datei passt (auch bei einem Widerspruch).
func claim(ctx *Context, rel, text string, readable []*Adapter) (a *Adapter, f *Finding, names []string) {
	if h := header(text); h != "" {
		if h == "none" {
			return nil, nil, nil
		}
		a, ok := Lookup(h)
		if !ok {
			return nil, &Finding{Path: rel, Line: headerLine(text), Kind: Hint, Message: fmt.Sprintf("Objekttyp „%s“ im Kopf ist unbekannt.", h)}, nil
		}
		if a.Read == nil {
			return nil, nil, nil // Typ liest keine einzelnen Dateien: fehlt in der Ausgabe
		}
		return a, nil, []string{a.Type}
	}
	for _, stage := range []func(*Adapter) bool{
		func(a *Adapter) bool { return a.Configured != nil && a.Configured(ctx.Config, rel) },
		func(a *Adapter) bool { return a.Convention != nil && a.Convention(rel) },
	} {
		var hit []*Adapter
		for _, a := range readable {
			if stage(a) {
				hit = append(hit, a)
			}
		}
		if len(hit) == 1 {
			return hit[0], nil, []string{hit[0].Type}
		}
		if len(hit) > 1 {
			names := make([]string, len(hit))
			for i, a := range hit {
				names[i] = a.Type
			}
			return nil, &Finding{Path: rel, Kind: Error, Message: fmt.Sprintf(
				"Datei passt zu mehreren Objekttypen (%s); im Kopf „%s: <typ>“ festlegen.", strings.Join(names, ", "), HeaderKey)}, names
		}
	}
	return nil, nil, nil
}

func headerLine(text string) int {
	for i, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, HeaderKey+":") {
			return i + 1
		}
	}
	return 1
}

// idLine ist die Zeile, an der die Kennung eines Objekts steht: id: im Kopf,
// wenn der Typ sie kennt (Feature), sonst die Zeile des Objekts.
func idLine(o *Object) int {
	if f, ok := o.Fields.(interface{ IDLine() int }); ok && f.IDLine() > 0 {
		return f.IDLine()
	}
	return o.Line
}

// Scan liest das Repo unter root und baut den Index.
func Scan(root string) *Index {
	ctx, findings := Open(root)
	readable := Readable()
	ix := &Index{Ctx: ctx, byKey: map[string]*Object{}, byPath: map[string]*Object{}, docs: map[string]*Doc{}, claimed: map[string][]string{}, dups: map[string][]string{}}
	for _, a := range readable {
		ix.Types = append(ix.Types, a.Type)
	}
	ix.Findings = append(ix.Findings, findings...)
	ix.Findings = append(ix.Findings, configTargets(ctx, readable)...)

	files, walkFindings := markdown(root)
	ix.Findings = append(ix.Findings, walkFindings...)
	put := func(a *Adapter, rel, text string, o *Object) {
		o.Type, o.Path = a.Type, rel
		if prev, dup := ix.byKey[o.Key()]; dup {
			ix.Findings = append(ix.Findings, Finding{Path: rel, Line: idLine(o), Kind: Error,
				Message: fmt.Sprintf("Kennung %s gibt es schon in %s.", o.ID, prev.Path)})
			ix.dups[o.Key()] = append(ix.dups[o.Key()], rel)
			return
		}
		ix.byKey[o.Key()] = o
		ix.byPath[rel] = o
		ix.docs[rel] = ParseDoc(text)
		ix.Objects = append(ix.Objects, o)
	}
	for _, rel := range files {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			ix.Findings = append(ix.Findings, Finding{Path: rel, Kind: Error, Message: "Datei nicht lesbar."})
			// Ohne Text nur Erkennen über leno.yaml oder Konvention.
			if a, _, _ := claim(ctx, rel, "", readable); a != nil && a.Unreadable != nil {
				if o := a.Unreadable(ctx, rel); o != nil {
					put(a, rel, "", o)
				}
			}
			continue
		}
		text := normalize(string(raw))
		a, f, names := claim(ctx, rel, text, readable)
		if len(names) > 0 {
			ix.claimed[rel] = names
		}
		if f != nil {
			ix.Findings = append(ix.Findings, *f)
		}
		if a == nil {
			continue
		}
		o, fs := a.Read(ctx, File{Path: rel, Text: text})
		ix.Findings = append(ix.Findings, fs...)
		if o != nil {
			put(a, rel, text, o)
		}
	}
	for _, a := range readable {
		if a.Discover == nil {
			continue
		}
		objs, rels, fs := a.Discover(ctx)
		for _, o := range objs {
			o.Type = a.Type
			if prev, dup := ix.byKey[o.Key()]; dup {
				ix.Findings = append(ix.Findings, Finding{Path: o.Path, Line: o.Line, Kind: Error,
					Message: fmt.Sprintf("Kennung %s gibt es schon in %s.", o.ID, prev.Path)})
				continue
			}
			ix.byKey[o.Key()] = o
			ix.Objects = append(ix.Objects, o)
		}
		ix.Relations = append(ix.Relations, rels...)
		// Meldungen folgen beim Filter dem Typ, der sie gefunden hat, nicht
		// der Datei: Dieselbe Datei (z. B. CONCEPT.md) kann ein anderer Typ lesen.
		for _, f := range fs {
			f.typ = a.Type
			ix.Findings = append(ix.Findings, f)
		}
	}
	sort.SliceStable(ix.Objects, func(i, j int) bool {
		a, b := ix.Objects[i], ix.Objects[j]
		if a.Type != b.Type {
			return a.Type < b.Type
		}
		return a.Path < b.Path
	})
	for _, a := range readable {
		if a.Link == nil {
			continue
		}
		rels, fs := a.Link(ix)
		ix.Relations = append(ix.Relations, rels...)
		// Eine Meldung zu einer Datei, die keinem Typ zugeordnet ist (z. B.
		// CHANGELOG.md, deren Einträge der Adapter selbst findet), folgt beim
		// Filter dem Typ, der sie gefunden hat.
		for _, f := range fs {
			if len(ix.claimed[f.Path]) == 0 {
				f.typ = a.Type
			}
			ix.Findings = append(ix.Findings, f)
		}
	}
	for _, a := range readable {
		if a.Derive != nil {
			a.Derive(ix)
		}
	}
	direct := map[string]bool{}
	for _, r := range ix.Relations {
		direct[base(r.From)+" "+base(r.To)] = true
	}
	for _, r := range references(ix) {
		if !direct[r.From+" "+r.To] { // schon als feste Beziehung da
			ix.Relations = append(ix.Relations, r)
		}
	}
	sortRelations(ix.Relations)
	SortFindings(ix.Findings)
	return ix
}

// references: Links einer Objektdatei auf die Datei eines anderen Objekts.
func references(ix *Index) []Relation {
	var out []Relation
	for _, o := range ix.Objects {
		if ix.docs[o.Path] == nil || ix.byPath[o.Path] != o {
			continue // selbst gefundenes Objekt, keine eigene Datei
		}
		seen := map[string]bool{}
		for _, l := range Links(o.Path, ix.docs[o.Path]) {
			t := ix.byPath[l.Target]
			if t == nil || t == o || seen[t.Key()] {
				continue
			}
			seen[t.Key()] = true
			out = append(out, Relation{Kind: References, From: o.Key(), To: t.Key()})
		}
	}
	return out
}

// configTargets meldet Pfade aus leno.yaml, die es nicht gibt (nur Schlüssel,
// die in leno.yaml stehen und ein Adapter nutzt). Ein fehlender Ordner ist
// nur ein Hinweis: Ein frisch eingerichtetes Repo hat noch keine Objekte
// (Grenzfall „Kein Objekt eines Typs im Repo“); ebenso ein fehlendes Konzept
// (overview-start, „Repo ohne Konzept“). Eine andere fehlende Datei ist ein Fehler.
func configTargets(ctx *Context, readable []*Adapter) []Finding {
	if ctx.ConfigText == "" {
		return nil
	}
	var out []Finding
	seen := map[string]bool{}
	for _, a := range readable {
		for _, k := range a.ConfigKeys {
			line := ctx.ConfigLine(k)
			if line == 0 || seen[k] {
				continue
			}
			seen[k] = true
			if prob := ctx.Config.PathProblems[k]; prob != "" {
				out = append(out, Finding{Path: "leno.yaml", Line: line, Kind: Error, Message: prob})
				continue
			}
			p := ConfigPath(ctx.Config, k)
			if _, err := os.Stat(filepath.Join(ctx.Root, filepath.FromSlash(p))); err != nil {
				kind := Error
				if strings.HasSuffix(k, "_dir") || k == "concept" || k == "changelog" || k == "architecture" {
					kind = Hint // noch nicht angelegt; Konzept und Architektur mit leno new, Changelog mit dem ersten Eintrag
				}
				out = append(out, Finding{Path: "leno.yaml", Line: line, Kind: kind,
					Message: fmt.Sprintf("%s verweist auf „%s“, das es im Repo nicht gibt.", k, p)})
			}
		}
	}
	return out
}

// ConfigPath liefert den Wert eines Pfadschlüssels aus leno.yaml.
func ConfigPath(c *intent.Config, key string) string {
	switch key {
	case "intents_dir":
		return c.IntentsDir
	case "features_dir":
		return c.FeaturesDir
	case "adr_dir":
		return c.AdrDir
	case "trd_dir":
		return c.TrdDir
	case "concept":
		return c.Concept
	case "changelog":
		return c.Changelog
	case "discovery_dir":
		return c.DiscoveryDir
	case "architecture":
		return c.Architecture
	}
	return ""
}

// InDir meldet, ob p eine Markdown-Datei direkt in dir ist (Name passt zu re, falls gesetzt).
func InDir(p, dir string, re *regexp.Regexp) bool {
	if path.Dir(p) != dir || !strings.HasSuffix(p, ".md") {
		return false
	}
	return re == nil || re.MatchString(path.Base(p))
}

func sortRelations(r []Relation) {
	sort.Slice(r, func(i, j int) bool {
		if r[i].From != r[j].From {
			return r[i].From < r[j].From
		}
		if r[i].Kind != r[j].Kind {
			return r[i].Kind < r[j].Kind
		}
		return r[i].To < r[j].To
	})
}

// SortFindings ordnet Meldungen nach Datei, Zeile und Text.
func SortFindings(f []Finding) {
	sort.SliceStable(f, func(i, j int) bool {
		if f[i].Path != f[j].Path {
			return f[i].Path < f[j].Path
		}
		if f[i].Line != f[j].Line {
			return f[i].Line < f[j].Line
		}
		return f[i].Message < f[j].Message
	})
}
