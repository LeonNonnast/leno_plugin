// Package workflows liest die Abläufe des Workflow-Builders (Feature
// workflow-builder, ADR-0007): Standard-Abläufe aus dem Leno Guide (in leno
// eingebettet) und repo-eigene aus docs/workflows bzw. workflows_dir in
// leno.yaml. Ein repo-eigener Ablauf mit gleichem Namen ersetzt den
// Standard; ist er fehlerhaft, gibt es eine Meldung mit Datei und Zeile, und
// der Standard bleibt nutzbar.
//
// Nicht zu verwechseln mit internal/workflow (Arbeitsweise Intent → Task →
// Commit).
package workflows

import (
	"embed"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	"github.com/LeonNonnast/leno_plugin/cli/internal/pytext"
	"github.com/LeonNonnast/leno_plugin/cli/internal/textsafe"
	"github.com/LeonNonnast/leno_plugin/cli/internal/yamlsubset"
)

// Format ist die Kennung des Vertrags von `leno workflows --json`.
const Format = "leno.workflows/1"

// Herkunft eines Ablaufs.
const (
	OriginGuide = "leno-guide"
	OriginRepo  = "repo"
)

// StdDir ist der Ort der Standard-Abläufe im Repo des Marketplace; Pfade der
// Standard-Abläufe beginnen damit.
const StdDir = "leno-guide/workflows"

// DefaultDir ist der Ort repo-eigener Abläufe ohne workflows_dir.
const DefaultDir = "docs/workflows"

// Dateien in einem Ablauf-Ordner, die keine Abläufe sind.
const (
	readmeFile     = "README.md"
	guardrailsFile = "guardrails.md"
)

//go:embed std/*.md
var std embed.FS

// Arten der Felder.
const (
	KindLine      = "line"
	KindText      = "text"
	KindChoice    = "choice"
	KindFeature   = "feature"
	KindIntent    = "intent"
	KindTask      = "task"
	KindNote      = "note" // Eintrag im Eingang (Feature inbox)
	KindExecution = "execution"
	KindBranch    = "branch"
)

// Kinds sind alle Arten in der Reihenfolge der Beschreibung.
var Kinds = []string{KindLine, KindText, KindChoice, KindFeature, KindIntent, KindTask, KindNote, KindExecution, KindBranch}

// Schritte im Mod.
const (
	StepSelect    = "select"
	StepKind      = "kind"
	StepExecution = "execution"
	StepFinish    = "finish"
)

// Steps sind die Schritte mit Feldern in ihrer Reihenfolge.
var Steps = []string{StepSelect, StepKind, StepExecution, StepFinish}

// Werte der Art execution.
const (
	ExecSelf      = "self"
	ExecSubagents = "subagents"
)

// Option ist eine Möglichkeit eines Auswahlfelds.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Field ist ein Feld eines Ablaufs.
type Field struct {
	Name     string   `json:"name"`
	Label    string   `json:"label"`
	Kind     string   `json:"kind"`
	Step     string   `json:"step"`
	Required bool     `json:"required"`
	Multiple bool     `json:"multiple"`
	Default  string   `json:"default"`
	Options  []Option `json:"options"`
	// Hint sagt, warum ein Auswahlfeld keine Möglichkeiten hat.
	Hint string `json:"hint"`
	// ImplementsOn: Werte eines Felds der Art choice, bei denen ein Ablauf mit
	// implements: true etwas umsetzt; bei anderen Werten entfallen Abschluss und
	// „fertig“-Leitplanke. Leer heißt: der Wert ändert daran nichts.
	ImplementsOn []string `json:"-"`
}

// Workflow ist ein gelesener Ablauf.
type Workflow struct {
	Name        string   `json:"name"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Origin      string   `json:"origin"`
	Path        string   `json:"path"`
	Implements  bool     `json:"implements"`
	Release     bool     `json:"release"`
	Fields      []Field  `json:"fields"`
	Skills      []string `json:"skills"`
	Objects     []string `json:"objects"`
	// Replaces: ein repo-eigener Ablauf ersetzt den Standard gleichen Namens.
	Replaces bool `json:"replaces"`

	Order int    `json:"-"`
	Body  string `json:"-"`
	// hasOrder: order steht im Kopf; sonst übernimmt ein Ersatz die Stelle des Standards.
	hasOrder bool
}

// Field liefert das Feld mit diesem Namen.
func (w *Workflow) Field(name string) *Field {
	for i := range w.Fields {
		if w.Fields[i].Name == name {
			return &w.Fields[i]
		}
	}
	return nil
}

// Finding ist eine Prüfmeldung zu einer Ablauf-Datei.
type Finding struct {
	Path    string `json:"path"`
	Line    int    `json:"line"`
	Kind    string `json:"kind"`
	Message string `json:"message"`
}

var (
	nameRE        = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	fieldNameRE   = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	placeholderRE = regexp.MustCompile(`\{\{([^{}]*)\}\}`)
	skillNameRE   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]*$`)
	headRE        = regexp.MustCompile(`(?s)\A---[ \t]*\n(.*?)\n---[ \t]*(?:\n|\z)`)
)

