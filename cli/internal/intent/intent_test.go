package intent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/LeonNonnast/leno_plugin/cli/internal/yamlsubset"
)

func TestDefaultConfigTextMatchesDefaults(t *testing.T) {
	parsed, err := yamlsubset.Parse(DefaultConfigText)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(parsed)
	b, _ := json.Marshal(Defaults())
	if string(a) != string(b) {
		t.Fatalf("DefaultConfigText:\n%s\nDefaults:\n%s", a, b)
	}
}

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()
	if cfg, err := LoadConfig(dir); cfg != nil || err != nil {
		t.Fatalf("ohne Datei: %v %v", cfg, err)
	}
	os.WriteFile(filepath.Join(dir, "leno.yaml"), []byte("\ufeffmode: warn\nintents_dir: ./cli/docs//intents/\nexempt_branches: release/*\nadr_dir:\nconcept: docs/../CONCEPT.md\n"), 0o644)
	cfg, err := LoadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Mode != "warn" || cfg.IntentsDir != "cli/docs/intents" || cfg.AdrDir != "docs/adr" || cfg.Concept != "CONCEPT.md" ||
		!reflect.DeepEqual(cfg.ExemptBranches, []string{"release/*"}) || len(cfg.TestPatterns) != 6 {
		t.Fatalf("%+v", cfg)
	}
	os.WriteFile(filepath.Join(dir, "leno.yaml"), []byte("- a\n"), 0o644)
	if _, err := LoadConfig(dir); err == nil || !strings.Contains(err.Error(), "Schlüssel/Wert") {
		t.Fatalf("Liste: %v", err)
	}
}

func TestParse(t *testing.T) {
	good := "---\nid: I-0001\ntype: feature\ntitle: X\nstatus: planned\ntasks:\n  - id: T1\n    duties: test\n    status: open\n---\n"
	in, errs := Parse(good)
	if len(errs) > 0 || in.Tasks[0].Duties[0] != "test" || in.Tasks[0].Title != "" {
		t.Fatalf("%v %+v", errs, in.Tasks)
	}
	cases := []struct{ text, want string }{
		{"kein frontmatter", "Kein YAML-Frontmatter"},
		{"---\nid: I-1\ntype: x\nstatus: planned\n---\n", "type „x“ ungültig; erlaubt: feature, bugfix, refactoring, docs, patch."},
		{"---\nid: I-1\ntype: docs\n---\n", "status „None“ ungültig"},
		{"---\ntype: docs\nstatus: planned\ntasks: x\n---\n", "tasks muss eine Liste sein."},
		{"---\ntype: docs\nstatus: planned\ntasks:\n  - id: X1\n---\n", "Task ohne gültige id (T1, T2 …): {'id': 'X1'}."},
		{"---\ntype: docs\nstatus: planned\ntasks:\n  - id: T1\n    status: open\n  - id: T1\n    status: open\n---\n", "Task-ID T1 ist doppelt vergeben."},
		{"---\ntype: docs\nstatus: planned\ntasks:\n  - id: T1\n    status: fertig\n---\n", "Task T1: status „fertig“ ungültig"},
		{"---\ntype: docs\nstatus: planned\ntasks:\n  - id: T1\n    status: open\n    duties: [foo:bar]\n---\n", "Task T1: Pflicht „foo:bar“ unbekannt"},
	}
	for _, c := range cases {
		_, errs := Parse(c.text)
		if !strings.Contains(strings.Join(errs, "|"), c.want) {
			t.Errorf("%q: %v, erwartet %q", c.text, errs, c.want)
		}
	}
	// Formfehler in feature: und covers: sind Bezugsfehler (L7), keine
	// Fehler von Parse: L1 bleibt wie in der Python-Prüfung.
	refs := []struct{ text, task, want string }{
		{"---\ntype: docs\nstatus: planned\nfeature: [a, b]\n---\n", "", "feature „['a', 'b']“ muss eine einzelne Kennung sein"},
		{"---\ntype: docs\nstatus: planned\ntasks:\n  - id: T1\n    status: open\n    covers: [AC-01, Export]\n---\n", "T1", "Task T1: covers „Export“ ist keine Kennung"},
	}
	for _, c := range refs {
		in, errs := Parse(c.text)
		if len(errs) > 0 || len(in.RefProblems) != 1 || in.RefProblems[0].Task != c.task || !strings.Contains(in.RefProblems[0].Message, c.want) {
			t.Errorf("%q: %v %+v, erwartet %q", c.text, errs, in.RefProblems, c.want)
		}
	}
}

// Feature-Bezug und abgedeckte Kriterien gehören zum Schema (I-0001 T2).
func TestParseFeatureAndCovers(t *testing.T) {
	text := "---\nid: I-0001\ntype: feature\ntitle: X\nstatus: planned\nfeature: export\ntasks:\n" +
		"  - id: T1\n    covers: [AC-01, AC-02]\n    status: open\n  - id: T2\n    covers: AC-03\n    status: open\n  - id: T3\n    covers: []\n    status: open\n---\n"
	in, errs := Parse(text)
	if len(errs) > 0 || !in.Is("feature", "export") {
		t.Fatalf("%v", errs)
	}
	got := [][]string{in.Tasks[0].Covers, in.Tasks[1].Covers, in.Tasks[2].Covers}
	want := [][]string{{"AC-01", "AC-02"}, {"AC-03"}, {}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("covers %v, erwartet %v", got, want)
	}
	// covers bleibt aus der JSON-Ausgabe von `leno intent status` (wie Python).
	b, _ := json.Marshal(in.Tasks[0])
	if strings.Contains(string(b), "covers") {
		t.Fatalf("covers in JSON: %s", b)
	}
}

func TestLoadConfigRejectsBadPaths(t *testing.T) {
	dir := t.TempDir()
	for _, line := range []string{"intents_dir: /etc", "adr_dir: ../x", "trd_dir: docs/../..", "changelog: .", "concept: ''",
		"features_dir: C:/docs", "intents_dir: a/../../b"} {
		os.WriteFile(filepath.Join(dir, "leno.yaml"), []byte(line+"\n"), 0o644)
		_, err := LoadConfig(dir)
		if err == nil || !strings.Contains(err.Error(), "leno.yaml: ungültiger Pfad") {
			t.Errorf("%q: %v", line, err)
		}
	}
}

func TestParseWithBOM(t *testing.T) {
	in, errs := Parse("\ufeff---\nid: I-0001\ntype: docs\nstatus: planned\n---\n")
	if len(errs) > 0 || !in.Is("id", "I-0001") {
		t.Fatalf("%v", errs)
	}
}
