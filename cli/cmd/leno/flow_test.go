package main

// Ablauftests mit echten Git-Repos. Die Fälle entsprechen
// leno-guide/tests/test_leno_check.py; der Hook ruft dieses Testprogramm als
// „leno“ auf (siehe TestMain), damit der echte commit-msg-Weg geprüft wird.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
)

const asCLI = "LENO_TEST_AS_CLI"

var binDir string

func TestMain(m *testing.M) {
	if os.Getenv(asCLI) == "1" {
		os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
	}
	self, err := os.Executable()
	if err != nil {
		panic(err)
	}
	binDir, err = os.MkdirTemp("", "leno-bin-")
	if err != nil {
		panic(err)
	}
	wrapper := fmt.Sprintf("#!/bin/sh\n%s=1 exec %q \"$@\"\n", asCLI, self)
	if err := os.WriteFile(filepath.Join(binDir, "leno"), []byte(wrapper), 0o755); err != nil {
		panic(err)
	}
	env := map[string]string{
		"PATH":                    binDir + string(os.PathListSeparator) + os.Getenv("PATH"),
		"GIT_AUTHOR_NAME":         "Leno Test",
		"GIT_AUTHOR_EMAIL":        "test@example.invalid",
		"GIT_COMMITTER_NAME":      "Leno Test",
		"GIT_COMMITTER_EMAIL":     "test@example.invalid",
		"GIT_CONFIG_GLOBAL":       os.DevNull,
		"GIT_CONFIG_NOSYSTEM":     "1",
		"PYTHONDONTWRITEBYTECODE": "1",
	}
	for k, v := range env {
		os.Setenv(k, v)
	}
	for _, k := range []string{"GITHUB_HEAD_REF", "GITHUB_REF_NAME", "SYSTEM_PULLREQUEST_SOURCEBRANCH", "BUILD_SOURCEBRANCH"} {
		os.Unsetenv(k)
	}
	code := m.Run()
	os.RemoveAll(binDir)
	os.Exit(code)
}

// --- Testrepo -------------------------------------------------------------

type flavor int

const (
	goFlavor flavor = iota
	pyFlavor
)

type repo struct {
	t    *testing.T
	path string
	fl   flavor
}

func pythonScript() string {
	return filepath.Join("..", "..", "..", "leno-guide", "skills", "leno-setup", "scripts", "leno_check.py")
}

func newRepo(t *testing.T, fl flavor) *repo {
	t.Helper()
	r := &repo{t: t, path: t.TempDir(), fl: fl}
	r.git("init", "-q", "-b", "main")
	if fl == goFlavor {
		var out, errOut bytes.Buffer
		if code := run([]string{"--root", r.path, "setup"}, &out, &errOut); code != 0 {
			t.Fatalf("setup: %d %s", code, errOut.String())
		}
	} else {
		script, _ := filepath.Abs(pythonScript())
		cmd := exec.Command("python3", script, "install")
		cmd.Dir = r.path
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("install: %v %s", err, out)
		}
	}
	r.write("CHANGELOG.md", "# Changelog\n")
	r.write("CONCEPT.md", "# Konzept\n")
	r.write("docs/trd/TRD-0001-export.md", "# TRD\n")
	r.write("docs/adr/ADR-0001-start.md", "# ADR\n")
	if code, err := r.commit("chore: start\n\nLeno-Exempt: all – Initialisierung", true); code != 0 {
		t.Fatalf("Start-Commit: %s", err)
	}
	return r
}

func (r *repo) git(args ...string) (string, string, int) {
	cmd := exec.Command("git", args...)
	cmd.Dir = r.path
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		r.t.Fatalf("git %v: %v", args, err)
	}
	return out.String(), errOut.String(), code
}

func (r *repo) write(rel, text string) {
	r.t.Helper()
	p := filepath.Join(r.path, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		r.t.Fatal(err)
	}
	r.git("add", rel)
}

func (r *repo) commit(msg string, verify bool) (int, string) {
	args := []string{"commit", "-q", "-m", msg}
	if !verify {
		args = append(args, "--no-verify")
	}
	_, errOut, code := r.git(args...)
	return code, errOut
}

// leno ruft die CLI (Go) bzw. das kopierte Skript (Python) im Repo auf.
func (r *repo) leno(args ...string) (int, string, string) {
	if r.fl == goFlavor {
		var out, errOut bytes.Buffer
		code := run(append([]string{"--root", r.path}, args...), &out, &errOut)
		return code, out.String(), errOut.String()
	}
	py := map[string][]string{"check": nil, "intent": nil}
	if _, ok := py[args[0]]; ok {
		args = args[1:]
	}
	cmd := exec.Command("python3", append([]string{filepath.Join(".leno", "leno_check.py")}, args...)...)
	cmd.Dir = r.path
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	}
	return code, out.String(), errOut.String()
}

// --- Intent-Vorlage wie intent() in test_leno_check.py --------------------

type tk struct{ id, status, duties string }

