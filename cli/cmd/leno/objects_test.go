package main

// leno objects, leno validate und leno new auf Beispiel-Repos (ohne Git).

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	src := filepath.Join("..", "..", "internal", "objects", "testdata", name)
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

func TestObjectsJSONMatchesGolden(t *testing.T) {
	dir := fixture(t, "repo")
	code, out, errOut := call("--root", dir, "objects", "--json")
	want, _ := os.ReadFile(filepath.Join("..", "..", "internal", "objects", "testdata", "repo.golden.json"))
	if code != 0 || errOut != "" || out != string(want) {
		t.Fatalf("code=%d err=%q\n%s", code, errOut, out)
	}
	var d struct{ Format string }
	if json.Unmarshal([]byte(out), &d) != nil || d.Format != "leno.objects/2" {
		t.Fatalf("format: %q", d.Format)
	}
}

func TestObjectsByTypeAsList(t *testing.T) {
	dir := fixture(t, "repo")
	code, out, _ := call("--root", dir, "objects", "--type", "feature")
	if code != 0 || !strings.HasPrefix(out, "Features (4)\n") || strings.Contains(out, "Entscheidungen") || strings.Contains(out, "ADR-0001") {
		t.Fatalf("code=%d\n%s", code, out)
	}
	if !strings.Contains(out, "  export  Export  docs/features/export.md\n") {
		t.Errorf("Zeile fehlt:\n%s", out)
	}
	code, out, _ = call("--root", dir, "objects", "--type=adr", "--json")
	if code != 0 || strings.Contains(out, `"type": "feature"`) || !strings.Contains(out, `"types": [
    "adr"
  ]`) {
		t.Fatalf("code=%d\n%s", code, out)
	}
	if code, _, errOut := call("--root", dir, "objects", "--type", "gibtsnicht"); code != 2 || !strings.Contains(errOut, "möglich: adr, architecture, changelog, component, concept, discovery, feature, intent") {
		t.Errorf("unbekannter Typ: code=%d %s", code, errOut)
	}
	if code, _, errOut := call("--root", dir, "objects", "--yaml"); code != 2 || !strings.Contains(errOut, "leno help") {
		t.Errorf("code=%d %s", code, errOut)
	}
}

func TestObjectsEmptyRepo(t *testing.T) {
	dir := t.TempDir()
	code, out, _ := call("--root", dir, "objects")
	if code != 0 || !strings.Contains(out, "Features (0)\n  keine\n") {
		t.Fatalf("code=%d\n%s", code, out)
	}
}

func TestValidate(t *testing.T) {
	dir := fixture(t, "repo")
	code, out, _ := call("--root", dir, "validate")
	if code != 1 {
		t.Fatalf("code=%d\n%s", code, out)
	}
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		parts := strings.SplitN(l, ": ", 2)
		if len(parts) != 2 || strings.Count(parts[0], ":") > 1 {
			t.Errorf("keine Form Datei:Zeile: Meldung: %q", l)
		}
	}
	if !strings.Contains(out, "docs/features/twice.md:8: Kennung AC-01 ist doppelt (zuerst in Zeile 7).\n") {
		t.Errorf("\n%s", out)
	}
	// Nur eine Datei: nur ihre Meldungen; nur Hinweise ergeben Exit 0.
	code, out, _ = call("--root", dir, "validate", filepath.Join(dir, "docs", "features", "export.md"))
	if code != 0 || strings.Contains(out, "twice.md") || !strings.Contains(out, "export.md:28: Abschnitt „Notizen“") {
		t.Fatalf("code=%d\n%s", code, out)
	}
	code, out, _ = call("--root", dir, "validate", filepath.Join(dir, "docs", "intents"))
	if code != 1 || strings.Contains(out, "features/") || !strings.Contains(out, "I-0002-missing.md:6:") {
		t.Fatalf("code=%d\n%s", code, out)
	}
	if code, _, _ := call("--root", dir, "validate", filepath.Join(dir, "gibtsnicht.md")); code != 2 {
		t.Errorf("fehlender Pfad: code=%d", code)
	}
	clean := t.TempDir()
	if code, out, _ := call("--root", clean, "validate"); code != 0 || out != "" {
		t.Errorf("ohne Fehler: code=%d %q", code, out)
	}
}