var (
	headKeys  = []string{"title", "description", "order", "implements", "fields", "skills", "objects"}
	fieldKeys = []string{"name", "label", "kind", "step", "required", "multiple", "default", "options", "implements"}
)

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// lineOf liefert die Zeile (ab 1), in der text zuerst vorkommt; sonst def.
func lineOf(file, text string, def int) int {
	if text == "" {
		return def
	}
	for i, l := range strings.Split(file, "\n") {
		if strings.Contains(l, text) {
			return i + 1
		}
	}
	return def
}

// quoted holt den Text in „…“ aus einer Meldung von yamlsubset.
func quoted(msg string) string {
	a := strings.Index(msg, "„")
	b := strings.LastIndex(msg, "“")
	if a < 0 || b <= a {
		return ""
	}
	return msg[a+len("„") : b]
}

func boolOf(v any) (bool, bool) {
	switch v {
	case nil:
		return false, true
	case "true", "yes", "ja":
		return true, true
	case "false", "no", "nein":
		return false, true
	}
	return false, false
}

func strList(v any) ([]string, bool) {
	switch x := v.(type) {
	case nil:
		return nil, true
	case []any:
		out := make([]string, 0, len(x))
		for _, e := range x {
			s, ok := e.(string)
			if !ok {
				return nil, false
			}
			out = append(out, s)
		}
		return out, true
	}
	return nil, false
}

// Parse liest eine Ablauf-Datei. name ist der Dateiname ohne .md, rel der
// Pfad für Meldungen. Fehler machen den Ablauf unbrauchbar (nil).
func Parse(name, rel, text string) (*Workflow, []Finding) {
	text = pytext.UniversalNewlines(pytext.TrimBOM(text))
	var out []Finding
	bad := func(line int, format string, a ...any) {
		out = append(out, Finding{Path: rel, Line: line, Kind: objects.Error, Message: fmt.Sprintf(format, a...)})
	}
	if !nameRE.MatchString(name) {
		bad(1, "Der Dateiname „%s“ taugt nicht als Name eines Ablaufs: nur Kleinbuchstaben, Ziffern und Bindestriche.", name)
		return nil, out
	}
	m := headRE.FindStringSubmatchIndex(text)
	if m == nil {
		bad(1, "Kein Kopf zwischen zwei „---“-Zeilen gefunden.")
		return nil, out
	}
	head := text[m[2]:m[3]]
	body := text[m[1]:]
	bodyLine := strings.Count(text[:m[1]], "\n") + 1
	data, err := yamlsubset.Parse(head)
	if err != nil {
		bad(lineOf(text, quoted(err.Error()), 1), "Kopf nicht lesbar: %s", err)
		return nil, out
	}
	h, ok := data.(*yamlsubset.Map)
	if !ok {
		bad(1, "Der Kopf muss aus Schlüssel/Wert-Paaren bestehen.")
		return nil, out
	}
	keyLine := func(k string) int { return lineOf(text, k+":", 1) }
	w := &Workflow{Name: name, Path: rel, Release: name == "release", Order: 1000}
	for _, k := range h.Keys() {
		if !contains(headKeys, k) {
			bad(keyLine(k), "Unbekannte Angabe „%s“ im Kopf; erlaubt sind %s.", k, strings.Join(headKeys, ", "))
		}
	}
	str := func(k string, required bool) string {
		v := h.Get(k)
		s, ok := v.(string)
		if v != nil && !ok {
			bad(keyLine(k), "„%s“ muss ein Text sein.", k)
		}
		if required && strings.TrimSpace(s) == "" {
			bad(1, "„%s“ fehlt im Kopf.", k)
		}
		return strings.TrimSpace(s)
	}
	w.Title = str("title", true)
	w.Description = str("description", true)
	if v := h.Get("order"); v != nil {
		n, err := strconv.Atoi(yamlsubset.Str(v))
		if err != nil || n < 0 {
			bad(keyLine("order"), "„order“ muss eine ganze Zahl ab 0 sein.")
		}
		w.Order, w.hasOrder = n, true
	}
	var isOK bool
	if w.Implements, isOK = boolOf(h.Get("implements")); !isOK {
		bad(keyLine("implements"), "„implements“ muss true oder false sein.")
	}
	if !h.Has("implements") {
		bad(1, "„implements“ fehlt im Kopf: Setzt der Ablauf etwas um (true) oder nicht (false)?")
	}
	if w.Skills, isOK = strList(h.Get("skills")); !isOK {
		bad(keyLine("skills"), "„skills“ muss eine Liste von Namen sein.")
	}
	for _, s := range w.Skills {
		if !skillNameRE.MatchString(s) {
			bad(lineOf(text, s, keyLine("skills")), "Skill „%s“: kein gültiger Name.", s)
		}
	}
	if w.Objects, isOK = strList(h.Get("objects")); !isOK {
		bad(keyLine("objects"), "„objects“ muss eine Liste von Dateien sein.")
	}
	for _, o := range w.Objects {
		if _, err := CleanObject(o); err != nil {
			bad(lineOf(text, o, keyLine("objects")), "%s", err)
		}
	}
	if w.Skills == nil {
		w.Skills = []string{}
	}
	if w.Objects == nil {
		w.Objects = []string{}
	}
	w.Fields = parseFields(h.Get("fields"), text, keyLine("fields"), bad)
	// Platzhalter im Text: nur Felder des Ablaufs.
	for i, l := range strings.Split(body, "\n") {
		for _, p := range placeholderRE.FindAllStringSubmatch(l, -1) {
			if w.Field(strings.TrimSpace(p[1])) == nil {
				bad(bodyLine+i, "Platzhalter {{%s}} ist kein Feld des Ablaufs.", p[1])
			}
		}
	}
	// Steuer- und Richtungszeichen aus dem Text des Ablaufs, wie bei den Werten.
	w.Body = strings.TrimSpace(cleanText(body, true))
	if w.Body == "" {
		bad(bodyLine, "Der Text des Prompts fehlt unter dem Kopf.")
	}
	if len(out) > 0 {
		return nil, out
	}
	return w, nil
}