func intentText(iid, typ, status string, tasks []tk) string {
	if tasks == nil {
		tasks = []tk{{"T1", "in_progress", "[trd:TRD-0001, test]"}}
	}
	var b strings.Builder
	for _, t := range tasks {
		fmt.Fprintf(&b, "  - id: %s\n    title: Ergebnis %s\n    duties: %s\n    status: %s\n", t.id, t.id, t.duties, t.status)
	}
	return fmt.Sprintf("---\nid: %s\ntype: %s\ntitle: Test\nstatus: %s\ntasks:\n%s---\n\n## Ziel\nTest.\n", iid, typ, status, b.String())
}

func feat(status string, tasks ...tk) string { return intentText("I-0001", "feature", status, tasks) }

// --- Szenarien ------------------------------------------------------------

type wfile struct{ path, text string }

// step ist ein Schritt eines Szenarios. Ist commit gesetzt, wird committet
// und geprüft: fail leer = muss durchgehen, sonst muss die Regel gemeldet werden.
type step struct {
	branch   string // git checkout -b
	checkout string // git checkout
	writes   []wfile
	warnMode bool // leno.yaml auf mode: warn stellen
	dropCfg  bool // leno.yaml löschen
	// changelog stellt changelog: in leno.yaml auf diesen Pfad.
	changelog string
	commit    string
	noVerify  bool
	fail      string
	contains  []string
	exit0     bool // Befund erwartet, Commit trotzdem erlaubt (warn)
}

type scenario struct {
	name  string
	steps []step
	// deviation begründet, warum Python hier bewusst anders entscheidet
	// (Fehler, der nur in Go behoben ist); der Abgleich protokolliert dann nur.
	deviation string
}

func w(path, text string) wfile { return wfile{path, text} }

