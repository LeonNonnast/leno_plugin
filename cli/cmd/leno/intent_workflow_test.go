package main

// Arbeiten mit Intents über leno (Feature intent-workflow): Intent in einem
// Schritt anlegen, Stand des Branches, Sperre vor dem Schreiben und die
// Agenten-Hooks – mit echten Git-Repos.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/workflow"
)

func (r *repo) branch() string {
	out, _, _ := r.git("branch", "--show-current")
	return strings.TrimSpace(out)
}

func (r *repo) current() workflow.State {
	r.t.Helper()
	code, out, errOut := r.leno("intent", "current", "--json")
	if code != 0 {
		r.t.Fatalf("intent current: %d %s", code, errOut)
	}
	var st workflow.State
	if err := json.Unmarshal([]byte(out), &st); err != nil {
		r.t.Fatalf("%v\n%s", err, out)
	}
	if st.Format != workflow.CurrentFormat || st.Message == "" || st.Next == "" {
		r.t.Fatalf("Stand ohne Format, Meldung oder nächsten Schritt: %+v", st)
	}
	return st
}

func withFeature(t *testing.T) *repo {
	r := newRepo(t, goFlavor)
	r.write("docs/features/export.md", exportFeature)
	if code, err := r.commit("docs: Feature\n\nLeno-Exempt: all – Testaufbau", true); code != 0 {
		t.Fatal(err)
	}
	return r
}

// AC-01, AC-02: Ein Befehl legt ID, Branch und Datei an; der Intent erscheint im Stand.
func TestIntentNewCreatesBranchAndFile(t *testing.T) {
	r := withFeature(t)
	code, out, errOut := r.leno("intent", "new", "Daten exportieren", "--feature", "export", "--json")
	if code != 0 {
		t.Fatalf("%d %s %s", code, out, errOut)
	}
	var c workflow.Created
	if err := json.Unmarshal([]byte(out), &c); err != nil {
		t.Fatal(err)
	}
	if !c.OK || c.ID != "I-0001" || c.Branch != "feature/I-0001-daten-exportieren" || !c.BranchCreated ||
		c.From != "main" || c.File != "docs/intents/I-0001-daten-exportieren.md" || c.Feature == nil || *c.Feature != "export" || c.Next == "" {
		t.Fatalf("%+v", c)
	}
	if b := r.branch(); b != c.Branch {
		t.Fatalf("ausgecheckt ist %q", b)
	}
	raw, err := os.ReadFile(filepath.Join(r.path, c.File))
	if err != nil {
		t.Fatal(err)
	}
	in, errs := intent.Parse(string(raw))
	if len(errs) > 0 || !in.Is("feature", "export") || !in.Is("status", "planned") || !in.Is("id", "I-0001") {
		t.Fatalf("%v\n%s", errs, raw)
	}
	st := r.current()
	if st.State != workflow.Planned || st.Active || st.Intent == nil || st.Intent.ID != "I-0001" || len(st.OpenTasks) != 1 {
		t.Fatalf("Stand nach dem Anlegen: %+v", st)
	}
	// Der neue Intent lässt sich so committen; die Commit-Prüfung kennt feature:.
	r.git("add", c.File)
	if code, err := r.commit("docs: Intent planen", true); code != 0 {
		t.Fatalf("Commit des neuen Intents: %s", err)
	}
	// Text: Meldung und nächster Schritt.
	r.git("switch", "-q", "main")
	code, out, _ = r.leno("intent", "new", "Zweiter Export", "--type", "bugfix", "--slug", "zweiter")
	if code != 0 || !strings.Contains(out, "Intent I-0002 angelegt: docs/intents/I-0002-zweiter.md.") ||
		!strings.Contains(out, "Branch fix/I-0002-zweiter ab main angelegt") || !strings.Contains(out, "→ Weiter: ") {
		t.Fatalf("%d %q", code, out)
	}
}