func TestNewEachType(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct {
		args []string
		path string
		has  string
	}{
		{[]string{"feature", "--title", "Daten exportieren", "--slug", "export"}, "docs/features/F-0001-export.md", "---\nid: F-0001\n---\n# Feature: Daten exportieren\n"},
		{[]string{"intent", "--title", "Export \"CSV\"", "--type", "bugfix"}, "docs/intents/I-0001-export-csv.md", "title: 'Export \"CSV\"'\n"},
		{[]string{"adr", "--title", "Größe der Dateien"}, "docs/adr/ADR-0001-groesse-der-dateien.md", "# ADR-0001 – Größe der Dateien\n"},
		{[]string{"adr", "--title=Zweite"}, "docs/adr/ADR-0002-zweite.md", "Entscheidungsstatus: vorgeschlagen"},
		{[]string{"concept", "--title", "Beispiel"}, "CONCEPT.md", "# Beispiel – Konzept\n"},
		{[]string{"concept", "--dir", "sub/part"}, "sub/part/CONCEPT.md", "## Vision\n"},
	} {
		code, out, errOut := call(append([]string{"--root", dir, "new"}, c.args...)...)
		if code != 0 || out != c.path+"\n" {
			t.Errorf("%v: code=%d out=%q err=%q", c.args, code, out, errOut)
			continue
		}
		b, _ := os.ReadFile(filepath.Join(dir, filepath.FromSlash(c.path)))
		if !strings.Contains(string(b), c.has) {
			t.Errorf("%s: %q fehlt\n%s", c.path, c.has, b)
		}
		if strings.Contains(string(b), "{{") {
			t.Errorf("%s: Platzhalter übrig\n%s", c.path, b)
		}
	}
	b, _ := os.ReadFile(filepath.Join(dir, "docs", "intents", "I-0001-export-csv.md"))
	if in, errs := intent.Parse(string(b)); len(errs) > 0 || !in.Is("type", "bugfix") || !in.Is("status", "planned") ||
		in.Get("feature") != nil || len(in.Tasks) != 1 || len(in.Tasks[0].Covers) != 0 {
		t.Errorf("Intent ungültig: %v", errs)
	}
	// Die Vorlage kennt feature: und covers: (I-0001 T2).
	for _, want := range []string{"\nfeature: ", "\n    covers: []"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("Vorlage ohne %q:\n%s", want, b)
		}
	}
	if code, out, errOut := call("--root", dir, "new", "intent", "--title", "Mit Feature", "--set", "feature=F-0001"); code != 0 {
		t.Errorf("intent mit feature: %d %s %s", code, out, errOut)
	} else {
		b, _ := os.ReadFile(filepath.Join(dir, strings.TrimSpace(out)))
		if in, errs := intent.Parse(string(b)); len(errs) > 0 || !in.Is("feature", "F-0001") {
			t.Errorf("feature nicht gesetzt: %v\n%s", errs, b)
		}
	}
	// Neu angelegte Objekte erscheinen sofort, ohne Fehler.
	if code, out, _ := call("--root", dir, "validate"); code != 0 {
		t.Errorf("validate nach new: code=%d\n%s", code, out)
	}
}

func TestNewRefuses(t *testing.T) {
	dir := t.TempDir()
	if code, _, _ := call("--root", dir, "new", "feature", "--title", "X", "--slug", "x"); code != 0 {
		t.Fatal("erstes Anlegen")
	}
	p := filepath.Join(dir, "docs", "features", "F-0001-x.md")
	os.WriteFile(p, []byte("eigener Inhalt"), 0o644)
	for _, c := range []struct {
		args []string
		msg  string
	}{
		{[]string{"feature", "--title", "X", "--slug", "x", "--id", "F-0001"}, "gibt es schon"},
		{[]string{"trd", "--title", "X"}, "keine Vorlage"},
		{[]string{"feature"}, "ist --title nötig"},
		{[]string{"feature", "--title", "X", "--slug", "Böse Datei"}, "--slug"},
		{[]string{"concept", "--dir", "../draußen"}, "im Repo"},
		{[]string{"feature", "--title", "X", "--dir", "plans"}, "--dir gilt nur für concept"},
		{[]string{"adr", "--title", "X", "--id", "ADR-1"}, "ADR-0001"},
		{[]string{"feature", "--title", "X", "--id", "I-0001"}, "F-0001"},
		{[]string{"concept", "--title", "X", "--id", "I-0001"}, "--id gilt nicht"},
		{[]string{"feature", "--title", "Zwei\nZeilen"}, "einzelne Zeile"},
	} {
		code, out, errOut := call(append([]string{"--root", dir, "new"}, c.args...)...)
		if code != 1 || out != "" || !strings.Contains(errOut, c.msg) {
			t.Errorf("%v: code=%d out=%q err=%q", c.args, code, out, errOut)
		}
	}
	if b, _ := os.ReadFile(p); string(b) != "eigener Inhalt" {
		t.Error("vorhandene Datei überschrieben")
	}
	if _, err := os.Stat(filepath.Join(dir, "docs", "trd")); err == nil {
		t.Error("Datei für einen Typ ohne Vorlage angelegt")
	}
	if code, _, errOut := call("--root", dir, "new"); code != 2 || !strings.Contains(errOut, "adr, architecture, concept, discovery, feature, intent") {
		t.Errorf("code=%d %s", code, errOut)
	}
	if code, _, _ := call("--root", dir, "new", "feature", "--title", "X", "--color", "rot"); code != 2 {
		t.Error("unbekannte Option")
	}
}

