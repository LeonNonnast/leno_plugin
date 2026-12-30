// Package note ist der Objekttyp Eingangseintrag (`note`, Feature inbox):
// eine Idee, ein Feedback oder ein Fehler, festgehalten mit `leno note add`
// und später abgearbeitet. Ein Eintrag ist eine Datei N-0001-<slug>.md im
// Eingang (inbox_dir, Standard docs/inbox) mit allen Angaben im Kopf und dem
// Text darunter.
package note

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	"github.com/LeonNonnast/leno_plugin/cli/internal/yamlsubset"
)

// Type ist die Typ-ID.
const Type = "note"

// Werte im Kopf wie in der Befehlszeile: Art und Herkunft englisch, der
// Status noch deutsch (Vorschlag, offen).
var (
	Kinds    = []string{"idea", "feedback", "bug"}
	Froms    = []string{"human", "agent"}
	Statuses = []string{"neu", "übernommen", "erledigt", "verworfen"}
)

// Frühere deutsche Werte: Bestandseinträge und alte Aufrufe gelten weiter.
var (
	oldKinds = map[string]string{"idee": "idea", "fehler": "bug"}
	oldFroms = map[string]string{"mensch": "human"}
)

// current liefert zu einem früheren Wert den heutigen, sonst den Wert selbst.
func current(old map[string]string, v string) string {
	if n, ok := old[v]; ok {
		return n
	}
	return v
}

// Status, die ein Ergebnis brauchen: Verweis bzw. Grund fürs Verwerfen.
var needsResult = map[string]string{
	"übernommen": "ohne Ergebnis (result: Verweis auf das Feature oder den Intent)",
	"erledigt":   "ohne Ergebnis (result: Commit der Korrektur)",
	"verworfen":  "ohne Grund (result: warum verworfen)",
}

var (
	// nameRE: Dateiname eines Eintrags (erkannt wird jede Datei mit N- vorn).
	nameRE = regexp.MustCompile(`^N-`)
	// fileRE: erwartete Form N-0001-<slug>.md, Slug nur a-z, Ziffern, Bindestriche.
	fileRE = regexp.MustCompile(`^(N-[0-9]{4,})-([a-z0-9]+(?:-[a-z0-9]+)*)\.md$`)
	idRE   = regexp.MustCompile(`^N-[0-9]{4,}$`)
)

func init() {
	objects.Register(&objects.Adapter{
		Type:       Type,
		Label:      "Eingang",
		Configured: func(c *intent.Config, p string) bool { return c.InboxDir != "" && objects.InDir(p, c.InboxDir, nameRE) },
		Convention: func(p string) bool { return objects.InDir(p, intent.DefaultInboxDir, nameRE) },
		ConfigKeys: []string{"inbox_dir"},
		Read:       read,
		Link:       link,
	})
}

// Fields sind die Angaben eines Eintrags im Vertrag über Status hinaus.
type Fields struct {
	Kind   string `json:"kind"`
	From   string `json:"from"`
	About  string `json:"about"`
	Date   string `json:"date"`
	Text   string `json:"text"`
	Result string `json:"result"`
	// aboutLine: Zeile von about: (für den Hinweis auf einen unbekannten Bezug).
	aboutLine int
}

// headLines liefert je Schlüssel des Kopfs seine Zeile (ab 1).
func headLines(lines []string) map[string]int {
	out := map[string]int{}
	if len(lines) == 0 || strings.TrimRight(lines[0], " \t") != "---" {
		return out
	}
	for i := 1; i < len(lines); i++ {
		l := lines[i]
		if strings.TrimRight(l, " \t") == "---" {
			break
		}
		if k, _, ok := strings.Cut(l, ":"); ok && k != "" && !strings.HasPrefix(k, " ") && !strings.HasPrefix(k, "#") {
			if _, seen := out[k]; !seen {
				out[k] = i + 1
			}
		}
	}
	return out
}

func str(m *yamlsubset.Map, k string) string {
	if s, ok := m.Get(k).(string); ok {
		return strings.TrimSpace(s)
	}
	return ""
}

// Title liefert den Titel eines Eintrags: die erste Zeile des Texts, auf
// höchstens 80 Zeichen gekürzt.
func Title(text string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	first = strings.TrimSpace(first)
	if utf8.RuneCountInString(first) > 80 {
		r := []rune(first)
		first = strings.TrimSpace(string(r[:79])) + "…"
	}
	return first
}