// AC-02 und Grenzfälle: Abgelehnt wird, ohne dass etwas entsteht.
func TestIntentNewRefusesWithoutLeavingAnything(t *testing.T) {
	r := withFeature(t)
	r.write("other/export.md", "---\nobject: feature\n---\n# Feature: Export woanders\n\n## Verhalten und Nutzen\nx\n\n## Akzeptanzkriterien\n- AC-01: x\n")
	r.write("docs/features/export-csv.md", "# Feature: CSV\n\n## Verhalten und Nutzen\nx\n\n## Akzeptanzkriterien\n- AC-01: x\n")
	if code, err := r.commit("docs: mehr Features\n\nLeno-Exempt: all – Testaufbau", true); code != 0 {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		args []string
		want []string
	}{
		{"unbekannt", []string{"X", "--feature", "exprt"}, []string{"Das Feature „exprt“ gibt es nicht; nichts angelegt.", "→ Weiter: Mit --feature"}},
		{"ähnlich", []string{"X", "--feature", "csv"}, []string{"Gemeint ist vielleicht „export-csv“."}},
		{"mehrere ähnlich", []string{"X", "--feature", "xpor"}, []string{"Passend wären mehrere: export, export-csv."}},
		{"mehrdeutig", []string{"X", "--feature", "export"}, []string{"Das Feature „export“ ist mehrdeutig: docs/features/export.md, other/export.md"}},
		{"falsche Art", []string{"X", "--type", "fix"}, []string{"--type „fix“ ist ungültig"}},
		{"leerer Titel", []string{" "}, []string{"Der Titel fehlt"}},
	}
	for _, c := range cases {
		code, _, errOut := r.leno(append([]string{"intent", "new"}, c.args...)...)
		if code != 1 {
			t.Errorf("%s: Exit %d, erwartet 1\n%s", c.name, code, errOut)
		}
		for _, w := range c.want {
			if !strings.Contains(errOut, w) {
				t.Errorf("%s: %q fehlt in\n%s", c.name, w, errOut)
			}
		}
		if b := r.branch(); b != "main" {
			t.Fatalf("%s: Branch gewechselt auf %q", c.name, b)
		}
		if m, _ := filepath.Glob(filepath.Join(r.path, "docs", "intents", "I-*.md")); len(m) != 0 {
			t.Fatalf("%s: Datei angelegt: %v", c.name, m)
		}
	}
	if out, _, _ := r.git("branch", "--list", "*/I-0001-x"); strings.TrimSpace(out) != "" {
		t.Fatalf("Branch übrig: %s", out)
	}
	// Ungesicherte Änderungen: abgelehnt; mit --no-branch nur die Datei, Branch als Vorschlag.
	os.WriteFile(filepath.Join(r.path, "CHANGELOG.md"), []byte("# Changelog\n- neu\n"), 0o644)
	code, _, errOut := r.leno("intent", "new", "Mit Änderungen")
	if code != 1 || !strings.Contains(errOut, "ungesicherte Änderungen") || !strings.Contains(errOut, "--no-branch") {
		t.Fatalf("%d %s", code, errOut)
	}
	code, out, errOut := r.leno("intent", "new", "Mit Änderungen", "--no-branch")
	if code != 0 || !strings.Contains(out, "Vorschlag für den Branch: feature/I-0001-mit-aenderungen") || r.branch() != "main" {
		t.Fatalf("%d %s %s", code, out, errOut)
	}
	// Eingabefehler: Exit 2.
	if code, _, _ := r.leno("intent", "new"); code != 2 {
		t.Fatalf("ohne Titel: %d", code)
	}
	if code, _, _ := r.leno("intent", "new", "X", "--wat"); code != 2 {
		t.Fatalf("unbekannte Option: %d", code)
	}
}

// Die nächste ID zählt alle Branches.
func TestIntentNewCountsAllBranches(t *testing.T) {
	r := newRepo(t, goFlavor)
	r.git("switch", "-q", "-c", "feature/I-0004-anderswo")
	r.write("docs/intents/I-0004-anderswo.md", feat("planned"))
	r.commit("docs: plan\n\nLeno-Exempt: all – Testaufbau", true)
	r.git("switch", "-q", "main")
	code, out, errOut := r.leno("intent", "new", "Neu")
	if code != 0 || !strings.Contains(out, "I-0005") {
		t.Fatalf("%d %s %s", code, out, errOut)
	}
}

