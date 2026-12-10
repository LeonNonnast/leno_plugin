//go:build !unix

package install

// writable: Ohne Unix-Rechte prüft leno nicht vorab; scheitert der Client,
// steht seine Meldung im Ergebnis.
func writable(string) error { return nil }
