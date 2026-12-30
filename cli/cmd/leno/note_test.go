package main

// leno note add (Feature inbox, AC-01, AC-02, AC-04): legt einen Eintrag an
// und nennt den Ort; Feedback zum Plugin landet außerhalb des Repos.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNoteAdd(t *testing.T) {
	dir := t.TempDir()
	code, out, errOut := call("--root", dir, "note", "add", "--kind", "idee", "--about=docs/x.md", "Export schneller")
	if code != 0 || errOut != "" || !strings.HasPrefix(out, "docs/inbox/N-0001-export-schneller.md\n") {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "docs", "inbox", "N-0001-export-schneller.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"id: N-0001\n", "kind: idea ", "from: human ", "about: 'docs/x.md'\n", "status: neu ", "\nExport schneller\n"} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("%q fehlt in\n%s", want, raw)
		}
	}
	code, out, _ = call("--root", dir, "note", "add", "--from", "agent", "--kind", "fehler", "--about", "README.md", "Zweiter")
	if code != 0 || !strings.HasPrefix(out, "docs/inbox/N-0002-zweiter.md") {
		t.Fatalf("code=%d out=%q", code, out)
	}
	raw, _ = os.ReadFile(filepath.Join(dir, "docs", "inbox", "N-0002-zweiter.md"))
	if !strings.Contains(string(raw), "from: agent ") {
		t.Errorf("Herkunft Agent fehlt:\n%s", raw)
	}
	code, out, _ = call("--root", dir, "objects", "--type", "note")
	if code != 0 || !strings.Contains(out, "Eingang (2)") {
		t.Errorf("objects: code=%d out=%q", code, out)
	}
}

// Ein Text, der mit -- beginnt, ist Text, auch ohne vorangestelltes --.
func TestNoteAddTextWithDashes(t *testing.T) {
	dir := t.TempDir()
	for i, text := range []string{"--json fehlt bei leno objects", "---\nTrenner"} {
		code, out, errOut := call("--root", dir, "note", "add", "--kind", "idee", "--about", "README.md", text)
		if code != 0 || errOut != "" || !strings.HasPrefix(out, fmt.Sprintf("docs/inbox/N-%04d-", i+1)) {
			t.Fatalf("%q: code=%d out=%q err=%q", text, code, out, errOut)
		}
	}
}

func TestNoteAddPluginFeedbackNamesThePlace(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("LENO_CONFIG", filepath.Join(home, "fehlt.yaml"))
	dir := t.TempDir()
	code, out, errOut := call("--root", dir, "note", "add", "--kind", "feedback", "--from", "agent", "--about", "leno validate", "Meldung ohne Zeile")
	want := filepath.Join(home, ".leno", "inbox", "N-0001-meldung-ohne-zeile.md")
	if code != 0 || errOut != "" || !strings.HasPrefix(out, want+"\n") || !strings.Contains(out, "nicht committet") {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(dir, "docs")); err == nil {
		t.Error("Feedback zum Plugin im Ausgangsrepo abgelegt")
	}
}

func TestNoteAddUsage(t *testing.T) {
	for _, args := range [][]string{
		{"note"},
		{"note", "add", "--kind", "idee", "--about", "mod"},
		{"note", "add", "--kind", "idee", "--about", "mod", "a", "b"},
		{"note", "add", "--gibts", "x", "Text"},
	} {
		if code, _, _ := call(append([]string{"--root", t.TempDir()}, args...)...); code != 2 {
			t.Errorf("%v: code=%d, erwartet 2", args, code)
		}
	}
	// Unbekanntes mit -- ist kein Optionsname: Hinweis mit erster Zeile.
	_, _, errOut := call("--root", t.TempDir(), "note", "add", "--kind", "idee", "--about", "mod", "---\nstatus: x", "Text")
	if !strings.Contains(errOut, "„--- …“ ist keine Option") || strings.Contains(errOut, "status: x") {
		t.Errorf("Hinweis fehlt: %q", errOut)
	}
	code, _, errOut := call("--root", t.TempDir(), "note", "add", "--kind", "wunsch", "--about", "README.md", "Text")
	if code != 1 || !strings.Contains(errOut, "--kind „wunsch“ ist unbekannt") {
		t.Errorf("code=%d err=%q", code, errOut)
	}
}

