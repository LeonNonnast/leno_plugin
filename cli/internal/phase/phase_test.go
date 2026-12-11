package phase_test

// leno phase (Feature design-phases, AC-07; Regeln in ADR-0008) am
// Beispiel-Repo objects/testdata/design. Golden-Datei neu schreiben:
// go test ./internal/phase -update

import (
	"bytes"
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/LeonNonnast/my-plugins/cli/internal/objects/all"
	"github.com/LeonNonnast/my-plugins/cli/internal/phase"
)

var update = flag.Bool("update", false, "Golden-Datei neu schreiben")

func copyTree(t *testing.T, src string) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

func design(t *testing.T) string {
	return copyTree(t, filepath.Join("..", "objects", "testdata", "design"))
}

func TestRules(t *testing.T) {
	root := design(t)
	for id, want := range map[string]string{
		"F-0001": "ideate Weder ein ADR noch ein Intent nennt das Feature.",
		"F-0002": "define Das Feature hat keine Akzeptanzkriterien.",
		"F-0003": "ideate Weder ein ADR noch ein Intent nennt das Feature.", // nur in Backticks genannt
		"F-0004": "prototype ADR-0002 nennt das Feature, aber noch kein Intent setzt es um.",
		"F-0005": "prototype Offener Intent: I-0001 (in Arbeit).",
		"F-0006": "test Intent in Prüfung: I-0002.",
		"F-0007": "test Kein Task deckt AC-02 ab.",
		"F-0008": "done Alle Intents sind erledigt, jedes Kriterium deckt ein Task ab.", // I-0005 abgebrochen
		"D-0001": "ideate Darauf beruht F-0001; F-0001: Weder ein ADR noch ein Intent nennt das Feature.",
		"d-0002": "ideate Darauf beruht F-0001; F-0001: Weder ein ADR noch ein Intent nennt das Feature.",
		"D-0004": "discover Kein Konzept und kein Feature nennt die Erkundung.",
		"D-0005": "define Konzept app/CONCEPT.md nennt die Erkundung, aber noch kein Feature.",
	} {
		r := phase.Read(root, id)
		if !r.Found || len(r.Items) != 1 {
			t.Errorf("%s: %+v", id, r)
			continue
		}
		if got := r.Items[0].Phase + " " + r.Items[0].Reason; got != want {
			t.Errorf("%s: %q, erwartet %q", id, got, want)
		}
		if *r.Query != strings.ToUpper(id) {
			t.Errorf("%s: query %q", id, *r.Query)
		}
	}
}

func TestUnknown(t *testing.T) {
	root := design(t)
	if r := phase.Read(root, "F-0099"); r.Found || r.Message != "F-0099 gibt es nicht." || len(r.Items) != 0 {
		t.Errorf("%+v", r)
	}
	if r := phase.Read(root, "I-0001"); r.Found || !strings.Contains(r.Message, "keine Kennung eines Features") {
		t.Errorf("%+v", r)
	}
}

// Ohne Kennung: je offene Erkundung und je offenes Feature eine Zeile,
// erledigte fehlen; festgehalten als Golden-Datei (Vertrag leno.phase/1).
func TestAllGolden(t *testing.T) {
	r := phase.Read(design(t), "")
	var b bytes.Buffer
	if err := r.JSON(&b); err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "design.golden.json")
	if *update {
		os.MkdirAll("testdata", 0o755)
		if err := os.WriteFile(golden, b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, _ := os.ReadFile(golden)
	if !bytes.Equal(b.Bytes(), want) {
		t.Errorf("Ausgabe weicht von %s ab:\n%s", golden, b.String())
	}
	if r.Query != nil || !r.Found {
		t.Errorf("%+v", r)
	}
	var ids []string
	for _, it := range r.Items {
		ids = append(ids, it.ID)
	}
	if got := strings.Join(ids, ","); got != "D-0001,D-0002,D-0004,D-0005,F-0001,F-0002,F-0003,F-0004,F-0005,F-0006,F-0007" {
		t.Errorf("Vorhaben: %s", got)
	}
	var text bytes.Buffer
	r.Text(&text)
	if !strings.Contains(text.String(), "F-0007  test       Erinnerungen – Kein Task deckt AC-02 ab.\n") {
		t.Errorf("Text:\n%s", text.String())
	}
}

func TestNothingOpen(t *testing.T) {
	r := phase.Read(t.TempDir(), "")
	if !r.Found || len(r.Items) != 0 || !strings.HasPrefix(r.Message, "Keine offenen Vorhaben") {
		t.Errorf("%+v", r)
	}
}
