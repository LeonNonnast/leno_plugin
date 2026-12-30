package objects_test

// Golden-Tests: feste Beispiel-Repos unter testdata/ ergeben genau die
// Ausgabe in testdata/<name>.golden.json (Vertrag leno.objects/2, AC-04).
// Neu schreiben: go test ./internal/objects -run "Golden|ModCopy" -update
//
// Der Mod prüft seine Darstellung an Kopien von repo.golden.json und
// arch.golden.json (smr/claude-mod/tests/golden.ts, golden-arch.ts); er darf
// nur Code-Dateien aus seinem Ordner laden. TestModCopy hält die Kopien
// gleich, -update schreibt sie mit.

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
)

var update = flag.Bool("update", false, "Golden-Dateien neu schreiben")

func scanJSON(t *testing.T, root string) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := objects.Scan(root).JSON(&b); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// copyTree kopiert ein Beispiel-Repo an einen anderen Ort (anderer „Rechner“).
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

func TestGolden(t *testing.T) {
	for _, name := range []string{"repo", "conflict", "empty", "arch", "components", "ids", "design"} {
		t.Run(name, func(t *testing.T) {
			root := copyTree(t, filepath.Join("testdata", name))
			got := scanJSON(t, root)
			golden := filepath.Join("testdata", name+".golden.json")
			if *update {
				if err := os.WriteFile(golden, got, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("Ausgabe weicht von %s ab:\n%s", golden, got)
			}
			// Derselbe Inhalt an anderem Ort, zweimal gelesen: Zeichen für Zeichen gleich.
			if again := scanJSON(t, copyTree(t, root)); !bytes.Equal(again, got) {
				t.Error("Ausgabe hängt vom Ort oder vom Aufruf ab")
			}
		})
	}
}

func TestCRLFAndBOMReadLikeLF(t *testing.T) {
	root := copyTree(t, filepath.Join("testdata", "repo"))
	want := scanJSON(t, root)
	p := filepath.Join(root, "docs", "features", "export.md")
	b, _ := os.ReadFile(p)
	os.WriteFile(p, append([]byte("\xef\xbb\xbf"), bytes.ReplaceAll(b, []byte("\n"), []byte("\r\n"))...), 0o644)
	if got := scanJSON(t, root); !bytes.Equal(got, want) {
		t.Errorf("CRLF/BOM ändert die Ausgabe:\n%s", got)
	}
}

func TestFindingsInRepo(t *testing.T) {
	ix := objects.Scan(copyTree(t, filepath.Join("testdata", "repo")))
	var lines []string
	for _, f := range ix.Findings {
		lines = append(lines, f.Kind+" "+f.String())
	}
	got := strings.Join(lines, "\n")
	for _, want := range []string{
		"hint docs/adr/ADR-0002-open.md: Status fehlt",
		"error docs/features/broken.md: Abschnitt „Akzeptanzkriterien“ fehlt.",
		"hint docs/features/broken.md:6: Abschnitt „Kriterien“ gehört nicht zum Schema der Vorlage.",
		"hint docs/features/export.md:28: Abschnitt „Notizen“ gehört nicht zum Schema der Vorlage.",
		"hint docs/features/export.md:31: Abschnitt „Verweise und offene Fachfragen“ ist leer.",
		"error docs/features/twice.md:8: Kennung AC-01 ist doppelt (zuerst in Zeile 7).",
		"error docs/features/twice.md:9: Akzeptanzkriterium ohne Kennung",
		"error docs/intents/I-0001-export.md:16: Task T2 nennt AC-99; das gibt es im Feature „export“ nicht.",
		"error docs/intents/I-0002-missing.md:6: Feature „gibtsnicht“ gibt es nicht.",
		"error docs/intents/I-0003-nofeature.md:10: Task T1 nennt AC-01, der Intent aber kein Feature",
		"error docs/intents/I-0004-broken.md:1: Kein YAML-Frontmatter",
		"hint notes/unknown.md:2: Objekttyp „gibtsnicht“ im Kopf ist unbekannt.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("Meldung fehlt: %q\nalle:\n%s", want, got)
		}
	}
	if strings.Contains(got, "excluded.md") || strings.Contains(got, ".hidden") {
		t.Errorf("ausgeschlossene Datei gemeldet:\n%s", got)
	}
}

func TestRelations(t *testing.T) {
	ix := objects.Scan(copyTree(t, filepath.Join("testdata", "repo")))
	var got []string
	for _, r := range ix.Relations {
		got = append(got, r.From+" "+r.Kind+" "+r.To)
	}
	all := strings.Join(got, "\n")
	for _, want := range []string{
		"intent:I-0001 implements feature:export",
		"intent:I-0001#T1 covers feature:export#AC-01",
		"intent:I-0001#T1 covers feature:export#AC-03",
		"intent:I-0001 references adr:ADR-0001",
		"feature:export references adr:ADR-0001",
		"adr:ADR-0001 references adr:ADR-0002",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("Beziehung fehlt: %q\n%s", want, all)
		}
	}
	for _, not := range []string{"AC-99", "gibtsnicht", "intent:I-0001 references feature:export"} {
		if strings.Contains(all, not) {
			t.Errorf("Beziehung %q gehört nicht in den Index:\n%s", not, all)
		}
	}
}