var scenarios = []scenario{
	{name: "umlaut_paths", deviation: "Python liest git-Dateilisten ohne -z/core.quotePath=false; Umlaut-Pfade kommen dort maskiert an",
		steps: []step{
			{branch: "docs/I-0001-übersicht", writes: []wfile{
				w("docs/intents/I-0001-übersicht.md", intentText("I-0001", "docs", "in_progress", []tk{{"T1", "in_progress", `["docs:docs/handbuch/*.md"]`}})),
				w("docs/handbuch/äöü ß.md", "# Größe\n"),
			}, commit: "docs: start\n\nTask: I-0001/T1"},
			{writes: []wfile{w("docs/intents/I-0001-übersicht.md", intentText("I-0001", "docs", "in_progress", []tk{{"T1", "done", `["docs:docs/handbuch/*.md"]`}}))},
				commit: "docs: fertig\n\nTask: I-0001/T1"},
			{writes: []wfile{w("src/äpp.py", "x = 1\n")}, commit: "docs: code\n\nTask: I-0001/T1", fail: "L4", contains: []string{"src/äpp.py"}},
		}},
	{name: "bom_in_intent", steps: []step{
		{branch: "feature/I-0001-export", writes: []wfile{
			w("docs/intents/I-0001-export.md", "\ufeff"+feat("in_progress")), w("src/app.py", "x = 1\n"),
		}, commit: "feat: x\n\nTask: I-0001/T1"},
		{writes: []wfile{w("src/app.py", "x = 2\n")}, commit: "feat: y", fail: "L2"},
	}},
	{name: "main_without_intent_blocked", steps: []step{
		{writes: []wfile{w("src/app.py", "x = 1\n")}, commit: "feat: x", fail: "L1"},
	}},
	{name: "exempt_without_reason_rejected", steps: []step{
		{writes: []wfile{w("src/app.py", "x = 1\n")}, commit: "feat: x\n\nLeno-Exempt: all", fail: "L0"},
	}},
	{name: "planned_allows_only_planning_files", steps: []step{
		{branch: "feature/I-0001-export", writes: []wfile{
			w("docs/intents/I-0001-export.md", feat("planned")),
			w("docs/trd/TRD-0001-export.md", "# TRD\nEntwurf\n"),
			w("docs/features/export.md", "# Export\nFachliche Kriterien\n"),
		}, commit: "docs: plane Export"},
		{writes: []wfile{w("src/app.py", "x = 1\n")}, commit: "feat: zu früh\n\nTask: I-0001/T1", fail: "L1"},
	}},
	{name: "trailer_required_and_multiple_commits_per_task", steps: []step{
		{branch: "feature/I-0001-export", writes: []wfile{
			w("docs/intents/I-0001-export.md", feat("in_progress")), w("src/app.py", "x = 1\n"),
		}, commit: "feat: ohne trailer", fail: "L2"},
		{commit: "feat: teil 1\n\nTask: I-0001/T1"},
		{writes: []wfile{w("docs/trd/TRD-0001-export.md", "# TRD\nAngepasst\n")}, commit: "docs: trd\n\nTask: I-0001/T1"},
		{writes: []wfile{
			w("tests/test_app.py", "def test(): pass\n"),
			w("docs/intents/I-0001-export.md", feat("in_progress", tk{"T1", "done", "[trd:TRD-0001, test]"})),
		}, commit: "test: abschluss T1\n\nTask: I-0001/T1"},
	}},
	{name: "unknown_task_rejected", steps: []step{
		{branch: "feature/I-0001-export", writes: []wfile{
			w("docs/intents/I-0001-export.md", feat("in_progress")), w("src/app.py", "x = 1\n"),
		}, commit: "feat: x\n\nTask: I-0001/T9", fail: "L2"},
	}},
	{name: "task_done_requires_duties_or_exemption", steps: []step{
		{branch: "feature/I-0001-export", writes: []wfile{
			w("docs/intents/I-0001-export.md", feat("in_progress")), w("src/app.py", "x = 1\n"),
		}, commit: "feat: x\n\nTask: I-0001/T1"},
		{writes: []wfile{w("docs/intents/I-0001-export.md", feat("in_progress", tk{"T1", "done", "[trd:TRD-0001, test]"}))},
			commit: "feat: fertig\n\nTask: I-0001/T1", fail: "L3", contains: []string{"trd:TRD-0001"}},
		{commit: "feat: fertig\n\nTask: I-0001/T1\nLeno-Exempt: trd – Design unverändert\nLeno-Exempt: test – nur Konfiguration"},
	}},
	{name: "concept_change_does_not_force_adr", steps: []step{
		{branch: "feature/I-0001-export", writes: []wfile{
			w("docs/intents/I-0001-export.md", feat("in_progress")), w("CONCEPT.md", "# Konzept\nNeues Ziel\n"),
		}, commit: "docs: ziel\n\nTask: I-0001/T1"},
		{writes: []wfile{w("docs/adr/ADR-0002-ziel.md", "# ADR\n")}, commit: "docs: ziel\n\nTask: I-0001/T1"},
	}},
	{name: "feature_can_close_without_unnecessary_design_or_changelog", steps: []step{
		{branch: "feature/I-0001-export", writes: []wfile{
			w("docs/intents/I-0001-export.md", feat("done", tk{"T1", "done", "[]"})), w("src/app.py", "x = 1\n"),
		}, commit: "feat: export\n\nTask: I-0001/T1"},
	}},
	{name: "explicit_changelog_duty_is_still_enforced", steps: []step{
		{branch: "feature/I-0001-export", writes: []wfile{
			w("docs/intents/I-0001-export.md", feat("done", tk{"T1", "done", "[changelog]"})), w("src/app.py", "x = 1\n"),
		}, commit: "feat: export\n\nTask: I-0001/T1", fail: "L3"},
		{writes: []wfile{w("CHANGELOG.md", "# Changelog\n- Export verfügbar.\n")}, commit: "feat: export\n\nTask: I-0001/T1"},
	}},
	// Feature changelog-view AC-08: Die Pflicht changelog folgt dem Ort aus changelog: in leno.yaml.
	{name: "changelog_duty_follows_configured_path", steps: []step{
		{branch: "feature/I-0001-export", changelog: "docs/HISTORY.md", writes: []wfile{
			w("docs/intents/I-0001-export.md", feat("in_progress", tk{"T1", "in_progress", "[changelog]"})), w("src/app.py", "x = 0\n"),
		}, commit: "feat: anfang\n\nTask: I-0001/T1"},
		{writes: []wfile{
			w("docs/intents/I-0001-export.md", feat("done", tk{"T1", "done", "[changelog]"})), w("src/app.py", "x = 1\n"),
			w("CHANGELOG.md", "# Changelog\n- Export verfügbar.\n"),
		}, commit: "feat: export\n\nTask: I-0001/T1", fail: "L3", contains: []string{"docs/HISTORY.md wurde nicht geändert."}},
		{writes: []wfile{w("docs/HISTORY.md", "# Verlauf\n- Export verfügbar.\n")}, commit: "feat: export\n\nTask: I-0001/T1"},
	}},
	{name: "docs_intent_limits_scope", steps: []step{
		{branch: "docs/I-0001-handbuch", writes: []wfile{
			w("docs/intents/I-0001-handbuch.md", intentText("I-0001", "docs", "in_progress", []tk{{"T1", "in_progress", `["docs:docs/manual/*.md"]`}})),
			w("docs/manual/start.md", "# Start\n"),
		}, commit: "docs: start\n\nTask: I-0001/T1"},
		{writes: []wfile{w("src/app.py", "x = 1\n")}, commit: "docs: code\n\nTask: I-0001/T1", fail: "L4"},
	}},
	{name: "intent_close_needs_tasks_and_type_minimum", steps: []step{
		{branch: "fix/I-0001-absturz", writes: []wfile{
			w("docs/intents/I-0001-absturz.md", intentText("I-0001", "bugfix", "in_progress", []tk{{"T1", "in_progress", "[]"}, {"T2", "open", "[]"}})),
			w("src/app.py", "x = 1\n"),
		}, commit: "fix: absturz\n\nTask: I-0001/T1"},
		{writes: []wfile{w("docs/intents/I-0001-absturz.md", intentText("I-0001", "bugfix", "done", []tk{{"T1", "done", "[]"}, {"T2", "open", "[]"}}))},
			commit: "chore: abschluss\n\nTask: I-0001/T1", fail: "L6", contains: []string{"offene Tasks: T2", "LENO L4"}},
		{writes: []wfile{
			w("docs/intents/I-0001-absturz.md", intentText("I-0001", "bugfix", "done", []tk{{"T1", "done", "[test]"}, {"T2", "cancelled", "[]"}})),
			w("tests/test_app.py", "def test(): pass\n"),
			w("CHANGELOG.md", "# Changelog\n- Absturz behoben\n"),
		}, commit: "fix: abschluss\n\nTask: I-0001/T1"},
		{writes: []wfile{w("src/app.py", "x = 2\n")}, commit: "fix: danach\n\nTask: I-0001/T1", fail: "L1"},
	}},
	{name: "fixup_and_intent_only_commits_need_no_trailer", steps: []step{
		{branch: "feature/I-0001-export", writes: []wfile{w("docs/intents/I-0001-export.md", feat("in_progress"))}, commit: "docs: intent"},
		{writes: []wfile{w("src/app.py", "x = 1\n")}, commit: "fixup! feat: x"},
	}},
	{name: "warn_mode_lets_commit_pass", steps: []step{
		{warnMode: true, commit: "chore: warn", fail: "L1", exit0: true},
	}},
	{name: "without_config_nothing_is_checked", steps: []step{
		{dropCfg: true, writes: []wfile{w("src/app.py", "x = 1\n")}, commit: "feat: ohne leno"},
	}},
	// Zusätzliche Fälle für den Vergleich mit Python
	{name: "foreign_intent_trailer_and_cancelled_task", steps: []step{
		{branch: "feature/I-0001-export", writes: []wfile{
			w("docs/intents/I-0001-export.md", feat("in_progress", tk{"T1", "in_progress", "[]"}, tk{"T2", "cancelled", "[]"})),
			w("src/app.py", "x = 1\n"),
		}, commit: "feat: x\n\nTask: I-0002/T1", fail: "L2"},
		{commit: "feat: x\n\nTask: I-0001/T2", fail: "L2"},
	}},
	{name: "broken_intent_and_id_mismatch", steps: []step{
		{branch: "feature/I-0001-export", writes: []wfile{w("docs/intents/I-0001-export.md", "---\nid: I-0001\ntype: kaputt\nstatus: offen\n---\n")},
			commit: "docs: x", fail: "L1", contains: []string{"type „kaputt“ ungültig"}},
		{writes: []wfile{w("docs/intents/I-0001-export.md", intentText("I-0002", "feature", "planned", nil))}, commit: "docs: x", fail: "L1", contains: []string{"passt nicht zum Branch"}},
	}},
	{name: "missing_and_duplicate_intent_file", steps: []step{
		{branch: "feature/I-0001-export", writes: []wfile{w("src/app.py", "x = 1\n")}, commit: "feat: x", fail: "L1", contains: []string{"fehlt in docs/intents/"}},
		{writes: []wfile{
			w("docs/intents/I-0001-a.md", feat("in_progress")), w("docs/intents/I-0001-b.md", feat("in_progress")),
		}, commit: "feat: x\n\nTask: I-0001/T1", fail: "L1", contains: []string{"mehrfach vergeben"}},
	}},
	{name: "patch_scope_and_file_duty", steps: []step{
		{branch: "patch/I-0001-deps", writes: []wfile{
			w("docs/intents/I-0001-deps.md", intentText("I-0001", "patch", "in_progress", []tk{{"T1", "in_progress", `["file:go.mod"]`}})),
			w("go.mod", "module x\n"),
		}, commit: "chore: deps\n\nTask: I-0001/T1"},
		{writes: []wfile{w("src/app.go", "package x\n")}, commit: "chore: code\n\nTask: I-0001/T1", fail: "L4"},
		{commit: "chore: code\n\nTask: I-0001/T1\nLeno-Exempt: scope – Build-Anpassung"},
		{writes: []wfile{w("docs/intents/I-0001-deps.md", intentText("I-0001", "patch", "in_progress", []tk{{"T1", "done", `["file:go.mod", "adr:ADR-0009"]`}}))},
			commit: "chore: fertig\n\nTask: I-0001/T1", fail: "L3", contains: []string{"ADR-0009 liegt nicht in docs/adr/"}},
	}},
	{name: "l7_feature_and_criteria", deviation: "L7 gibt es nur in leno; die Python-Prüfung ist eingefroren (ADR-0004)",
		steps: []step{
			{branch: "feature/I-0001-export", writes: []wfile{
				w("docs/features/export.md", exportFeature),
				w("docs/intents/I-0001-export.md", refIntent("export", "[AC-01, AC-09]")),
				w("src/app.py", "x = 1\n"),
			}, commit: "feat: x\n\nTask: I-0001/T1", fail: "L7",
				contains: []string{"docs/intents/I-0001-export.md:14: Task T2 nennt AC-09; das gibt es im Feature „export“ nicht.", "docs/features/export.md ergänzen"}},
			{writes: []wfile{w("docs/intents/I-0001-export.md", refIntent("exprot", "[AC-01]"))},
				commit: "feat: x\n\nTask: I-0001/T1", fail: "L7", contains: []string{"docs/intents/I-0001-export.md:6: Feature „exprot“ gibt es nicht. Gesucht in: docs/features/."}},
			{writes: []wfile{w("docs/intents/I-0001-export.md", refIntent("", "[AC-01]"))},
				commit: "feat: x\n\nTask: I-0001/T1", fail: "L7", contains: []string{"der Intent aber kein Feature", "feature: setzen"}},
			{writes: []wfile{w("docs/intents/I-0001-export.md", refIntent("export", "[AC-01, AC-02]"))},
				commit: "feat: x\n\nTask: I-0001/T1"},
			// Ein später entferntes Kriterium meldet den verwaisten Verweis.
			{writes: []wfile{w("docs/features/export.md", strings.Replace(exportFeature, "- AC-02: CSV.\n", "", 1))},
				commit: "docs: AC-02 weg\n\nTask: I-0001/T1", fail: "L7", contains: []string{"AC-02"}},
		}},
	// Formfehler in covers: und feature: meldet L7 mit Zeile; L1 bleibt wie
	// in der Python-Prüfung, die beide Felder nicht kennt.
	{name: "l7_reference_form", deviation: "L7 gibt es nur in leno; Python kennt feature: und covers: nicht und lässt den Commit durch (ADR-0004)",
		steps: []step{
			{branch: "feature/I-0001-export", writes: []wfile{
				w("docs/features/export.md", exportFeature),
				w("docs/intents/I-0001-export.md", refIntent("export", "[AC1]")),
				w("src/app.py", "x = 1\n"),
			}, commit: "feat: x\n\nTask: I-0001/T1", fail: "L7",
				contains: []string{"docs/intents/I-0001-export.md:14: Task T2: covers „AC1“ ist keine Kennung"}},
			{writes: []wfile{w("docs/intents/I-0001-export.md", refIntent("[export, b]", "[AC-01]"))},
				commit: "feat: x\n\nTask: I-0001/T1", fail: "L7", contains: []string{"docs/intents/I-0001-export.md:6: feature „"}},
		}},
	// Feature-Kennungen (feature-ids AC-03, AC-10): feature: nennt die
	// Kennung, covers: auch Kriterien anderer Features.
	{name: "l7_feature_ids", deviation: "L7 gibt es nur in leno; die Python-Prüfung ist eingefroren (ADR-0004)",
		steps: []step{
			{branch: "feature/I-0001-export", writes: []wfile{
				w("docs/features/F-0001-export.md", "---\nid: F-0001\n---\n"+exportFeature),
				w("docs/features/F-0002-import.md", "---\nid: F-0002\n---\n"+strings.Replace(exportFeature, "Export", "Import", 1)),
				w("docs/intents/I-0001-export.md", refIntent("export", "[AC-01]")),
				w("src/app.py", "x = 1\n"),
			}, commit: "feat: x\n\nTask: I-0001/T1", fail: "L7",
				contains: []string{"docs/intents/I-0001-export.md:6: feature: nennt den Namen „export“; Features heißen jetzt nach ihrer Kennung: feature: F-0001."}},
			{writes: []wfile{w("docs/intents/I-0001-export.md", refIntent("F-0001", "[AC-01, F-0002/AC-02]"))},
				commit: "feat: x\n\nTask: I-0001/T1"},
			{writes: []wfile{w("docs/intents/I-0001-export.md", refIntent("F-0001", "[F-0009/AC-01, F-0002/AC-07]"))},
				commit: "feat: x\n\nTask: I-0001/T1", fail: "L7",
				contains: []string{"Task T2 nennt F-0009/AC-01; das Feature F-0009 gibt es nicht.", "Task T2 nennt AC-07; das gibt es im Feature „F-0002“ nicht."}},
		}},
	{name: "exempt_branch", steps: []step{
		{branch: "release/1.0", writes: []wfile{
			w("leno.yaml", strings.Replace(defaultCfg(), "exempt_branches: []", "exempt_branches: [release/*]", 1)),
			w("src/app.py", "x = 1\n"),
		}, commit: "chore: release"},
	}},
}

