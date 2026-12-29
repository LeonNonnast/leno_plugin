package main

// Befunde aus dem Review von I-0001: Grenzfälle der Arbeit mit Intents, die
// vorher ungetestet waren (Zurückrollen, Links, .git/, Hook-Eingaben, ohne
// leno.yaml, ohne Basis, Steuerzeichen, JSON-Ausgaben).

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeonNonnast/leno_plugin/cli/internal/workflow"
)

// AC-02 mit L7: Ein Feature außerhalb von features_dir lehnt `intent new`
// ab, weil die Commit-Prüfung es dort nicht fände. Ein Feature in
// features_dir besteht intent new, validate und die Commit-Prüfung.
func TestIntentNewFeatureMatchesCommitCheck(t *testing.T) {
	r := withFeature(t)
	r.write("other/nur-hier.md", "---\nobject: feature\n---\n# Feature: Nur hier\n\n## Verhalten und Nutzen\nx\n\n## Akzeptanzkriterien\n- AC-01: x\n")
	if code, err := r.commit("docs: Feature woanders\n\nLeno-Exempt: all – Testaufbau", true); code != 0 {
		t.Fatal(err)
	}
	code, _, errOut := r.leno("intent", "new", "Nur hier bauen", "--feature", "nur-hier")
	if code != 1 || !strings.Contains(errOut, "liegt in other/nur-hier.md, nicht in docs/features/") || !strings.Contains(errOut, "→ Weiter: ") {
		t.Fatalf("%d %s", code, errOut)
	}
	if b := r.branch(); b != "main" {
		t.Fatalf("Branch gewechselt: %s", b)
	}
	if m, _ := filepath.Glob(filepath.Join(r.path, "docs", "intents", "I-*.md")); len(m) != 0 {
		t.Fatalf("Datei angelegt: %v", m)
	}

	code, out, errOut := r.leno("intent", "new", "Export bauen", "--feature", "export", "--json")
	if code != 0 {
		t.Fatalf("%d %s %s", code, out, errOut)
	}
	var c workflow.Created
	json.Unmarshal([]byte(out), &c)
	r.write(c.File, strings.Replace(mustRead(t, filepath.Join(r.path, c.File)), "status: planned", "status: in_progress", 1))
	r.write("src/app.py", "x = 1\n")
	code, out, _ = r.leno("validate", c.File, "--json")
	var v struct {
		Format string `json:"format"`
		OK     bool   `json:"ok"`
		Errors int    `json:"errors"`
		Next   string `json:"next"`
	}
	if err := json.Unmarshal([]byte(out), &v); err != nil || code != 0 || v.Format != "leno.validate/1" || !v.OK || v.Next == "" {
		t.Fatalf("validate: %d %v %s", code, err, out)
	}
	msg := filepath.Join(t.TempDir(), "msg.txt")
	os.WriteFile(msg, []byte("feat: Start\n\nTask: I-0001/T1\n"), 0o644)
	if code, _, errOut := r.leno("check", "commit-msg", msg); code != 0 {
		t.Fatalf("commit-msg: %d %s", code, errOut)
	}
}

