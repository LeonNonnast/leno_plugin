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

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	_ "github.com/LeonNonnast/leno_plugin/cli/internal/objects/all"
	"github.com/LeonNonnast/leno_plugin/cli/internal/phase"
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
	if r := phase.Read(root, "X-1"); r.Found || !strings.Contains(r.Message, "keine Kennung eines Features") {
		t.Errorf("%+v", r)
	}
	for _, id := range []string{"I-0099", "ADR-0099"} {
		if r := phase.Read(root, id); r.Found || r.Message != id+" gibt es nicht." {
			t.Errorf("%s: %+v", id, r)
		}
	}
}

// Ein frisches Feature aus der Vorlage hat nur den Platzhalter AC-01:
// [Beobachtbares Ergebnis …]; das ist noch kein Kriterium → define.
func TestFreshFeatureFromTemplate(t *testing.T) {
	root := t.TempDir()
	ctx, _ := objects.Open(root)
	if _, err := objects.New(ctx, "feature", objects.NewOptions{Title: "Neu"}); err != nil {
		t.Fatal(err)
	}
	r := phase.Read(root, "")
	if len(r.Items) != 1 || r.Items[0].Phase != phase.Define {
		t.Errorf("%+v", r)
	}
}

// Intent- und ADR-Kennung: Phase der Features, die sie nennen; Intent ohne
// Feature nach seinem Status; abgelehnte und ersetzte ADRs zählen nicht.
func TestIntentAndADR(t *testing.T) {
	root := design(t)
	r := phase.Read(root, "i-0001")
	if !r.Found || *r.Query != "I-0001" || len(r.Items) != 1 || r.Items[0].ID != "F-0005" || r.Items[0].Phase != phase.Prototype ||
		r.Message != "I-0001 setzt F-0005 um; es gilt die Phase des Features." {
		t.Errorf("I-0001: %+v", r)
	}
	r = phase.Read(root, "ADR-0002")
	if !r.Found || len(r.Items) != 1 || r.Items[0].ID != "F-0004" || r.Items[0].Phase != phase.Prototype {
		t.Errorf("ADR-0002: %+v", r)
	}
	r = phase.Read(root, "adr-0001")
	if !r.Found || *r.Query != "ADR-0001" || len(r.Items) != 0 || !strings.Contains(r.Message, "nennt kein Feature") {
		t.Errorf("ADR-0001: %+v", r)
	}

	dir := filepath.Join(root, "docs", "intents")
	for id, status := range map[string]string{"I-0010": "planned", "I-0011": "review", "I-0012": "done", "I-0013": "cancelled", "I-0014": "in_progress\nfeature: F-0099", "I-0015": "planned\nfeature:          # optional"} {
		text := "---\nid: " + id + "\ntype: patch\ntitle: 'x'\nstatus: " + status + "\ntasks:\n  - id: T1\n    title: X\n    status: open\n---\n\n## Bezug und Änderung\nTest.\n"
		if err := os.WriteFile(filepath.Join(dir, id+"-x.md"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for id, want := range map[string]string{
		"I-0010": "prototype Intent ohne Feature, geplant.",
		"I-0011": "test Intent ohne Feature, in Prüfung.",
		"I-0012": "done Intent ohne Feature, erledigt.",
		"I-0013": "done Intent ohne Feature, abgebrochen.",
		"I-0015": "prototype Intent ohne Feature, geplant.",
		"I-0014": "prototype Feature F-0099 aus feature: gibt es nicht; Phase aus dem Status (in Arbeit).",
	} {
		r := phase.Read(root, id)
		if !r.Found || len(r.Items) != 1 || r.Items[0].Type != "intent" {
			t.Errorf("%s: %+v", id, r)
			continue
		}
		if got := r.Items[0].Phase + " " + r.Items[0].Reason; got != want {
			t.Errorf("%s: %q, erwartet %q", id, got, want)
		}
	}

	// ADR-0002 abgelehnt bzw. ersetzt: F-0004 hat dann weder ADR noch Intent → ideate.
	adr := filepath.Join(root, "docs", "adr", "ADR-0002-export.md")
	raw, _ := os.ReadFile(adr)
	for _, status := range []string{"abgelehnt", "ersetzt durch ADR-0003"} {
		text := strings.Replace(string(raw), "Entscheidungsstatus: vorgeschlagen", "Entscheidungsstatus: "+status, 1)
		os.WriteFile(adr, []byte(text), 0o644)
		if r := phase.Read(root, "F-0004"); r.Items[0].Phase != phase.Ideate ||
			r.Items[0].Reason != "Weder ein ADR noch ein Intent nennt das Feature (ADR-0002 abgelehnt oder ersetzt)." {
			t.Errorf("%s: %+v", status, r.Items[0])
		}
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