func defaultCfg() string { return intent.DefaultConfigText }

const exportFeature = "# Feature: Export\n\n## Verhalten und Nutzen\nDaten exportieren.\n\n## Akzeptanzkriterien\n- AC-01: Export startet.\n- AC-02: CSV.\n"

// refIntent ist ein Intent in Arbeit mit feature: (Zeile 6) und covers: an T2 (Zeile 14).
func refIntent(feature, covers string) string {
	return "---\nid: I-0001\ntype: feature\ntitle: Test\nstatus: in_progress\nfeature: " + feature + "\ntasks:\n" +
		"  - id: T1\n    title: Ergebnis T1\n    duties: []\n    status: in_progress\n" +
		"  - id: T2\n    title: Ergebnis T2\n    covers: " + covers + "\n    status: open\n---\n\n## Ziel\nTest.\n"
}

type outcome struct {
	code  int
	rules []string
}

var ruleRE = regexp.MustCompile(`LENO (L[0-9])`)

func rulesOf(stderr string) []string {
	set := map[string]bool{}
	for _, m := range ruleRE.FindAllStringSubmatch(stderr, -1) {
		set[m[1]] = true
	}
	out := make([]string, 0, len(set))
	for r := range set {
		out = append(out, r)
	}
	sort.Strings(out)
	return out
}

