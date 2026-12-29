// Package feature ist der Objekttyp Feature (`feature`), der erste
// vollständige Typ (Feature object-model): Erkennen, Auslesen, Prüfen,
// Erzeugen. Schema sind die „## “-Überschriften von template.md.
//
// Jedes Feature hat eine Kennung F-0003 (Feature feature-ids): im
// Dateinamen (F-0003-<slug>.md) und als id: im Kopf. Solange kein Feature
// eines Repos eine Kennung hat, gilt der Dateiname ohne .md als Kennung
// (Übergang), und fehlende Kennungen sind nur Hinweise.
package feature

import (
	_ "embed"
	"fmt"
	"path"
	"regexp"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	"github.com/LeonNonnast/leno_plugin/cli/internal/yamlsubset"
)

//go:embed template.md
var template string

// Type ist die Typ-ID.
const Type = "feature"

// Abschnitte, die ein Feature haben muss.
const (
	Story    = "Verhalten und Nutzen"
	Criteria = "Akzeptanzkriterien"
	Cases    = "Grenzfälle und Fehlerfälle"
)

var required = []string{Story, Criteria}

func init() {
	objects.Register(&objects.Adapter{
		Type:       Type,
		Label:      "Features",
		Configured: func(c *intent.Config, p string) bool { return objects.InDir(p, c.FeaturesDir, nil) },
		Convention: func(p string) bool { return objects.InDir(p, "docs/features", nil) },
		ConfigKeys: []string{"features_dir"},
		Read:       read,
		Link:       link,
		Derive:     derive,
		New: &objects.NewSpec{Template: template, DirKey: "features_dir", Prefix: "F", NeedsTitle: true,
			NextID: NextFree, Finish: withID},
	})
}

// Section ist ein Abschnitt mit Fundstelle.
type Section struct {
	Name string `json:"name"`
	Line int    `json:"line"`
}

// Criterion ist ein Akzeptanzkriterium.
type Criterion struct {
	ID         string `json:"id"`
	Line       int    `json:"line"`
	Text       string `json:"text"`
	IsProposal bool   `json:"isProposal"`
}

// Case ist ein Grenz- oder Fehlerfall.
type Case struct {
	Situation string `json:"situation"`
	Expected  string `json:"expected"`
	Line      int    `json:"line"`
}

// Fields sind die Angaben eines Features im Vertrag.
type Fields struct {
	// SlugName ist der Name ohne Kennung (Dateiname ohne F-0003- und .md).
	SlugName string      `json:"slug"`
	Story    string      `json:"story"`
	Concept  *string     `json:"concept"`
	Sections []Section   `json:"sections"`
	Criteria []Criterion `json:"criteria"`
	Cases    []Case      `json:"cases"`
	// Progress: abgedeckte Kriterien; nil (null), solange kein Task ein
	// Kriterium dieses Features nennt (Fortschritt unbekannt).
	Progress *Progress `json:"progress"`
	// Open: ungeklärte Vorschläge und offene Fachfragen.
	Open []objects.OpenQuestion `json:"open"`

	// noHead: Der Kopf nennt keine Kennung (Meldung erst in link, weil
	// sie davon abhängt, ob das Repo schon umgestellt ist).
	noHead bool
	// idLine: Zeile von id: im Kopf (0 ohne Kopf).
	idLine int
}

// Slug liefert den Namen ohne Kennung.
func (f Fields) Slug() string { return f.SlugName }

// IDLine liefert die Zeile von id: im Kopf (0 ohne); dort zeigt die Meldung
// zu einer doppelten Kennung hin.
func (f Fields) IDLine() int { return f.idLine }

// Ref ist, was ein Feature ausmacht, um es zu finden: Kennung (oder im
// Übergang der Name), Name ohne Kennung und Datei. Gelesen ohne Scan, z. B.
// aus einem Commit für die Commit-Prüfung.
type Ref struct {
	ID, Slug, Path string
	// HasID: Die Kennung hat die Form F-0003 (aus Kopf oder Dateiname).
	HasID bool
}

var fileRE = regexp.MustCompile(`^(F-[0-9]+)-(.+)$`)

