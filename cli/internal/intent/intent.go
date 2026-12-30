// Package intent enthält das Intent-Schema und die Projektkonfiguration
// (leno.yaml) der Leno-Arbeitsweise. Verhalten wie leno_common.py und
// load_config in leno_check.py.
package intent

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/yamlsubset"
)

var (
	Types        = []string{"feature", "bugfix", "refactoring", "docs", "patch"}
	Statuses     = []string{"planned", "in_progress", "review", "done", "cancelled"}
	TaskStatuses = []string{"open", "in_progress", "done", "cancelled"}
	DutyKinds    = []string{"adr", "trd", "docs", "file", "test", "changelog", "concept"}
)

// statusWords: Status von Intents und Tasks in Alltagssprache, dieselben
// Wörter wie im Mod (smr/claude-mod/hooks/model.ts).
var statusWords = map[string]string{
	"open": "offen", "in_progress": "in Arbeit", "done": "erledigt", "cancelled": "abgebrochen",
	"planned": "geplant", "review": "in Prüfung",
}

// StatusWord liefert einen Status in Alltagssprache; Unbekanntes bleibt.
func StatusWord(status string) string {
	if w, ok := statusWords[status]; ok {
		return w
	}
	return status
}

// DefaultInboxDir ist der Eingang, wenn leno.yaml kein inbox_dir nennt.
const DefaultInboxDir = "docs/inbox"

// DefaultDiscoveryDir ist der Ordner der Erkundungen, wenn leno.yaml kein
// discovery_dir nennt (Feature design-phases, ADR-0008).
const DefaultDiscoveryDir = "docs/discovery"

// DefaultArchitecture ist die Architektur im Stamm, wenn leno.yaml kein
// architecture nennt (Feature design-phases, ADR-0008).
const DefaultArchitecture = "ARCHITECTURE.md"

// Config ist die ausgewertete leno.yaml mit Standardwerten.
type Config struct {
	Mode, BaseBranch                        string
	IntentsDir, FeaturesDir, AdrDir, TrdDir string
	Concept, Changelog                      string
	// InboxDir ist der Eingang für Ideen und Feedback (inbox_dir, Standard
	// docs/inbox; Feature inbox). Ist der Pfad ungültig, ist InboxDir leer
	// und InboxProblem nennt den Grund; die übrige leno.yaml bleibt gültig,
	// damit `leno validate` die Stelle mit Zeile melden kann.
	InboxDir, InboxProblem string
	// DiscoveryDir (discovery_dir) und Architecture (architecture) stehen
	// nicht in Defaults(), weil diese der Python-Prüfung gleicht; ihre
	// Standardwerte setzt ParseConfig. Ist ein Pfad ungültig, ist er leer
	// und PathProblems nennt je Schlüssel den Grund; wie bei inbox_dir
	// bleibt die übrige leno.yaml gültig.
	DiscoveryDir, Architecture       string
	PathProblems                     map[string]string
	ExemptBranches, TestPatterns     []string
	DocsPatterns, DependencyPatterns []string
}

// Dir liefert den Ordner für adr oder trd.
func (c *Config) Dir(kind string) string {
	if kind == "adr" {
		return c.AdrDir
	}
	return c.TrdDir
}

// File liefert die Datei für changelog oder concept.
func (c *Config) File(kind string) string {
	if kind == "changelog" {
		return c.Changelog
	}
	return c.Concept
}

// DefaultConfigText ist die leno.yaml, die `leno setup` anlegt.
const DefaultConfigText = `# Leno – Intent → Task → Commit (Skill leno-intent).
# Pfade an bestehende Konventionen anpassen; bestehende Ablagen gehen vor.
mode: strict            # strict = Commit blockieren | warn = nur melden
base_branch: main
intents_dir: docs/intents
features_dir: docs/features
adr_dir: docs/adr
trd_dir: docs/trd
concept: CONCEPT.md
changelog: CHANGELOG.md
exempt_branches: []     # z. B. [release/*]
test_patterns: [tests/**, test/**, "**/*_test.*", "**/*.test.*", "**/*.spec.*", "**/test_*.py"]
docs_patterns: [docs/**, "**/*.md"]
dependency_patterns: ["**/package.json", "**/package-lock.json", "**/pnpm-lock.yaml", "**/yarn.lock", "**/requirements*.txt", "**/pyproject.toml", "**/poetry.lock", "**/uv.lock", "**/go.mod", "**/go.sum", "**/Cargo.toml", "**/Cargo.lock", "**/*.csproj", "**/Directory.Packages.props", "**/packages.lock.json"]
`

