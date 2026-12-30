package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOfficeContext(t *testing.T) {
	e := newOffice(t, true)
	const catalog = "https://office.nonnast.dev/a2ui/catalogs/office/v1/catalog.json"
	dir := t.TempDir()
	file := func(name, components string) string {
		p := filepath.Join(dir, name)
		doc := `{"version":"1.0","createSurface":{"surfaceId":"q","catalogId":"` + catalog + `","components":[` + components + `]}}`
		if err := os.WriteFile(p, []byte(doc), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	letter := file("letter.json", `{"id":"root","component":"Column","children":["s"]},{"id":"s","component":"Summary","text":"Kurz"}`)
	ask := file("ask.json", `{"id":"root","component":"Column","children":["s","send"]},{"id":"s","component":"Summary","text":"Kurz"},
		{"id":"send","component":"Button","child":"t","action":{"event":{"name":"submit"}}},{"id":"t","component":"Text","text":"Antworten"}`)

	for _, args := range [][]string{{"ask", "Wie?", "--form", ask}, {"inbox", "send", "human", "Fertig.", "--form", letter}} {
		if code, _, errOut := e.run(t, args...); code != 0 || strings.Contains(errOut, "Einzelheiten") {
			t.Fatalf("%v: %d %s", args, code, errOut)
		}
	}
	if body := e.server.Requests[len(e.server.Requests)-1].Body; !strings.Contains(body, `"document":{`) {
		t.Fatalf("Körper: %s", body)
	}
	// Eingaben gehören nicht in einen Brief, --form nicht in Post an Assistenten.
	for _, args := range [][]string{{"inbox", "send", "human", "x", "--form", ask}, {"inbox", "send", "CLI 2", "x", "--form", letter}} {
		if code, _, _ := e.run(t, args...); code != 2 {
			t.Fatalf("%v: %d", args, code)
		}
	}

	e.server.Do(func() { e.server.NoDetails = true })
	for _, args := range [][]string{{"ask", "Wie?", "--form", ask}, {"inbox", "send", "human", "Fertig.", "--form", letter}} {
		if code, _, errOut := e.run(t, args...); code != 0 || !strings.Contains(errOut, "Einzelheiten") {
			t.Fatalf("älteres Büro %v: %d %s", args, code, errOut)
		}
	}

	e.server.Do(func() { e.server.NoDetails, e.server.Brief = false, true })
	for _, args := range [][]string{{"ask", "Wie?", "--form", ask}, {"inbox", "send", "human", "Fertig.", "--form", letter}} {
		if code, out, _ := e.run(t, append(args, "--json")...); code != 1 || !strings.Contains(out, `"brief_only"`) {
			t.Fatalf("Kurzfassung %v: %d %s", args, code, out)
		}
	}
}
