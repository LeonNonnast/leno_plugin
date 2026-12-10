package main

// leno workflows, leno workflow render, leno skills (Feature workflow-builder):
// Aufruf, Optionen, Fehler. Die Regeln prüfen internal/workflows und
// internal/skills; TestModWorkflows schreibt mit -self die echte Ausgabe für
// dieses Repo als Testdaten des Mods.

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeEnv setzt HOME auf einen leeren Ordner: keine installierten Plugins,
// keine Nutzereinstellung; so ist die Ausgabe auf jedem Rechner gleich.
func fakeEnv(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	old := getenv
	getenv = func(k string) string { return map[string]string{"HOME": home}[k] }
	t.Cleanup(func() { getenv = old })
}

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for p, text := range files {
		full := filepath.Join(root, filepath.FromSlash(p))
		os.MkdirAll(filepath.Dir(full), 0o755)
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

const ownStatus = "---\ntitle: Mein Stand\ndescription: eigener\nimplements: false\n---\nNur der Stand.\n"

func TestWorkflowsCommand(t *testing.T) {
	fakeEnv(t)
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"docs/workflows/status.md": ownStatus, "docs/workflows/kaputt.md": "nix"})
	code, out, errOut := call("--root", root, "workflows", "--json")
	var d struct {
		Format    string
		Workflows []struct{ Name, Origin, Path string }
		Findings  []struct {
			Path    string
			Line    int
			Message string
		}
	}
	if code != 0 || errOut != "" || json.Unmarshal([]byte(out), &d) != nil {
		t.Fatalf("code=%d err=%q\n%s", code, errOut, out)
	}
	if d.Format != "leno.workflows/1" || len(d.Workflows) != 10 || d.Workflows[0].Name != "status" || d.Workflows[0].Origin != "repo" || d.Workflows[1].Origin != "leno-guide" {
		t.Fatalf("%+v", d.Workflows)
	}
	if len(d.Findings) != 1 || d.Findings[0].Path != "docs/workflows/kaputt.md" || d.Findings[0].Line != 1 {
		t.Fatalf("%+v", d.Findings)
	}
	code, out, _ = call("--root", root, "workflows")
	if code != 0 || !strings.Contains(out, "status       Mein Stand (Repo: docs/workflows/status.md)") || !strings.Contains(out, "docs/workflows/kaputt.md:1: Kein Kopf") {
		t.Fatalf("Text:\n%s", out)
	}
	if code, _, errOut := call("workflows", "--alle"); code != 2 || !strings.Contains(errOut, `unbekannte Option "--alle"`) {
		t.Errorf("Option: %d %q", code, errOut)
	}
}

// Text aus repo-eigenen Abläufen kommt ohne Steuer- und Richtungszeichen aufs Terminal.
func TestWorkflowsTextIsClean(t *testing.T) {
	fakeEnv(t)
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"docs/workflows/status.md": "---\ntitle: Rot\x1b[31m\ndescription: Titel\x1b]0;weg\x07 \u202eumgedreht\nimplements: false\n---\nText\x1b[2J mit\u202e Zeichen\n",
		"docs/workflows/odd.md":    "---\ntitle: x\ndescription: y\nimplements: false\nb\x1b[2Jse: 1\n---\nText\n",
	})
	_, out, _ := call("--root", root, "workflows")
	_, prompt, _ := call("--root", root, "workflow", "render", "status")
	for name, text := range map[string]string{"workflows": out, "render": prompt} {
		if strings.ContainsAny(text, "\x1b\x07\u202e") {
			t.Errorf("%s: Steuerzeichen im Text:\n%q", name, text)
		}
	}
	if !strings.Contains(out, "Rot [31m") || !strings.Contains(out, "docs/workflows/odd.md:") || !strings.HasPrefix(prompt, "Text [2J mit  Zeichen") {
		t.Errorf("Text:\n%s\n%s", out, prompt)
	}
}