// Defaults liefert die Standardwerte (wie DEFAULTS in leno_common.py).
func Defaults() *yamlsubset.Map {
	m := yamlsubset.NewMap()
	m.Set("mode", "strict")
	m.Set("base_branch", "main")
	m.Set("intents_dir", "docs/intents")
	m.Set("features_dir", "docs/features")
	m.Set("adr_dir", "docs/adr")
	m.Set("trd_dir", "docs/trd")
	m.Set("concept", "CONCEPT.md")
	m.Set("changelog", "CHANGELOG.md")
	m.Set("exempt_branches", []any{})
	m.Set("test_patterns", strs("tests/**", "test/**", "**/*_test.*", "**/*.test.*", "**/*.spec.*", "**/test_*.py"))
	m.Set("docs_patterns", strs("docs/**", "**/*.md"))
	m.Set("dependency_patterns", strs("**/package.json", "**/package-lock.json", "**/pnpm-lock.yaml", "**/yarn.lock",
		"**/requirements*.txt", "**/pyproject.toml", "**/poetry.lock", "**/uv.lock",
		"**/go.mod", "**/go.sum", "**/Cargo.toml", "**/Cargo.lock", "**/*.csproj",
		"**/Directory.Packages.props", "**/packages.lock.json"))
	return m
}

func strs(s ...string) []any {
	out := make([]any, len(s))
	for i, x := range s {
		out[i] = x
	}
	return out
}

func asList(v any) []string {
	l, ok := v.([]any)
	if !ok {
		l = []any{v}
	}
	out := make([]string, len(l))
	for i, x := range l {
		out[i] = yamlsubset.Str(x)
	}
	return out
}

