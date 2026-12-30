// Package yamlsubset liest die YAML-Teilmenge der Leno-Dateien (leno.yaml,
// Intent-Frontmatter): Schlüssel/Wert-Paare, Block- und Flow-Listen,
// Kommentare, Anführungszeichen. Verhalten wie leno_common.py (parse_yaml,
// frontmatter), damit Go- und Python-Prüfung dasselbe lesen.
//
// Werte sind string, nil, []any oder *Map.
package yamlsubset

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/LeonNonnast/leno_plugin/cli/internal/pytext"
)

// Map ist eine Zuordnung, die die Reihenfolge der Schlüssel behält.
type Map struct {
	keys []string
	vals map[string]any
}

// NewMap legt eine leere Map an.
func NewMap() *Map { return &Map{vals: map[string]any{}} }

// Set setzt einen Wert; ein bestehender Schlüssel behält seine Position.
func (m *Map) Set(k string, v any) {
	if _, ok := m.vals[k]; !ok {
		m.keys = append(m.keys, k)
	}
	m.vals[k] = v
}

// Get liefert den Wert (nil, wenn der Schlüssel fehlt).
func (m *Map) Get(k string) any { return m.vals[k] }

// Has meldet, ob der Schlüssel vorhanden ist.
func (m *Map) Has(k string) bool { _, ok := m.vals[k]; return ok }

// Keys liefert die Schlüssel in Einfügereihenfolge.
func (m *Map) Keys() []string { return append([]string(nil), m.keys...) }

// MarshalJSON schreibt die Schlüssel in Einfügereihenfolge.
func (m *Map) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range m.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, err := marshal(k)
		if err != nil {
			return nil, err
		}
		vb, err := marshal(m.vals[k])
		if err != nil {
			return nil, err
		}
		b.Write(kb)
		b.WriteByte(':')
		b.Write(vb)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

func marshal(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}

var keyRE = regexp.MustCompile(`^([A-Za-z0-9_.\-]+):(?:` + pytext.Space + `+(.*))?$`)

type line struct {
	ind  int
	text string
}

func lstrip(s string) string { return pytext.LStrip(s) }

func stripComment(s string) string {
	var out []rune
	var quote rune
	runes := []rune(s)
	for i, ch := range runes {
		if quote != 0 {
			if ch == quote {
				quote = 0
			}
		} else if ch == '"' || ch == '\'' {
			quote = ch
		} else if ch == '#' && (i == 0 || runes[i-1] == ' ' || runes[i-1] == '\t') {
			break
		}
		out = append(out, ch)
	}
	return pytext.RStrip(string(out))
}

func splitFlow(s string) []string {
	var parts []string
	var cur []rune
	var quote rune
	for _, ch := range s {
		if quote != 0 {
			if ch == quote {
				quote = 0
			}
		} else if ch == '"' || ch == '\'' {
			quote = ch
		} else if ch == ',' {
			parts = append(parts, string(cur))
			cur = nil
			continue
		}
		cur = append(cur, ch)
	}
	parts = append(parts, string(cur))
	out := []string{}
	for _, p := range parts {
		if pytext.Strip(p) != "" {
			out = append(out, p)
		}
	}
	return out
}

func scalar(s string) any {
	s = pytext.Strip(s)
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		out := []any{}
		for _, x := range splitFlow(s[1 : len(s)-1]) {
			out = append(out, scalar(x))
		}
		return out
	}
	if r := []rune(s); len(r) >= 2 && r[0] == r[len(r)-1] && (r[0] == '"' || r[0] == '\'') {
		return string(r[1 : len(r)-1])
	}
	if s == "" || s == "~" || s == "null" {
		return nil
	}
	return s
}

// Parse liest einen YAML-Text der Teilmenge. Ein BOM am Anfang wird ignoriert.
func Parse(text string) (any, error) {
	var lines []line
	for _, raw := range pytext.SplitLines(pytext.TrimBOM(text)) {
		if pytext.Strip(raw) == "" || strings.HasPrefix(lstrip(raw), "#") {
			continue
		}
		lead := raw[:len(raw)-len(lstrip(raw))]
		if strings.Contains(lead, "\t") {
			return nil, errors.New("Tabulator in der Einrückung; bitte Leerzeichen verwenden.")
		}
		s := stripComment(raw)
		if pytext.Strip(s) != "" {
			ind := utf8.RuneCountInString(s) - utf8.RuneCountInString(lstrip(s))
			lines = append(lines, line{ind, pytext.Strip(s)})
		}
	}
	if len(lines) == 0 {
		return NewMap(), nil
	}
	obj, i, err := block(lines, 0, lines[0].ind)
	if err != nil {
		return nil, err
	}
	if i != len(lines) {
		return nil, fmt.Errorf("Unerwartete Einrückung bei „%s“.", lines[i].text)
	}
	return obj, nil
}

