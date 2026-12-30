// Package discovery ist der Objekttyp Erkundung (`discovery`, Feature
// design-phases, ADR-0008): was die Phase Discover findet und noch kein
// Konzept ist. Eine Erkundung ist eine Datei D-0001-<slug>.md in
// discovery_dir (Standard docs/discovery) mit der Kennung auch als id: im
// Kopf. Schema sind die „## “-Überschriften von template.md.
//
// Beziehung: Ein Konzept oder Feature, das die Kennung nennt oder die Datei
// verlinkt, beruht auf der Erkundung (references, Konzept/Feature →
// Erkundung).
package discovery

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
const Type = "discovery"

// Prefix ist das Präfix der Kennung.
const Prefix = "D"

// Abschnitte mit eigener Bedeutung.
const (
	Question   = "Frage und Wozu"
	References = "Referenzen"
)

var (
	// IDRE ist die Form der Kennung: D- und mindestens vier Ziffern.
	IDRE   = regexp.MustCompile(`^D-[0-9]{4,}$`)
	fileRE = regexp.MustCompile(`^([Dd]-[0-9]{4,})-(.+)$`)
	// nameRE: Dateiname, der eine Kennung nennen will (auch klein: d-0003-…).
	// Eine Datei ohne sie und ohne id: im Kopf (z. B. README.md) ist keine
	// Erkundung und ergibt keine Meldung.
	nameRE = regexp.MustCompile(`(?i)^d-[0-9]`)
	// mentionRE findet eine Kennung im Fließtext (nicht in AD-0001 o. Ä.).
	mentionRE = regexp.MustCompile(`\bD-[0-9]{4,}\b`)
	codeRE    = regexp.MustCompile("`[^`]*`")
	itemRE    = regexp.MustCompile(`^\s*(?:[-*]|[0-9]+\.)\s+(.*)$`)
	// placeholderRE: Listenpunkt, der nur aus einem Platzhalter der Vorlage besteht.
	placeholderRE = regexp.MustCompile(`^\[[^\]]*\]$`)
	// sourceRE: Ein Link, eine URL oder „Quelle:“ nennt die Quelle.
	sourceRE = regexp.MustCompile(`\]\([^)]+\)|https?://|(?i)quelle\s*:`)
	prefixRE = regexp.MustCompile(`^Erkundung:\s*`)
)

func init() {
	objects.Register(&objects.Adapter{
		Type:  Type,
		Label: "Erkundungen",
		Configured: func(c *intent.Config, p string) bool {
			return c.DiscoveryDir != "" && objects.InDir(p, c.DiscoveryDir, nil)
		},
		Convention: func(p string) bool { return objects.InDir(p, intent.DefaultDiscoveryDir, nil) },
		ConfigKeys: []string{"discovery_dir"},
		Read:       read,
		Link:       link,
		New: &objects.NewSpec{Template: template, DirKey: "discovery_dir", Prefix: Prefix, NeedsTitle: true,
			NextID: NextFree, Finish: withID},
	})
}

// Section ist ein Abschnitt mit Fundstelle.
type Section struct {
	Name string `json:"name"`
	Line int    `json:"line"`
}

// Fields sind die Angaben einer Erkundung im Vertrag.
type Fields struct {
	// SlugName ist der Name ohne Kennung (Dateiname ohne D-0001- und .md).
	SlugName string    `json:"slug"`
	Question string    `json:"question"` // erster Absatz von „Frage und Wozu“
	Sections []Section `json:"sections"`
	// Open: ungeklärte Vorschläge (Kennzeichen „(Vorschlag, offen)“).
	Open []objects.OpenQuestion `json:"open"`

	idLine int
}

// IDLine liefert die Zeile von id: im Kopf (0 ohne).
func (f Fields) IDLine() int { return f.idLine }

// SplitName trennt einen Dateinamen in Kennung und Namen:
// „D-0001-onboarding.md“ → D-0001, onboarding; „x.md“ → "", x. Eine klein
// geschriebene Kennung (d-0001-…) gilt, kommt großgeschrieben zurück.
func SplitName(p string) (id, slug string) {
	name := strings.TrimSuffix(path.Base(p), ".md")
	if m := fileRE.FindStringSubmatch(name); m != nil {
		return strings.ToUpper(m[1]), m[2]
	}
	return "", name
}

// head liest die Kennung aus dem Kopf: Wert und Zeile; leer ohne Kopf oder id:.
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

