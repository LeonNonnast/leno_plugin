// Package textsafe bereinigt Text aus Repo-Dateien und aus git, bevor leno
// ihn lesbar auf das Terminal schreibt. Das JSON bleibt unverändert.
package textsafe

import "strings"

// Unsafe: Steuer-, Zeilentrenn- und Richtungszeichen. Sie könnten die
// Terminalausgabe verfälschen; dieselbe Zeichenklasse wie CONTROL_CHARS in
// smr/claude-mod/hooks/model.ts. Einziger Ort dieser Zeichenklasse in leno.
func Unsafe(r rune) bool {
	return r <= 0x1f || (r >= 0x7f && r <= 0x9f) || r == 0x200e || r == 0x200f || r == 0x2028 || r == 0x2029 ||
		(r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069)
}

// Clean ersetzt diese Zeichen durch ein Leerzeichen.
func Clean(s string) string {
	return strings.Map(func(r rune) rune {
		if Unsafe(r) {
			return ' '
		}
		return r
	}, s)
}

// CleanLines ersetzt diese Zeichen durch ein Leerzeichen, lässt aber
// Zeilenumbrüche (\n, auch aus \r\n) stehen.
func CleanLines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.Map(func(r rune) rune {
		if r == '\n' {
			return r
		}
		if Unsafe(r) {
			return ' '
		}
		return r
	}, s)
}
