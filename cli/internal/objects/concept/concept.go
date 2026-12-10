// Package concept ist der Objekttyp Konzept (`concept`), beschrieben im
// Feature overview-start: Erkennen nach ADR-0003 (Kopf, dann leno.yaml
// `concept:`, dann exakt `CONCEPT.md`), Auslesen nach dem Schema der
// Vorlage, Prüfen der Abschnitte und Erzeugen mit `leno new concept`.
package concept

import (
	_ "embed"
	"fmt"
	"path"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/LeonNonnast/my-plugins/cli/internal/intent"
	"github.com/LeonNonnast/my-plugins/cli/internal/objects"
	"github.com/LeonNonnast/my-plugins/cli/internal/yamlsubset"
)

//go:embed template.md
var template string

// Type ist die Typ-ID.
const Type = "concept"

// FileName ist der Name eines Konzepts nach Konvention (Groß- und
// Kleinschreibung zählen, ADR-0003).
const FileName = "CONCEPT.md"

// Abschnitte, aus denen die Idee entsteht.
const (
	Problem = "Problem"
	Goal    = "Ziel"
)

// MaxIdeaPart begrenzt einen Teil der Idee (in Zeichen); längere Sätze
// werden mit „…“ gekürzt, der volle Text steht im Abschnitt.
const MaxIdeaPart = 160

func init() {
	objects.Register(&objects.Adapter{
		Type:       Type,
		Label:      "Vorhaben", // Anzeigename, siehe Feature overview-start
		Configured: func(c *intent.Config, p string) bool { return c.Concept != "" && p == c.Concept },
		Convention: func(p string) bool { return path.Base(p) == FileName },
		ConfigKeys: []string{"concept"},
		Read:       read,
		New:        &objects.NewSpec{Template: template, FileKey: "concept"},
	})
}