func read(ctx *objects.Context, f objects.File) (*objects.Object, []objects.Finding) {
	d := objects.ParseDoc(f.Text)
	var out []objects.Finding
	add := func(line int, kind, msg string) {
		out = append(out, objects.Finding{Path: f.Path, Line: line, Kind: kind, Message: msg})
	}
	fileID, slug := SplitName(f.Path)
	headID, headLine := head(f.Text)
	if headID == "" && !nameRE.MatchString(path.Base(f.Path)) {
		return nil, nil // z. B. README.md: keine Erkundung
	}
	id := ""
	switch {
	case IDRE.MatchString(headID):
		id = headID
	case IDRE.MatchString(fileID):
		id = fileID
	default:
		id = strings.TrimSuffix(path.Base(f.Path), ".md")
	}
	switch {
	case headID == "" && fileID != "":
		add(1, objects.Error, fmt.Sprintf("Kennung fehlt im Kopf (id: %s).", fileID))
	case headID == "":
		add(1, objects.Error, "Kennung fehlt (Dateiname D-0001-<slug>.md und id: D-0001 im Kopf); leno new discovery vergibt sie.")
	case !IDRE.MatchString(headID):
		add(headLine, objects.Error, fmt.Sprintf("Kennung „%s“ hat die falsche Form; erwartet D- und vier Ziffern, z. B. D-0001.", headID))
	case fileID == "":
		add(headLine, objects.Error, fmt.Sprintf("Der Dateiname nennt die Kennung nicht; erwartet %s-%s.md.", headID, slug))
	case fileID != headID:
		add(headLine, objects.Error, fmt.Sprintf("Der Dateiname nennt %s, der Kopf %s; beides muss übereinstimmen.", fileID, headID))
	}
	if fileID != "" && !strings.HasPrefix(path.Base(f.Path), fileID) {
		add(1, objects.Error, fmt.Sprintf("Der Dateiname schreibt die Kennung klein; erwartet %s-%s.md.", fileID, slug))
	}

	title := prefixRE.ReplaceAllString(d.Title, "")
	line := d.TitleAt
	if title == "" {
		add(0, objects.Hint, "Titel fehlt (Zeile „# Erkundung: …“).")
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
	fields := Fields{SlugName: slug, Sections: []Section{}, idLine: headLine}
	for _, s := range d.Sections {
		fields.Sections = append(fields.Sections, Section{Name: s.Name, Line: s.Line})
		if len(schema) > 0 && !schema[s.Name] {
			add(s.Line, objects.Hint, fmt.Sprintf("Abschnitt „%s“ gehört nicht zum Schema der Vorlage.", s.Name))
		}
		if s.Empty() {
			add(s.Line, objects.Hint, fmt.Sprintf("Abschnitt „%s“ ist leer.", s.Name))
		}
	}
	if s, ok := d.Section(Question); ok {
		fields.Question = objects.Paragraph(s)
	} else {
		add(0, objects.Error, fmt.Sprintf("Abschnitt „%s“ fehlt.", Question))
	}
	if s, ok := d.Section(References); ok {
		var prose objects.Prose
		for i, l := range s.Lines {
			if prose.Skip(l) {
				continue
			}
			m := itemRE.FindStringSubmatch(l)
			if m == nil {
				continue
			}
			item := strings.TrimSpace(m[1])
			if placeholderRE.MatchString(item) || sourceRE.MatchString(item) {
				continue
			}
			add(s.Start+i, objects.Hint, "Referenz ohne Quelle; einen Link, eine URL oder „Quelle: …“ ergänzen.")
		}
	}
	fields.Open = objects.OpenQuestions(d)
	return &objects.Object{ID: id, Title: title, Line: line, Fields: fields}, out
}

// Mentions liefert die Kennungen von Erkundungen, die ein Text im Fließtext
// nennt, jede einmal in der Reihenfolge des ersten Auftretens. Code-Blöcke,
// Code in Backticks, Kommentare und der Kopf zählen nicht.
func Mentions(d *objects.Doc) []string {
	var out []string
	seen := map[string]bool{}
	var prose objects.Prose
	for i := d.Body - 1; i >= 0 && i < len(d.Lines); i++ {
		l := d.Lines[i]
		if prose.Skip(l) {
			continue
		}
		for _, id := range mentionRE.FindAllString(codeRE.ReplaceAllString(l, ""), -1) {
			if !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	return out
}

// link verknüpft Konzepte und Features mit den Erkundungen, deren Kennung sie
// nennen (references); Links auf die Datei knüpft der Scan selbst. Eine
// genannte Kennung, die es nicht gibt, ergibt einen Hinweis.
func link(ix *objects.Index) ([]objects.Relation, []objects.Finding) {
	var rels []objects.Relation
	var out []objects.Finding
	for _, o := range ix.Objects {
		if o.Type != "concept" && o.Type != "feature" {
			continue
		}
		d := ix.Doc(o.Path)
		if d == nil || ix.At(o.Path) != o {
			continue
		}
		for _, id := range Mentions(d) {
			if t := ix.Get(Type, id); t != nil {
				rels = append(rels, objects.Relation{Kind: objects.References, From: o.Key(), To: t.Key()})
				continue
			}
			out = append(out, objects.Finding{Path: o.Path, Line: mentionLine(d, id), Kind: objects.Hint,
				Message: fmt.Sprintf("Erkundung %s gibt es nicht.", id)})
		}
	}
	return rels, out
}

func mentionLine(d *objects.Doc, id string) int {
	re := regexp.MustCompile(`\b` + regexp.QuoteMeta(id) + `\b`)
	for i := d.Body - 1; i >= 0 && i < len(d.Lines); i++ {
		if re.MatchString(codeRE.ReplaceAllString(d.Lines[i], "")) {
			return i + 1
		}
	}
	return 0
}

// BasedOn liefert die Konzepte und Features, die auf einer Erkundung beruhen:
// alle mit einer Beziehung references auf sie (Kennung oder Link).
func BasedOn(ix *objects.Index, o *objects.Object) []*objects.Object {
	var out []*objects.Object
	seen := map[string]bool{}
	for _, r := range ix.Relations {
		if r.Kind != objects.References || r.To != o.Key() || seen[r.From] {
			continue
		}
		typ, id, _ := strings.Cut(r.From, ":")
		if typ != "concept" && typ != "feature" {
			continue
		}
		if src := ix.Get(typ, id); src != nil {
			seen[r.From] = true
			out = append(out, src)
		}
	}
	return out
}

// Slug liefert den Namen ohne Kennung.
func (f Fields) Slug() string { return f.SlugName }