// LoadConfig liest <root>/leno.yaml. Ohne Datei: nil, nil.
func LoadConfig(root string) (*Config, error) {
	raw, err := os.ReadFile(filepath.Join(root, "leno.yaml"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return ParseConfig(string(raw))
}

// ParseConfig wertet den Text einer leno.yaml aus; ein leerer Text ergibt
// die Standardwerte.
func ParseConfig(raw string) (*Config, error) {
	cfg := Defaults()
	data, err := yamlsubset.Parse(raw)
	if err != nil {
		return nil, err
	}
	if data != nil {
		m, ok := data.(*yamlsubset.Map)
		if !ok {
			if l, isList := data.([]any); !isList || len(l) > 0 {
				return nil, errors.New("leno.yaml muss aus Schlüssel/Wert-Paaren bestehen.")
			}
			m = yamlsubset.NewMap()
		}
		for _, k := range m.Keys() {
			if v := m.Get(k); v != nil {
				cfg.Set(k, v)
			}
		}
	}
	s := func(k string) string { return yamlsubset.Str(cfg.Get(k)) }
	var bad []string
	rel := func(k string) string {
		p, ok := cleanRel(s(k))
		if !ok {
			bad = append(bad, fmt.Sprintf("%s „%s“", k, s(k)))
		}
		return p
	}
	c := &Config{
		Mode: s("mode"), BaseBranch: s("base_branch"),
		IntentsDir: rel("intents_dir"), FeaturesDir: rel("features_dir"), AdrDir: rel("adr_dir"), TrdDir: rel("trd_dir"),
		Concept: rel("concept"), Changelog: rel("changelog"),
		ExemptBranches: asList(cfg.Get("exempt_branches")), TestPatterns: asList(cfg.Get("test_patterns")),
		DocsPatterns: asList(cfg.Get("docs_patterns")), DependencyPatterns: asList(cfg.Get("dependency_patterns")),
	}
	c.DiscoveryDir, c.Architecture = DefaultDiscoveryDir, DefaultArchitecture
	// Ungültige Pfade der Design-Phasen machen nicht die ganze leno.yaml
	// ungültig: der Pfad bleibt leer, PathProblems nennt den Grund.
	soft := func(k, example string) (string, bool) {
		v := cfg.Get(k)
		if v == nil {
			return "", false
		}
		if p, ok := cleanRel(yamlsubset.Str(v)); ok {
			return p, true
		}
		if c.PathProblems == nil {
			c.PathProblems = map[string]string{}
		}
		c.PathProblems[k] = fmt.Sprintf("%s „%s“ ist ungültig – erlaubt ist nur ein relativer Pfad innerhalb des Repos (kein absoluter Pfad, kein ..), z. B. %s.", k, yamlsubset.Str(v), example)
		return "", true
	}
	if p, set := soft("discovery_dir", DefaultDiscoveryDir); set {
		c.DiscoveryDir = p
	}
	if p, set := soft("architecture", DefaultArchitecture); set {
		c.Architecture = p
	}
	c.InboxDir = DefaultInboxDir
	if v := cfg.Get("inbox_dir"); v != nil {
		if p, ok := cleanRel(yamlsubset.Str(v)); ok {
			c.InboxDir = p
		} else {
			c.InboxDir = ""
			c.InboxProblem = fmt.Sprintf("inbox_dir „%s“ ist ungültig – erlaubt ist nur ein relativer Pfad innerhalb des Repos (kein absoluter Pfad, kein ..), z. B. docs/inbox.", yamlsubset.Str(v))
		}
	}
	if len(bad) > 0 {
		return nil, fmt.Errorf("leno.yaml: ungültiger Pfad bei %s – erlaubt sind nur relative Pfade innerhalb des Repos, z. B. docs/intents.",
			strings.Join(bad, ", "))
	}
	return c, nil
}

// cleanRel normalisiert einen Pfad aus leno.yaml (path.Clean, ohne „/“ am
// Ende) und lehnt leere, absolute und aus dem Repo führende Pfade ab.
// Abweichung von Python: Dort wird nur „/“ an den Enden entfernt.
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

// Task ist ein normalisierter Task eines Intents.
type Task struct {
	ID     string
	Title  any
	Status any
	Duties []string
	// Covers nennt die Akzeptanzkriterien des Features (AC-01 …), die der
	// Task erfüllt; nicht Teil der JSON-Ausgabe von `leno intent status`.
	Covers []string
}

// StatusIs vergleicht den Task-Status mit einem Wert.
func (t Task) StatusIs(s string) bool { v, ok := t.Status.(string); return ok && v == s }

// MarshalJSON schreibt den Task wie parse_intent ({id, title, status, duties}).
func (t Task) MarshalJSON() ([]byte, error) {
	m := yamlsubset.NewMap()
	m.Set("id", t.ID)
	m.Set("title", t.Title)
	m.Set("status", t.Status)
	duties := make([]any, len(t.Duties))
	for i, d := range t.Duties {
		duties[i] = d
	}
	m.Set("duties", duties)
	return m.MarshalJSON()
}

// Intent ist das gelesene Frontmatter samt normalisierter Tasks.
type Intent struct {
	FM    *yamlsubset.Map // vollständiges Frontmatter; "tasks" ist durch []Task ersetzt
	Tasks []Task
	// RefProblems sind Formfehler in feature: und covers:. Sie gehören zu
	// den Bezügen (Regel L7, `leno validate` mit Zeile), nicht zu den
	// Fehlern von Parse: L1 bleibt so wie in der Python-Prüfung.
	RefProblems []RefProblem
}

// RefProblem ist ein Formfehler in feature: (Task leer) oder in covers:
// eines Tasks.
type RefProblem struct {
	Task, Message string
}

// Get liefert einen Frontmatter-Wert.
func (in *Intent) Get(k string) any { return in.FM.Get(k) }

// Str liefert einen Frontmatter-Wert als Text (Python str()).
func (in *Intent) Str(k string) string { return yamlsubset.Str(in.FM.Get(k)) }

// Is vergleicht einen Frontmatter-Wert mit einem Text.
func (in *Intent) Is(k, s string) bool { v, ok := in.FM.Get(k).(string); return ok && v == s }

// truthy entspricht Pythons Wahrheitswert für die gelesenen YAML-Werte.
func truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case string:
		return x != ""
	case []any:
		return len(x) > 0
	case *yamlsubset.Map:
		return len(x.Keys()) > 0
	}
	return true
}

var (
	taskIDRE = regexp.MustCompile(`^T[0-9]+$`)
	// Ein Kriterium des eigenen Features (AC-01) oder eines anderen mit
	// dessen Kennung (F-0005/AC-01; Feature feature-ids, AC-10).
	criterionRE = regexp.MustCompile(`^(?:F-[0-9]{4,}/)?AC-[0-9]+$`)
)

// FeatureIDRE ist die Form einer Feature-Kennung (F-0003; Feature feature-ids).
var FeatureIDRE = regexp.MustCompile(`^F-[0-9]{4,}$`)

// IsFeatureID meldet, ob s eine Feature-Kennung wie F-0003 ist.
func IsFeatureID(s string) bool { return FeatureIDRE.MatchString(s) }