func TestWorkflowRender(t *testing.T) {
	fakeEnv(t)
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"AGENTS.md": "# A\n"})
	code, out, errOut := call("--root", root, "workflow", "render", "run", "--set", "target=die App", "--skills=", "--objects", "AGENTS.md,fehlt.md")
	if code != 0 || !strings.HasPrefix(out, "Starte das Projekt und zeig es mir: die App (") || !strings.Contains(out, "- Dateien: @AGENTS.md @fehlt.md") ||
		strings.Contains(out, "- Skills:") || !strings.Contains(errOut, "Hinweis: Die Datei „fehlt.md“ gibt es im Repo nicht") {
		t.Fatalf("code=%d err=%q\n%s", code, errOut, out)
	}
	code, out, _ = call("--root", root, "workflow", "render", "run", "--json")
	var r struct {
		Format, Name, Prompt string
		Notes                []string
	}
	if code != 0 || json.Unmarshal([]byte(out), &r) != nil || r.Format != "leno.workflow-render/1" || r.Name != "run" || !strings.Contains(r.Prompt, "Leitplanken") {
		t.Fatalf("JSON: %d %s", code, out)
	}
	// Ohne leno-cli im Repo: Hinweis auf den nicht installierten Skill.
	if len(r.Notes) != 1 || !strings.Contains(r.Notes[0], "Skill „leno-cli“ ist nicht installiert") {
		t.Fatalf("Hinweise: %q", r.Notes)
	}
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"workflow"}, 2, "workflow braucht „render <name>“"},
		{[]string{"workflow", "render"}, 2, "braucht den Namen eines Ablaufs"},
		{[]string{"workflow", "render", "run", "--farbe", "rot"}, 2, `unbekannte Option "--farbe"`},
		{[]string{"workflow", "render", "run", "--set"}, 2, "--set braucht einen Wert"},
		{[]string{"workflow", "render", "run", "--set", "ohne"}, 2, "--set erwartet feld=wert"},
		{[]string{"workflow", "render", "run", "--set", "target=a", "--set", "target=b"}, 1, "Feld „target“ ist doppelt gesetzt; es entsteht kein Prompt."},
		{[]string{"workflow", "render", "run", "--set", "farbe=rot"}, 1, "Feld „farbe“ kennt der Ablauf „run“ nicht"},
		{[]string{"workflow", "render", "review"}, 1, "Pflichtfeld „intent“ (Intent) fehlt. Es entsteht kein Prompt."},
		{[]string{"workflow", "render", "gibts"}, 1, "Einen Ablauf „gibts“ gibt es nicht"},
	} {
		code, out, errOut := call(append([]string{"--root", root}, c.args...)...)
		if code != c.code || out != "" || !strings.Contains(errOut, c.want) {
			t.Errorf("%v: code=%d out=%q err=%q", c.args, code, out, errOut)
		}
	}
}

func TestSkillsCommand(t *testing.T) {
	fakeEnv(t)
	root := t.TempDir()
	writeFiles(t, root, map[string]string{".agents/skills/eins/SKILL.md": "---\nname: eins\ndescription: Erster\n---\n"})
	code, out, errOut := call("--root", root, "skills", "--json")
	if code != 0 || errOut != "" || !strings.Contains(out, `"format": "leno.skills/1"`) || !strings.Contains(out, `"path": ".agents/skills/eins/SKILL.md"`) {
		t.Fatalf("code=%d err=%q\n%s", code, errOut, out)
	}
	if code, out, _ := call("--root", root, "skills"); code != 0 || out != "eins (repo): Erster\n" {
		t.Fatalf("Text: %q", out)
	}
	if code, out, _ := call("help"); code != 0 || !strings.Contains(out, "leno workflows [--json]") || !strings.Contains(out, "leno skills [--json]") || !strings.Contains(out, "leno workflow render <name>") {
		t.Fatalf("Hilfe:\n%s", out)
	}
}

var self = flag.Bool("self", false, "Ausgabe für dieses Repo als Testdaten des Mods schreiben")

const modWorkflowsHead = "// Echte Ausgabe von `leno workflows --json`, `leno skills --json` und `leno workflow render … --json`\n" +
	"// für dieses Repo (Feature workflow-builder, AC-13), ohne installierte Plugins und ohne Nutzereinstellung.\n" +
	"// Erzeugt mit: (cd cli && go test ./cmd/leno -run TestModWorkflows -self); nicht von Hand ändern.\n"

// modRender ist ein Aufruf, wie ihn der Reiter „Abläufe“ baut, mit Antwort.
type modRender struct {
	Argv     []string `json:"argv"`
	ExitCode int      `json:"exitCode"`
	Stdout   string   `json:"stdout"`
	Stderr   string   `json:"stderr"`
}