func TestNoteAddPluginFeedbackToMarketplaceClone(t *testing.T) {
	m := t.TempDir()
	for _, p := range []string{".claude-plugin/marketplace.json", "leno-guide/skills/leno-cli/SKILL.md"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(m, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(m, p), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	home := t.TempDir()
	cfg := filepath.Join(home, "config.yaml")
	if err := os.WriteFile(cfg, []byte("marketplace: "+m+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("LENO_CONFIG", cfg)
	dir := t.TempDir()
	code, out, errOut := call("--root", dir, "note", "add", "--kind", "idee", "--about", "leno-intent", "Beispiel für covers fehlt")
	want := filepath.Join(m, "docs", "inbox", "N-0001-beispiel-fuer-covers-fehlt.md")
	if code != 0 || errOut != "" || !strings.HasPrefix(out, want+"\n") || !strings.Contains(out, "im Eingang des Marketplace-Repos") ||
		!strings.Contains(out, "nicht committet") {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if _, err := os.Stat(want); err != nil {
		t.Error(err)
	}
}

// Nach dem Erfassen nennt leno den nächsten Schritt wie nach dem Annehmen
// einer Entscheidung und committet nie selbst (Feature inbox, AC-12).

type noteNextJSON struct {
	Format, Message string
	Notes           []struct{ ID, Path string }
	Next            *struct{ Kind, Text, Branch, Instruction string }
}

func noteNext(t *testing.T, dir string) (int, noteNextJSON, string) {
	t.Helper()
	code, out, errOut := call("--root", dir, "note", "next", "--json")
	var n noteNextJSON
	if err := json.Unmarshal([]byte(out), &n); err != nil {
		t.Fatalf("kein JSON (%v): %q err=%q", err, out, errOut)
	}
	return code, n, out
}

func TestNoteAddOnBaseNamesShortBranch(t *testing.T) {
	dir := acceptGitRepo(t, "  - id: T1\n    title: A\n    status: open\n")
	before := headOf(t, dir)
	code, n, raw := noteNext(t, dir)
	if code != 0 || n.Format != "leno.note-next/1" || len(n.Notes) != 0 || n.Next != nil {
		t.Fatalf("leerer Eingang: code=%d %s", code, raw)
	}
	code, out, errOut := call("--root", dir, "note", "add", "--kind", "idee", "--about", "README.md", "Export schneller")
	exempt := "Leno-Exempt: all – Eingangseintrag N-0001 erfasst, nur die Eingangsdatei, gehört zu keinem Intent"
	if code != 0 || errOut != "" || !strings.HasPrefix(out, "docs/inbox/N-0001-export-schneller.md\n→ Weiter: Kein aktiver Intent auf der Basis „main“: ") ||
		!strings.Contains(out, "docs/N-0001-inbox") || !strings.Contains(out, exempt) {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	code, n, raw = noteNext(t, dir)
	if code != 0 || len(n.Notes) != 1 || n.Notes[0].ID != "N-0001" || n.Notes[0].Path != "docs/inbox/N-0001-export-schneller.md" || n.Next == nil ||
		n.Next.Kind != "branch" || n.Next.Branch != "docs/N-0001-inbox" || !strings.Contains(n.Next.Instruction, exempt) ||
		!strings.HasPrefix(n.Next.Instruction, "Eingangseintrag N-0001 ist erfasst; die Änderung an docs/inbox/N-0001-export-schneller.md gehört zu keinem Intent.") {
		t.Fatalf("code=%d %s", code, raw)
	}
	// Ein zweiter Eintrag, einer davon schon im Index: ein Schritt für beide.
	gitIn(t, dir, "add", "docs/inbox")
	call("--root", dir, "note", "add", "--kind", "fehler", "--about", "README.md", "Zweiter")
	_, n, raw = noteNext(t, dir)
	if len(n.Notes) != 2 || n.Next == nil || n.Next.Branch != "docs/N-0001-N-0002-inbox" || !strings.Contains(n.Next.Text, "nur diese Dateien") ||
		!strings.Contains(n.Next.Instruction, "Eingangseinträge N-0001, N-0002 sind erfasst") || n.Message != "Noch nicht committet: N-0001, N-0002." {
		t.Errorf("%s", raw)
	}
	// Kein Commit, kein Branchwechsel.
	if headOf(t, dir) != before {
		t.Error("HEAD hat sich geändert")
	}
	// Nach dem Commit ist nichts mehr offen; geänderte Einträge zählen nicht.
	gitIn(t, dir, "add", "docs/inbox")
	gitIn(t, dir, "commit", "-q", "-m", "eingang")
	write(t, dir, "docs/inbox/N-0001-export-schneller.md", "geändert\n")
	if _, n, raw = noteNext(t, dir); len(n.Notes) != 0 || n.Next != nil {
		t.Errorf("nach dem Commit: %s", raw)
	}
	_, out, _ = call("--root", dir, "note", "next")
	if !strings.Contains(out, "Keine neuen Einträge") || strings.Contains(out, "Weiter") {
		t.Errorf("Text: %q", out)
	}
}

func TestNoteAddOnIntentBranchNamesTask(t *testing.T) {
	dir := acceptGitRepo(t, "  - id: T1\n    title: A\n    status: in_progress\n")
	gitIn(t, dir, "switch", "-q", "-c", "feature/I-0001-x")
	_, out, _ := call("--root", dir, "note", "add", "--kind", "idee", "--about", "README.md", "Idee")
	if !strings.Contains(out, "→ Weiter: Änderung an docs/inbox/N-0001-idee.md committen mit der Zeile 'Task: I-0001/T1'.") {
		t.Errorf("%q", out)
	}
	_, n, raw := noteNext(t, dir)
	if n.Next == nil || n.Next.Kind != "commit" || n.Next.Instruction != "" || n.Next.Branch != "" {
		t.Errorf("%s", raw)
	}
}

func TestNoteNextWithoutGitAndUsage(t *testing.T) {
	dir := t.TempDir()
	_, out, _ := call("--root", dir, "note", "add", "--kind", "idee", "--about", "README.md", "Ohne Git")
	if !strings.Contains(out, "→ Weiter: Kein Git-Repository") {
		t.Errorf("%q", out)
	}
	if code, n, raw := noteNext(t, dir); code != 0 || len(n.Notes) != 0 || n.Next != nil {
		t.Errorf("code=%d %s", code, raw)
	}
	if code, _, _ := call("--root", dir, "note", "next", "--gibts"); code != 2 {
		t.Errorf("code=%d, erwartet 2", code)
	}
}

// Ablauf (Feature inbox, AC-12): Auf main erfasst, dann genau so committet,
// wie leno note next es sagt; Hook und CI-Prüfung lassen es durch.
func TestNoteNextStepPassesCommitCheck(t *testing.T) {
	r := newRepo(t, goFlavor)
	code, _, errOut := r.leno("note", "add", "--kind", "idee", "--about", "README.md", "Export schneller")
	if code != 0 {
		t.Fatal(errOut)
	}
	code, out, _ := r.leno("note", "next", "--json")
	var n noteNextJSON
	if err := json.Unmarshal([]byte(out), &n); err != nil || code != 0 || n.Next == nil || n.Next.Kind != "branch" || len(n.Notes) != 1 {
		t.Fatalf("code=%d %s", code, out)
	}
	// Ohne den Schritt: auf main lehnt der Hook ab.
	r.git("add", n.Notes[0].Path)
	if code, _ := r.commit("docs: Eingang", true); code == 0 {
		t.Fatal("Commit auf main ohne Ausnahme durchgelassen")
	}
	exempt := "Leno-Exempt: all – Eingangseintrag N-0001 erfasst, nur die Eingangsdatei, gehört zu keinem Intent"
	if !strings.Contains(n.Next.Instruction, exempt) {
		t.Fatalf("Anweisung: %s", n.Next.Instruction)
	}
	r.git("switch", "-q", "-c", n.Next.Branch)
	if code, errOut := r.commit("docs: Eingangseintrag N-0001\n\n"+exempt, true); code != 0 {
		t.Fatalf("Hook: %s", errOut)
	}
	if code, _, errOut := r.leno("check", "range", "main..HEAD", "--branch", n.Next.Branch); code != 0 {
		t.Errorf("CI: %s", errOut)
	}
	r.git("switch", "-q", "main")
	if _, errOut, code := r.git("merge", "-q", "--no-ff", "-m", "merge: Eingang", n.Next.Branch); code != 0 {
		t.Fatalf("Merge: %s", errOut)
	}
	if code, out, _ = r.leno("note", "next", "--json"); code != 0 || !strings.Contains(out, `"next": null`) {
		t.Errorf("danach noch offen: %s", out)
	}
}

// Alte deutsche Werte gelten weiter; geschrieben werden die englischen.
func TestNoteAddOldValues(t *testing.T) {
	dir := t.TempDir()
	code, _, errOut := call("--root", dir, "note", "add", "--kind", "fehler", "--from", "mensch", "--about", "README.md", "Alt")
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	p := filepath.Join(dir, "docs", "inbox", "N-0001-alt.md")
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"kind: bug ", "from: human "} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("%q fehlt in\n%s", want, raw)
		}
	}
	// Ein Bestandseintrag mit alten Werten bleibt ohne Fehler lesbar.
	old := strings.NewReplacer("kind: bug ", "kind: idee ", "from: human ", "from: mensch ").Replace(string(raw))
	if err := os.WriteFile(p, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ := call("--root", dir, "objects", "--type", "note", "--json")
	if code != 0 || !strings.Contains(out, `"kind": "idea"`) || !strings.Contains(out, `"from": "human"`) || strings.Contains(out, "unbekannt") {
		t.Errorf("code=%d out=%s", code, out)
	}
}