// SplitCriterion trennt „F-0005/AC-01“ in Kennung des Features und
// Kriterium; ohne Präfix ist die Kennung leer (Feature des Intents).
func SplitCriterion(c string) (feature, criterion string) {
	if f, ac, ok := strings.Cut(c, "/"); ok {
		return f, ac
	}
	return "", c
}

func in(v any, set []string) bool {
	s, ok := v.(string)
	if !ok {
		return false
	}
	for _, x := range set {
		if x == s {
			return true
		}
	}
	return false
}

// Parse liest eine Intent-Datei. Wie parse_intent: Bei unlesbarem
// Frontmatter ist der Intent nil; sonst wird er auch mit Fehlern geliefert.
func Parse(text string) (*Intent, []string) {
	fm, err := yamlsubset.Frontmatter(text)
	if err != nil {
		return nil, []string{err.Error()}
	}
	var errs []string
	var refs []RefProblem
	if !in(fm.Get("type"), Types) {
		errs = append(errs, fmt.Sprintf("type „%s“ ungültig; erlaubt: %s.", yamlsubset.Str(fm.Get("type")), strings.Join(Types, ", ")))
	}
	if !in(fm.Get("status"), Statuses) {
		errs = append(errs, fmt.Sprintf("status „%s“ ungültig; erlaubt: %s.", yamlsubset.Str(fm.Get("status")), strings.Join(Statuses, ", ")))
	}
	switch v := fm.Get("feature"); v.(type) {
	case nil, string:
	default:
		refs = append(refs, RefProblem{"", fmt.Sprintf("feature „%s“ muss eine einzelne Kennung sein (z. B. F-0003; vor der Umstellung der Dateiname des Features ohne .md).", yamlsubset.Str(v))})
	}
	var tasks []any
	if v := fm.Get("tasks"); truthy(v) {
		if l, ok := v.([]any); ok {
			tasks = l
		} else {
			errs = append(errs, "tasks muss eine Liste sein.")
		}
	}
	norm := []Task{}
	seen := map[string]bool{}
	for _, raw := range tasks {
		t, ok := raw.(*yamlsubset.Map)
		id := ""
		if ok && t.Has("id") {
			id = yamlsubset.Str(t.Get("id"))
		}
		if !ok || !taskIDRE.MatchString(id) {
			errs = append(errs, fmt.Sprintf("Task ohne gültige id (T1, T2 …): %s.", yamlsubset.Str(raw)))
			continue
		}
		if seen[id] {
			errs = append(errs, fmt.Sprintf("Task-ID %s ist doppelt vergeben.", id))
		}
		seen[id] = true
		if !in(t.Get("status"), TaskStatuses) {
			errs = append(errs, fmt.Sprintf("Task %s: status „%s“ ungültig; erlaubt: %s.", id, yamlsubset.Str(t.Get("status")), strings.Join(TaskStatuses, ", ")))
		}
		var duties []any
		if d := t.Get("duties"); truthy(d) {
			if l, isList := d.([]any); isList {
				duties = l
			} else {
				duties = []any{d}
			}
		}
		ds := make([]string, 0, len(duties))
		for _, d := range duties {
			s := yamlsubset.Str(d)
			if !in(strings.SplitN(s, ":", 2)[0], DutyKinds) {
				errs = append(errs, fmt.Sprintf("Task %s: Pflicht „%s“ unbekannt; erlaubt: %s.", id, s, strings.Join(DutyKinds, ", ")))
			}
			ds = append(ds, s)
		}
		var covers []any
		if c := t.Get("covers"); truthy(c) {
			if l, isList := c.([]any); isList {
				covers = l
			} else {
				covers = []any{c}
			}
		}
		cs := make([]string, 0, len(covers))
		for _, c := range covers {
			s, ok := c.(string)
			s = strings.TrimSpace(s)
			if !ok || !criterionRE.MatchString(s) {
				refs = append(refs, RefProblem{id, fmt.Sprintf("Task %s: covers „%s“ ist keine Kennung eines Akzeptanzkriteriums (AC-01 …, eines anderen Features F-0005/AC-01).", id, yamlsubset.Str(c))})
				continue
			}
			cs = append(cs, s)
		}
		title := t.Get("title")
		if !truthy(title) {
			title = ""
		}
		norm = append(norm, Task{ID: id, Title: title, Status: t.Get("status"), Duties: ds, Covers: cs})
	}
	fm.Set("tasks", norm)
	return &Intent{FM: fm, Tasks: norm, RefProblems: refs}, errs
}
