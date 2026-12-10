// Package report enthält gemeinsame Ausgaben der Leno-Befehle.
package report

import (
	"fmt"
	"io"
)

// AbortHint ist der nächste Schritt, wenn ein Befehl selbst scheitert.
const AbortHint = "Meldung beheben; im Notfall einmalig 'git commit --no-verify' – die CI prüft nach."

// Abort gibt einen Abbruch im Leno-Format aus und liefert Exit-Code 1
// (wie der Abbruch in leno_check.py).
func Abort(w io.Writer, err error) int {
	fmt.Fprintf(w, "LENO · Prüfung abgebrochen: %s\n  → Weiter: %s\n", err, AbortHint)
	return 1
}