func TestConflictAndConfig(t *testing.T) {
	ix := objects.Scan(copyTree(t, filepath.Join("testdata", "conflict")))
	var lines []string
	for _, f := range ix.Findings {
		lines = append(lines, f.String())
	}
	got := strings.Join(lines, "\n")
	for _, want := range []string{
		"docs/shared/ADR-0001-both.md: Datei passt zu mehreren Objekttypen (adr, feature)",
		"leno.yaml:3: intents_dir verweist auf „docs/plans“, das es im Repo nicht gibt.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("Meldung fehlt: %q\n%s", want, got)
		}
	}
	if adrs := ix.OfType("adr"); len(adrs) != 1 || adrs[0].ID != "ADR-0002" || len(ix.OfType("feature")) != 0 {
		t.Errorf("nur ADR-0002 (per Kopf) erwartet: %+v", ix.Objects)
	}
	// Zwei Konzepte im selben Ordner: Widerspruch nach ADR-0003, das erste gilt.
	if c := ix.OfType("concept"); len(c) != 1 || c[0].Path != "other/CONCEPT.md" {
		t.Errorf("ein Konzept in other/ erwartet: %+v", c)
	}
	if !strings.Contains(got, "other/idea.md:4: Kennung other gibt es schon in other/CONCEPT.md.") {
		t.Errorf("Widerspruch zweier Konzepte fehlt:\n%s", got)
	}
}

func TestFilter(t *testing.T) {
	ix := objects.Scan(copyTree(t, filepath.Join("testdata", "repo"))).Filter("adr")
	if len(ix.Objects) != 3 || len(ix.Types) != 1 {
		t.Fatalf("%+v", ix.Objects)
	}
	for _, f := range ix.Findings {
		if !strings.HasPrefix(f.Path, "docs/adr/") {
			t.Errorf("fremde Meldung: %v", f)
		}
	}
	for _, r := range ix.Relations {
		if !strings.HasPrefix(r.From, "adr:") {
			t.Errorf("fremde Beziehung: %v", r)
		}
	}
}

// Meldungen zu Dateien, die sich nicht auslesen ließen, bleiben beim Filter erhalten.
func TestFilterKeepsFindingsOfUnreadableFiles(t *testing.T) {
	root := copyTree(t, filepath.Join("testdata", "repo"))
	all := objects.Scan(root)
	ix := all.Filter("intent")
	var want, got int
	for _, f := range all.Findings {
		if strings.HasPrefix(f.Path, "docs/intents/") {
			want++
		}
	}
	for _, f := range ix.Findings {
		if !strings.HasPrefix(f.Path, "docs/intents/") {
			t.Errorf("fremde Meldung: %v", f)
		}
		got++
	}
	if got != want || want == 0 {
		t.Errorf("%d von %d Meldungen der Intents", got, want)
	}
	conflict := objects.Scan(copyTree(t, filepath.Join("testdata", "conflict")))
	for _, typ := range []string{"adr", "feature"} {
		found := false
		for _, f := range conflict.Filter(typ).Findings {
			found = found || f.Path == "docs/shared/ADR-0001-both.md"
		}
		if !found {
			t.Errorf("Widerspruch fehlt bei --type %s", typ)
		}
	}
}

// modCopies: Golden-Datei → Kopie im Mod und Name der Konstante.
var modCopies = []struct{ golden, file, name string }{
	{"repo.golden.json", "golden.ts", "GOLDEN"},
	{"arch.golden.json", "golden-arch.ts", "ARCH_GOLDEN"},
	{"components.golden.json", "golden-components.ts", "COMPONENTS_GOLDEN"},
}

func TestModCopy(t *testing.T) {
	for _, c := range modCopies {
		want, err := os.ReadFile(filepath.Join("testdata", c.golden))
		if err != nil {
			t.Fatal(err)
		}
		head := "// Erzeugt aus cli/internal/objects/testdata/" + c.golden + " (TestModCopy); nicht von Hand ändern.\n" +
			"export const " + c.name + " = "
		want = append([]byte(head), want...)
		cp := filepath.Join("..", "..", "..", "smr", "claude-mod", "tests", c.file)
		if *update {
			if err := os.WriteFile(cp, want, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if got, err := os.ReadFile(cp); err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s weicht von testdata/%s ab; mit -update neu schreiben (%v)", cp, c.golden, err)
		}
	}
}

func TestSlugify(t *testing.T) {
	for in, want := range map[string]string{"Größe & Übersicht": "groesse-uebersicht", "  Export CSV ": "export-csv", "Café-Ü2": "cafe-ue2"} {
		if got := objects.Slugify(in); got != want {
			t.Errorf("%q: %q, erwartet %q", in, got, want)
		}
	}
}