func TestNewWithProjectTemplateAndValues(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "leno.yaml"), []byte(`features_dir: specs
files:
  values:
    team: Plattform
  feature:
    template: tpl/feature.md
    values:
      owner: Leon
`), 0o644)
	os.MkdirAll(filepath.Join(dir, "tpl"), 0o755)
	os.MkdirAll(filepath.Join(dir, "specs"), 0o755)
	os.WriteFile(filepath.Join(dir, "tpl", "feature.md"), []byte("# Feature: {{title}}\n\nTeam {{team}}, {{owner}}, {{extra}}\n\n## Verhalten und Nutzen\nx\n\n## Akzeptanzkriterien\n- AC-01: y\n"), 0o644)
	code, _, errOut := call("--root", dir, "new", "feature", "--title", "Eigen")
	if code != 1 || !strings.Contains(errOut, "extra") {
		t.Fatalf("fehlender Wert: code=%d %s", code, errOut)
	}
	code, out, errOut := call("--root", dir, "new", "feature", "--title", "Eigen", "--set", "extra=mehr")
	if code != 0 || out != "specs/F-0001-eigen.md\n" {
		t.Fatalf("code=%d %q %s", code, out, errOut)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "specs", "F-0001-eigen.md"))
	// Die eigene Vorlage hat keinen Kopf; id: kommt trotzdem dazu.
	if !strings.Contains(string(b), "Team Plattform, Leon, mehr") || !strings.HasPrefix(string(b), "---\nid: F-0001\n---\n# Feature: Eigen") {
		t.Errorf("%s", b)
	}
	// Die Projektvorlage ist auch das Schema der Prüfung.
	if code, out, _ := call("--root", dir, "validate"); code != 0 || strings.Contains(out, "Schema") {
		t.Errorf("code=%d\n%s", code, out)
	}
}

func TestTemplate(t *testing.T) {
	dir := t.TempDir()
	code, out, _ := call("--root", dir, "template", "feature")
	if code != 0 || !strings.HasPrefix(out, "---\nid: {{id}}\n---\n# Feature: {{title}}\n") || !strings.Contains(out, "\n## Akzeptanzkriterien\n") {
		t.Fatalf("code=%d\n%s", code, out)
	}
	if code, _, errOut := call("--root", dir, "template", "trd"); code != 1 || !strings.Contains(errOut, "keine Vorlage") {
		t.Errorf("code=%d %s", code, errOut)
	}
	if code, _, _ := call("--root", dir, "template"); code != 2 {
		t.Errorf("ohne Typ: code=%d", code)
	}
	os.WriteFile(filepath.Join(dir, "leno.yaml"), []byte("files:\n  adr:\n    template: eigene.md\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "eigene.md"), []byte("# {{id}} eigen\n"), 0o644)
	if code, out, _ := call("--root", dir, "template", "adr"); code != 0 || out != "# {{id}} eigen\n" {
		t.Errorf("Projektvorlage: code=%d %q", code, out)
	}
}

// AC-07 (architecture-view): leno objects --type component --json liefert
// Komponenten mit Art, Kindern und Beziehungen.
func TestObjectsComponents(t *testing.T) {
	dir := fixture(t, "arch")
	code, out, errOut := call("--root", dir, "objects", "--type", "component", "--json")
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	var d struct {
		Types   []string `json:"types"`
		Objects []struct {
			ID       string `json:"id"`
			Kind     string `json:"kind"`
			Children []struct {
				Name string `json:"name"`
				Part string `json:"part"`
			} `json:"children"`
		} `json:"objects"`
		Relations []struct{ Kind, From, To string } `json:"relations"`
	}
	if err := json.Unmarshal([]byte(out), &d); err != nil {
		t.Fatal(err)
	}
	if strings.Join(d.Types, ",") != "component" || len(d.Objects) != 4 {
		t.Fatalf("%s", out)
	}
	if o := d.Objects[0]; o.ID != "cli" || o.Kind != "cli" || len(o.Children) != 2 || o.Children[0].Part != "command" {
		t.Errorf("cli: %+v", o)
	}
	if len(d.Relations) != 2 || d.Relations[0].Kind != "uses" || d.Relations[0].To != "component:cli" {
		t.Errorf("Beziehungen: %+v", d.Relations)
	}
	code, out, _ = call("--root", dir, "objects", "--type", "component")
	if code != 0 || !strings.HasPrefix(out, "Komponenten (4)\n") || !strings.Contains(out, "  smr/vscode  VS-Code-Ansicht  smr/vscode/CONCEPT.md\n") {
		t.Errorf("Liste:\n%s", out)
	}
}