// Parallele Worktrees: `intent new` legt Branch und Datei ohne Commit an; ein
// zweiter Worktree darf dieselbe ID nicht noch einmal vergeben.
func TestIntentNewInParallelWorktrees(t *testing.T) {
	a := newRepo(t, goFlavor)
	a.git("add", "-A")
	if code, err := a.commit("chore: leno.yaml\n\nLeno-Exempt: all – Testaufbau", true); code != 0 {
		t.Fatal(err)
	}
	b := &repo{t: t, path: filepath.Join(t.TempDir(), "b"), fl: goFlavor}
	if out, errOut, code := a.git("worktree", "add", "-q", "--detach", b.path); code != 0 {
		t.Fatal(code, out, errOut)
	}
	code, out, errOut := a.leno("intent", "new", "Bar")
	if code != 0 || !strings.Contains(out, "I-0001") {
		t.Fatalf("A: %d %s %s", code, out, errOut)
	}
	if code, out, errOut := b.leno("intent", "next-id"); code != 0 || strings.TrimSpace(out) != "I-0002" {
		t.Fatalf("B next-id: %d %q %s", code, out, errOut)
	}
	code, out, errOut = b.leno("intent", "new", "Qux")
	if code != 0 || !strings.Contains(out, "I-0002") || b.branch() != "feature/I-0002-qux" {
		t.Fatalf("B: %d %s %s", code, out, errOut)
	}
}

// AC-04, AC-10: Stand je Lage, jeweils mit Meldung und nächstem Schritt (AC-11).
func TestIntentCurrentStates(t *testing.T) {
	r := newRepo(t, goFlavor)
	if st := r.current(); st.State != workflow.None || st.Active || *st.Branch != "main" || !strings.Contains(st.Next, "leno intent new") {
		t.Fatalf("main: %+v", st)
	}
	r.git("switch", "-q", "-c", "feature/I-0001-export")
	if st := r.current(); st.State != workflow.Missing || !strings.Contains(st.Next, "leno new intent --id I-0001") {
		t.Fatalf("ohne Datei: %+v", st)
	}
	r.write("docs/intents/I-0001-export.md", feat("in_progress", tk{"T1", "done", "[]"}, tk{"T2", "in_progress", "[]"}, tk{"T3", "open", "[]"}))
	r.write("src/app.py", "x = 1\n")
	if code, err := r.commit("feat: x\n\nTask: I-0001/T2\nLeno-Exempt: test – nur ein Platzhalter", true); code != 0 {
		t.Fatal(err)
	}
	st := r.current()
	if st.State != workflow.Active || !st.Active || st.Intent.Done != 1 || st.Intent.Total != 3 || len(st.OpenTasks) != 2 ||
		!strings.Contains(st.Next, "T2") {
		t.Fatalf("aktiv: %+v", st)
	}
	if len(st.Exemptions) != 1 || st.Exemptions[0].Key != "test" || st.Exemptions[0].Reason != "nur ein Platzhalter" || st.Exemptions[0].Commit == "" {
		t.Fatalf("Ausnahmen: %+v", st.Exemptions)
	}
	_, text, _ := r.leno("intent", "current")
	for _, w := range []string{"Branch: feature/I-0001-export", "ist in Arbeit; 1 von 3 Tasks erledigt.", "T2   in Arbeit", "Genutzte Ausnahmen (Leno-Exempt) auf diesem Branch (1):", "test – nur ein Platzhalter", "→ Weiter: Weiter mit T2"} {
		if !strings.Contains(text, w) {
			t.Errorf("%q fehlt in\n%s", w, text)
		}
	}
	for status, want := range map[string]string{"review": workflow.Active, "planned": workflow.Planned, "done": workflow.Closed, "cancelled": workflow.Closed} {
		os.WriteFile(filepath.Join(r.path, "docs/intents/I-0001-export.md"), []byte(feat(status)), 0o644)
		if st := r.current(); st.State != want || st.Active != (want == workflow.Active) {
			t.Errorf("%s: %+v", status, st)
		}
	}
	os.WriteFile(filepath.Join(r.path, "docs/intents/I-0001-export.md"), []byte("---\nid: I-0001\n---\n"), 0o644)
	if st := r.current(); st.State != workflow.Invalid || !strings.Contains(st.Next, "leno validate") {
		t.Errorf("fehlerhaft: %+v", st)
	}
	r.git("checkout", "-q", "--", ".")
	r.git("switch", "-q", "--detach")
	if st := r.current(); st.State != workflow.Detached || st.Branch != nil {
		t.Errorf("losgelöst: %+v", st)
	}
	r.git("switch", "-q", "-c", "release/1.0")
	os.WriteFile(filepath.Join(r.path, "leno.yaml"), []byte(strings.Replace(defaultCfg(), "exempt_branches: []", "exempt_branches: [release/*]", 1)), 0o644)
	if st := r.current(); st.State != workflow.Exempt || st.ExemptBranch == nil || *st.ExemptBranch != "release/*" {
		t.Errorf("ausgenommen: %+v", st)
	}
	os.Remove(filepath.Join(r.path, "leno.yaml"))
	if st := r.current(); st.State != workflow.None || st.Configured || !strings.Contains(st.Next, "leno setup") {
		t.Errorf("ohne leno.yaml: %+v", st)
	}
	if code, _, errOut := call("--root", t.TempDir(), "intent", "current"); code != 1 || !strings.Contains(errOut, "Kein Git-Repository") || !strings.Contains(errOut, "→ Weiter") {
		t.Errorf("ohne Git: %d %s", code, errOut)
	}
}

