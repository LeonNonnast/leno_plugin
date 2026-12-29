// Package component ist der Objekttyp Komponente (`component`, Feature
// architecture-view): ein Ordner mit CONCEPT.md oder einem Manifest
// (plugin.json, package.json, go.mod). Der Repo-Stamm ist der Rahmen, keine
// Komponente. Ausgelesen werden Name, Ort, Art, Kinder und Beziehungen; was
// sich nicht ableiten lässt, nennen kind: und uses: im Kopf des Konzepts.
//
// Komponenten sind keine einzelne Markdown-Datei; der Adapter findet sie
// selbst (Discover). Wie die Kinder einer CLI entstehen: ADR-0006.
package component

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	"github.com/LeonNonnast/leno_plugin/cli/internal/pytext"
	"github.com/LeonNonnast/leno_plugin/cli/internal/yamlsubset"
)

// Type ist die Typ-ID.
const Type = "component"

// Arten einer Komponente.
const (
	Client = "client" // Oberfläche: Mod (Hooks-Datei nennt modules, ADR-0006), VS-Code-Erweiterung
	CLI    = "cli"    // go.mod mit Ordner cmd/
	Plugin = "plugin" // plugin.json, dessen Hooks-Datei keine modules nennt
	Other  = "other"  // weder ableitbar noch im Konzept genannt
)

// Kinds sind die Arten, die kind: im Konzeptkopf nennen darf (Vorschlag, offen).
var Kinds = []string{Client, CLI, Plugin, Other}

// Teile, die als Kinder einer Komponente erscheinen.
const (
	PartComponent = "component" // Unterordner, der selbst Komponente ist
	PartCommand   = "command"   // Befehl einer CLI (cmd/<programm>/cmd_<name>.go)
	PartProgram   = "program"   // Programm unter cmd/ ohne Dateien je Befehl
	PartPackage   = "package"   // Paket eines Go-Moduls, das keine CLI ist
)

// Concept ist die Datei, an der eine Komponente ihr Konzept trägt.
const Concept = "CONCEPT.md"

// Manifeste in fester Reihenfolge: Das erste vorhandene bestimmt die Art.
var manifests = []string{".claude-plugin/plugin.json", "plugin.json", "package.json", "go.mod"}

// IsComponentDir meldet, ob der Ordner dir (relativ zum Repo) eine
// Komponente ist: Er hat ein CONCEPT.md oder ein Manifest. So erkennt die
// Architektur, ob eine ARCHITECTURE.md neben einer Komponente liegt.
func IsComponentDir(root, dir string) bool {
	for _, f := range append([]string{Concept}, manifests...) {
		if isFile(filepath.Join(root, filepath.FromSlash(dir), filepath.FromSlash(f))) {
			return true
		}
	}
	return false
}

// buildDirs werden nicht durchsucht (Vorschlag, offen: welche Namen zählen).
var buildDirs = map[string]bool{"dist": true, "build": true, "out": true, "target": true}

func init() {
	objects.Register(&objects.Adapter{
		Type:     Type,
		Label:    "Komponenten",
		Discover: discover,
	})
}

// Child ist ein Kind einer Komponente.
type Child struct {
	Name string `json:"name"`
	Part string `json:"part"`
	// Path ist die Datei als Klickziel; leer, wenn es keine gibt.
	Path string `json:"path"`
	// Component ist die ID, wenn das Kind selbst Komponente ist.
	Component *string `json:"component"`
}

// Fields sind die Angaben einer Komponente im Vertrag.
type Fields struct {
	Kind string `json:"kind"`
	// KindFrom: manifest, concept oder none.
	KindFrom string  `json:"kindFrom"`
	Dir      string  `json:"dir"`
	Concept  *string `json:"concept"`
	Manifest *string `json:"manifest"`
	Parent   *string `json:"parent"`
	Children []Child `json:"children"`
}