func parseFields(v any, text string, at int, bad func(int, string, ...any)) []Field {
	fields := []Field{}
	if v == nil {
		return fields
	}
	list, ok := v.([]any)
	if !ok {
		bad(at, "„fields“ muss eine Liste von Feldern sein.")
		return fields
	}
	seen := map[string]bool{}
	for _, item := range list {
		m, ok := item.(*yamlsubset.Map)
		if !ok {
			bad(at, "Jedes Feld braucht name, label und kind.")
			continue
		}
		name, _ := m.Get("name").(string)
		line := at
		if name != "" {
			line = lineOf(text, "name: "+name, at)
		}
		for _, k := range m.Keys() {
			if !contains(fieldKeys, k) {
				bad(line, "Feld „%s“: unbekannte Angabe „%s“; erlaubt sind %s.", name, k, strings.Join(fieldKeys, ", "))
			}
		}
		if !fieldNameRE.MatchString(name) {
			bad(line, "Feld „%s“: Name nur aus Kleinbuchstaben, Ziffern und _ (Platzhalter {{name}}).", name)
			continue
		}
		if seen[name] {
			bad(line, "Feld „%s“ gibt es doppelt.", name)
			continue
		}
		seen[name] = true
		f := Field{Name: name, Options: []Option{}}
		f.Label, _ = m.Get("label").(string)
		if strings.TrimSpace(f.Label) == "" {
			bad(line, "Feld „%s“: label fehlt.", name)
		}
		f.Kind, _ = m.Get("kind").(string)
		if !contains(Kinds, f.Kind) {
			bad(line, "Feld „%s“: Art „%s“ unbekannt; erlaubt sind %s.", name, f.Kind, strings.Join(Kinds, ", "))
			continue
		}
		f.Step, _ = m.Get("step").(string)
		if f.Step == "" {
			f.Step = defaultStep(f.Kind)
		} else if !contains(Steps, f.Step) {
			bad(line, "Feld „%s“: Schritt „%s“ unbekannt; erlaubt sind %s.", name, f.Step, strings.Join(Steps, ", "))
		}
		var isOK bool
		if f.Required, isOK = boolOf(m.Get("required")); !isOK {
			bad(line, "Feld „%s“: required muss true oder false sein.", name)
		}
		if f.Multiple, isOK = boolOf(m.Get("multiple")); !isOK {
			bad(line, "Feld „%s“: multiple muss true oder false sein.", name)
		}
		if f.Multiple && !isSelection(f.Kind) {
			bad(line, "Feld „%s“: multiple gibt es nur bei feature, intent und task.", name)
		}
		if d := m.Get("default"); d != nil {
			s, ok := d.(string)
			if !ok {
				bad(line, "Feld „%s“: default muss ein Text sein.", name)
			}
			f.Default = s
		}
		opts, isOK := strList(m.Get("options"))
		if !isOK {
			bad(line, "Feld „%s“: options muss eine Liste sein.", name)
		}
		switch {
		case f.Kind == KindChoice && len(opts) == 0:
			bad(line, "Feld „%s“: Art choice braucht options.", name)
		case f.Kind != KindChoice && len(opts) > 0:
			bad(line, "Feld „%s“: options gibt es nur bei der Art choice.", name)
		}
		for _, o := range opts {
			f.Options = append(f.Options, Option{Value: o, Label: o})
		}
		if f.Kind == KindExecution {
			f.Options = []Option{{ExecSelf, "selbst"}, {ExecSubagents, "über Subagenten (Umsetzung, Test, Review, Doku getrennt)"}}
		}
		if f.ImplementsOn, isOK = strList(m.Get("implements")); !isOK {
			bad(line, "Feld „%s“: implements muss eine Liste von Möglichkeiten sein.", name)
		}
		if len(f.ImplementsOn) > 0 && f.Kind != KindChoice {
			bad(line, "Feld „%s“: implements gibt es nur bei der Art choice.", name)
		}
		for _, v := range f.ImplementsOn {
			if f.Kind == KindChoice && !hasOption(f.Options, v) {
				bad(line, "Feld „%s“: implements „%s“ ist keine der Möglichkeiten.", name, v)
			}
		}
		if f.Default != "" && len(f.Options) > 0 && !hasOption(f.Options, f.Default) {
			bad(line, "Feld „%s“: default „%s“ ist keine der Möglichkeiten.", name, f.Default)
		}
		fields = append(fields, f)
	}
	return fields
}

