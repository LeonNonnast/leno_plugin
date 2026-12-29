package changelog_test

// Objekttyp Changelog-Eintrag (Feature changelog-view): Einträge aus den
// „## “-Abschnitten, Punkte, genannte Intents, Version und Datum; Prüfen
// meldet Einträge ohne Punkte und Intents, die es nicht gibt.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	_ "github.com/LeonNonnast/leno_plugin/cli/internal/objects/all"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects/changelog"
)

func TestParseEntries(t *testing.T) {
	text := "# Changelog\n\n## 1.2.0 – 2026-12-10\n### Hinzugefügt\n- Reiter Changelog (I-0012, I-0012/T3)\n  zweite Zeile\n- Kennung I-0011\n\n## 2026-12-09\n1. erster\n2) zweiter\n\n<!-- - kein Punkt -->\n## 2026-12-09\n- noch einer\n"
	es, fs := changelog.Parse("CHANGELOG.md", text)
	if len(es) != 3 || len(fs) != 0 {
		t.Fatalf("Einträge %d, Meldungen %v", len(es), fs)
	}
	e := es[0]
	if e.ID != "1.2.0" || e.Title != "1.2.0 – 2026-12-10" || e.Line != 3 || *e.Fields.Version != "1.2.0" || *e.Fields.Date != "2026-12-10" {
		t.Errorf("Kopf: %+v", e)
	}
	if len(e.Fields.Items) != 2 || e.Fields.Items[0].Text != "Reiter Changelog (I-0012, I-0012/T3) zweite Zeile" || e.Fields.Items[0].Line != 5 || e.Fields.Items[0].Section != "Hinzugefügt" {
		t.Errorf("Punkte: %+v", e.Fields.Items)
	}
	if strings.Join(e.Fields.Items[0].Intents, ",") != "I-0012" || strings.Join(e.Fields.Intents, ",") != "I-0012,I-0011" {
		t.Errorf("Intents: %v %v", e.Fields.Items[0].Intents, e.Fields.Intents)
	}
	if es[1].ID != "2026-12-09" || es[1].Fields.Version != nil || len(es[1].Fields.Items) != 2 || es[1].Fields.Items[1].Text != "zweiter" {
		t.Errorf("zweiter Eintrag: %+v", es[1])
	}
	// Gleiches Datum: eindeutige Kennung mit Zähler; Kommentar zählt nicht als Punkt.
	if es[2].ID != "2026-12-09 (2)" || len(es[2].Fields.Items) != 1 {
		t.Errorf("dritter Eintrag: %+v", es[2])
	}
}

func TestParseWithoutSections(t *testing.T) {
	es, fs := changelog.Parse("CHANGELOG.md", "# Änderungen\n\n- eins\n- zwei\n")
	if len(es) != 1 || es[0].Title != "Änderungen" || es[0].Line != 1 || len(es[0].Fields.Items) != 2 {
		t.Fatalf("%+v", es)
	}
	if len(fs) != 1 || fs[0].Kind != objects.Hint || !strings.Contains(fs[0].Message, "ganze Text") {
		t.Errorf("Hinweis fehlt: %v", fs)
	}
	// Leere Datei: ein Eintrag ohne Punkte, beide Hinweise.
	es, fs = changelog.Parse("CHANGELOG.md", "")
	if len(es) != 1 || len(fs) != 2 {
		t.Errorf("leer: %+v %v", es, fs)
	}
}

func TestScanFindsChangelogAtConfiguredPath(t *testing.T) {
	dir := t.TempDir()
	write := func(p, s string) {
		os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755)
		if err := os.WriteFile(filepath.Join(dir, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("leno.yaml", "changelog: docs/HISTORY.md\n")
	write("docs/HISTORY.md", "# Verlauf\n\n## 2026-12-10\n- Export (I-0001)\n- Import (I-0007)\n\n## 2026-12-01\n")
	write("CHANGELOG.md", "# Nicht diese\n\n## 1.0\n- falsch\n")
	write("docs/intents/I-0001-export.md", "---\nid: I-0001\ntitle: Export\nstatus: done\ntasks: []\n---\n")
	ix := objects.Scan(dir)
	es := ix.OfType(changelog.Type)
	if len(es) != 2 || es[0].Path != "docs/HISTORY.md" || es[0].ID != "2026-12-10" {
		t.Fatalf("Einträge: %+v", es)
	}
	f := ix.Filter(changelog.Type)
	var msgs []string
	for _, x := range f.Findings {
		msgs = append(msgs, x.String())
	}
	want := []string{"docs/HISTORY.md:5: Intent I-0007 gibt es nicht.", "docs/HISTORY.md:7: Eintrag „2026-12-01“ hat keine Punkte."}
	if strings.Join(msgs, "\n") != strings.Join(want, "\n") {
		t.Errorf("Meldungen:\n%s", strings.Join(msgs, "\n"))
	}
	if len(f.Relations) != 1 || f.Relations[0].To != "intent:I-0001" {
		t.Errorf("Beziehungen: %+v", f.Relations)
	}
	// Fehlt die Datei aus leno.yaml: ein Hinweis, kein Fehler.
	os.Remove(filepath.Join(dir, "docs/HISTORY.md"))
	ix = objects.Scan(dir)
	if len(ix.OfType(changelog.Type)) != 0 {
		t.Error("Einträge ohne Datei")
	}
	found := false
	for _, x := range ix.Findings {
		if x.Path == "leno.yaml" && x.Kind == objects.Hint && strings.Contains(x.Message, "docs/HISTORY.md") {
			found = true
		}
	}
	if !found {
		t.Errorf("Hinweis zu leno.yaml fehlt: %v", ix.Findings)
	}
}
