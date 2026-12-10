// Package textsafe bereinigt Text aus Repo-Dateien und aus git, bevor leno
// ihn lesbar auf das Terminal schreibt. Das JSON bleibt unverändert.
package textsafe

import "strings"

// unsafeRune: Steuer-, Zeilentrenn- und Richtungszeichen. Sie könnten die
// Terminalausgabe verfälschen; dieselbe Zeichenklasse wie CONTROL_CHARS in
// smr/claude-mod/hooks/model.ts.
func unsafeRune(r rune) bool {
	return r <= 0x1f || (r >= 0x7f && r <= 0x9f) || r == 0x200e || r == 0x200f || r == 0x2028 || r == 0x2029 ||
		(r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069)
}

// Clean ersetzt diese Zeichen durch ein Leerzeichen.
func Clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unsafeRune(r) {
			return ' '
		}
		return r
	}, s)
}