// play spielt ein Szenario durch und liefert je Commit-Schritt das Ergebnis.
func play(t *testing.T, r *repo, sc scenario, assert bool) []outcome {
	t.Helper()
	var res []outcome
	for i, s := range sc.steps {
		if s.branch != "" {
			r.git("checkout", "-q", "-b", s.branch)
		}
		if s.checkout != "" {
			r.git("checkout", "-q", s.checkout)
		}
		if s.warnMode {
			p := filepath.Join(r.path, "leno.yaml")
			b, _ := os.ReadFile(p)
			os.WriteFile(p, []byte(strings.Replace(string(b), "mode: strict", "mode: warn", 1)), 0o644)
			r.git("add", "leno.yaml")
		}
		if s.dropCfg {
			os.Remove(filepath.Join(r.path, "leno.yaml"))
		}
		if s.changelog != "" {
			p := filepath.Join(r.path, "leno.yaml")
			b, _ := os.ReadFile(p)
			if !strings.Contains(string(b), "changelog: CHANGELOG.md") {
				t.Fatalf("leno.yaml ohne changelog:\n%s", b)
			}
			os.WriteFile(p, []byte(strings.Replace(string(b), "changelog: CHANGELOG.md", "changelog: "+s.changelog, 1)), 0o644)
			r.git("add", "leno.yaml")
		}
		for _, f := range s.writes {
			r.write(f.path, f.text)
		}
		if s.commit == "" {
			continue
		}
		code, errOut := r.commit(s.commit, !s.noVerify)
		res = append(res, outcome{code, rulesOf(errOut)})
		if !assert {
			continue
		}
		switch {
		case s.fail == "" && code != 0:
			t.Fatalf("Schritt %d: Commit sollte durchgehen:\n%s", i, errOut)
		case s.fail != "" && s.exit0 && code != 0:
			t.Fatalf("Schritt %d: warn-Modus sollte durchlassen:\n%s", i, errOut)
		case s.fail != "" && !s.exit0 && code == 0:
			t.Fatalf("Schritt %d: Commit sollte mit %s scheitern", i, s.fail)
		}
		if s.fail != "" && !strings.Contains(errOut, "LENO "+s.fail) {
			t.Fatalf("Schritt %d: %s fehlt:\n%s", i, s.fail, errOut)
		}
		for _, c := range s.contains {
			if !strings.Contains(errOut, c) {
				t.Fatalf("Schritt %d: %q fehlt:\n%s", i, c, errOut)
			}
		}
		if s.fail != "" && !strings.Contains(errOut, "→ Weiter: ") {
			t.Fatalf("Schritt %d: „Weiter“ fehlt:\n%s", i, errOut)
		}
	}
	return res
}