func defaultStep(kind string) string {
	switch kind {
	case KindExecution:
		return StepExecution
	case KindBranch:
		return StepFinish
	}
	return StepSelect
}

func isSelection(kind string) bool {
	return kind == KindFeature || kind == KindIntent || kind == KindTask || kind == KindNote
}

func hasOption(opts []Option, v string) bool {
	for _, o := range opts {
		if o.Value == v {
			return true
		}
	}
	return false
}

// CleanObject prüft eine Datei für den Kontext: relativ im Repo, ohne
// Leerraum und Steuerzeichen (sonst trägt der Verweis @Datei nicht).
func CleanObject(p string) (string, error) {
	bad := fmt.Errorf("Datei „%s“: nur relative Pfade im Repo, ohne Leerzeichen und ohne „..“.", cleanText(p, false))
	if p == "" || path.IsAbs(p) || (len(p) >= 2 && p[1] == ':') || strings.ContainsAny(p, " \t\\") {
		return "", bad
	}
	for _, r := range p {
		if textsafe.Unsafe(r) {
			return "", bad
		}
	}
	c := path.Clean(p)
	if c == "." || c == ".." || strings.HasPrefix(c, "../") {
		return "", bad
	}
	return c, nil
}

// List ist das Ergebnis von Load.
type List struct {
	Format    string     `json:"format"`
	Workflows []Workflow `json:"workflows"`
	Findings  []Finding  `json:"findings"`
	// Dir ist der Ordner der repo-eigenen Abläufe.
	Dir string `json:"dir"`

	guardrails *Guardrails
	extra      []string
}

// Get liefert den Ablauf mit diesem Namen.
func (l *List) Get(name string) *Workflow {
	for i := range l.Workflows {
		if l.Workflows[i].Name == name {
			return &l.Workflows[i]
		}
	}
	return nil
}

// Names liefert die Namen aller Abläufe.
func (l *List) Names() []string {
	out := make([]string, len(l.Workflows))
	for i, w := range l.Workflows {
		out[i] = w.Name
	}
	return out
}