// Section ist ein Abschnitt mit Fundstelle und Text (ohne Kommentare und
// Markdown-Hervorhebungen; Zeilen bleiben erhalten).
type Section struct {
	Name string `json:"name"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

// Idea ist der eine Satz „Idee“ aus Problem und Ziel. Fehlt ein Teil, ist
// er leer; Text nennt, was vorhanden ist.
type Idea struct {
	Text    string `json:"text"`
	Problem string `json:"problem"`
	Goal    string `json:"goal"`
	// Line ist die Fundstelle: Ziel, sonst Problem; 0 ohne beides.
	Line int `json:"line"`
}

// Fields sind die Angaben eines Konzepts im Vertrag.
type Fields struct {
	Folder   string    `json:"folder"` // Ordner relativ zum Repo, „.“ im Stamm
	Depth    int       `json:"depth"`  // 0 im Stamm
	Kind     *string   `json:"kind"`   // kind: im Kopf oder null
	Uses     []string  `json:"uses"`   // uses: im Kopf
	Idea     Idea      `json:"idea"`
	Sections []Section `json:"sections"`
}

var suffixRE = regexp.MustCompile(`\s*[–—-]\s*Konzept\s*$`)

func read(ctx *objects.Context, f objects.File) (*objects.Object, []objects.Finding) {
	d := objects.ParseDoc(f.Text)
	var out []objects.Finding
	add := func(line int, kind, msg string) {
		out = append(out, objects.Finding{Path: f.Path, Line: line, Kind: kind, Message: msg})
	}
	folder := path.Dir(f.Path)
	fields := Fields{Folder: folder, Depth: Depth(folder), Uses: []string{}, Sections: []Section{}}

	title, line := Title(d.Title, folder, ctx.RepoName), d.TitleAt
	if d.Title == "" {
		add(0, objects.Hint, "Titel fehlt (Zeile „# … – Konzept“).")
		line = 1
	}

	if strings.HasPrefix(f.Text, "---\n") {
		fm, err := yamlsubset.Frontmatter(f.Text)
		if err != nil {
			add(1, objects.Error, "Kopf nicht lesbar: "+err.Error())
		} else {
			if v, ok := fm.Get("kind").(string); ok && strings.TrimSpace(v) != "" {
				k := strings.TrimSpace(v)
				fields.Kind = &k
			}
			switch v := fm.Get("uses").(type) {
			case []any:
				for _, u := range v {
					if u == nil {
						continue
					}
					if s := strings.TrimSpace(yamlsubset.Str(u)); s != "" {
						fields.Uses = append(fields.Uses, s)
					}
				}
			case string:
				if s := strings.TrimSpace(v); s != "" {
					fields.Uses = append(fields.Uses, s)
				}
			}
		}
	}

	tpl, _, err := ctx.Template(Type)
	if err != nil {
		add(0, objects.Error, err.Error())
	}
	schema := objects.Headings(tpl)
	inSchema := map[string]bool{}
	for _, h := range schema {
		inSchema[h] = true
	}
	seen := map[string]int{}
	for _, s := range d.Sections {
		if first, dup := seen[s.Name]; dup {
			add(s.Line, objects.Error, fmt.Sprintf("Abschnitt „%s“ steht doppelt (zuerst in Zeile %d).", s.Name, first))
			continue
		}
		seen[s.Name] = s.Line
		fields.Sections = append(fields.Sections, Section{Name: s.Name, Line: s.Line, Text: Body(s)})
		if len(inSchema) > 0 && !inSchema[s.Name] {
			add(s.Line, objects.Hint, fmt.Sprintf("Abschnitt „%s“ gehört nicht zum Schema der Vorlage.", s.Name))
		}
		if s.Empty() {
			add(s.Line, objects.Hint, fmt.Sprintf("Abschnitt „%s“ ist leer.", s.Name))
		}
	}
	for _, name := range schema {
		if _, ok := seen[name]; !ok {
			add(0, objects.Hint, fmt.Sprintf("Abschnitt „%s“ fehlt.", name))
		}
	}

	fields.Idea = IdeaOf(d)
	return &objects.Object{ID: folder, Title: title, Line: line, Fields: fields}, out
}

// Depth ist die Ordnertiefe: 0 im Stamm, sonst die Zahl der Ordner.
func Depth(folder string) int {
	if folder == "." || folder == "" {
		return 0
	}
	return strings.Count(folder, "/") + 1
}

// Title ist die erste „#“-Überschrift ohne „– Konzept“. Lautet sie nur
// „Konzept“ oder fehlt sie, gilt der Ordnername, im Stamm der Name des Repos.
func Title(heading, folder, repo string) string {
	t := strings.TrimSpace(suffixRE.ReplaceAllString(heading, ""))
	if t != "" && t != "Konzept" {
		return t
	}
	if folder == "." || folder == "" {
		if repo != "" {
			return repo
		}
		return "Konzept"
	}
	return path.Base(folder)
}

// IdeaOf bildet die Idee: der erste Punkt von „Problem“ und der erste Satz
// von „Ziel“, verbunden mit „→“ (Feature overview-start; Regel als
// Vorschlag, offen).
func IdeaOf(d *objects.Doc) Idea {
	var i Idea
	if s, ok := d.Section(Problem); ok && !s.Empty() {
		i.Problem = shorten(firstPoint(s))
		i.Line = s.Line
	}
	if s, ok := d.Section(Goal); ok && !s.Empty() {
		i.Goal = shorten(FirstSentence(Plain(objects.Paragraph(s))))
		i.Line = s.Line
	}
	var parts []string
	for _, p := range []string{i.Problem, i.Goal} {
		if p != "" {
			parts = append(parts, p)
		}
	}
	i.Text = strings.Join(parts, " → ")
	return i
}

var (
	itemRE = regexp.MustCompile(`^\s*(?:[-*]|[0-9]+\.)\s+(.*)$`)
	leadRE = regexp.MustCompile(`^\*\*([^*]+)\*\*`)
)

// firstPoint: der erste Listenpunkt (sein fett gesetzter Anfang, sonst sein
// erster Satz); ohne Liste der erste Satz des ersten Absatzes.
func firstPoint(s objects.Section) string {
	for _, l := range s.Lines {
		m := itemRE.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		if lead := leadRE.FindStringSubmatch(strings.TrimSpace(m[1])); lead != nil {
			return strings.TrimSpace(Plain(lead[1]))
		}
		return FirstSentence(Plain(m[1]))
	}
	return FirstSentence(Plain(objects.Paragraph(s)))
}

// abbrev: Abkürzungen, nach denen ein Punkt keinen Satz beendet.
var abbrev = map[string]bool{"bzw": true, "ca": true, "usw": true, "vgl": true, "ggf": true, "inkl": true, "evtl": true, "etc": true, "Nr": true, "bspw": true}

// FirstSentence liefert den ersten Satz: bis zum ersten „.“, „!“ oder „?“,
// dem ein Leerzeichen und ein Großbuchstabe folgen. Punkte nach einzelnen
// Buchstaben (z. B., d. h.) und nach Abkürzungen zählen nicht.
func FirstSentence(s string) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	for i, c := range r {
		if c != '.' && c != '!' && c != '?' {
			continue
		}
		if i+2 >= len(r) || r[i+1] != ' ' || !unicode.IsUpper(r[i+2]) {
			continue
		}
		if c == '.' {
			j := i
			for j > 0 && unicode.IsLetter(r[j-1]) {
				j--
			}
			word := string(r[j:i])
			if utf8.RuneCountInString(word) <= 1 || abbrev[word] {
				continue
			}
		}
		return string(r[:i+1])
	}
	return s
}

func shorten(s string) string {
	r := []rune(s)
	if len(r) <= MaxIdeaPart {
		return s
	}
	return strings.TrimSpace(string(r[:MaxIdeaPart-1])) + "…"
}

var linkRE = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)

// Plain entfernt Hervorhebungen (**, __, `) und macht aus Links ihren Text.
func Plain(s string) string {
	s = linkRE.ReplaceAllString(s, "$1")
	return strings.NewReplacer("**", "", "__", "", "`", "").Replace(s)
}

// Body ist der Text eines Abschnitts ohne Kommentare und Hervorhebungen,
// ohne Leerzeilen am Anfang und Ende; Zeilen bleiben erhalten.
func Body(s objects.Section) string {
	var lines []string
	inComment := false
	for _, l := range s.Lines {
		t := l
		if inComment {
			k := strings.Index(t, "-->")
			if k < 0 {
				continue
			}
			t, inComment = t[k+3:], false
		}
		for {
			a := strings.Index(t, "<!--")
			if a < 0 {
				break
			}
			if b := strings.Index(t[a:], "-->"); b >= 0 {
				t = t[:a] + t[a+b+3:]
				continue
			}
			t, inComment = t[:a], true
			break
		}
		lines = append(lines, strings.TrimRight(Plain(t), " \t"))
	}
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}