func read(_ *objects.Context, f objects.File) (*objects.Object, []objects.Finding) {
	var out []objects.Finding
	add := func(line int, kind, msg string) {
		out = append(out, objects.Finding{Path: f.Path, Line: line, Kind: kind, Message: msg})
	}
	name := path.Base(f.Path)
	m := fileRE.FindStringSubmatch(name)
	id := strings.TrimSuffix(name, ".md")
	if m != nil {
		id = m[1]
	} else {
		if p := regexp.MustCompile(`^N-[0-9]{4,}`).FindString(name); p != "" {
			id = p
		}
		add(1, objects.Error, fmt.Sprintf("Dateiname „%s“ hat nicht die Form N-0001-<slug>.md; der Slug besteht nur aus a-z, Ziffern und Bindestrichen.", name))
	}
	d := objects.ParseDoc(f.Text)
	fm, err := yamlsubset.Frontmatter(f.Text)
	if err != nil {
		add(1, objects.Error, "Kopf nicht lesbar: "+err.Error())
		return &objects.Object{ID: id, Title: id, Line: 1, Fields: Fields{}}, out
	}
	at := headLines(d.Lines)
	line := func(k string) int {
		if n := at[k]; n > 0 {
			return n
		}
		return 1
	}
	fields := Fields{Kind: current(oldKinds, str(fm, "kind")), From: current(oldFroms, str(fm, "from")), About: str(fm, "about"), Date: str(fm, "date"),
		Result: str(fm, "result"), aboutLine: line("about")}
	switch hid := str(fm, "id"); {
	case hid == "":
		add(1, objects.Error, fmt.Sprintf("Kennung fehlt im Kopf (id: %s).", id))
	case !idRE.MatchString(hid):
		add(line("id"), objects.Error, fmt.Sprintf("Kennung „%s“ hat die falsche Form; erwartet N- und vier Ziffern, z. B. N-0001.", hid))
	case m != nil && hid != m[1]:
		add(line("id"), objects.Error, fmt.Sprintf("Der Dateiname nennt %s, der Kopf %s; beides muss übereinstimmen.", m[1], hid))
	}
	if !contains(Kinds, fields.Kind) {
		add(line("kind"), objects.Error, fmt.Sprintf("Art „%s“ ist unbekannt; erlaubt: %s.", fields.Kind, strings.Join(Kinds, ", ")))
	}
	switch {
	case fields.From == "":
		add(line("from"), objects.Hint, "Herkunft fehlt (from: human oder agent); gilt als human.")
	case !contains(Froms, fields.From):
		add(line("from"), objects.Error, fmt.Sprintf("Herkunft „%s“ ist unbekannt; erlaubt: %s.", fields.From, strings.Join(Froms, ", ")))
	}
	if fields.About == "" {
		add(line("about"), objects.Error, "Bezug fehlt (about: z. B. ein Pfad, eine Kennung wie F-0003, ein Skill, ein leno-Befehl oder mod).")
	}
	status := str(fm, "status")
	switch {
	case !contains(Statuses, status):
		add(line("status"), objects.Error, fmt.Sprintf("Status „%s“ ist unbekannt; erlaubt: %s.", status, strings.Join(Statuses, ", ")))
	case needsResult[status] != "" && fields.Result == "":
		add(line("status"), objects.Error, fmt.Sprintf("Status „%s“ %s.", status, needsResult[status]))
	}
	if fields.Date == "" {
		add(line("date"), objects.Hint, "Datum fehlt (date: JJJJ-MM-TT).")
	}
	// Text: alles nach dem Kopf, ohne Leerzeilen am Rand; Zeile der ersten Zeile.
	textLine := 0
	var body []string
	for i := d.Body - 1; i >= 0 && i < len(d.Lines); i++ {
		if textLine == 0 && strings.TrimSpace(d.Lines[i]) == "" {
			continue
		}
		if textLine == 0 {
			textLine = i + 1
		}
		body = append(body, d.Lines[i])
	}
	fields.Text = strings.TrimSpace(strings.Join(body, "\n"))
	title := Title(fields.Text)
	if fields.Text == "" {
		add(1, objects.Hint, "Text fehlt.")
		title, textLine = id, 1
	}
	return &objects.Object{ID: id, Title: title, Line: textLine, Status: status, Fields: fields}, out
}

// link meldet ein ungültiges inbox_dir und Bezüge, die es nicht gibt: eine
// Kennung ohne Objekt oder einen Pfad ohne Datei. Skills, Befehle, mod und
// freie Wörter prüft leno nicht (Vorschlag, offen).
func link(ix *objects.Index) ([]objects.Relation, []objects.Finding) {
	var out []objects.Finding
	if p := ix.Ctx.Config.InboxProblem; p != "" {
		out = append(out, objects.Finding{Path: "leno.yaml", Line: ix.Ctx.ConfigLine("inbox_dir"), Kind: objects.Error, Message: p})
	}
	var rels []objects.Relation
	for _, o := range ix.OfType(Type) {
		f, ok := o.Fields.(Fields)
		if !ok || f.About == "" || IsPlugin(f.About) {
			continue
		}
		missing := ""
		switch typ, id := refType(f.About); {
		case typ != "":
			t := ix.Get(typ, id)
			if t == nil {
				missing = id
			} else if t != o {
				rels = append(rels, objects.Relation{Kind: objects.References, From: o.Key(), To: t.Key()})
			}
		case strings.Contains(f.About, "/") || strings.HasSuffix(f.About, ".md"):
			p, _, _ := strings.Cut(f.About, ":") // Pfad:Zeile
			p = strings.TrimPrefix(p, "./")
			if c, ok := cleanRel(p); !ok {
				missing = f.About
			} else if _, err := os.Stat(filepath.Join(ix.Ctx.Root, filepath.FromSlash(c))); err != nil {
				missing = f.About
			} else if t := ix.At(c); t != nil && t != o {
				rels = append(rels, objects.Relation{Kind: objects.References, From: o.Key(), To: t.Key()})
			}
		}
		if missing != "" {
			out = append(out, objects.Finding{Path: o.Path, Line: f.aboutLine, Kind: objects.Hint,
				Message: fmt.Sprintf("Bezug „%s“ gibt es im Repo nicht.", missing)})
		}
	}
	return rels, out
}

var refRE = regexp.MustCompile(`^(F|I|ADR|N)-[0-9]{4,}$`)

// refType ordnet eine Kennung ihrem Typ zu (F-0003 → feature); leer, wenn
// der Bezug keine Kennung ist.
func refType(about string) (string, string) {
	m := refRE.FindStringSubmatch(about)
	if m == nil {
		return "", ""
	}
	return map[string]string{"F": "feature", "I": "intent", "ADR": "adr", "N": Type}[m[1]], about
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

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