// comp ist eine gefundene Komponente während des Auslesens.
type comp struct {
	root      string // Wurzel des Repos (Dateisystem)
	dir       string
	concept   string   // Pfad oder leer
	manifests []string // vorhandene Manifeste in fester Reihenfolge
	obj       *objects.Object
	fields    *Fields
	name      string // Name aus dem Manifest
	module    string // Modulpfad aus go.mod
	pkgName   string // name aus package.json
	deps      []dep  // Abhängigkeiten aus Manifesten
	uses      []use  // uses: aus dem Konzept
	kindLine  int
	kindValue string
	hints     []objects.Finding // Hinweise beim Lesen der Manifeste
}

type dep struct {
	path   string // Ordner relativ zum Repo (file:, replace)
	module string // Modulpfad (go.mod require)
	pkg    string // Paketname (package.json)
}

type use struct {
	value string
	line  int
}

func discover(ctx *objects.Context) ([]*objects.Object, []objects.Relation, []objects.Finding) {
	var findings []objects.Finding
	comps, walk := find(ctx.Root)
	findings = append(findings, walk...)
	byDir := map[string]*comp{}
	for _, c := range comps {
		byDir[c.dir] = c
		findings = append(findings, read(ctx.Root, c)...)
	}
	link(comps, byDir)
	rels, fs := relate(comps, byDir)
	findings = append(findings, fs...)
	out := make([]*objects.Object, len(comps))
	for i, c := range comps {
		out[i] = c.obj
	}
	return out, rels, findings
}

// find liefert die Ordner mit Konzept oder Manifest, nach Pfad sortiert.
func find(root string) ([]*comp, []objects.Finding) {
	var out []*comp
	var findings []objects.Finding
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if err != nil {
			if d != nil && d.IsDir() {
				findings = append(findings, objects.Finding{Path: rel, Kind: objects.Error, Message: "Ordner nicht lesbar: " + err.Error()})
				return fs.SkipDir
			}
			return nil
		}
		if !d.IsDir() {
			return nil
		}
		if p == root {
			return nil // Der Stamm ist der Rahmen, keine Komponente.
		}
		if objects.SkipDir(d.Name()) || buildDirs[d.Name()] {
			return fs.SkipDir
		}
		c := &comp{root: root, dir: rel}
		if isFile(filepath.Join(p, Concept)) {
			c.concept = path.Join(rel, Concept)
		}
		for _, m := range manifests {
			if isFile(filepath.Join(p, filepath.FromSlash(m))) {
				if m == "plugin.json" && len(c.manifests) > 0 && strings.HasSuffix(c.manifests[0], "plugin.json") {
					continue // .claude-plugin/plugin.json geht vor
				}
				c.manifests = append(c.manifests, path.Join(rel, m))
			}
		}
		if c.concept != "" || len(c.manifests) > 0 {
			out = append(out, c)
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].dir < out[j].dir })
	return out, findings
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.Mode().IsRegular()
}

// errOutside: Die Datei liegt (über einen Symlink) außerhalb des Repos. Das
// Ergebnis soll auf jedem Rechner dasselbe sein, deshalb wird sie nicht gelesen.
var errOutside = errors.New("liegt außerhalb des Repos")

