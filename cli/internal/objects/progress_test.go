package objects_test

// Fortschritt je Feature und ungeklärte Vorschläge (Feature work-progress,
// AC-01 und AC-02; maßgeblich intent-workflow AC-05).

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects/adr"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects/feature"
)

func writeRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for p, text := range files {
		abs := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abs, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func intentFile(id, feat, tasks string) string {
	return "---\nid: " + id + "\ntype: feature\ntitle: \"x\"\nstatus: in_progress\nfeature: " + feat + "\ntasks:\n" + tasks + "---\n"
}

func progressOf(t *testing.T, ix *objects.Index, id string) *feature.Progress {
	t.Helper()
	o := ix.Get("feature", id)
	if o == nil {
		t.Fatalf("Feature %s fehlt", id)
	}
	return o.Fields.(feature.Fields).Progress
}

func TestProgressPerFeature(t *testing.T) {
	root := writeRepo(t, map[string]string{
		"docs/features/a.md": "# Feature: A\n\n## Verhalten und Nutzen\nx\n\n## Akzeptanzkriterien\n- AC-01: eins\n- AC-02: zwei\n- AC-03: drei\n- AC-04: vier\n",
		"docs/features/b.md": "# Feature: B\n\n## Verhalten und Nutzen\nx\n\n## Akzeptanzkriterien\n- AC-01: eins\n",
		"docs/features/c.md": "# Feature: C\n\n## Verhalten und Nutzen\nx\n\n## Akzeptanzkriterien\n",
		// AC-01 zweimal erledigt: zählt einmal. AC-02 offen, AC-03 abgebrochen: zählen nicht.
		"docs/intents/I-0001-a.md": intentFile("I-0001", "a",
			"  - id: T1\n    title: a\n    covers: [AC-01]\n    status: done\n"+
				"  - id: T2\n    title: b\n    covers: [AC-02]\n    status: open\n"),
		"docs/intents/I-0002-a.md": intentFile("I-0002", "a",
			"  - id: T1\n    title: a\n    covers: [AC-01, AC-99]\n    status: done\n"+
				"  - id: T2\n    title: b\n    covers: [AC-03]\n    status: cancelled\n"),
		// Kriterium, das es nicht gibt: kein Fortschritt, aber eine Meldung.
		"docs/intents/I-0003-c.md": intentFile("I-0003", "c", "  - id: T1\n    title: a\n    covers: [AC-01]\n    status: done\n"),
	})
	ix := objects.Scan(root)
	if p := progressOf(t, ix, "a"); p == nil || !reflect.DeepEqual(p.Covered, []string{"AC-01"}) || p.Total != 4 {
		t.Errorf("a: %+v", p)
	}
	// Kein Task nennt ein Kriterium von b: unbekannt statt 0 von 1.
	if p := progressOf(t, ix, "b"); p != nil {
		t.Errorf("b: %+v", p)
	}
	// c hat keine Kriterien; der falsche Verweis zählt nicht.
	if p := progressOf(t, ix, "c"); p != nil {
		t.Errorf("c: %+v", p)
	}
	var msgs []string
	for _, f := range ix.Findings {
		msgs = append(msgs, f.String())
	}
	for _, want := range []string{
		"docs/intents/I-0002-a.md:10: Task T1 nennt AC-99; das gibt es im Feature „a“ nicht.",
		"docs/intents/I-0003-c.md:10: Task T1 nennt AC-01; das gibt es im Feature „c“ nicht.",
	} {
		found := false
		for _, m := range msgs {
			found = found || m == want
		}
		if !found {
			t.Errorf("Meldung fehlt: %q\n%v", want, msgs)
		}
	}
	// Im Vertrag: progress als Objekt oder null.
	b, _ := json.Marshal(ix.Get("feature", "b"))
	var got map[string]any
	_ = json.Unmarshal(b, &got)
	if v, ok := got["progress"]; !ok || v != nil {
		t.Errorf("progress von b: %v", got["progress"])
	}
}

func TestOpenQuestions(t *testing.T) {
	doc := objects.ParseDoc("---\nnote: (Vorschlag, offen) im Kopf\n---\n" +
		"# Feature: X\n\n" +
		"<!-- (Vorschlag, offen) im Kommentar -->\n" +
		"<!--\n(Vorschlag, offen) im langen Kommentar\n-->\n" +
		"## Akzeptanzkriterien\n" +
		"- AC-01 (Vorschlag, offen – unklar): Text\n" +
		"- AC-02: Kennzeichen als „(Vorschlag, offen)“ zitiert und als `(Vorschlag, offen)` Code\n" +
		"- AC-03: `siehe (Vorschlag, offen)`, „wie (Vorschlag, offen) markiert“ und \"als (Vorschlag, offen)\"\n" +
		"```\n(Vorschlag, offen) im Code\n```\n" +
		"- Offen: außerhalb des Abschnitts zählt nicht\n" +
		"## Verweise und offene Fachfragen\n" +
		"- Offen: Wer entscheidet? (Vorschlag, offen)\n" +
		"* Offen: Zweite Frage\n" +
		"- Verweis\n")
	got := objects.OpenQuestions(doc)
	want := []objects.OpenQuestion{
		{Line: 11, Text: "AC-01 (Vorschlag, offen – unklar): Text"},
		{Line: 19, Text: "Offen: Wer entscheidet? (Vorschlag, offen)"},
		{Line: 20, Text: "Offen: Zweite Frage"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%+v", got)
	}
}

func TestAdrOpenQuestions(t *testing.T) {
	root := writeRepo(t, map[string]string{
		"docs/adr/ADR-0001-x.md": "# ADR-0001 – X\n\nEntscheidungsstatus: vorgeschlagen\n\n## Entscheidung und Gründe\n- (Vorschlag, offen) Erst A.\n",
	})
	o := objects.Scan(root).Get("adr", "ADR-0001")
	if o == nil || !reflect.DeepEqual(o.Fields.(adr.Fields).Open, []objects.OpenQuestion{{Line: 6, Text: "(Vorschlag, offen) Erst A."}}) {
		t.Errorf("%+v", o)
	}
}
