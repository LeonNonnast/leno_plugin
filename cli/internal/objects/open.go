package objects

import (
	"regexp"
	"strings"
)

// OpenQuestion ist ein ungeklärter Vorschlag oder eine offene Fachfrage in einer
// Datei (Feature work-progress, „Zu erledigen“).
type OpenQuestion struct {
	Line int    `json:"line"`
	Text string `json:"text"`
}

// OpenSection ist der Abschnitt, in dem Listenpunkte mit „Offen:“ als offene
// Fachfrage zählen.
const OpenSection = "Verweise und offene Fachfragen"

var (
	// proposalRE: das Kennzeichen „(Vorschlag, offen“.
	proposalRE = regexp.MustCompile(`\(Vorschlag, offen`)
	// quotedRE: Zitate („…“, "…" oder in `…`); ein Kennzeichen darin zählt
	// nicht, damit Erklärungen des Kennzeichens nicht als offen gelten.
	quotedRE   = regexp.MustCompile("`[^`]*`|„[^“]*“|\"[^\"]*\"")
	openItemRE = regexp.MustCompile(`^[-*]\s+Offen:`)
	markerRE   = regexp.MustCompile(`^[-*]\s+`)
)

// OpenQuestions liefert die ungeklärten Vorschläge einer Datei, je Zeile
// höchstens einmal (Erkennungsregel: Vorschlag, offen):
//
//   - jede Zeile mit dem Kennzeichen „(Vorschlag, offen“,
//   - jeder Listenpunkt „Offen: …“ im Abschnitt „Verweise und offene Fachfragen“.
//
// Frontmatter, Code-Blöcke und HTML-Kommentare zählen nicht.
func OpenQuestions(d *Doc) []OpenQuestion {
	out := []OpenQuestion{}
	inFence, inComment := false, false
	section := ""
	for i := d.Body - 1; i >= 0 && i < len(d.Lines); i++ {
		l := d.Lines[i]
		t := strings.TrimSpace(l)
		switch {
		case fence.MatchString(l):
			inFence = !inFence
			continue
		case inFence:
			continue
		case inComment:
			if strings.Contains(l, "-->") {
				inComment = false
			}
			continue
		case strings.HasPrefix(t, "<!--"):
			inComment = !strings.Contains(t, "-->")
			continue
		case strings.HasPrefix(l, "## "):
			section = strings.TrimSpace(l[3:])
			continue
		}
		if proposalRE.MatchString(quotedRE.ReplaceAllString(t, "")) || (section == OpenSection && openItemRE.MatchString(t)) {
			out = append(out, OpenQuestion{Line: i + 1, Text: markerRE.ReplaceAllString(t, "")})
		}
	}
	return out
}