func isItem(text string) bool { return text == "-" || strings.HasPrefix(text, "- ") }

func block(lines []line, i, ind int) (any, int, error) {
	if isItem(lines[i].text) {
		return list(lines, i, ind)
	}
	return mapping(lines, i, ind)
}

func mapping(lines []line, i, ind int) (any, int, error) {
	d := NewMap()
	for i < len(lines) && lines[i].ind == ind && !isItem(lines[i].text) {
		m := keyRE.FindStringSubmatch(lines[i].text)
		if m == nil {
			return nil, i, fmt.Errorf("Zeile nicht lesbar: „%s“.", lines[i].text)
		}
		key, rest := m[1], m[2]
		i++
		if rest != "" {
			d.Set(key, scalar(rest))
		} else if i < len(lines) && (lines[i].ind > ind || (lines[i].ind == ind && isItem(lines[i].text))) {
			v, j, err := block(lines, i, lines[i].ind)
			if err != nil {
				return nil, j, err
			}
			d.Set(key, v)
			i = j
		} else {
			d.Set(key, nil)
		}
	}
	return d, i, nil
}

func list(lines []line, i, ind int) (any, int, error) {
	out := []any{}
	for i < len(lines) && lines[i].ind == ind && isItem(lines[i].text) {
		item := pytext.Strip(lines[i].text[1:])
		i++
		if item != "" && !strings.ContainsAny(item[:1], `"'[`) && keyRE.MatchString(item) {
			subInd := ind + 2
			if i < len(lines) && lines[i].ind > ind {
				subInd = lines[i].ind
			}
			sub := []line{{subInd, item}}
			for i < len(lines) && lines[i].ind > ind {
				sub = append(sub, lines[i])
				i++
			}
			v, j, err := mapping(sub, 0, subInd)
			if err != nil {
				return nil, i, err
			}
			if j != len(sub) {
				return nil, i, fmt.Errorf("Unerwartete Einrückung bei „%s“.", sub[j].text)
			}
			out = append(out, v)
		} else if item == "" && i < len(lines) && lines[i].ind > ind {
			v, j, err := block(lines, i, lines[i].ind)
			if err != nil {
				return nil, j, err
			}
			out = append(out, v)
			i = j
		} else {
			out = append(out, scalar(item))
		}
	}
	return out, i, nil
}

var fmRE = regexp.MustCompile(`(?s)\A---[ \t]*\n(.*?)\n---[ \t]*(?:\n|\z)`)

// Frontmatter liest den YAML-Kopf zwischen zwei „---“-Zeilen.
func Frontmatter(text string) (*Map, error) {
	text = pytext.UniversalNewlines(pytext.TrimBOM(text))
	m := fmRE.FindStringSubmatch(text)
	if m == nil {
		return nil, errors.New("Kein YAML-Frontmatter zwischen zwei „---“-Zeilen gefunden.")
	}
	data, err := Parse(m[1])
	if err != nil {
		return nil, err
	}
	d, ok := data.(*Map)
	if !ok {
		return nil, errors.New("Frontmatter muss aus Schlüssel/Wert-Paaren bestehen.")
	}
	return d, nil
}

// Str gibt einen Wert so aus wie Pythons str() (für Meldungen und Vergleiche).
func Str(v any) string {
	switch x := v.(type) {
	case nil:
		return "None"
	case string:
		return x
	default:
		return Repr(v)
	}
}

// Repr gibt einen Wert so aus wie Pythons repr() (vereinfacht).
func Repr(v any) string {
	switch x := v.(type) {
	case nil:
		return "None"
	case string:
		return "'" + x + "'"
	case []any:
		parts := make([]string, len(x))
		for i, e := range x {
			parts[i] = Repr(e)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *Map:
		parts := make([]string, 0, len(x.keys))
		for _, k := range x.keys {
			parts = append(parts, Repr(k)+": "+Repr(x.vals[k]))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	default:
		return fmt.Sprint(x)
	}
}