func mustRead(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// AC-03, AC-11: validate nennt Formfehler in covers: mit Zeile, auch als JSON.
func TestValidateJSONNamesLine(t *testing.T) {
	r := newRepo(t, goFlavor)
	r.write("docs/features/export.md", exportFeature)
	r.write("docs/intents/I-0001-export.md", refIntent("export", "[AC1]"))
	code, out, _ := r.leno("validate", "--json")
	var v struct {
		OK       bool `json:"ok"`
		Errors   int  `json:"errors"`
		Findings []struct {
			Path    string `json:"path"`
			Line    int    `json:"line"`
			Message string `json:"message"`
		} `json:"findings"`
		Next string `json:"next"`
	}
	if err := json.Unmarshal([]byte(out), &v); err != nil || code != 1 || v.OK || v.Errors != 1 {
		t.Fatalf("%d %v %s", code, err, out)
	}
	var f struct {
		Path    string `json:"path"`
		Line    int    `json:"line"`
		Message string `json:"message"`
	}
	for _, x := range v.Findings {
		if x.Path == "docs/intents/I-0001-export.md" {
			f = x
		}
	}
	if f.Path != "docs/intents/I-0001-export.md" || f.Line != 14 || !strings.Contains(f.Message, "covers „AC1“") || !strings.Contains(v.Next, "beheben") {
		t.Fatalf("%+v", v)
	}
	if code, out, _ := r.leno("validate"); code != 1 || !strings.Contains(out, "docs/intents/I-0001-export.md:14: Task T2: covers „AC1“") {
		t.Fatalf("Text: %d %s", code, out)
	}
	if code, _, _ := r.leno("validate", "--wat"); code != 2 {
		t.Fatalf("unbekannte Option: %d", code)
	}
}

// AC-11: next-id auf Wunsch als JSON.
func TestNextIDJSON(t *testing.T) {
	r := newRepo(t, goFlavor)
	code, out, errOut := r.leno("intent", "next-id", "--json")
	var v struct{ Format, ID, Next string }
	if err := json.Unmarshal([]byte(out), &v); err != nil || code != 0 || v.Format != "leno.intent-next-id/1" || v.ID != "I-0001" || !strings.Contains(v.Next, "leno intent new") {
		t.Fatalf("%d %v %s %s", code, err, out, errOut)
	}
	if code, out, _ := r.leno("intent", "next-id"); code != 0 || out != "I-0001\n" {
		t.Fatalf("Text: %d %q", code, out)
	}
	if code, _, _ := r.leno("intent", "next-id", "x"); code != 2 {
		t.Fatalf("Argument: %d", code)
	}
}

// AC-01, Grenzfall „Anlegen ohne leno.yaml“: Der neue Intent erscheint im
// Stand; Sperre und Prüfung gibt es ohne leno.yaml nicht.
func TestIntentNewWithoutConfigShowsInCurrent(t *testing.T) {
	r := newRepo(t, goFlavor)
	if err := os.Remove(filepath.Join(r.path, "leno.yaml")); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := r.leno("intent", "new", "Ohne Einrichtung")
	if code != 0 || !strings.Contains(out, "docs/intents/I-0001-ohne-einrichtung.md") {
		t.Fatalf("%d %s %s", code, out, errOut)
	}
	st := r.current()
	if st.Configured || st.State != workflow.Planned || st.Intent == nil || st.Intent.ID != "I-0001" ||
		!strings.Contains(st.Message, "keine leno.yaml") || !strings.Contains(st.Next, "leno setup") {
		t.Fatalf("%+v", st)
	}
	code, out, _ = r.leno("intent", "guard", filepath.Join(r.path, "src", "app.py"))
	if code != 0 || !strings.Contains(out, "keine leno.yaml") {
		t.Fatalf("Sperre ohne leno.yaml: %d %s", code, out)
	}
	if code, out, _ := hook(t, "session-start", `{"cwd":"`+r.path+`"}`); code != 0 || out != "" {
		t.Fatalf("Sitzungshinweis ohne leno.yaml: %d %q", code, out)
	}
}

// AC-10: Ohne auffindbare Basis werden keine Ausnahmen der ganzen Historie
// als Ausnahmen des Branches gezeigt; der Text sagt, warum.
func TestCurrentWithoutBase(t *testing.T) {
	r := newRepo(t, goFlavor) // Start-Commit trägt Leno-Exempt
	r.write("leno.yaml", strings.Replace(defaultCfg(), "base_branch: main", "base_branch: gibtsnicht", 1))
	st := r.current()
	if !st.NoBase || len(st.Exemptions) != 0 {
		t.Fatalf("%+v", st)
	}
	_, out, _ := r.leno("intent", "current")
	if !strings.Contains(out, "Ausnahmen (Leno-Exempt) nicht ermittelt: Die Basis „gibtsnicht“ gibt es weder lokal noch auf origin.") {
		t.Fatalf("%s", out)
	}
	r.write("leno.yaml", defaultCfg())
	if st := r.current(); st.NoBase || len(st.Exemptions) != 0 {
		t.Fatalf("mit Basis: %+v", st)
	}
}

// Steuerzeichen aus Titel und Pfad erreichen das Terminal und die
// Oberfläche von Claude Code nicht; das JSON bleibt unverändert.
func TestIntentOutputCleansControlChars(t *testing.T) {
	r := newRepo(t, goFlavor)
	r.git("switch", "-q", "-c", "feature/I-0001-export")
	r.write("docs/intents/I-0001-export.md", strings.Replace(feat("planned"), "title: ", "title: ROT\x1b[31mX\x07", 1))
	if raw := mustRead(t, filepath.Join(r.path, "docs/intents/I-0001-export.md")); !strings.Contains(raw, "\x1b") {
		t.Fatalf("Testaufbau: Titel ohne ESC\n%s", raw)
	}
	_, guardOut, _ := r.leno("intent", "guard", filepath.Join(r.path, "src", "app.py"))
	_, curOut, _ := r.leno("intent", "current")
	_, startOut, _ := hook(t, "session-start", `{"cwd":"`+r.path+`"}`)
	var start struct {
		SystemMessage string `json:"systemMessage"`
	}
	if err := json.Unmarshal([]byte(startOut), &start); err != nil {
		t.Fatal(err)
	}
	_, denyOut, _ := hook(t, "pre-write", `{"cwd":"`+r.path+`","tool_input":{"file_path":"src/app.py"}}`)
	var deny struct {
		HookSpecificOutput struct {
			PermissionDecisionReason string `json:"permissionDecisionReason"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(denyOut), &deny); err != nil {
		t.Fatal(err)
	}
	for name, s := range map[string]string{"guard": guardOut, "current": curOut, "systemMessage": start.SystemMessage,
		"deny": deny.HookSpecificOutput.PermissionDecisionReason} {
		if strings.ContainsAny(s, "\x1b\x07") || !strings.Contains(s, "ROT [31mX") {
			t.Errorf("%s: %q", name, s)
		}
	}
	if st := r.current(); st.Intent == nil || !strings.Contains(st.Intent.Title, "\x1b") {
		t.Errorf("JSON verändert: %+v", st.Intent)
	}
}

// Geht das Anlegen der Datei schief (mehrzeiliger Titel), bleiben Branch,
// HEAD und Arbeitsbaum wie vorher – auf einem Branch, losgelöst und ohne
// ersten Commit.
func TestIntentNewRollsBack(t *testing.T) {
	check := func(t *testing.T, r *repo, wantHead string) {
		t.Helper()
		before, _, _ := r.git("status", "--porcelain", "--untracked-files=all")
		code, _, errOut := r.leno("intent", "new", "Zwei\nZeilen")
		if code != 1 || !strings.Contains(errOut, "Nichts angelegt.") {
			t.Fatalf("%d %s", code, errOut)
		}
		if head, _, _ := r.git("symbolic-ref", "-q", "HEAD"); wantHead != "" && strings.TrimSpace(head) != wantHead {
			t.Fatalf("HEAD zeigt auf %q, erwartet %q", head, wantHead)
		}
		if out, _, _ := r.git("branch", "--list", "*/I-*"); strings.TrimSpace(out) != "" {
			t.Fatalf("Branch übrig: %s", out)
		}
		if out, _, _ := r.git("status", "--porcelain", "--untracked-files=all"); out != before {
			t.Fatalf("Arbeitsbaum verändert:\n%s\nvorher:\n%s", out, before)
		}
	}
	t.Run("Branch", func(t *testing.T) {
		r := newRepo(t, goFlavor)
		check(t, r, "refs/heads/main")
	})
	t.Run("losgelöst", func(t *testing.T) {
		r := newRepo(t, goFlavor)
		sha, _, _ := r.git("rev-parse", "HEAD")
		r.git("switch", "-q", "--detach")
		check(t, r, "")
		if now, _, _ := r.git("rev-parse", "HEAD"); now != sha {
			t.Fatalf("HEAD %s, vorher %s", now, sha)
		}
		if _, _, code := r.git("symbolic-ref", "-q", "HEAD"); code == 0 {
			t.Fatal("HEAD ist nicht mehr losgelöst")
		}
	})
	t.Run("ohne ersten Commit", func(t *testing.T) {
		r := &repo{t: t, path: t.TempDir(), fl: goFlavor}
		r.git("init", "-q", "-b", "main")
		check(t, r, "refs/heads/main")
	})
}

// AC-06, AC-07: Die Sperre gibt nur Planungsdateien frei, auch nicht über
// einen Link im Planungsordner; .git/ ist nicht Sache der Sperre.
func TestIntentGuardLinksAndGit(t *testing.T) {
	r := newRepo(t, goFlavor)
	for _, d := range []string{"cli", "docs/intents", "docs/features"} {
		if err := os.MkdirAll(filepath.Join(r.path, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join("..", "..", "cli"), filepath.Join(r.path, "docs", "intents", "link")); err != nil {
		t.Skip("keine Links möglich:", err)
	}
	os.WriteFile(filepath.Join(r.path, "docs", "features", "echt.md"), []byte("# x\n"), 0o644)
	if err := os.Symlink(filepath.Join("..", "..", "cli", "go.mod"), filepath.Join(r.path, "docs", "features", "datei.md")); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"docs/intents/link/go.mod", "docs/intents/link/neu/x.go", "docs/features/datei.md"} {
		code, out, _ := r.leno("intent", "guard", filepath.Join(r.path, p))
		if code != 1 || !strings.Contains(out, "gesperrt") {
			t.Errorf("%s: %d %s", p, code, out)
		}
	}
	for _, p := range []string{"docs/features/echt.md", ".git/COMMIT_EDITMSG", ".git/hooks/neu"} {
		if code, out, _ := r.leno("intent", "guard", filepath.Join(r.path, p)); code != 0 {
			t.Errorf("%s: %d %s", p, code, out)
		}
	}
	// Das Repo selbst über einen Link erreicht: Planungsdateien bleiben frei.
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(r.path, alias); err != nil {
		t.Fatal(err)
	}
	if code, out, _ := r.leno("intent", "guard", filepath.Join(alias, "docs", "features", "neu.md")); code != 0 {
		t.Errorf("über Link: %d %s", code, out)
	}
	if code, out, _ := r.leno("intent", "guard", filepath.Join(alias, "src", "app.py")); code != 1 {
		t.Errorf("über Link gesperrt: %d %s", code, out)
	}
}

// Der Hook prüft auch notebook_path; die Meldung beim Abbruch passt zum Hook.
func TestIntentHookInputs(t *testing.T) {
	r := newRepo(t, goFlavor)
	code, out, _ := hook(t, "pre-write", `{"cwd":"`+r.path+`","tool_name":"NotebookEdit","tool_input":{"notebook_path":"`+filepath.Join(r.path, "nb", "a.ipynb")+`"}}`)
	if code != 0 || !strings.Contains(out, `"permissionDecision": "deny"`) || !strings.Contains(out, "nb/a.ipynb") {
		t.Fatalf("notebook_path: %d %s", code, out)
	}
	code, _, errOut := hook(t, "session-start", "kein json")
	if code != 1 || !strings.Contains(errOut, "Stand des Branches nicht ermittelbar") || strings.Contains(errOut, "Änderung") {
		t.Fatalf("session-start: %d %s", code, errOut)
	}
}

// Die Hilfe hält zwischen Befehl und Beschreibung immer Abstand.
func TestHelpColumns(t *testing.T) {
	_, out, _ := call("help")
	for _, l := range strings.Split(out, "\n") {
		if !strings.HasPrefix(l, "  leno ") || strings.HasPrefix(l, "  leno [") {
			continue
		}
		if !strings.Contains(l[2:], "  ") {
			t.Errorf("ohne Abstand: %q", l)
		}
	}
}
