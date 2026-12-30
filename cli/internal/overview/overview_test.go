package overview_test

// leno overview (Feature overview-start, AC-01, AC-02, AC-05): Golden-Datei
// für das Beispiel-Repo der Objekte; der Mod prüft seine Startseite an einer
// Kopie (smr/claude-mod/tests/overview.golden.ts).
// Neu schreiben: go test ./internal/overview -update

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	_ "github.com/LeonNonnast/leno_plugin/cli/internal/objects/all"
	"github.com/LeonNonnast/leno_plugin/cli/internal/overview"
)

var update = flag.Bool("update", false, "Golden-Dateien neu schreiben")

var fixture = filepath.Join("..", "objects", "testdata", "repo")

func render(t *testing.T, root string) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := overview.Build(objects.Scan(root)).JSON(&b); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

const modHead = "// Erzeugt aus cli/internal/overview/testdata/repo.golden.json (TestGolden); nicht von Hand ändern.\n" +
	"export const OVERVIEW = "

func TestGolden(t *testing.T) {
	got := render(t, fixture)
	golden := filepath.Join("testdata", "repo.golden.json")
	cp := filepath.Join("..", "..", "..", "smr", "claude-mod", "tests", "overview.golden.ts")
	if *update {
		os.MkdirAll("testdata", 0o755)
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(cp, append([]byte(modHead), got...), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("Ausgabe weicht von %s ab (%v):\n%s", golden, err, got)
	}
	if mod, err := os.ReadFile(cp); err != nil || !bytes.Equal(mod, append([]byte(modHead), got...)) {
		t.Errorf("%s weicht ab; mit -update neu schreiben (%v)", cp, err)
	}
}

type doc struct {
	Format string          `json:"format"`
	Kpis   []overview.Kpi  `json:"kpis"`
	Objs   json.RawMessage `json:"objects"`
	Conc   []struct {
		Path  string `json:"path"`
		Title string `json:"title"`
		Depth int    `json:"depth"`
	} `json:"concepts"`
}

func parse(t *testing.T, b []byte) doc {
	t.Helper()
	var d doc
	if err := json.Unmarshal(b, &d); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestKpisAndOrder(t *testing.T) {
	d := parse(t, render(t, fixture))
	if d.Format != overview.Format {
		t.Errorf("format %q", d.Format)
	}
	var kpis []string
	for _, k := range d.Kpis {
		kpis = append(kpis, k.Key+"="+itoa(k.Value))
	}
	// Dateien und Worktrees fehlen, bis es ihre Quelle gibt (kein 0).
	if got := strings.Join(kpis, " "); got != "concepts=4 features=4 criteria_done=2 criteria=6 decisions=1 intents=1 tasks=2 findings=48 inbox=1" {
		t.Errorf("Kennzahlen: %s", got)
	}
	var order []string
	for _, c := range d.Conc {
		order = append(order, c.Path)
	}
	if got := strings.Join(order, " "); got != "CONCEPT.md app/CONCEPT.md notes/vision.md app/web/CONCEPT.md" {
		t.Errorf("Reihenfolge nach Tiefe, dann Ordner: %s", got)
	}
	// objects ist dieselbe Ausgabe wie leno objects --json.
	var b bytes.Buffer
	objects.Scan(fixture).JSON(&b)
	var a, c any
	json.Unmarshal(b.Bytes(), &a)
	json.Unmarshal(d.Objs, &c)
	if x, _ := json.Marshal(a); string(x) != string(mustJSON(c)) {
		t.Error("objects weicht von leno objects --json ab")
	}
}

func TestEmptyRepo(t *testing.T) {
	d := parse(t, render(t, t.TempDir()))
	if len(d.Conc) != 0 || d.Kpis[0].Key != "concepts" || d.Kpis[0].Value != 0 {
		t.Errorf("%+v", d)
	}
	var b bytes.Buffer
	overview.Build(objects.Scan(t.TempDir())).Text(&b)
	if !strings.Contains(b.String(), "keine – anlegen mit „leno new concept“") {
		t.Errorf("Hinweis zum Anlegen fehlt:\n%s", b.String())
	}
}

func mustJSON(v any) []byte { b, _ := json.Marshal(v); return b }

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

// Bei 1 steht die Einzahl („1 offene Entscheidung“), sonst die Mehrzahl.
func TestKpiText(t *testing.T) {
	k := overview.Kpi{Key: "decisions", Label: "offene Entscheidungen", One: "offene Entscheidung", Value: 1}
	if got := k.Text(); got != "1 offene Entscheidung" {
		t.Errorf("%q", got)
	}
	k.Value = 2
	if got := k.Text(); got != "2 offene Entscheidungen" {
		t.Errorf("%q", got)
	}
	for _, k := range overview.Build(objects.Scan(fixture)).Kpis {
		if k.One == "" {
			t.Errorf("Einzahl fehlt: %s", k.Key)
		}
	}
}

var self = flag.Bool("self", false, "Ausgabe für dieses Repo als Testdaten des Mods schreiben")

const selfHead = "// Echte Ausgabe von `leno overview --json` für dieses Repo (Feature nested-overview, AC-08).\n" +
	"// Erzeugt mit: (cd cli && go test ./internal/overview -run TestModSelf -self); nicht von Hand ändern.\n" +
	"export const SELF = "

// TestModSelf schreibt mit -self die Startseite dieses Repos als Testdaten
// des Mods (smr/claude-mod/tests/self.golden.ts). Das Repo ändert sich mit
// jeder Arbeit; ohne -self prüft der Test deshalb nur, dass die Datei da ist
// und dieselbe Fassung der Verträge hat wie leno.
func TestModSelf(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	cp := filepath.Join(root, "smr", "claude-mod", "tests", "self.golden.ts")
	if *self {
		if err := os.WriteFile(cp, append([]byte(selfHead), render(t, root)...), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(cp)
	if err != nil {
		t.Fatalf("%s fehlt; mit -self erzeugen (%v)", cp, err)
	}
	var d struct {
		Format  string `json:"format"`
		Objects struct {
			Format string `json:"format"`
		} `json:"objects"`
	}
	if err := json.Unmarshal(bytes.TrimPrefix(b, []byte(selfHead)), &d); err != nil || d.Format != overview.Format || d.Objects.Format != objects.Format {
		t.Errorf("%s hat eine andere Fassung (%s, %s); mit -self neu erzeugen (%v)", cp, d.Format, d.Objects.Format, err)
	}
}