func TestFlows(t *testing.T) {
	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			play(t, newRepo(t, goFlavor), sc, true)
		})
	}
}

// TestCompareWithPython spielt dieselben Szenarien mit der Python-Prüfung
// und vergleicht Exit-Code und gemeldete Regeln je Commit.
func TestCompareWithPython(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 fehlt")
	}
	if _, err := os.Stat(pythonScript()); err != nil {
		t.Skip("leno_check.py nicht gefunden")
	}
	for _, sc := range scenarios {
		t.Run(sc.name, func(t *testing.T) {
			goRes := play(t, newRepo(t, goFlavor), sc, true)
			if sc.deviation != "" {
				pyRes := play(t, newRepo(t, pyFlavor), sc, false)
				t.Logf("bewusste Abweichung (%s):\nGo:     %v\nPython: %v", sc.deviation, goRes, pyRes)
				return
			}
			pyRes := play(t, newRepo(t, pyFlavor), sc, true)
			if fmt.Sprint(goRes) != fmt.Sprint(pyRes) {
				t.Fatalf("Abweichung je Commit (code rules):\nGo:     %v\nPython: %v", goRes, pyRes)
			}
		})
	}
	t.Run("range_status_next-id", func(t *testing.T) {
		var got [2][]string
		for i, fl := range []flavor{goFlavor, pyFlavor} {
			r := newRepo(t, fl)
			play(t, r, rangeScenario, false)
			code, _, errOut := r.leno("check", "range", "main", "HEAD", "--branch", "feature/I-0001-export")
			_, js, _ := r.leno("intent", "status", "--json")
			_, txt, _ := r.leno("intent", "status")
			r.git("checkout", "-q", "main")
			_, next, _ := r.leno("intent", "next-id")
			got[i] = []string{fmt.Sprint(code), strings.Join(rulesOf(errOut), ","), js, txt, next}
		}
		for k, name := range []string{"range-Exit", "range-Regeln", "status --json", "status", "next-id"} {
			if got[0][k] != got[1][k] {
				t.Errorf("%s weicht ab:\nGo:     %q\nPython: %q", name, got[0][k], got[1][k])
			}
		}
	})
}

