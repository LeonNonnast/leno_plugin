package architecture_test

// Objekttyp Architektur (Feature design-phases, AC-06): Erkennen, Prüfen
// gegen Komponentenlisten und Erzeugen. Den Gesamtfall hält die
// Golden-Datei testdata/design.golden.json fest.

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	_ "github.com/LeonNonnast/leno_plugin/cli/internal/objects/all"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects/architecture"
)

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

func findings(ix *objects.Index) string {
	var lines []string
	for _, f := range ix.Findings {
		lines = append(lines, f.Kind+" "+f.String())
	}
	return strings.Join(lines, "\n")
}

func TestReadAndCheck(t *testing.T) {
	ix := objects.Scan(copyTree(t, filepath.Join("..", "testdata", "design")))
	got := ix.OfType("architecture")
	if len(got) != 3 || got[0].ID != "." || got[1].ID != "app" || got[2].ID != "stray" {
		t.Fatalf("Architekturen: %+v", got)
	}
	if got[0].Title != "Lernplattform" || got[1].Title != "App" || got[2].Title != "stray" {
		t.Errorf("Titel: %q %q %q", got[0].Title, got[1].Title, got[2].Title)
	}
	if f := got[0].Fields.(architecture.Fields); strings.Join(f.Decisions, ",") != "ADR-0001" {
		t.Errorf("Entscheidungen: %v", f.Decisions)
	}
	all := findings(ix)
	for _, want := range []string{
		"hint ARCHITECTURE.md:9: Abschnitt „Komponenten“ zählt Komponenten auf; die leitet leno ab (leno objects --type component).",
		"hint ARCHITECTURE.md:12: Abschnitt „Betrieb“ gehört nicht zum Schema der Vorlage",
		"hint ARCHITECTURE.md:17: „Entscheidungen“ nennt nur Verweise auf ADRs",
		"hint stray/ARCHITECTURE.md: ARCHITECTURE.md liegt weder im Stamm noch neben einem CONCEPT.md oder Manifest",
		"hint stray/ARCHITECTURE.md: Abschnitt „Qualitätsziele“ fehlt.",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("Meldung fehlt: %q\n%s", want, all)
		}
	}
	for _, not := range []string{"app/ARCHITECTURE.md", "ARCHITECTURE.md:16", "„Komponenten“ gehört nicht"} {
		if strings.Contains(all, not) {
			t.Errorf("Meldung %q gehört nicht dazu:\n%s", not, all)
		}
	}
	var rels []string
	for _, r := range ix.Relations {
		rels = append(rels, r.From+" "+r.Kind+" "+r.To)
	}
	if !strings.Contains(strings.Join(rels, "\n"), "architecture:. references adr:ADR-0001") {
		t.Errorf("Verweis auf das ADR fehlt:\n%s", strings.Join(rels, "\n"))
	}
}

func TestComponentSectionNames(t *testing.T) {
	for _, name := range []string{"Komponenten", "Bausteine", "Module", "Bausteinsicht", "Components"} {
		root := t.TempDir()
		os.WriteFile(filepath.Join(root, "ARCHITECTURE.md"), []byte("# X\n\n## Leitideen\n- a\n\n## Qualitätsziele\n- b\n\n## "+name+"\n- c\n"), 0o644)
		all := findings(objects.Scan(root))
		if !strings.Contains(all, "ARCHITECTURE.md:9: Abschnitt „"+name+"“ zählt Komponenten auf") {
			t.Errorf("%s: %s", name, all)
		}
	}
}

func TestConfiguredPath(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "leno.yaml"), []byte("architecture: docs/ARCHITECTURE.md\n"), 0o644)
	os.MkdirAll(filepath.Join(root, "docs"), 0o755)
	os.WriteFile(filepath.Join(root, "docs", "ARCHITECTURE.md"), []byte("# X – Architektur\n\n## Leitideen\n- a\n\n## Qualitätsziele\n- b\n"), 0o644)
	ix := objects.Scan(root)
	if o := ix.Get("architecture", "docs"); o == nil {
		t.Fatalf("nicht erkannt: %+v", ix.Objects)
	}
	if all := findings(ix); all != "" {
		t.Errorf("Meldungen: %s", all)
	}
	// leno new legt die Datei am Ort aus leno.yaml an.
	root2 := t.TempDir()
	os.WriteFile(filepath.Join(root2, "leno.yaml"), []byte("architecture: docs/ARCHITECTURE.md\n"), 0o644)
	ctx, _ := objects.Open(root2)
	if rel, err := objects.New(ctx, "architecture", objects.NewOptions{Title: "Y"}); err != nil || rel != "docs/ARCHITECTURE.md" {
		t.Errorf("%q %v", rel, err)
	}
}

func TestNew(t *testing.T) {
	root := t.TempDir()
	ctx, _ := objects.Open(root)
	rel, err := objects.New(ctx, "architecture", objects.NewOptions{})
	if err != nil || rel != "ARCHITECTURE.md" {
		t.Fatalf("%q %v", rel, err)
	}
	raw, _ := os.ReadFile(filepath.Join(root, rel))
	text := string(raw)
	for _, want := range []string{"# " + filepath.Base(root) + " – Architektur\n", "## Leitideen\n", "## Qualitätsziele\n", "## Entscheidungen\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("fehlt %q:\n%s", want, text)
		}
	}
	// Eine frisch angelegte Architektur hat keine Meldungen.
	if all := findings(objects.Scan(root)); all != "" {
		t.Errorf("Meldungen zur Vorlage:\n%s", all)
	}
	if _, err := objects.New(ctx, "architecture", objects.NewOptions{}); err == nil || !strings.Contains(err.Error(), "gibt es schon") {
		t.Errorf("überschrieben? %v", err)
	}
	// Ein Ordner ohne CONCEPT.md oder Manifest ist keine Komponente.
	os.MkdirAll(filepath.Join(root, "loose"), 0o755)
	if _, err := objects.New(ctx, "architecture", objects.NewOptions{Dir: "loose", Title: "Lose"}); err == nil || !strings.Contains(err.Error(), "keine Komponente") {
		t.Errorf("Ordner ohne Komponente angenommen: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "loose", "ARCHITECTURE.md")); err == nil {
		t.Error("Datei trotz Fehler angelegt")
	}
	// Neben dem Konzept einer Komponente.
	os.MkdirAll(filepath.Join(root, "app"), 0o755)
	os.WriteFile(filepath.Join(root, "app", "go.mod"), []byte("module app\n"), 0o644)
	if rel, err := objects.New(ctx, "architecture", objects.NewOptions{Dir: "app", Title: "App"}); err != nil || rel != "app/ARCHITECTURE.md" {
		t.Fatalf("%q %v", rel, err)
	}
	if all := findings(objects.Scan(root)); strings.Contains(all, "app/ARCHITECTURE.md") {
		t.Errorf("Meldungen:\n%s", all)
	}
}