func readText(root, rel string) (string, error) {
	p := filepath.Join(root, filepath.FromSlash(rel))
	if !inside(root, p) {
		return "", errOutside
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	return pytext.UniversalNewlines(pytext.TrimBOM(string(b))), nil
}

// inside: p liegt nach Auflösen aller Symlinks unter root. Gibt es p nicht,
// zählt der Pfad selbst (das Lesen scheitert dann ohnehin).
func inside(root, p string) bool {
	r, err := filepath.EvalSymlinks(root)
	if err != nil {
		r = root
	}
	q, err := filepath.EvalSymlinks(p)
	if err != nil {
		q = p
	}
	rel, err := filepath.Rel(r, q)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

var conceptSuffix = regexp.MustCompile(`^(.*?)\s*[–—-]\s*Konzept$`)

// ConceptTitle ist der Titel eines Konzepts: die erste „# “-Überschrift ohne
// „– Konzept“; lautet sie nur „Konzept“, der Ordnername (Feature overview-start).
func ConceptTitle(title, dir string) string {
	if t := conceptName(title); t != "" {
		return t
	}
	return path.Base(dir)
}

// conceptName ist der Name aus der Überschrift eines Konzepts; leer, wenn sie
// nur „Konzept“ lautet. Dann gilt der Name aus dem Manifest, sonst der Ordner.
func conceptName(title string) string {
	t := strings.TrimSpace(title)
	if m := conceptSuffix.FindStringSubmatch(t); m != nil {
		t = strings.TrimSpace(m[1])
	}
	if t == "Konzept" {
		return ""
	}
	return t
}

// read liest Konzept und Manifeste einer Komponente und leitet die Art ab.
func read(root string, c *comp) []objects.Finding {
	var out []objects.Finding
	f := &Fields{Dir: c.dir, Children: []Child{}}
	c.fields = f
	c.obj = &objects.Object{ID: c.dir, Line: 1, Fields: f}
	title, titleLine := "", 0
	if c.concept != "" {
		p := c.concept
		f.Concept = &p
		text, err := readText(root, c.concept)
		if err != nil {
			out = append(out, objects.Finding{Path: c.concept, Kind: objects.Error, Message: "Konzept nicht lesbar."})
		} else {
			d := objects.ParseDoc(text)
			if t := conceptName(d.Title); t != "" {
				title, titleLine = t, d.TitleAt
			}
			out = append(out, c.header(text)...)
		}
	}
	derived := ""
	for i, m := range c.manifests {
		kind, fs := c.manifest(root, m)
		out = append(out, fs...)
		out = append(out, c.hints...)
		c.hints = nil
		if i == 0 {
			p := m
			f.Manifest = &p
			derived = kind
		}
	}
	switch {
	case derived != "":
		f.Kind, f.KindFrom = derived, "manifest"
		if c.kindValue != "" && c.kindValue != derived {
			out = append(out, objects.Finding{Path: c.concept, Line: c.kindLine, Kind: objects.Error, Message: fmt.Sprintf(
				"kind: „%s“ widerspricht der Art „%s“ aus %s; es gilt „%s“.", c.kindValue, derived, path.Base(*f.Manifest), derived)})
		}
	case c.kindValue != "" && known(c.kindValue):
		f.Kind, f.KindFrom = c.kindValue, "concept"
	default:
		f.Kind, f.KindFrom = Other, "none"
	}
	if c.kindValue != "" && !known(c.kindValue) {
		out = append(out, objects.Finding{Path: c.concept, Line: c.kindLine, Kind: objects.Error, Message: fmt.Sprintf(
			"kind: „%s“ ist keine bekannte Art; möglich: %s.", c.kindValue, strings.Join(Kinds, ", "))})
	}
	if f.Kind == Client && c.concept == "" {
		out = append(out, objects.Finding{Path: c.manifests[0], Kind: objects.Hint, Message: fmt.Sprintf(
			"Client „%s“ hat kein Konzept; ohne CONCEPT.md fehlt, was er nutzt (uses:).", c.dir)})
	}
	switch {
	case title != "":
		c.obj.Title, c.obj.Line = title, titleLine
	case c.name != "":
		c.obj.Title = c.name
	default:
		c.obj.Title = path.Base(c.dir)
	}
	if c.concept != "" {
		c.obj.Path = c.concept
	} else {
		c.obj.Path = c.manifests[0]
		c.obj.Line = 1
	}
	return out
}

func known(k string) bool {
	for _, x := range Kinds {
		if x == k {
			return true
		}
	}
	return false
}

// header liest kind: und uses: aus dem Kopf des Konzepts.
func (c *comp) header(text string) []objects.Finding {
	if !strings.HasPrefix(text, "---\n") {
		return nil
	}
	fm, err := yamlsubset.Frontmatter(text)
	if err != nil {
		return []objects.Finding{{Path: c.concept, Line: 1, Kind: objects.Error, Message: "Kopf des Konzepts nicht lesbar: " + err.Error()}}
	}
	lines := headLines(text)
	var out []objects.Finding
	if v := fm.Get("kind"); v != nil {
		s, ok := v.(string)
		c.kindLine = keyLine(lines, "kind")
		if !ok || strings.TrimSpace(s) == "" {
			out = append(out, objects.Finding{Path: c.concept, Line: c.kindLine, Kind: objects.Error, Message: "kind: muss eine Art nennen, z. B. „kind: client“."})
		} else {
			c.kindValue = strings.TrimSpace(s)
		}
	}
	if v := fm.Get("uses"); v != nil {
		at := keyLine(lines, "uses")
		var vals []any
		switch x := v.(type) {
		case string:
			vals = []any{x}
		case []any:
			vals = x
		default:
			out = append(out, objects.Finding{Path: c.concept, Line: at, Kind: objects.Error, Message: "uses: muss eine Liste von Komponenten sein, z. B. „uses: [cli]“."})
		}
		for _, x := range vals {
			s, ok := x.(string)
			if !ok || strings.TrimSpace(s) == "" {
				out = append(out, objects.Finding{Path: c.concept, Line: at, Kind: objects.Error, Message: "uses: enthält einen leeren oder unlesbaren Eintrag."})
				continue
			}
			s = strings.TrimSpace(s)
			c.uses = append(c.uses, use{value: s, line: itemLine(lines, at, s)})
		}
	}
	return out
}

// headLines liefert die Zeilen des Kopfes (Index 0 = Zeile 1 der Datei).
func headLines(text string) []string {
	lines := strings.Split(text, "\n")
	for i := 1; i < len(lines); i++ {
		if strings.TrimRight(lines[i], " \t") == "---" {
			return lines[:i]
		}
	}
	return nil
}

func keyLine(lines []string, key string) int {
	for i, l := range lines {
		if strings.HasPrefix(l, key+":") {
			return i + 1
		}
	}
	return 1
}

// itemLine sucht einen Listeneintrag unter der Zeile at (Blockliste); sonst at.
func itemLine(lines []string, at int, item string) int {
	for i := at; i < len(lines); i++ {
		l := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(l, "-") {
			break
		}
		v := strings.Trim(strings.TrimSpace(strings.TrimPrefix(l, "-")), `"'`)
		if v == item {
			return i + 1
		}
	}
	return at
}

// manifest liest ein Manifest: Name, Abhängigkeiten und die Art, die es ergibt
// ("" = nicht ableitbar). Ein unlesbares Manifest ergibt eine Meldung und nichts sonst.
func (c *comp) manifest(root, rel string) (string, []objects.Finding) {
	text, err := readText(root, rel)
	if err != nil {
		return "", []objects.Finding{{Path: rel, Kind: objects.Error, Message: "Manifest nicht lesbar."}}
	}
	bad := func(err error) []objects.Finding {
		return []objects.Finding{{Path: rel, Kind: objects.Error, Message: "Manifest nicht lesbar: " + err.Error()}}
	}
	switch path.Base(rel) {
	case "plugin.json":
		var m struct {
			Name  string `json:"name"`
			Hooks any    `json:"hooks"`
		}
		if err := json.Unmarshal([]byte(text), &m); err != nil {
			return "", bad(err)
		}
		c.setName(m.Name)
		if c.mod(root, rel, m.Hooks) {
			return Client, nil
		}
		return Plugin, nil
	case "package.json":
		// Jedes Feld für sich: Ein Wert vom falschen Typ (npm warnt dort nur)
		// soll weder Name noch engines.vscode kosten.
		var m map[string]json.RawMessage
		if err := json.Unmarshal([]byte(text), &m); err != nil {
			return "", bad(err)
		}
		str := func(k string) string {
			var s string
			_ = json.Unmarshal(m[k], &s)
			return strings.TrimSpace(s)
		}
		c.pkgName = str("name")
		c.setName(str("displayName"))
		c.setName(c.pkgName)
		for _, k := range []string{"dependencies", "devDependencies", "peerDependencies", "optionalDependencies"} {
			var deps map[string]any
			_ = json.Unmarshal(m[k], &deps)
			for name, x := range deps {
				v, _ := x.(string)
				d := dep{pkg: name}
				for _, pre := range []string{"file:", "link:"} {
					if strings.HasPrefix(v, pre) {
						d.path = path.Clean(path.Join(c.dir, strings.TrimPrefix(v, pre)))
					}
				}
				c.deps = append(c.deps, d)
			}
		}
		var engines map[string]any
		_ = json.Unmarshal(m["engines"], &engines)
		if v, ok := engines["vscode"].(string); ok && v != "" {
			return Client, nil
		}
		return "", nil
	case "go.mod":
		c.goMod(text)
		if st, err := os.Stat(filepath.Join(root, filepath.FromSlash(c.dir), "cmd")); err == nil && st.IsDir() {
			return CLI, nil
		}
		return "", nil
	}
	return "", nil
}

func (c *comp) setName(n string) {
	if c.name == "" && strings.TrimSpace(n) != "" {
		c.name = strings.TrimSpace(n)
	}
}

// pluginRoot steht in plugin.json für den Ordner des Plugins.
const pluginRoot = "${CLAUDE_PLUGIN_ROOT}"

// mod: Die Hooks eines Plugins laden Module für die Oberfläche (Mod). Erkannt
// wird ein Mod am Schlüssel modules mit mindestens einem Eintrag (ADR-0006).
// hooks in plugin.json ist ein Pfad, eine Liste von Pfaden oder die Hooks
// selbst; ohne Angabe gilt hooks/hooks.json. Pfade außerhalb des Plugins oder
// nicht lesbare Angaben ergeben einen Hinweis; das Plugin gilt dann als plugin.
func (c *comp) mod(root, manifest string, hooks any) bool {
	hint := func(msg string) {
		c.hints = append(c.hints, objects.Finding{Path: manifest, Kind: objects.Hint, Message: msg + " Die Art gilt als „plugin“, solange nichts anderes erkennbar ist."})
	}
	var files []string
	switch h := hooks.(type) {
	case nil:
		def := path.Join(c.dir, "hooks", "hooks.json")
		return isFile(filepath.Join(root, filepath.FromSlash(def))) && modules(root, def, hint)
	case map[string]any:
		return hasModules(h)
	case string:
		files = []string{h}
	case []any:
		for _, x := range h {
			s, ok := x.(string)
			if !ok {
				hint("hooks: enthält einen Eintrag, der kein Pfad ist.")
				continue
			}
			files = append(files, s)
		}
	default:
		hint("hooks: ist weder Pfad noch Liste noch Hooks.")
		return false
	}
	for _, s := range files {
		s = strings.TrimSpace(s)
		if strings.HasPrefix(s, pluginRoot) {
			s = "." + strings.TrimPrefix(s, pluginRoot)
		}
		rel := path.Clean(path.Join(c.dir, s))
		if s == "" || path.IsAbs(s) || (rel != c.dir && !strings.HasPrefix(rel, c.dir+"/")) {
			hint(fmt.Sprintf("hooks: „%s“ liegt außerhalb des Plugins und wird nicht gelesen.", s))
			continue
		}
		if modules(root, rel, hint) {
			return true
		}
	}
	return false
}

// modules liest eine Hooks-Datei und meldet, wenn sie nicht lesbar ist.
func modules(root, rel string, hint func(string)) bool {
	text, err := readText(root, rel)
	if err != nil {
		hint(fmt.Sprintf("Hooks-Datei %s nicht lesbar.", rel))
		return false
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(text), &m); err != nil {
		hint(fmt.Sprintf("Hooks-Datei %s nicht lesbar: %v.", rel, err))
		return false
	}
	return hasModules(m)
}

func hasModules(m map[string]any) bool {
	l, ok := m["modules"].([]any)
	return ok && len(l) > 0
}

var (
	moduleRE  = regexp.MustCompile(`^module\s+(\S+)`)
	requireRE = regexp.MustCompile(`^(?:require\s+)?(\S+)\s+v\S+`)
	replaceRE = regexp.MustCompile(`^(?:replace\s+)?(\S+)(?:\s+v\S+)?\s+=>\s+(\S+)`)
)

// goMod liest Modulpfad, require und lokale replace aus go.mod.
func (c *comp) goMod(text string) {
	block := ""
	for _, raw := range strings.Split(text, "\n") {
		l := strings.TrimSpace(raw)
		if i := strings.Index(l, "//"); i >= 0 {
			l = strings.TrimSpace(l[:i])
		}
		switch {
		case l == "":
			continue
		case l == ")":
			block = ""
			continue
		case strings.HasSuffix(l, "("):
			block = strings.TrimSpace(strings.TrimSuffix(l, "("))
			continue
		}
		if m := moduleRE.FindStringSubmatch(l); m != nil && block == "" {
			c.module = m[1]
			c.setName(path.Base(m[1]))
			continue
		}
		if block == "replace" || strings.HasPrefix(l, "replace ") {
			if m := replaceRE.FindStringSubmatch(l); m != nil && (strings.HasPrefix(m[2], "./") || strings.HasPrefix(m[2], "../")) {
				c.deps = append(c.deps, dep{path: path.Clean(path.Join(c.dir, m[2]))})
			}
			continue
		}
		if block == "require" || strings.HasPrefix(l, "require ") {
			if m := requireRE.FindStringSubmatch(l); m != nil {
				c.deps = append(c.deps, dep{module: m[1]})
			}
		}
	}
}

// link setzt Eltern und Kinder: Unterkomponenten, dazu Befehle oder Pakete.
func link(comps []*comp, byDir map[string]*comp) {
	for _, c := range comps {
		for d := path.Dir(c.dir); d != "."; d = path.Dir(d) {
			if p := byDir[d]; p != nil {
				id := p.dir
				c.fields.Parent = &id
				id2 := c.dir
				p.fields.Children = append(p.fields.Children, Child{Name: c.obj.Title, Part: PartComponent, Path: c.obj.Path, Component: &id2})
				break
			}
		}
	}
	for _, c := range comps {
		if c.module == "" {
			continue
		}
		if c.fields.Kind == CLI {
			c.fields.Children = append(c.fields.Children, commands(c)...)
		} else {
			c.fields.Children = append(c.fields.Children, packages(c, byDir)...)
		}
	}
}

var cmdFileRE = regexp.MustCompile(`^cmd_([a-z0-9][a-z0-9_-]*)\.go$`)

// commands liefert die Befehle einer CLI (ADR-0006): je Programm unter cmd/
// die Dateien cmd_<name>.go; ein Programm ohne solche Dateien ist selbst ein Kind.
func commands(c *comp) []Child {
	base := filepath.Join(c.root, filepath.FromSlash(c.dir), "cmd")
	progs, err := os.ReadDir(base)
	if err != nil {
		return nil
	}
	var out []Child
	for _, p := range progs {
		if !p.IsDir() || objects.SkipDir(p.Name()) {
			continue
		}
		files, _ := os.ReadDir(filepath.Join(base, p.Name()))
		var cmds []Child
		hasMain := false
		for _, f := range files {
			if f.IsDir() {
				continue
			}
			if f.Name() == "main.go" {
				hasMain = true
			}
			if m := cmdFileRE.FindStringSubmatch(f.Name()); m != nil && !strings.HasSuffix(f.Name(), "_test.go") {
				cmds = append(cmds, Child{Name: m[1], Part: PartCommand, Path: path.Join(c.dir, "cmd", p.Name(), f.Name())})
			}
		}
		if len(cmds) == 0 {
			ch := Child{Name: p.Name(), Part: PartProgram}
			if hasMain {
				ch.Path = path.Join(c.dir, "cmd", p.Name(), "main.go")
			}
			cmds = []Child{ch}
		}
		out = append(out, cmds...)
	}
	return out
}

// packages liefert die Pakete eines Go-Moduls: Ordner mit Go-Dateien (ohne
// Tests), ohne Unterkomponenten und ausgelassene Ordner.
func packages(c *comp, byDir map[string]*comp) []Child {
	root := c.root
	base := filepath.Join(root, filepath.FromSlash(c.dir))
	var out []Child
	_ = filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if p != base && (objects.SkipDir(d.Name()) || buildDirs[d.Name()] || byDir[rel] != nil) {
			return fs.SkipDir
		}
		files, _ := os.ReadDir(p)
		for _, f := range files {
			if !f.IsDir() && strings.HasSuffix(f.Name(), ".go") && !strings.HasSuffix(f.Name(), "_test.go") {
				name, _ := filepath.Rel(base, p)
				name = filepath.ToSlash(name)
				if name == "." {
					name = path.Base(c.module)
				}
				out = append(out, Child{Name: name, Part: PartPackage, Path: path.Join(rel, f.Name())})
				break
			}
		}
		return nil
	})
	return out
}

