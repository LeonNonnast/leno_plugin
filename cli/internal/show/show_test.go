package show_test

// leno show für dieses Repo als Testdaten des Mods (Feature feature-tree,
// AC-14). Das Repo ändert sich mit jeder Arbeit; ohne -self prüft der Test nur,
// dass die Datei da ist und dieselbe Fassung des Vertrags hat wie leno.

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/LeonNonnast/my-plugins/cli/internal/objects/all"
	"github.com/LeonNonnast/my-plugins/cli/internal/show"
)

var self = flag.Bool("self", false, "Ausgabe für dieses Repo als Testdaten des Mods schreiben")

// selfIDs: eine Entscheidung und ein Intent dieses Repos.
var selfIDs = []string{"ADR-0003", "I-0015"}

const selfHead = "// Echte Ausgabe von `leno show <kennung> --json` für dieses Repo (Feature feature-tree, AC-14).\n" +
	"// Erzeugt mit: (cd cli && go test ./internal/show -run TestModSelfShow -self); nicht von Hand ändern.\n" +
	"export const SELF_SHOW: Record<string, unknown> = "

func TestModSelfShow(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	cp := filepath.Join(root, "smr", "claude-mod", "tests", "self-show.golden.ts")
	if *self {
		var b bytes.Buffer
		b.WriteString("{\n")
		for i, id := range selfIDs {
			var one bytes.Buffer
			if err := show.Read(root, id).JSON(&one); err != nil {
				t.Fatal(err)
			}
			key, _ := json.Marshal(id)
			b.WriteString("  " + string(key) + ": ")
			b.Write(bytes.TrimRight(bytes.ReplaceAll(one.Bytes(), []byte("\n"), []byte("\n  ")), " \n"))
			if i < len(selfIDs)-1 {
				b.WriteString(",")
			}
			b.WriteString("\n")
		}
		b.WriteString("}\n")
		if err := os.WriteFile(cp, append([]byte(selfHead), b.Bytes()...), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	raw, err := os.ReadFile(cp)
	if err != nil {
		t.Fatalf("%s fehlt; mit -self erzeugen (%v)", cp, err)
	}
	var d map[string]struct {
		Format string `json:"format"`
		Found  bool   `json:"found"`
	}
	if err := json.Unmarshal(bytes.TrimPrefix(raw, []byte(selfHead)), &d); err != nil {
		t.Fatalf("%s nicht lesbar: %v", cp, err)
	}
	for _, id := range selfIDs {
		if d[id].Format != show.Format || !d[id].Found {
			t.Errorf("%s: %s hat eine andere Fassung oder fehlt (%+v); mit -self neu erzeugen", cp, id, d[id])
		}
	}
}