// SplitName trennt einen Dateinamen in Kennung und Namen:
// „F-0003-feature-ids.md“ → F-0003, feature-ids; „x.md“ → "", x.
func SplitName(p string) (id, slug string) {
	name := strings.TrimSuffix(path.Base(p), ".md")
	if m := fileRE.FindStringSubmatch(name); m != nil {
		return m[1], m[2]
	}
	return "", name
}

// head liest die Kennung aus dem Kopf: Wert und Zeile; leer, wenn es
// keinen Kopf oder kein id: gibt.
func head(text string) (string, int) {
	if !strings.HasPrefix(text, "---\n") {
		return "", 0
	}
	fm, err := yamlsubset.Frontmatter(text)
	if err != nil || !fm.Has("id") {
		return "", 0
	}
	at := 0
	for i, l := range strings.Split(text, "\n") {
		if i > 0 && strings.TrimRight(l, " \t") == "---" {
			break
		}
		if strings.HasPrefix(l, "id:") || strings.HasPrefix(l, "id ") {
			at = i + 1
			break
		}
	}
	return strings.TrimSpace(yamlsubset.Str(fm.Get("id"))), at
}

// Identify bestimmt Kennung und Namen einer Feature-Datei: zuerst der Kopf,
// dann die Nummer im Dateinamen, sonst (Übergang) der Name selbst.
func Identify(p, text string) Ref {
	fileID, slug := SplitName(p)
	r := Ref{Slug: slug, Path: p}
	if id, _ := head(text); intent.IsFeatureID(id) {
		r.ID, r.HasID = id, true
	} else if fileID != "" && intent.IsFeatureID(fileID) {
		r.ID, r.HasID = fileID, true
	} else {
		r.ID = strings.TrimSuffix(path.Base(p), ".md")
	}
	return r
}

// Progress ist der Fortschritt eines Features (intent-workflow, AC-05):
// Covered nennt die Kriterien, die ein erledigter Task über covers: abdeckt,
// jedes einmal; Total zählt alle Kriterien des Features.
type Progress struct {
	Covered []string `json:"covered"`
	Total   int      `json:"total"`
}

var (
	itemRE   = regexp.MustCompile(`^[-*]\s+(.*)$`)
	acRE     = regexp.MustCompile(`^(AC-[0-9]+)\b(.*)$`)
	sepRowRE = regexp.MustCompile(`^\|?\s*:?-{3,}`)
	prefixRE = regexp.MustCompile(`^Feature:\s*`)
)

func read(ctx *objects.Context, f objects.File) (*objects.Object, []objects.Finding) {
	d := objects.ParseDoc(f.Text)
	var out []objects.Finding
	add := func(line int, kind, msg string) {
		out = append(out, objects.Finding{Path: f.Path, Line: line, Kind: kind, Message: msg})
	}
	ref := Identify(f.Path, f.Text)
	id := ref.ID
	fileID, _ := SplitName(f.Path)
	headID, headLine := head(f.Text)
	noHead := false
	switch {
	case headID == "":
		noHead = true
	case !intent.IsFeatureID(headID):
		add(headLine, objects.Error, fmt.Sprintf("Kennung „%s“ hat die falsche Form; erwartet F- und vier Ziffern, z. B. F-0003.", headID))
	case fileID != "" && fileID != headID:
		add(headLine, objects.Error, fmt.Sprintf("Der Dateiname nennt %s, der Kopf %s; beides muss übereinstimmen.", fileID, headID))
	}
	if headID != "" && fileID == "" && intent.IsFeatureID(headID) {
		add(headLine, objects.Error, fmt.Sprintf("Der Dateiname nennt die Kennung nicht; erwartet %s-%s.md.", headID, ref.Slug))
	}
	title := prefixRE.ReplaceAllString(d.Title, "")
	line := d.TitleAt
	if title == "" {
		add(0, objects.Hint, "Titel fehlt (Zeile „# Feature: …“).")
		title, line = id, 1
	}

	schema := map[string]bool{}
	tpl, _, err := ctx.Template(Type)
	if err != nil {
		add(0, objects.Error, err.Error())
	}
	for _, h := range objects.Headings(tpl) {
		schema[h] = true
	}
	fields := Fields{SlugName: ref.Slug, Sections: []Section{}, Criteria: []Criterion{}, Cases: []Case{}, noHead: noHead, idLine: headLine}
	for _, s := range d.Sections {
		fields.Sections = append(fields.Sections, Section{Name: s.Name, Line: s.Line})
		if len(schema) > 0 && !schema[s.Name] {
			add(s.Line, objects.Hint, fmt.Sprintf("Abschnitt „%s“ gehört nicht zum Schema der Vorlage.", s.Name))
		}
		if s.Empty() {
			add(s.Line, objects.Hint, fmt.Sprintf("Abschnitt „%s“ ist leer.", s.Name))
		}
	}
	for _, name := range required {
		if _, ok := d.Section(name); !ok {
			add(0, objects.Error, fmt.Sprintf("Abschnitt „%s“ fehlt.", name))
		}
	}
	if s, ok := d.Section(Story); ok {
		fields.Story = objects.Paragraph(s)
	}
	for _, l := range objects.Links(f.Path, d) {
		if path.Base(l.Target) == "CONCEPT.md" || l.Target == ctx.Config.Concept {
			c := l.Target
			fields.Concept = &c
			break
		}
	}
	if s, ok := d.Section(Criteria); ok {
		fields.Criteria = criteria(s, add)
	}
	if s, ok := d.Section(Cases); ok {
		fields.Cases = cases(s)
	}
	fields.Open = objects.OpenQuestions(d)
	return &objects.Object{ID: id, Title: title, Line: line, Fields: fields}, out
}

