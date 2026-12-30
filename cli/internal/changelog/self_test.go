package changelog_test

// TestModSelf schreibt mit -self die echte Ausgabe von `leno changelog --json`
// für dieses Repo als Testdaten des Mods (smr/claude-mod/tests/changelog.self.ts,
// Feature changelog-view AC-07). Das Repo ändert sich mit jeder Arbeit; ohne
// -self prüft der Test deshalb nur, dass die Datei da ist und dieselbe Fassung
// des Vertrags hat wie leno.

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/LeonNonnast/leno_plugin/cli/internal/changelog"
	"github.com/LeonNonnast/leno_plugin/cli/internal/gitx"
)

var self = flag.Bool("self", false, "Testdaten des Mods aus diesem Repo neu schreiben")

const selfHead = "// Echte Ausgabe von `leno changelog --json` für dieses Repo (Feature changelog-view, AC-07).\n" +
	"// Erzeugt mit: (cd cli && go test ./internal/changelog -run TestModSelf -self); nicht von Hand ändern.\n" +
	"export const CHANGELOG_SELF = "

func TestModSelf(t *testing.T) {
	cp := filepath.Join("..", "..", "..", "smr", "claude-mod", "tests", "changelog.self.ts")
	if *self {
		root, err := gitx.Root(filepath.Join("..", "..", ".."))
		if err != nil || root == "" {
			t.Fatalf("kein Repo: %v", err)
		}
		o, err := changelog.Read(root, true)
		if err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		if err := o.JSON(&b); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(cp, append([]byte(selfHead), b.Bytes()...), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(cp)
	if err != nil {
		t.Fatalf("%s fehlt; mit -self erzeugen (%v)", cp, err)
	}
	var d struct {
		Format string `json:"format"`
	}
	if err := json.Unmarshal(bytes.TrimPrefix(b, []byte(selfHead)), &d); err != nil || d.Format != changelog.Format {
		t.Errorf("%s hat eine andere Fassung (%s); mit -self neu erzeugen (%v)", cp, d.Format, err)
	}
}
