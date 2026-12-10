package objects

import (
	"path"
	"regexp"
	"strings"
)

// Doc ist eine Markdown-Datei, zerlegt nach Überschriften. Zeilen sind ab 1
// gezählt und beziehen sich auf die ganze Datei (mit Frontmatter).
type Doc struct {
	Lines    []string
	Title    string // Text der ersten „# “-Überschrift
	TitleAt  int
	Sections []Section // „## “-Abschnitte in Reihenfolge
	Body     int       // erste Zeile nach dem Frontmatter
}

// Section ist ein „## “-Abschnitt; Lines sind seine Zeilen ohne Überschrift.
type Section struct {
	Name  string
	Line  int
	Start int // erste Zeile des Inhalts
	Lines []string
}

// Empty meldet, ob der Abschnitt nur Leerzeilen oder Kommentare enthält.
func (s Section) Empty() bool {
	for _, l := range s.Lines {
		t := strings.TrimSpace(l)
		if t != "" && !(strings.HasPrefix(t, "<!--") && strings.HasSuffix(t, "-->")) {
			return false
		}
	}
	return true
}

// Section liefert einen Abschnitt nach Namen.
func (d *Doc) Section(name string) (Section, bool) {
	for _, s := range d.Sections {
		if s.Name == name {
			return s, true
		}
	}
	return Section{}, false
}

var fence = regexp.MustCompile("^\\s*(```|~~~)")

// Prose erkennt Zeilen, die nicht zum Fließtext gehören: Code-Blöcke (samt
// Zaunzeilen) und HTML-Kommentare. Zeilen der Reihe nach an Skip geben.
type Prose struct{ inFence, inComment bool }

// Skip meldet, ob die Zeile in einem Code-Block oder Kommentar liegt.
func (p *Prose) Skip(l string) bool {
	t := strings.TrimSpace(l)
	switch {
	case fence.MatchString(l):
		p.inFence = !p.inFence
	case p.inFence:
	case p.inComment:
		if strings.Contains(l, "-->") {
			p.inComment = false
		}
	case strings.HasPrefix(t, "<!--"):
		p.inComment = !strings.Contains(t, "-->")
	default:
		return false
	}
	return true
}

// ParseDoc zerlegt einen Text. Überschriften in Code-Blöcken, Kommentaren und
// im Frontmatter zählen nicht.
func ParseDoc(text string) *Doc {
	lines := strings.Split(text, "\n")
	d := &Doc{Lines: lines, Body: 1}
	i := 0
	if len(lines) > 0 && strings.TrimRight(lines[0], " \t") == "---" {
		for j := 1; j < len(lines); j++ {
			if strings.TrimRight(lines[j], " \t") == "---" {
				i = j + 1
				d.Body = j + 2
				break
			}
		}
	}
	inFence, inComment := false, false
	var cur *Section
	for ; i < len(lines); i++ {
		l := lines[i]
		heading := ""
		switch {
		case fence.MatchString(l):
			inFence = !inFence
		case inFence:
		case inComment:
			if strings.Contains(l, "-->") {
				inComment = false
			}
		case strings.HasPrefix(strings.TrimSpace(l), "<!--") && !strings.Contains(l, "-->"):
			inComment = true
		default:
			heading = l
		}
		switch {
		case strings.HasPrefix(heading, "# ") && d.Title == "":
			d.Title = strings.TrimSpace(heading[2:])
			d.TitleAt = i + 1
			continue
		case strings.HasPrefix(heading, "## "):
			d.Sections = append(d.Sections, Section{Name: strings.TrimSpace(heading[3:]), Line: i + 1, Start: i + 2})
			cur = &d.Sections[len(d.Sections)-1]
			continue
		}
		if cur != nil {
			cur.Lines = append(cur.Lines, l)
		}
	}
	return d
}

// Headings liefert die „## “-Überschriften eines Textes (Schema einer Vorlage).
func Headings(text string) []string {
	var out []string
	for _, s := range ParseDoc(text).Sections {
		out = append(out, s.Name)
	}
	return out
}

// Link ist ein Markdown-Link auf eine Datei im Repo.
type Link struct {
	Target string // relativ zum Repo, ohne Anker
	Line   int
}

var linkRE = regexp.MustCompile(`\]\(([^)\s]+)\)`)

// Links liefert die Links einer Datei auf Dateien im Repo, in Reihenfolge.
// Externe Links, Anker allein und Ziele außerhalb des Repos entfallen.
func Links(file string, d *Doc) []Link {
	var out []Link
	inFence := false
	for i, l := range d.Lines {
		if fence.MatchString(l) {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		for _, m := range linkRE.FindAllStringSubmatch(l, -1) {
			t := m[1]
			if strings.Contains(t, "://") || strings.HasPrefix(t, "mailto:") || strings.HasPrefix(t, "#") || strings.HasPrefix(t, "/") {
				continue
			}
			if k := strings.IndexByte(t, '#'); k >= 0 {
				t = t[:k]
			}
			p := path.Clean(path.Join(path.Dir(file), t))
			if p == "." || p == ".." || strings.HasPrefix(p, "../") {
				continue
			}
			out = append(out, Link{Target: p, Line: i + 1})
		}
	}
	return out
}

// Paragraph liefert den ersten Absatz eines Abschnitts, auf eine Zeile gebracht.
func Paragraph(s Section) string {
	var parts []string
	for _, l := range s.Lines {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "<!--") {
			if len(parts) > 0 {
				break
			}
			continue
		}
		parts = append(parts, t)
	}
	return strings.Join(parts, " ")
}