// TestModWorkflows schreibt mit -self die echte Ausgabe für dieses Repo als
// Testdaten des Mods (smr/claude-mod/tests/workflows.golden.ts). Das Repo
// ändert sich mit jeder Arbeit; ohne -self prüft der Test nur, dass die Datei
// da ist, die Fassungen stimmen und die Prompts zur Vorlage passen.
func TestModWorkflows(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	cp := filepath.Join(root, "smr", "claude-mod", "tests", "workflows.golden.ts")
	if *self {
		fakeEnv(t)
		var b bytes.Buffer
		b.WriteString(modWorkflowsHead)
		get := func(args ...string) string {
			code, out, errOut := call(append([]string{"--root", root}, args...)...)
			if code != 0 {
				t.Fatalf("%v: %d %s", args, code, errOut)
			}
			return strings.TrimSpace(out)
		}
		wf := get("workflows", "--json")
		b.WriteString("export const WORKFLOWS = " + wf + "\n\n")
		b.WriteString("export const SKILLS = " + get("skills", "--json") + "\n\n")
		// Der erste offene Intent, wie ihn der Reiter vorschlägt.
		var d struct {
			Workflows []struct {
				Name   string
				Fields []struct {
					Name    string
					Options []struct{ Value string }
				}
			}
		}
		json.Unmarshal([]byte(wf), &d)
		intent, second, note := "", "", ""
		for _, w := range d.Workflows {
			for _, f := range w.Fields {
				if w.Name == "review" && f.Name == "intent" && len(f.Options) > 0 {
					intent = f.Options[0].Value
				}
				if w.Name == "open-work" && f.Name == "intent" && len(f.Options) > 1 {
					second = f.Options[1].Value
				}
				if w.Name == "inbox" && f.Name == "notes" && len(f.Options) > 0 {
					note = f.Options[0].Value
				}
			}
		}
		if intent == "" || second == "" {
			t.Fatal("zu wenige offene Intents für die Testdaten (zwei nötig)")
		}
		if note == "" {
			t.Fatal("kein neuer Eintrag im Eingang für die Testdaten")
		}
		var renders []modRender
		for _, argv := range [][]string{
			{"workflow", "render", "review", "--set", "intent=" + intent, "--set", "execution=subagents", "--skills", "leno-intent,leno-cli", "--objects", "AGENTS.md", "--json"},
			{"workflow", "render", "review", "--set", "execution=subagents", "--skills", "leno-intent,leno-cli", "--objects", "AGENTS.md", "--json"},
			{"workflow", "render", "open-work", "--set", "intent=" + intent, "--set", "kind=umsetzen", "--set", "execution=self", "--skills", "leno-intent,leno-cli,add-object-type", "--objects", "", "--json"},
			{"workflow", "render", "review", "--set", "intent=" + intent, "--set", "execution=self", "--skills", "leno-intent,leno-cli", "--objects", "AGENTS.md", "--json"},
			{"workflow", "render", "open-work", "--set", "intent=" + intent + "," + second, "--set", "kind=umsetzen", "--set", "execution=subagents", "--set", "branch=feature/sammel", "--skills", "leno-intent,leno-cli", "--objects", "AGENTS.md", "--json"},
			{"workflow", "render", "open-work", "--set", "intent=" + intent, "--set", "kind=planen", "--set", "execution=subagents", "--skills", "leno-intent,leno-cli", "--objects", "AGENTS.md", "--json"},
			// Ablauf „Eingang abarbeiten“ mit dem ersten neuen Eintrag (Feature inbox, AC-08).
			{"workflow", "render", "inbox", "--set", "notes=" + note, "--skills", "leno-guide,leno-core-function,leno-intent,leno-cli", "--objects", "CONCEPT.md", "--json"},
		} {
			code, out, errOut := call(append([]string{"--root", root}, argv...)...)
			renders = append(renders, modRender{Argv: append([]string{"leno"}, argv...), ExitCode: code, Stdout: out, Stderr: errOut})
		}
		rb, _ := json.MarshalIndent(renders, "", "  ")
		b.WriteString("export const RENDERS = " + string(rb) + "\n")
		if err := os.WriteFile(cp, b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	text, err := os.ReadFile(cp)
	if err != nil {
		t.Fatalf("%s fehlt; mit -self erzeugen (%v)", cp, err)
	}
	for _, want := range []string{modWorkflowsHead, `"format": "leno.workflows/1"`, `"format": "leno.skills/1"`, `leno.workflow-render/1`} {
		if !strings.Contains(string(text), want) {
			t.Errorf("%s hat eine andere Fassung (fehlt %q); mit -self neu erzeugen", cp, want)
		}
	}
	checkModRenders(t, root, cp, string(text))
}

// checkModRenders prüft ohne -self, dass jeder gespeicherte Prompt zur
// aktuellen Fassung seines Ablaufs passt: Jede Zeile ohne Platzhalter aus
// leno-guide/workflows/<name>.md steht darin. So fällt eine geänderte
// Vorlage auf, ohne dass der wechselnde Stand des Repos stört.
func checkModRenders(t *testing.T, root, cp, text string) {
	t.Helper()
	const mark = "export const RENDERS = "
	i := strings.Index(text, mark)
	if i < 0 {
		t.Fatalf("%s: RENDERS fehlt; mit -self neu erzeugen", cp)
	}
	var renders []modRender
	if err := json.Unmarshal([]byte(text[i+len(mark):]), &renders); err != nil {
		t.Fatalf("%s: RENDERS unlesbar: %v", cp, err)
	}
	for _, r := range renders {
		if r.ExitCode != 0 {
			continue // absichtlich abgelehnte Aufrufe haben keinen Prompt
		}
		var out struct{ Name, Prompt string }
		if json.Unmarshal([]byte(r.Stdout), &out) != nil || out.Name == "" {
			t.Errorf("%v: keine gültige Ausgabe gespeichert", r.Argv)
			continue
		}
		src, err := os.ReadFile(filepath.Join(root, "leno-guide", "workflows", out.Name+".md"))
		if err != nil {
			t.Fatal(err)
		}
		body := string(src)
		if parts := strings.SplitN(body, "\n---\n", 2); strings.HasPrefix(body, "---\n") && len(parts) == 2 {
			body = parts[1]
		}
		for _, line := range strings.Split(body, "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.Contains(line, "{{") {
				continue
			}
			if !strings.Contains(out.Prompt, line) {
				t.Errorf("%s: gespeicherter Prompt zu %q passt nicht mehr zur Vorlage (fehlt %q); mit -self neu erzeugen", cp, out.Name, line)
				break
			}
		}
	}
}
