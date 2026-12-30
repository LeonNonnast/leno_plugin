package discovery_test

// Objekttyp Erkundung (Feature design-phases, AC-05): Erkennen, Prüfen,
// Beziehung „beruht auf“ und Erzeugen. Den Gesamtfall hält die Golden-Datei
// testdata/design.golden.json fest.

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	_ "github.com/LeonNonnast/leno_plugin/cli/internal/objects/all"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects/discovery"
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

func design(t *testing.T) *objects.Index {
	return objects.Scan(copyTree(t, filepath.Join("..", "testdata", "design")))
}

func TestReadAndCheck(t *testing.T) {
	ix := design(t)
	got := ix.OfType("discovery")
	if len(got) != 4 || got[0].ID != "D-0001" || got[0].Title != "Einstieg neuer Mitglieder" {
		t.Fatalf("Erkundungen: %+v", got)
	}
	f := got[0].Fields.(discovery.Fields)
	if f.Slug() != "onboarding" || !strings.HasPrefix(f.Question, "Warum brauchen") {
		t.Errorf("Felder: %+v", f)
	}
	var lines []string
	for _, f := range ix.Findings {
		lines = append(lines, f.Kind+" "+f.String())
	}
	all := strings.Join(lines, "\n")
	for _, want := range []string{
		"hint docs/discovery/D-0001-onboarding.md:15: Referenz ohne Quelle",
		"hint docs/discovery/D-0002-pricing.md:9: Abschnitt „Notizen“ gehört nicht zum Schema der Vorlage.",
		"hint docs/discovery/D-0002-pricing.md:12: Abschnitt „Annahmen“ ist leer.",
		"error docs/discovery/D-0003-mismatch.md:2: Der Dateiname nennt D-0003, der Kopf D-0004",
		"error docs/discovery/D-0003-mismatch.md: Abschnitt „Frage und Wozu“ fehlt.",
		"hint docs/features/F-0001-onboarding.md:14: Erkundung D-0099 gibt es nicht.",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("Meldung fehlt: %q\n%s", want, all)
		}
	}
	for _, not := range []string{"D-0001-onboarding.md:13", "D-0001-onboarding.md:14", "D-0098"} {
		if strings.Contains(all, not) {
			t.Errorf("Meldung %q gehört nicht dazu:\n%s", not, all)
		}
	}
}

func TestBasedOn(t *testing.T) {
	ix := design(t)
	var rels []string
	for _, r := range ix.Relations {
		rels = append(rels, r.From+" "+r.Kind+" "+r.To)
	}
	all := strings.Join(rels, "\n")
	for _, want := range []string{
		"concept:. references discovery:D-0001",      // Kennung im Text
		"feature:F-0001 references discovery:D-0001", // Link auf die Datei
		"feature:F-0001 references discovery:D-0002", // Kennung im Text
	} {
		if !strings.Contains(all, want) {
			t.Errorf("Beziehung fehlt: %q\n%s", want, all)
		}
	}
	if strings.Count(all, "feature:F-0001 references discovery:D-0001") != 1 {
		t.Errorf("Beziehung doppelt:\n%s", all)
	}
	var ids []string
	for _, o := range discovery.BasedOn(ix, ix.Get("discovery", "D-0001")) {
		ids = append(ids, o.Key())
	}
	if strings.Join(ids, ",") != "concept:.,feature:F-0001" {
		t.Errorf("beruht auf: %v", ids)
	}
}

func TestConfiguredDir(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "leno.yaml"), []byte("discovery_dir: research\n"), 0o644)
	os.MkdirAll(filepath.Join(root, "research"), 0o755)
	os.WriteFile(filepath.Join(root, "research", "D-0001-x.md"), []byte("---\nid: D-0001\n---\n# Erkundung: X\n\n## Frage und Wozu\nWarum?\n"), 0o644)
	ix := objects.Scan(root)
	if o := ix.Get("discovery", "D-0001"); o == nil || o.Path != "research/D-0001-x.md" {
		t.Fatalf("nicht erkannt: %+v %v", ix.Objects, ix.Findings)
	}
	if len(ix.Findings) != 0 {
		t.Errorf("Meldungen: %v", ix.Findings)
	}
}

// Ein ungültiges discovery_dir bzw. architecture macht nicht die ganze
// leno.yaml ungültig: Meldung mit Zeile, die übrigen Pfade gelten weiter,
// leno new lehnt nur diese Typen ab.
func TestInvalidPathsStayLocal(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "leno.yaml"), []byte("intents_dir: work\ndiscovery_dir: /abs\narchitecture: ../ARCH.md\n"), 0o644)
	ctx, findings := objects.Open(root)
	if len(findings) != 0 || ctx.Config.IntentsDir != "work" {
		t.Fatalf("Konfiguration ungültig: %v %+v", findings, ctx.Config)
	}
	var got []string
	for _, f := range objects.Scan(root).Findings {
		if f.Path == "leno.yaml" && f.Kind == objects.Error {
			got = append(got, fmt.Sprintf("%d %s", f.Line, f.Message))
		}
	}
	if len(got) != 2 || !strings.HasPrefix(got[0], "2 discovery_dir „/abs“ ist ungültig") || !strings.HasPrefix(got[1], "3 architecture „../ARCH.md“ ist ungültig") {
		t.Errorf("Meldungen: %v", got)
	}
	for _, typ := range []string{"discovery", "architecture"} {
		if _, err := objects.New(ctx, typ, objects.NewOptions{Title: "X"}); err == nil || !strings.Contains(err.Error(), "ist ungültig") {
			t.Errorf("%s: %v", typ, err)
		}
	}
	if _, err := objects.New(ctx, "feature", objects.NewOptions{Title: "X"}); err != nil {
		t.Errorf("feature: %v", err)
	}
}

