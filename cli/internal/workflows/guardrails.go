package workflows

import (
	"fmt"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	"github.com/LeonNonnast/leno_plugin/cli/internal/pytext"
)

// Bausteine aus guardrails.md (Leno Guide). Die Namen sind die
// ##-Überschriften der Datei.
const (
	secContext           = "Kontext"
	secExecSelf          = "Ausführung selbst"
	secExecSubagents     = "Ausführung über Subagenten"
	secExecSubagentsImpl = "Ausführung über Subagenten bei Umsetzung"
	secFinish            = "Abschluss"
	secOwnBranch         = "Eigener Branch"
	secOwnBranchNoIntent = "Eigener Branch ohne Intent"
	secSharedBranch      = "Gemeinsamer Branch"
	secRemote            = "Mit Remote"
	secNoRemote          = "Ohne Remote"
	secFinishRelease     = "Abschluss bei Release"
	secReleaseRemote     = "Release mit Remote"
	secReleaseNoRemote   = "Release ohne Remote"
	secReleaseNoDevelop  = "Release ohne Entwicklungs-Branch"
	secPrecedence        = "Vorrang"
	secGuardrails        = "Leitplanken"
	secGuardrailsImpl    = "Leitplanken bei Umsetzung"
	secPrivate           = "Privat"
	secBusiness          = "Geschäftlich"
	secUnclear           = "Privat oder geschäftlich unklar"
	secTarget            = "Ziel"
	secTargetRelease     = "Ziel bei Release"
)

var sections = []string{secContext, secExecSelf, secExecSubagents, secExecSubagentsImpl, secFinish, secOwnBranch, secOwnBranchNoIntent,
	secSharedBranch, secRemote, secNoRemote, secFinishRelease, secReleaseRemote, secReleaseNoRemote, secReleaseNoDevelop,
	secPrecedence, secGuardrails, secGuardrailsImpl, secPrivate, secBusiness, secUnclear, secTarget, secTargetRelease}

// Guardrails sind die Bausteine, die leno an jeden Prompt hängt.
type Guardrails struct {
	text map[string]string
}

// body liefert die Zeilen außerhalb von HTML-Kommentaren und Codeblöcken.
func proseLines(text string) []string {
	var out []string
	p := &objects.Prose{}
	for _, l := range strings.Split(pytext.UniversalNewlines(pytext.TrimBOM(text)), "\n") {
		if p.Skip(l) {
			continue
		}
		out = append(out, l)
	}
	return out
}

// ParseGuardrails liest guardrails.md; jede ##-Überschrift ist ein Baustein.
func ParseGuardrails(rel, text string) (*Guardrails, []Finding) {
	g := &Guardrails{text: map[string]string{}}
	cur := ""
	var buf []string
	flush := func() {
		if cur != "" {
			g.text[cur] = strings.TrimSpace(strings.Join(buf, "\n"))
		}
		buf = nil
	}
	for _, l := range proseLines(text) {
		if strings.HasPrefix(l, "## ") {
			flush()
			cur = strings.TrimSpace(l[3:])
			continue
		}
		buf = append(buf, l)
	}
	flush()
	var out []Finding
	for _, s := range sections {
		if g.text[s] == "" {
			out = append(out, Finding{Path: rel, Line: 1, Kind: objects.Error, Message: fmt.Sprintf("Baustein „## %s“ fehlt oder ist leer.", s)})
		}
	}
	if len(out) > 0 {
		return nil, out
	}
	return g, nil
}

// ExtraGuardrails liefert die Aufzählungspunkte einer repo-eigenen
// guardrails.md: Leitplanken, die das Repo ergänzt (Vorschlag, offen).
func ExtraGuardrails(text string) []string {
	var out []string
	for _, l := range proseLines(text) {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "- ") && strings.TrimSpace(t[2:]) != "" {
			out = append(out, "- "+cleanText(strings.TrimSpace(t[2:]), false))
		}
	}
	return out
}

// fill setzt interne Werte in einen Baustein, in einem Durchgang. Eine Zeile,
// in der ein Platzhalter leer bleibt, entfällt.
func (g *Guardrails) fill(name string, vals map[string]string) string {
	var lines []string
	for _, l := range strings.Split(g.text[name], "\n") {
		empty := false
		l = placeholderRE.ReplaceAllStringFunc(l, func(m string) string {
			v := vals[strings.TrimSpace(m[2:len(m)-2])]
			if v == "" {
				empty = true
			}
			return v
		})
		if !empty {
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, "\n")
}
