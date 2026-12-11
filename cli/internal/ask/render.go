package ask

import (
	"bytes"
	"crypto/rand"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
)

//go:embed page.html
var page []byte

const (
	keyPlaceholder    = "__LENO_ASK_KEY__"
	schemaPlaceholder = "__LENO_ASK_SCHEMA__"
)

var keyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// NewKey liefert einen zufälligen, einmaligen Schlüssel (32 Byte, base64url
// ohne Auffüllung); er steht in der Adresse und im Header X-Leno-Key.
func NewKey() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// Render setzt Schlüssel und Fragebogen in die Seite. Erst den Schlüssel,
// dann den Fragebogen, damit Text im Fragebogen nie ersetzt wird. Der
// Fragebogen steht kompakt und mit < > & als JSON-Escapes (json.HTMLEscape)
// im script-Element; „</script>“ im Text beendet es so nicht.
func Render(f *Form, key string) ([]byte, error) {
	if !keyPattern.MatchString(key) {
		return nil, fmt.Errorf("Schlüssel darf nur A–Z, a–z, 0–9, _ und - enthalten")
	}
	var data bytes.Buffer
	json.HTMLEscape(&data, f.raw)
	out, err := replaceOnce(page, keyPlaceholder, []byte(key))
	if err != nil {
		return nil, err
	}
	return replaceOnce(out, schemaPlaceholder, data.Bytes())
}

func replaceOnce(src []byte, placeholder string, value []byte) ([]byte, error) {
	if n := bytes.Count(src, []byte(placeholder)); n != 1 {
		return nil, fmt.Errorf("Seite enthält den Platzhalter %s %d-mal statt einmal", placeholder, n)
	}
	return bytes.Replace(src, []byte(placeholder), value, 1), nil
}