// Eine Datei ohne D-Kennung im Namen und ohne id: im Kopf (README.md) ist
// keine Erkundung und ergibt keine Meldung; die übrigen werden gemeldet.
func TestOtherFilesIgnored(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "docs", "discovery"), 0o755)
	os.WriteFile(filepath.Join(root, "docs", "discovery", "README.md"), []byte("# Erkundungen\n\nHier liegen Erkundungen.\n"), 0o644)
	// Kennung nur im Kopf bzw. nur klein im Namen: erkannt und gemeldet.
	os.WriteFile(filepath.Join(root, "docs", "discovery", "onboarding.md"), []byte("---\nid: D-0002\n---\n# Erkundung: Onboarding\n"), 0o644)
	os.WriteFile(filepath.Join(root, "docs", "discovery", "d-0003-klein.md"), []byte("---\nid: D-0003\n---\n# Erkundung: Klein\n"), 0o644)
	ix := objects.Scan(root)
	var paths []string
	for _, o := range ix.OfType("discovery") {
		paths = append(paths, o.Path)
	}
	if strings.Join(paths, ",") != "docs/discovery/d-0003-klein.md,docs/discovery/onboarding.md" &&
		strings.Join(paths, ",") != "docs/discovery/onboarding.md,docs/discovery/d-0003-klein.md" {
		t.Errorf("Erkundungen: %v", paths)
	}
	if ix.Get("discovery", "D-0003") == nil {
		t.Error("D-0003 aus d-0003-klein.md nicht erkannt")
	}
	if ix.Get("discovery", "D-0002") == nil {
		t.Error("D-0002 aus dem Kopf nicht erkannt")
	}
	var msgs []string
	for _, f := range ix.Findings {
		if strings.Contains(f.Path, "README.md") {
			t.Errorf("Meldung: %v", f)
		}
		if f.Kind == objects.Error {
			msgs = append(msgs, f.Path+": "+f.Message)
		}
	}
	all := strings.Join(msgs, "\n")
	if !strings.Contains(all, "onboarding.md: Der Dateiname nennt die Kennung nicht") || !strings.Contains(all, "d-0003-klein.md: Der Dateiname schreibt die Kennung klein; erwartet D-0003-klein.md.") ||
		strings.Contains(all, "D-0003-d-0003") {
		t.Errorf("Meldungen:\n%s", all)
	}
}

// Grenzfall „Repo ohne docs/discovery/“: leno new discovery legt den Ordner an.
func TestNewCreatesFolder(t *testing.T) {
	root := t.TempDir()
	ctx, _ := objects.Open(root)
	rel, err := objects.New(ctx, "discovery", objects.NewOptions{Title: "Einstieg neuer Mitglieder"})
	if err != nil || rel != "docs/discovery/D-0001-einstieg-neuer-mitglieder.md" {
		t.Fatalf("%q %v", rel, err)
	}
	raw, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	text := string(raw)
	for _, want := range []string{"id: D-0001\n", "# Erkundung: Einstieg neuer Mitglieder\n", "## Frage und Wozu\n", "## Referenzen\n", "## Offene Fragen\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("fehlt %q:\n%s", want, text)
		}
	}
	rel2, err := objects.New(ctx, "discovery", objects.NewOptions{Title: "Zweite"})
	if err != nil || rel2 != "docs/discovery/D-0002-zweite.md" {
		t.Fatalf("%q %v", rel2, err)
	}
	// Eine frisch angelegte Erkundung hat keine Fehler (Platzhalter sind keine Referenz ohne Quelle).
	for _, f := range objects.Scan(root).Findings {
		if f.Kind == objects.Error || strings.Contains(f.Message, "Quelle") {
			t.Errorf("Meldung zur Vorlage: %v", f)
		}
	}
}

func TestMentionsSkipCode(t *testing.T) {
	d := objects.ParseDoc("---\nid: D-0007\n---\n# X\nNennt D-0001 und D-0001, `D-0002`, AD-0003.\n```\nD-0004\n```\n<!-- D-0005 -->\nD-0006\n")
	if got := strings.Join(discovery.Mentions(d), ","); got != "D-0001,D-0006" {
		t.Errorf("Kennungen: %s", got)
	}
}
