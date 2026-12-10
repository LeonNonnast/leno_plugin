// Package pytext bildet Pythons Text-Grundlagen nach, auf die sich die
// Leno-Regeln stützen: Leerraum (str.isspace, \s in re), Zeilen (str.splitlines)
// und das Entfernen eines BOM.
package pytext

import (
	"strings"
	"unicode"
)

// WS ist eine Regex-Zeichenklasse (ohne Klammern) für Leerraum wie Pythons \s.
const WS = `\t\n\v\f\r\x{1c}-\x{1f}\x{85}\p{Z}`

// Space ist \s, NonSpace ist \S – für Go-Regexps.
const (
	Space    = `[` + WS + `]`
	NonSpace = `[^` + WS + `]`
)

// IsSpace entspricht str.isspace für ein Zeichen.
func IsSpace(r rune) bool {
	switch {
	case r >= '\t' && r <= '\r', r >= 0x1c && r <= 0x1f, r == 0x85:
		return true
	}
	return unicode.Is(unicode.Z, r)
}

// Strip, LStrip und RStrip entsprechen str.strip, lstrip und rstrip.
func Strip(s string) string  { return strings.TrimFunc(s, IsSpace) }
func LStrip(s string) string { return strings.TrimLeftFunc(s, IsSpace) }
func RStrip(s string) string { return strings.TrimRightFunc(s, IsSpace) }

func isBreak(r rune) bool {
	switch r {
	case '\n', '\r', '\v', '\f', 0x1c, 0x1d, 0x1e, 0x85, 0x2028, 0x2029:
		return true
	}
	return false
}

// SplitLines entspricht str.splitlines() (Zeilenenden werden entfernt).
func SplitLines(s string) []string {
	var out []string
	r := []rune(s)
	start := 0
	for i := 0; i < len(r); i++ {
		if !isBreak(r[i]) {
			continue
		}
		out = append(out, string(r[start:i]))
		if r[i] == '\r' && i+1 < len(r) && r[i+1] == '\n' {
			i++
		}
		start = i + 1
	}
	if start < len(r) {
		out = append(out, string(r[start:]))
	}
	return out
}

// UniversalNewlines wandelt \r\n und \r in \n, wie Python beim Lesen von Text.
func UniversalNewlines(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

// bom ist U+FEFF als UTF-8.
const bom = "\xef\xbb\xbf"

// TrimBOM entfernt ein Byte-Order-Mark am Textanfang.
func TrimBOM(s string) string { return strings.TrimPrefix(s, bom) }