// criteria liest die Listenpunkte eines Abschnitts als Akzeptanzkriterien.
func criteria(s objects.Section, add func(int, string, string)) []Criterion {
	out := []Criterion{}
	seen := map[string]int{}
	cur := -1
	for i, l := range s.Lines {
		n := s.Start + i
		m := itemRE.FindStringSubmatch(l)
		if m == nil {
			// Fortsetzung eines Listenpunkts: eingerückt, nicht leer.
			if cur >= 0 && strings.TrimSpace(l) != "" && (strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t")) {
				out[cur].Text += " " + strings.TrimSpace(l)
				continue
			}
			cur = -1
			continue
		}
		a := acRE.FindStringSubmatch(m[1])
		if a == nil {
			add(n, objects.Error, "Akzeptanzkriterium ohne Kennung (AC-01 …).")
			cur = -1
			continue
		}
		id, rest := a[1], a[2]
		note, text := split(rest)
		if first, dup := seen[id]; dup {
			add(n, objects.Error, fmt.Sprintf("Kennung %s ist doppelt (zuerst in Zeile %d).", id, first))
		} else {
			seen[id] = n
		}
		out = append(out, Criterion{ID: id, Line: n, Text: text,
			IsProposal: strings.Contains(note, "Vorschlag, offen") || strings.HasPrefix(text, "(Vorschlag, offen")})
		cur = len(out) - 1
	}
	return out
}

// split trennt „ (Zusatz): Text“ in Zusatz und Text; der Doppelpunkt zählt
// nur außerhalb von Klammern.
func split(rest string) (note, text string) {
	depth := 0
	for i, r := range rest {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
		case ':':
			if depth == 0 {
				return strings.TrimSpace(rest[:i]), strings.TrimSpace(rest[i+1:])
			}
		}
	}
	return "", strings.TrimSpace(rest)
}

// cases liest die Tabelle eines Abschnitts: erste Spalte Situation, zweite das erwartete Verhalten.
func cases(s objects.Section) []Case {
	out := []Case{}
	header := true
	for i, l := range s.Lines {
		t := strings.TrimSpace(l)
		if !strings.HasPrefix(t, "|") {
			header = true
			continue
		}
		if sepRowRE.MatchString(t) {
			continue
		}
		if header {
			header = false
			continue
		}
		cells := cells(t)
		c := Case{Line: s.Start + i}
		if len(cells) > 0 {
			c.Situation = cells[0]
		}
		if len(cells) > 1 {
			c.Expected = strings.Join(cells[1:], " | ")
		}
		out = append(out, c)
	}
	return out
}