// Std liefert die Standard-Abläufe und die Bausteine aus dem Leno Guide.
func Std() ([]*Workflow, *Guardrails, []Finding) {
	entries, err := std.ReadDir("std")
	if err != nil {
		panic(err)
	}
	var list []*Workflow
	var out []Finding
	var g *Guardrails
	for _, e := range entries {
		b, err := std.ReadFile("std/" + e.Name())
		if err != nil {
			panic(err)
		}
		rel := StdDir + "/" + e.Name()
		switch e.Name() {
		case readmeFile:
			continue
		case guardrailsFile:
			var f []Finding
			g, f = ParseGuardrails(rel, string(b))
			out = append(out, f...)
			continue
		}
		w, f := Parse(strings.TrimSuffix(e.Name(), ".md"), rel, string(b))
		out = append(out, f...)
		if w != nil {
			w.Origin = OriginGuide
			list = append(list, w)
		}
	}
	return list, g, out
}

// RepoConfig sind die Angaben aus leno.yaml, die Abläufe betreffen.
type RepoConfig struct {
	Dir        string // workflows_dir oder DefaultDir
	Develop    string // develop: oder leer
	BaseBranch string
	// Problem: workflows_dir ist kein gültiger Pfad.
	Problem string
}

// ReadConfig liest workflows_dir, develop und base_branch aus leno.yaml.
func ReadConfig(ctx *objects.Context) RepoConfig {
	c := RepoConfig{Dir: DefaultDir, BaseBranch: "main"}
	if ctx.Config != nil && ctx.Config.BaseBranch != "" {
		c.BaseBranch = ctx.Config.BaseBranch
	}
	if ctx.ConfigText == "" {
		return c
	}
	data, err := yamlsubset.Parse(ctx.ConfigText)
	if err != nil {
		return c
	}
	m, ok := data.(*yamlsubset.Map)
	if !ok {
		return c
	}
	if s, ok := m.Get("develop").(string); ok {
		c.Develop = strings.TrimSpace(s)
	}
	if s, ok := m.Get("workflows_dir").(string); ok {
		p := path.Clean(strings.TrimSpace(s))
		if s == "" || path.IsAbs(p) || p == "." || p == ".." || strings.HasPrefix(p, "../") {
			c.Problem = fmt.Sprintf("leno.yaml: workflows_dir „%s“ muss ein relativer Ordner im Repo sein; es gilt %s.", cleanText(s, false), DefaultDir)
		} else {
			c.Dir = p
		}
	}
	return c
}

// Load liest Standard- und repo-eigene Abläufe. Ein repo-eigener ersetzt den
// Standard gleichen Namens; ein fehlerhafter ersetzt nichts.
func Load(ctx *objects.Context) *List {
	stdList, g, out := Std()
	l := &List{Format: Format, Findings: []Finding{}}
	l.Findings = append(l.Findings, out...)
	rc := ReadConfig(ctx)
	l.Dir = rc.Dir
	if rc.Problem != "" {
		l.Findings = append(l.Findings, Finding{Path: "leno.yaml", Line: ctx.ConfigLine("workflows_dir"), Kind: objects.Error, Message: rc.Problem})
	}
	byName := map[string]*Workflow{}
	for _, w := range stdList {
		byName[w.Name] = w
	}
	dir := filepath.Join(ctx.Root, filepath.FromSlash(rc.Dir))
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") || e.Name() == readmeFile {
			continue
		}
		rel := rc.Dir + "/" + e.Name()
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			l.Findings = append(l.Findings, Finding{Path: rel, Kind: objects.Error, Message: "Datei nicht lesbar: " + err.Error()})
			continue
		}
		if e.Name() == guardrailsFile {
			l.extra = ExtraGuardrails(string(b))
			continue
		}
		name := strings.TrimSuffix(e.Name(), ".md")
		w, f := Parse(name, rel, string(b))
		if w == nil {
			if byName[name] != nil {
				f = append(f, Finding{Path: rel, Line: 1, Kind: objects.Hint,
					Message: fmt.Sprintf("Wegen der Fehler gilt weiter der Standard-Ablauf „%s“ aus dem Leno Guide.", name)})
			}
			l.Findings = append(l.Findings, f...)
			continue
		}
		w.Origin = OriginRepo
		if old := byName[name]; old != nil {
			w.Replaces = true
			if !w.hasOrder {
				w.Order = old.Order
			}
		}
		byName[name] = w
	}
	for _, w := range byName {
		l.Workflows = append(l.Workflows, *w)
	}
	sort.Slice(l.Workflows, func(i, j int) bool {
		a, b := l.Workflows[i], l.Workflows[j]
		if a.Order != b.Order {
			return a.Order < b.Order
		}
		return a.Name < b.Name
	})
	sort.SliceStable(l.Findings, func(i, j int) bool {
		a, b := l.Findings[i], l.Findings[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		return a.Line < b.Line
	})
	l.guardrails = g
	return l
}