// AC-06, AC-07: Ohne aktiven Intent ist nur Planung frei; mode: warn meldet nur.
func TestIntentGuard(t *testing.T) {
	r := newRepo(t, goFlavor)
	guard := func(p string) workflow.Decision {
		t.Helper()
		code, out, errOut := r.leno("intent", "guard", p, "--json")
		var d workflow.Decision
		if err := json.Unmarshal([]byte(out), &d); err != nil {
			t.Fatalf("%v %s %s", err, out, errOut)
		}
		if (code == 0) != d.Allowed {
			t.Fatalf("%s: Exit %d passt nicht zu %+v", p, code, d)
		}
		return d
	}
	if d := guard(filepath.Join(r.path, "src", "neu", "app.py")); d.Allowed || d.File != "src/neu/app.py" ||
		!strings.Contains(d.Next, "leno intent new") || !strings.Contains(d.Reason, "Kein Intent aktiv") {
		t.Fatalf("main: %+v", d)
	}
	for _, p := range []string{"docs/intents/I-0009-x.md", "docs/features/neu.md", "docs/adr/ADR-0002-x.md", "docs/trd/TRD-0002.md", "CONCEPT.md"} {
		if d := guard(filepath.Join(r.path, p)); !d.Allowed || !strings.Contains(d.Reason, "Planungsdatei") {
			t.Errorf("%s: %+v", p, d)
		}
	}
	// Nur das Konzept aus leno.yaml ist Planungsdatei, wie in L1 (check.Planning).
	if d := guard(filepath.Join(r.path, "app", "CONCEPT.md")); d.Allowed {
		t.Errorf("app/CONCEPT.md ist keine Planungsdatei: %+v", d)
	}
	if d := guard(filepath.Join(t.TempDir(), "x.txt")); !d.Allowed {
		t.Errorf("außerhalb: %+v", d)
	}
	r.git("switch", "-q", "-c", "feature/I-0001-export")
	r.write("docs/intents/I-0001-export.md", feat("planned"))
	if d := guard(filepath.Join(r.path, "src/app.py")); d.Allowed || !strings.Contains(d.Reason, "ist geplant") || !strings.Contains(d.Next, "status: in_progress") {
		t.Errorf("geplant: %+v", d)
	}
	r.write("docs/intents/I-0001-export.md", feat("in_progress"))
	if d := guard(filepath.Join(r.path, "src/app.py")); !d.Allowed || d.Warn {
		t.Errorf("aktiv: %+v", d)
	}
	r.write("docs/intents/I-0001-export.md", feat("done"))
	r.write("leno.yaml", strings.Replace(defaultCfg(), "mode: strict", "mode: warn", 1))
	if d := guard(filepath.Join(r.path, "src/app.py")); !d.Allowed || !d.Warn || !strings.Contains(d.Reason, "mode: warn") {
		t.Errorf("warn: %+v", d)
	}
	// Text und relativer Pfad.
	r.write("leno.yaml", defaultCfg())
	code, out, _ := call("--root", r.path, "intent", "guard", filepath.Join(r.path, "src/app.py"))
	if code != 1 || !strings.HasPrefix(out, "gesperrt: src/app.py ändern geht erst mit einem aktiven Intent.") || !strings.Contains(out, "→ Weiter: ") {
		t.Errorf("Text: %d %s", code, out)
	}
}

func hook(t *testing.T, name, input string) (int, string, string) {
	t.Helper()
	old := stdin
	stdin = strings.NewReader(input)
	defer func() { stdin = old }()
	return call("intent", "hook", name)
}