var rangeScenario = scenario{name: "range", steps: []step{
	{branch: "feature/I-0001-export", writes: []wfile{
		w("docs/intents/I-0001-export.md", feat("in_progress")), w("src/app.py", "x = 1\n"),
	}, commit: "feat: ok\n\nTask: I-0001/T1"},
	{writes: []wfile{w("src/app.py", "x = 2\n")}, commit: "feat: umgangen", noVerify: true},
}}

func TestRangeCatchesNoVerify(t *testing.T) {
	for _, form := range [][]string{{"main", "HEAD"}, {"main..HEAD"}, {"main"}} {
		r := newRepo(t, goFlavor)
		play(t, r, rangeScenario, true)
		args := append(append([]string{"check", "range"}, form...), "--branch", "feature/I-0001-export")
		code, _, errOut := r.leno(args...)
		if code != 1 || !strings.Contains(errOut, "umgangen") || !strings.Contains(errOut, "LENO L2") ||
			!strings.Contains(errOut, "LENO · 2 Commit(s) geprüft, 1 mit Befund.") {
			t.Fatalf("%v: code=%d\n%s", form, code, errOut)
		}
	}
}

func TestRangeBranchFromCI(t *testing.T) {
	r := newRepo(t, goFlavor)
	play(t, r, rangeScenario, true)
	t.Setenv("GITHUB_HEAD_REF", "refs/heads/feature/I-0001-export")
	code, _, errOut := r.leno("check", "range", "main..HEAD")
	if code != 1 || !strings.Contains(errOut, "LENO L2") {
		t.Fatalf("code=%d\n%s", code, errOut)
	}
}

func TestRangeWithoutConfig(t *testing.T) {
	r := newRepo(t, goFlavor)
	os.Remove(filepath.Join(r.path, "leno.yaml"))
	code, _, errOut := r.leno("check", "range", "main")
	if code != 0 || !strings.Contains(errOut, "keine leno.yaml") {
		t.Fatalf("code=%d %s", code, errOut)
	}
}

func TestRangeBadRevision(t *testing.T) {
	r := newRepo(t, goFlavor)
	code, _, errOut := r.leno("check", "range", "gibtsnicht..HEAD")
	if code != 1 || !strings.Contains(errOut, "LENO · Prüfung abgebrochen") || !strings.Contains(errOut, "→ Weiter:") {
		t.Fatalf("code=%d %s", code, errOut)
	}
}

func TestStatusAndNextID(t *testing.T) {
	r := newRepo(t, goFlavor)
	play(t, r, scenario{steps: []step{{branch: "feature/I-0001-export",
		writes: []wfile{w("docs/intents/I-0001-export.md", feat("in_progress"))}, commit: "docs: intent"}}}, true)
	r.git("checkout", "-q", "main")
	if _, out, _ := r.leno("intent", "next-id"); strings.TrimSpace(out) != "I-0002" {
		t.Fatalf("next-id: %q", out)
	}
	r.git("checkout", "-q", "feature/I-0001-export")
	_, out, _ := r.leno("intent", "status", "--json")
	var rows []struct {
		ID    string `json:"id"`
		Tasks []struct {
			Duties []string `json:"duties"`
		} `json:"tasks"`
	}
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if rows[0].ID != "I-0001" || strings.Join(rows[0].Tasks[0].Duties, ",") != "trd:TRD-0001,test" {
		t.Fatalf("%+v", rows)
	}
	if _, txt, _ := r.leno("intent", "status"); txt != "I-0001  feature     in_progress 0/1 Tasks  Test\n" {
		t.Fatalf("status: %q", txt)
	}
}

func TestStatusWithoutConfig(t *testing.T) {
	r := newRepo(t, goFlavor)
	os.Remove(filepath.Join(r.path, "leno.yaml"))
	for _, cmd := range []string{"status", "next-id"} {
		if code, _, errOut := r.leno("intent", cmd); code != 1 || !strings.Contains(errOut, "Keine leno.yaml") {
			t.Errorf("%s: code=%d %s", cmd, code, errOut)
		}
	}
}

func TestSetupIsIdempotentAndKeepsExistingHook(t *testing.T) {
	r := newRepo(t, goFlavor)
	hook := filepath.Join(r.path, ".git", "hooks", "commit-msg")
	os.WriteFile(hook, []byte("#!/bin/sh\necho eigener-hook\n"), 0o755)
	for i := 0; i < 2; i++ {
		if code, _, errOut := r.leno("setup"); code != 0 {
			t.Fatal(errOut)
		}
	}
	b, _ := os.ReadFile(hook)
	text := string(b)
	if strings.Count(text, "leno check commit-msg") != 1 || !strings.Contains(text, "eigener-hook") || !strings.HasPrefix(text, "#!/bin/sh\ncommand -v leno") {
		t.Fatalf("Hook: %q", text)
	}
	if _, out, _ := r.leno("setup"); !strings.Contains(out, "✓ Bereits eingerichtet.") {
		t.Fatalf("zweites setup: %q", out)
	}
}