// relate baut die Beziehungen: zuerst aus Manifesten, dann aus uses:.
func relate(comps []*comp, byDir map[string]*comp) ([]objects.Relation, []objects.Finding) {
	var rels []objects.Relation
	var out []objects.Finding
	byModule, byPkg, byTitle := map[string]*comp{}, map[string]*comp{}, map[string][]*comp{}
	for _, c := range comps {
		if c.module != "" {
			byModule[c.module] = c
		}
		if c.pkgName != "" {
			byPkg[c.pkgName] = c
		}
		byTitle[c.obj.Title] = append(byTitle[c.obj.Title], c)
	}
	key := func(c *comp) string { return Type + ":" + c.dir }
	for _, c := range comps {
		derived := map[string]bool{}
		for _, d := range c.deps {
			var t *comp
			switch {
			case d.path != "":
				t = byDir[d.path]
			case d.module != "":
				t = byModule[d.module]
			}
			if t == nil && d.pkg != "" {
				t = byPkg[d.pkg]
			}
			if t == nil || t == c || derived[t.dir] {
				continue
			}
			derived[t.dir] = true
			rels = append(rels, objects.Relation{Kind: objects.Uses, From: key(c), To: key(t)})
		}
		named := map[string]bool{}
		for _, u := range c.uses {
			t := resolve(c, u.value, byDir, byTitle)
			switch {
			case t == nil:
				out = append(out, objects.Finding{Path: c.concept, Line: u.line, Kind: objects.Error, Message: fmt.Sprintf(
					"uses: nennt „%s“; eine solche Komponente gibt es nicht (Ordner relativ zum Repo, z. B. „cli“).", u.value)})
			case t == c:
				out = append(out, objects.Finding{Path: c.concept, Line: u.line, Kind: objects.Error, Message: "uses: nennt die Komponente selbst."})
			case derived[t.dir]:
				out = append(out, objects.Finding{Path: c.concept, Line: u.line, Kind: objects.Hint, Message: fmt.Sprintf(
					"uses: „%s“ steht schon im Manifest; der Eintrag kann entfallen.", u.value)})
			case named[t.dir]:
				out = append(out, objects.Finding{Path: c.concept, Line: u.line, Kind: objects.Hint, Message: fmt.Sprintf("uses: nennt „%s“ doppelt.", u.value)})
			default:
				named[t.dir] = true
				rels = append(rels, objects.Relation{Kind: objects.Uses, From: key(c), To: key(t)})
			}
		}
	}
	return rels, out
}