func cells(row string) []string {
	row = strings.TrimSuffix(strings.TrimPrefix(row, "|"), "|")
	var out []string
	var b strings.Builder
	inCode := false
	for i := 0; i < len(row); i++ {
		c := row[i]
		switch {
		case c == '\\' && i+1 < len(row) && row[i+1] == '|':
			b.WriteByte('|')
			i++
		case c == '`':
			inCode = !inCode
			b.WriteByte(c)
		case c == '|' && !inCode:
			out = append(out, strings.TrimSpace(b.String()))
			b.Reset()
		default:
			b.WriteByte(c)
		}
	}
	return append(out, strings.TrimSpace(b.String()))
}

// link meldet fehlende Kennungen: als Fehler, sobald ein Feature des Repos
// eine Kennung hat, sonst als Hinweis (Übergang, Feature feature-ids).
func link(ix *objects.Index) ([]objects.Relation, []objects.Finding) {
	migrated := Migrated(ix)
	var out []objects.Finding
	for _, o := range ix.OfType(Type) {
		f, ok := o.Fields.(Fields)
		if !ok || !f.noHead {
			continue
		}
		if !migrated {
			out = append(out, objects.Finding{Path: o.Path, Line: 1, Kind: objects.Hint,
				Message: "Feature ohne Kennung (F-0001 …); alle Features umstellen: leno migrate feature-ids."})
			continue
		}
		want := "die nächste freie Kennung"
		if intent.IsFeatureID(o.ID) {
			want = o.ID
		}
		out = append(out, objects.Finding{Path: o.Path, Line: 1, Kind: objects.Error,
			Message: fmt.Sprintf("Kennung fehlt im Kopf (id: …); %s eintragen oder leno migrate feature-ids aufrufen.", want)})
	}
	return nil, out
}

// Migrated meldet, ob ein Feature des Repos eine Kennung hat. Dann ist das
// Repo umgestellt: Fehlende Kennungen und alte Namen sind Fehler.
func Migrated(ix *objects.Index) bool {
	for _, o := range ix.OfType(Type) {
		if intent.IsFeatureID(o.ID) {
			return true
		}
	}
	return false
}

// CriterionIDs liefert die Kennungen der Akzeptanzkriterien.
func (f Fields) CriterionIDs() []string {
	out := make([]string, len(f.Criteria))
	for i, c := range f.Criteria {
		out[i] = c.ID
	}
	return out
}

// derive setzt den Fortschritt aus den Beziehungen covers und dem Status der
// Tasks. Ein Kriterium zählt einmal, sobald ein erledigter Task es nennt;
// Kriterien, die es nicht gibt, haben keine Beziehung und zählen nicht.
func derive(ix *objects.Index) {
	named := map[string]map[string]bool{}   // Feature → Kriterien, die irgendein Task nennt
	covered := map[string]map[string]bool{} // Feature → Kriterien erledigter Tasks
	for _, r := range ix.Relations {
		if r.Kind != objects.Covers {
			continue
		}
		feat, crit, ok1 := strings.Cut(r.To, "#")
		from, task, ok2 := strings.Cut(r.From, "#")
		if !ok1 || !ok2 {
			continue
		}
		if named[feat] == nil {
			named[feat], covered[feat] = map[string]bool{}, map[string]bool{}
		}
		named[feat][crit] = true
		typ, id, _ := strings.Cut(from, ":")
		o := ix.Get(typ, id)
		if o == nil {
			continue
		}
		if h, ok := o.Fields.(objects.TaskHolder); ok && h.TaskStatus(task) == "done" {
			covered[feat][crit] = true
		}
	}
	for _, o := range ix.OfType(Type) {
		f, ok := o.Fields.(Fields)
		if !ok || len(named[o.Key()]) == 0 {
			continue
		}
		p := &Progress{Covered: []string{}, Total: len(f.Criteria)}
		seen := map[string]bool{}
		for _, c := range f.Criteria {
			if covered[o.Key()][c.ID] && !seen[c.ID] {
				seen[c.ID] = true
				p.Covered = append(p.Covered, c.ID)
			}
		}
		f.Progress = p
		o.Fields = f
	}
}

// CriteriaIn liefert die Kennungen der Akzeptanzkriterien aus dem Text eines
// Features, ohne Scan (z. B. aus einem Commit für die Commit-Prüfung).
func CriteriaIn(text string) []string {
	s, ok := objects.ParseDoc(text).Section(Criteria)
	if !ok {
		return nil
	}
	f := Fields{Criteria: criteria(s, func(int, string, string) {})}
	return f.CriterionIDs()
}
