package all_test

// AC-01: Ein neuer Objekttyp ist ein Adapter, der sich einträgt. Seine
// Objekte erscheinen in der Ausgabe; die Ausgabe der bestehenden Typen
// bleibt unverändert. Eigenes Testpaket, weil die Registry global ist.

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	_ "github.com/LeonNonnast/leno_plugin/cli/internal/objects/all"
)

type doc struct {
	Types     []string          `json:"types"`
	Objects   []json.RawMessage `json:"objects"`
	Relations []json.RawMessage `json:"relations"`
	Findings  []json.RawMessage `json:"findings"`
}

func scan(t *testing.T) doc {
	t.Helper()
	var b bytes.Buffer
	if err := objects.Scan(filepath.Join("..", "testdata", "repo")).JSON(&b); err != nil {
		t.Fatal(err)
	}
	var d doc
	if err := json.Unmarshal(b.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestNewTypeLeavesExistingOutput(t *testing.T) {
	before := scan(t)
	objects.Register(&objects.Adapter{
		Type:       "memo",
		Label:      "Notizen",
		Convention: func(p string) bool { return objects.InDir(p, "notes", nil) },
		Configured: func(*intent.Config, string) bool { return false },
		Read: func(_ *objects.Context, f objects.File) (*objects.Object, []objects.Finding) {
			d := objects.ParseDoc(f.Text)
			return &objects.Object{ID: filepath.Base(f.Path), Title: d.Title, Line: 1}, nil
		},
		New: &objects.NewSpec{Template: "# {{title}}\n", DirKey: "features_dir", NeedsTitle: true},
	})
	after := scan(t)

	if strings.Join(after.Types, ",") != "adr,architecture,changelog,component,concept,discovery,feature,intent,memo,note" {
		t.Errorf("types: %v", after.Types)
	}
	old := map[string]bool{}
	for _, o := range before.Objects {
		old[string(o)] = true
	}
	added := 0
	for _, o := range after.Objects {
		if !old[string(o)] {
			if !strings.Contains(string(o), `"type": "memo"`) {
				t.Errorf("bestehendes Objekt verändert: %s", o)
			}
			added++
		}
	}
	// notes/plain.md ist jetzt eine Notiz; import.md und unknown.md entscheidet weiter ihr Kopf.
	if added != 1 || len(after.Objects) != len(before.Objects)+1 {
		t.Errorf("neue Objekte: %d", added)
	}
	if string(mustJSON(before.Relations)) != string(mustJSON(after.Relations)) || string(mustJSON(before.Findings)) != string(mustJSON(after.Findings)) {
		t.Error("Beziehungen oder Meldungen der bestehenden Typen haben sich geändert")
	}
	found := false
	for _, typ := range objects.Creatable() {
		found = found || typ == "memo"
	}
	if !found {
		t.Error("leno new memo fehlt")
	}
}

func mustJSON(v any) []byte { b, _ := json.Marshal(v); return b }