// resolve findet die Komponente zu einem Eintrag in uses: Ordner relativ zum
// Repo, sonst relativ zum Ordner des Konzepts, sonst ein eindeutiger Name
// (Vorschlag, offen: Form von uses:).
func resolve(c *comp, v string, byDir map[string]*comp, byTitle map[string][]*comp) *comp {
	v = strings.TrimSuffix(v, "/")
	if t := byDir[path.Clean(strings.TrimPrefix(v, "./"))]; t != nil && !strings.HasPrefix(v, "../") && !strings.HasPrefix(v, "./") {
		return t
	}
	if t := byDir[path.Clean(path.Join(c.dir, v))]; t != nil {
		return t
	}
	if ts := byTitle[v]; len(ts) == 1 {
		return ts[0]
	}
	return nil
}

// IsMod meldet, ob das Plugin im Ordner dir (relativ zu root, mit /) ein Mod
// ist, nach derselben Regel wie die Art „client“ (ADR-0006). leno install
// richtet Mods nur für Claude Code ein (Feature installation).
func IsMod(root, dir string) bool {
	dir = path.Clean(dir)
	rel := path.Join(dir, ".claude-plugin", "plugin.json")
	text, err := readText(root, rel)
	if err != nil {
		return false
	}
	var m struct {
		Hooks any `json:"hooks"`
	}
	if json.Unmarshal([]byte(text), &m) != nil {
		return false
	}
	c := &comp{root: root, dir: dir}
	return c.mod(root, rel, m.Hooks)
}