// AC-06, AC-09: Hooks antworten im Format von Claude Code.
func TestIntentHooks(t *testing.T) {
	r := newRepo(t, goFlavor)
	in := func(file string) string {
		b, _ := json.Marshal(map[string]any{"cwd": r.path, "tool_name": "Write", "tool_input": map[string]string{"file_path": file}})
		return string(b)
	}
	code, out, _ := hook(t, "pre-write", in(filepath.Join(r.path, "src/app.py")))
	var deny struct {
		HookSpecificOutput struct {
			HookEventName            string `json:"hookEventName"`
			PermissionDecision       string `json:"permissionDecision"`
			PermissionDecisionReason string `json:"permissionDecisionReason"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(out), &deny); err != nil || code != 0 {
		t.Fatalf("%d %v %s", code, err, out)
	}
	h := deny.HookSpecificOutput
	if h.HookEventName != "PreToolUse" || h.PermissionDecision != "deny" || !strings.Contains(h.PermissionDecisionReason, "leno intent new") {
		t.Fatalf("%+v", h)
	}
	if code, out, _ := hook(t, "pre-write", in(filepath.Join(r.path, "docs/features/x.md"))); code != 0 || out != "" {
		t.Fatalf("Planungsdatei: %d %q", code, out)
	}
	if code, out, _ := hook(t, "pre-write", `{"cwd":"`+r.path+`","tool_name":"Bash","tool_input":{"command":"ls"}}`); code != 0 || out != "" {
		t.Fatalf("ohne Datei: %d %q", code, out)
	}
	code, out, _ = hook(t, "session-start", `{"cwd":"`+r.path+`","source":"startup"}`)
	var start struct {
		SystemMessage      string `json:"systemMessage"`
		HookSpecificOutput struct {
			HookEventName     string `json:"hookEventName"`
			AdditionalContext string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(out), &start); err != nil || code != 0 {
		t.Fatalf("%d %v %s", code, err, out)
	}
	if !strings.Contains(start.SystemMessage, "Kein Intent aktiv") || start.HookSpecificOutput.HookEventName != "SessionStart" ||
		!strings.Contains(start.HookSpecificOutput.AdditionalContext, "Branch: main") {
		t.Fatalf("%+v", start)
	}
	// Ohne Repo still; kaputte Eingabe: Exit 1 mit Meldung (Claude Code lässt dann durch).
	if code, out, _ := hook(t, "session-start", `{"cwd":"`+t.TempDir()+`"}`); code != 0 || out != "" {
		t.Fatalf("ohne Repo: %d %q", code, out)
	}
	if code, _, errOut := hook(t, "pre-write", "kein json"); code != 1 || !strings.Contains(errOut, "geht ohne Prüfung durch") {
		t.Fatalf("kaputt: %d %s", code, errOut)
	}
	if code, _, _ := call("intent", "hook", "wat"); code != 2 {
		t.Fatalf("unbekannter Hook: %d", code)
	}
}

// AC-11: Die Commit- und CI-Prüfung liefert dieselbe Auskunft als JSON.
func TestCheckJSON(t *testing.T) {
	r := newRepo(t, goFlavor)
	r.git("switch", "-q", "-c", "feature/I-0001-export")
	r.write("docs/intents/I-0001-export.md", feat("in_progress"))
	r.write("src/app.py", "x = 1\n")
	r.commit("feat: ok\n\nTask: I-0001/T1", true)
	r.write("src/app.py", "x = 2\n")
	r.commit("feat: ohne Trailer", false)
	code, out, errOut := r.leno("check", "range", "main..HEAD", "--branch", "feature/I-0001-export", "--json")
	var res struct {
		Format  string `json:"format"`
		OK      bool   `json:"ok"`
		Checked int    `json:"checked"`
		Commits []struct {
			Commit, Subject string
			Findings        []struct{ Rule, Text, Next string }
		} `json:"commits"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 1 || errOut != "" {
		t.Fatalf("%d %v %q %s", code, err, errOut, out)
	}
	if res.Format != "leno.check/1" || res.OK || res.Checked != 2 || len(res.Commits) != 1 ||
		res.Commits[0].Subject != "feat: ohne Trailer" || res.Commits[0].Commit == "" ||
		res.Commits[0].Findings[0].Rule != "L2" || res.Commits[0].Findings[0].Next == "" {
		t.Fatalf("%+v", res)
	}
	msg := filepath.Join(r.path, "msg.txt")
	os.WriteFile(msg, []byte("feat: x\n\nTask: I-0001/T1\n"), 0o644)
	r.write("src/app.py", "x = 3\n")
	code, out, _ = r.leno("check", "commit-msg", msg, "--json")
	if code != 0 || !strings.Contains(out, `"ok": true`) || !strings.Contains(out, `"checked": 1`) {
		t.Fatalf("commit-msg: %d %s", code, out)
	}
}

// Feature intent-workflow, AC-13: Folge-Intent zu einem erledigten Intent.
func TestIntentNewFollowup(t *testing.T) {
	r := withFeature(t)
	r.write("docs/intents/I-0001-export.md", "---\nid: I-0001\ntype: feature\ntitle: Export\nstatus: done\nfeature: export\ntasks:\n  - id: T1\n    title: A\n    duties: []\n    status: done\n---\n\n## Bezug und Änderung\nX.\n")
	r.write("docs/intents/I-0002-laeuft.md", "---\nid: I-0002\ntype: feature\ntitle: Läuft\nstatus: in_progress\ntasks:\n  - id: T1\n    title: A\n    duties: []\n    status: open\n---\n\n## Bezug und Änderung\nX.\n")
	if code, err := r.commit("docs: Intents\n\nLeno-Exempt: all – Testaufbau", true); code != 0 {
		t.Fatal(err)
	}
	// Abgelehnt, ohne etwas anzulegen: unbekannt und noch laufend.
	before, _, _ := r.git("status", "--porcelain")
	for _, c := range []struct{ id, want string }{
		{"I-0099", "Den Intent „I-0099“ gibt es nicht"},
		{"I-0002", "I-0002 ist noch in_progress, nicht erledigt"},
	} {
		code, _, errOut := r.leno("intent", "new", "Nacharbeit", "--followup", c.id)
		if code != 1 || !strings.Contains(errOut, c.want) || r.branch() != "main" {
			t.Errorf("%s: code=%d err=%q branch=%s", c.id, code, errOut, r.branch())
		}
	}
	if out, _, _ := r.git("status", "--porcelain"); out != before {
		t.Fatalf("etwas angelegt:\n%s", out)
	}
	code, out, errOut := r.leno("intent", "new", "Review-Befund", "--followup", "I-0001", "--type", "bugfix", "--json")
	if code != 0 {
		t.Fatalf("%d %s %s", code, out, errOut)
	}
	var c workflow.Created
	if err := json.Unmarshal([]byte(out), &c); err != nil {
		t.Fatal(err)
	}
	if c.ID != "I-0003" || c.Branch != "fix/I-0003-review-befund" || c.Followup == nil || *c.Followup != "I-0001" ||
		c.Feature == nil || *c.Feature != "export" || !strings.Contains(c.Message, "Nacharbeit zu I-0001") {
		t.Fatalf("%+v", c)
	}
	raw, _ := os.ReadFile(filepath.Join(r.path, c.File))
	if !strings.Contains(string(raw), "## Bezug und Änderung\nNacharbeit zu [I-0001](I-0001-export.md) (done).\n") {
		t.Errorf("Verweis fehlt:\n%s", raw)
	}
	if in, errs := intent.Parse(string(raw)); len(errs) > 0 || !in.Is("feature", "export") {
		t.Errorf("%v\n%s", errs, raw)
	}
	// Der Folge-Intent lässt sich committen.
	r.git("add", c.File)
	if code, err := r.commit("docs: Folge-Intent planen", true); code != 0 {
		t.Fatalf("Commit: %s", err)
	}
}

// Feature intent-workflow, AC-12: Arbeit auf dem Branch eines erledigten
// Intents wird abgelehnt; die Meldung nennt den Folge-Intent.
func TestDoneIntentNamesFollowup(t *testing.T) {
	r := newRepo(t, goFlavor)
	r.git("switch", "-q", "-c", "feature/I-0001-x")
	r.write("docs/intents/I-0001-x.md", feat("done", tk{"T1", "done", ""}))
	if code, err := r.commit("docs: erledigt\n\nLeno-Exempt: all – Testaufbau", true); code != 0 {
		t.Fatal(err)
	}
	r.write("src/a.go", "package a\n")
	code, errOut := r.commit("fix: Nacharbeit\n\nTask: I-0001/T1", true)
	if code == 0 || !strings.Contains(errOut, "LENO L1 · Intent I-0001 ist bereits done.") ||
		!strings.Contains(errOut, "leno intent new --followup I-0001") {
		t.Fatalf("code=%d %s", code, errOut)
	}
}