func TestSetupReplacesPythonHook(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 fehlt")
	}
	r := newRepo(t, pyFlavor)
	var out, errOut bytes.Buffer
	if code := run([]string{"--root", r.path, "setup"}, &out, &errOut); code != 0 {
		t.Fatal(errOut.String())
	}
	b, _ := os.ReadFile(filepath.Join(r.path, ".git", "hooks", "commit-msg"))
	if text := string(b); strings.Contains(text, "leno_check.py") || strings.Count(text, "leno check commit-msg") != 1 {
		t.Fatalf("Hook: %q", text)
	}
	if !strings.Contains(out.String(), "Python-Prüfung durch leno ersetzt") {
		t.Fatalf("Ausgabe: %q", out.String())
	}
}

func TestSetupCreatesConfigAndIntentsDir(t *testing.T) {
	dir := t.TempDir()
	exec.Command("git", "init", "-q", "-b", "main", dir).Run()
	var out, errOut bytes.Buffer
	if code := run([]string{"--root", dir, "setup"}, &out, &errOut); code != 0 {
		t.Fatal(errOut.String())
	}
	for _, p := range []string{"leno.yaml", "docs/intents/.gitkeep", ".git/hooks/commit-msg"} {
		if _, err := os.Stat(filepath.Join(dir, p)); err != nil {
			t.Error(p, err)
		}
	}
	if fi, _ := os.Stat(filepath.Join(dir, ".git/hooks/commit-msg")); fi.Mode().Perm()&0o100 == 0 {
		t.Error("Hook nicht ausführbar")
	}
}

func TestSetupOutsideRepo(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"--root", t.TempDir(), "setup"}, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "Kein Git-Repository") {
		t.Fatalf("code=%d %s", code, errOut.String())
	}
}

func TestCommitMsgOutsideRepoOrMerge(t *testing.T) {
	var out, errOut bytes.Buffer
	dir := t.TempDir()
	msg := filepath.Join(dir, "msg")
	os.WriteFile(msg, []byte("feat: x\n"), 0o644)
	if code := run([]string{"--root", dir, "check", "commit-msg", msg}, &out, &errOut); code != 0 {
		t.Fatalf("ohne Repo: %d %s", code, errOut.String())
	}
	r := newRepo(t, goFlavor)
	head, _, _ := r.git("rev-parse", "HEAD")
	os.WriteFile(filepath.Join(r.path, ".git", "MERGE_HEAD"), []byte(head), 0o644)
	r.write("src/app.py", "x = 1\n")
	if code, errOut := r.commit("feat: merge", true); code != 0 {
		t.Fatalf("Merge: %s", errOut)
	}
}

func TestDetachedHeadIsNote(t *testing.T) {
	r := newRepo(t, goFlavor)
	r.git("checkout", "-q", "--detach")
	r.write("src/app.py", "x = 1\n")
	code, errOut := r.commit("feat: x", true)
	if code != 0 || !strings.Contains(errOut, "LENO Hinweis · Kein Branch erkennbar") {
		t.Fatalf("code=%d %s", code, errOut)
	}
}

func TestUsageErrors(t *testing.T) {
	for _, args := range [][]string{{"check"}, {"check", "commit-msg"}, {"check", "range"}, {"check", "gibtsnicht"},
		{"intent"}, {"intent", "status", "--yaml"}, {"intent", "next-id", "x"}, {"setup", "x"}, {"--root"}} {
		if code, _, errOut := call(args...); code != 2 || !strings.Contains(errOut, "leno help") {
			t.Errorf("%v: code=%d %s", args, code, errOut)
		}
	}
}

func TestWithoutGit(t *testing.T) {
	dir := t.TempDir()
	msg := filepath.Join(dir, "msg")
	os.WriteFile(msg, []byte("feat: x\n"), 0o644)
	t.Setenv("PATH", dir)
	for _, args := range [][]string{{"check", "commit-msg", msg}, {"check", "range", "main..HEAD"}, {"intent", "status"}, {"intent", "next-id"}, {"setup"}} {
		code, _, errOut := call(append([]string{"--root", dir}, args...)...)
		if code != 1 || !strings.Contains(errOut, "LENO · Prüfung abgebrochen") {
			t.Errorf("%v: code=%d %s", args, code, errOut)
		}
	}
}

func TestRangeOptionLikeRevisionIsNoOption(t *testing.T) {
	r := newRepo(t, goFlavor)
	out := filepath.Join(t.TempDir(), "x")
	code, _, errOut := r.leno("check", "range", "--output="+out+"..HEAD")
	if code != 1 || !strings.Contains(errOut, "LENO · Prüfung abgebrochen") {
		t.Fatalf("code=%d %s", code, errOut)
	}
	if _, err := os.Stat(out); err == nil {
		t.Fatal("git hat die Option ausgeführt")
	}
}
