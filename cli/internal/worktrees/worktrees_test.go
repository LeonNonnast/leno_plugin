package worktrees

// Tests mit echten Git-Repos und festen Commit-Zeiten; „jetzt“ ist fest
// eingestellt, damit aktiv und ruhend nicht von der Uhr abhängen.

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	for k, v := range map[string]string{
		"GIT_AUTHOR_NAME":     "Leno Test",
		"GIT_AUTHOR_EMAIL":    "test@example.invalid",
		"GIT_COMMITTER_NAME":  "Leno Test",
		"GIT_COMMITTER_EMAIL": "test@example.invalid",
		"GIT_CONFIG_GLOBAL":   os.DevNull,
		"GIT_CONFIG_NOSYSTEM": "1",
	} {
		os.Setenv(k, v)
	}
	os.Exit(m.Run())
}

// now liegt zwei Tage nach dem alten Commit und eine Stunde nach dem neuen.
var (
	oldDate = "2026-01-01T10:00:00Z"
	newDate = "2026-01-03T09:00:00Z"
	now     = time.Date(2026, 1, 3, 10, 0, 0, 0, time.UTC)
)

func git(t *testing.T, dir, date string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return string(out)
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func intentFile(id, status string) string {
	return "---\nid: " + id + "\ntype: feature\ntitle: \"x\"\nstatus: " + status + "\ntasks: []\n---\n"
}

// repo legt ein Repo mit Haupt-Worktree und den Worktrees der Grenzfälle an.
func repo(t *testing.T) (string, map[string]string) {
	t.Helper()
	base := t.TempDir()
	root := filepath.Join(base, "main")
	os.Mkdir(root, 0o755)
	git(t, root, oldDate, "init", "-q", "-b", "main")
	write(t, filepath.Join(root, "README.md"), "x\n")
	git(t, root, oldDate, "add", ".")
	git(t, root, oldDate, "commit", "-q", "-m", "start")

	wt := map[string]string{}
	add := func(name string, args ...string) string {
		p := filepath.Join(base, name)
		// Der letzte Wert ist der Commit, er steht nach dem Ordner.
		flags, rev := args[:len(args)-1], args[len(args)-1]
		git(t, root, oldDate, append(append([]string{"worktree", "add", "-q"}, flags...), p, rev)...)
		wt[name] = p
		return p
	}
	// Intent erledigt, aber noch eine offene Datei.
	p := add("done-intent", "-b", "feature/I-0001-fertig", "main")
	write(t, filepath.Join(p, "docs/intents/I-0001-fertig.md"), intentFile("I-0001", "done"))
	git(t, p, newDate, "add", ".")
	git(t, p, newDate, "commit", "-q", "-m", "fertig")
	write(t, filepath.Join(p, "notiz.txt"), "offen\n")

	// Offene Änderungen, alter Commit: aktiv.
	p = add("dirty", "-b", "feature/I-0002-offen", "main")
	write(t, filepath.Join(p, "a.txt"), "neu\n")
	write(t, filepath.Join(p, "sub/b.txt"), "neu\n")

	// Alter Commit, nichts offen: ruhend.
	p = add("old", "-b", "feature/alt", "main")
	write(t, filepath.Join(p, "c.txt"), "c\n")
	git(t, p, oldDate, "add", ".")
	git(t, p, oldDate, "commit", "-q", "-m", "alt")

	// Frischer Commit: aktiv.
	p = add("fresh", "-b", "feature/neu", "main")
	write(t, filepath.Join(p, "d.txt"), "d\n")
	git(t, p, newDate, "add", ".")
	git(t, p, newDate, "commit", "-q", "-m", "neu")

	// Gemergt mit Merge-Commit: erledigt.
	p = add("merged", "-b", "feature/gemergt", "main")
	write(t, filepath.Join(p, "e.txt"), "e\n")
	git(t, p, oldDate, "add", ".")
	git(t, p, oldDate, "commit", "-q", "-m", "gemergt")
	git(t, root, oldDate, "merge", "-q", "--no-ff", "-m", "merge", "feature/gemergt")

	// Nur abgezweigt, noch kein eigener Commit: nicht gemergt.
	add("branched", "-b", "feature/abgezweigt", "main")

	// Losgelöster HEAD.
	add("detached", "--detach", "main~1")

	// Ordner gelöscht, aber noch eingetragen.
	p = add("gone", "-b", "feature/weg", "main")
	os.RemoveAll(p)
	return root, wt
}

func byName(l *List) map[string]Worktree {
	m := map[string]Worktree{}
	for _, w := range l.Worktrees {
		m[w.Name] = w
	}
	return m
}

func TestReadStates(t *testing.T) {
	root, _ := repo(t)
	l, err := Read(root, Options{Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if l.Format != Format || l.Base != "main" || !l.BaseFound || len(l.Findings) != 0 {
		t.Fatalf("Kopf: %+v", l)
	}
	if !l.Worktrees[0].IsMain || l.Worktrees[0].Name != "main" {
		t.Fatalf("Haupt-Worktree nicht zuerst: %+v", l.Worktrees[0])
	}
	w := byName(l)
	want := map[string]string{
		"main": Dormant, "done-intent": Done, "dirty": Active, "old": Dormant, "fresh": Active,
		"merged": Done, "branched": Dormant, "detached": Dormant, "gone": Dormant,
	}
	if len(w) != len(want) {
		t.Fatalf("%d Worktrees, erwartet %d", len(w), len(want))
	}
	for name, state := range want {
		if got := w[name].State; got != state {
			t.Errorf("%s: Zustand %s, erwartet %s (%s)", name, got, state, w[name].Reason)
		}
	}
	if l.Counts[Active] != 2 || l.Counts[Done] != 2 || l.Counts[Dormant] != 5 {
		t.Errorf("Kennzahlen: %v", l.Counts)
	}

	d := w["done-intent"]
	if *d.Intent != "I-0001" || *d.IntentStatus != "done" || *d.ChangedFiles != 1 || *d.Ahead != 1 || *d.Behind != 2 {
		t.Errorf("done-intent: %+v", d)
	}
	if d.Reason != "Intent I-0001 ist erledigt, aber 1 offene Datei" {
		t.Errorf("Hinweis auf offene Dateien fehlt: %q", d.Reason)
	}
	if c := w["dirty"]; *c.ChangedFiles != 2 || *c.Intent != "I-0002" || c.IntentStatus != nil {
		t.Errorf("dirty: %+v", c)
	}
	if c := w["old"]; *c.Ahead != 1 || *c.Behind != 2 || c.LastCommit.Subject != "alt" || c.LastCommit.Time != oldDate {
		t.Errorf("old: %+v %+v", c, c.LastCommit)
	}
	if c := w["merged"]; !c.IsMerged || *c.Ahead != 0 {
		t.Errorf("merged: %+v", c)
	}
	if c := w["branched"]; c.IsMerged || c.Intent != nil {
		t.Errorf("branched gilt als gemergt: %+v", c)
	}
	if c := w["detached"]; c.Branch != nil || c.Ahead == nil || *c.Ahead != 0 || *c.Behind != 2 {
		t.Errorf("detached: %+v", c)
	}
	if c := w["gone"]; !c.IsMissing || c.ChangedFiles != nil || *c.Branch != "feature/weg" {
		t.Errorf("gone: %+v", c)
	}
	if c := w["main"]; c.IsMerged || *c.Ahead != 0 || *c.Behind != 0 {
		t.Errorf("main: %+v", c)
	}
}

func TestOnlyMainWorktree(t *testing.T) {
	root := t.TempDir()
	git(t, root, newDate, "init", "-q", "-b", "main")
	write(t, filepath.Join(root, "x.txt"), "x\n")
	git(t, root, newDate, "add", ".")
	git(t, root, newDate, "commit", "-q", "-m", "x")
	l, err := Read(root, Options{Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Worktrees) != 1 || l.Worktrees[0].State != Active || l.Counts[Active] != 1 {
		t.Fatalf("%+v", l)
	}
}

func TestBaseFromConfigAndMissingBase(t *testing.T) {
	root := t.TempDir()
	git(t, root, newDate, "init", "-q", "-b", "trunk")
	write(t, filepath.Join(root, "x.txt"), "x\n")
	git(t, root, newDate, "add", ".")
	git(t, root, newDate, "commit", "-q", "-m", "x")
	git(t, root, newDate, "branch", "feature/a")

	write(t, filepath.Join(root, "leno.yaml"), "base_branch: trunk\n")
	l, err := Read(root, Options{Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if l.Base != "trunk" || !l.BaseFound || l.Worktrees[0].Ahead == nil {
		t.Fatalf("Basis aus leno.yaml: %+v", l)
	}

	write(t, filepath.Join(root, "leno.yaml"), "base_branch: develop\n")
	l, err = Read(root, Options{Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if l.BaseFound || l.Worktrees[0].Ahead != nil || l.Worktrees[0].Behind != nil {
		t.Fatalf("fehlende Basis: %+v", l.Worktrees[0])
	}
	if len(l.Findings) != 1 || !strings.Contains(l.Findings[0].Message, "„develop“") || !strings.Contains(l.Findings[0].Message, "base_branch") {
		t.Fatalf("Meldung nennt base_branch nicht: %+v", l.Findings)
	}
}

func TestJSONShape(t *testing.T) {
	root, _ := repo(t)
	l, err := Read(root, Options{Now: now})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := l.JSON(&buf); err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(buf.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"format", "base", "baseFound", "activeHours", "counts", "worktrees", "findings"} {
		if _, ok := raw[k]; !ok {
			t.Errorf("Feld %s fehlt", k)
		}
	}
	first := raw["worktrees"].([]any)[0].(map[string]any)
	for _, k := range []string{"path", "name", "isMain", "isMissing", "branch", "head", "ahead", "behind", "changedFiles",
		"lastCommit", "intent", "intentStatus", "isMerged", "state", "reason"} {
		if _, ok := first[k]; !ok {
			t.Errorf("Feld worktrees[].%s fehlt", k)
		}
	}
	var text bytes.Buffer
	l.Text(&text)
	for _, s := range []string{"Basis: main · 2 aktiv, 5 ruhend, 2 erledigt", "detached (kein Branch)", "gone (feature/weg) · fehlt"} {
		if !strings.Contains(text.String(), s) {
			t.Errorf("Text ohne %q:\n%s", s, text.String())
		}
	}
}

// Aufruf aus einem verknüpften Worktree: leno.yaml und der Intent-Status, die
// nur im Haupt-Worktree stehen, gelten trotzdem.
func TestReadFromLinkedWorktree(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "main")
	os.Mkdir(root, 0o755)
	git(t, root, oldDate, "init", "-q", "-b", "trunk")
	write(t, filepath.Join(root, "x.txt"), "x\n")
	git(t, root, oldDate, "add", ".")
	git(t, root, oldDate, "commit", "-q", "-m", "x")
	linked := filepath.Join(base, "linked")
	git(t, root, oldDate, "worktree", "add", "-q", "-b", "feature/I-0005-x", linked, "trunk")
	// Nur im Haupt-Worktree: Konfiguration und Intent-Datei.
	write(t, filepath.Join(root, "leno.yaml"), "base_branch: trunk\n")
	write(t, filepath.Join(root, "docs/intents/I-0005-x.md"), intentFile("I-0005", "done"))

	for _, from := range []string{root, linked} {
		l, err := Read(from, Options{Now: now})
		if err != nil {
			t.Fatal(err)
		}
		if l.Base != "trunk" || !l.BaseFound {
			t.Fatalf("Aufruf aus %s: Basis %q nicht aus dem Haupt-Worktree", from, l.Base)
		}
		w := byName(l)["linked"]
		if w.IntentStatus == nil || *w.IntentStatus != "done" || w.State != Done {
			t.Fatalf("Aufruf aus %s: Intent-Status nicht aus dem Haupt-Worktree: %+v", from, w)
		}
	}
}

// Gibt es die Basis nur auf dem Remote, zählt origin/<base>.
func TestBaseFromRemote(t *testing.T) {
	base := t.TempDir()
	up := filepath.Join(base, "up")
	os.Mkdir(up, 0o755)
	git(t, up, oldDate, "init", "-q", "-b", "main")
	write(t, filepath.Join(up, "x.txt"), "x\n")
	git(t, up, oldDate, "add", ".")
	git(t, up, oldDate, "commit", "-q", "-m", "x")
	clone := filepath.Join(base, "clone")
	git(t, base, oldDate, "clone", "-q", up, clone)
	git(t, clone, oldDate, "checkout", "-q", "-b", "feature/a")
	git(t, clone, oldDate, "branch", "-q", "-D", "main")
	write(t, filepath.Join(clone, "y.txt"), "y\n")
	git(t, clone, oldDate, "add", ".")
	git(t, clone, oldDate, "commit", "-q", "-m", "y")
	l, err := Read(clone, Options{Now: now})
	if err != nil {
		t.Fatal(err)
	}
	w := l.Worktrees[0]
	if !l.BaseFound || len(l.Findings) != 0 || w.Ahead == nil || *w.Ahead != 1 || *w.Behind != 0 {
		t.Fatalf("Basis origin/main nicht genutzt: %+v %+v", l, w)
	}
}

// Umbenennen mit git mv zählt als eine offene Datei, wie git status es meldet.
func TestRenameCountsOnce(t *testing.T) {
	root := t.TempDir()
	git(t, root, oldDate, "init", "-q", "-b", "main")
	write(t, filepath.Join(root, "alt.txt"), "inhalt\n")
	git(t, root, oldDate, "add", ".")
	git(t, root, oldDate, "commit", "-q", "-m", "x")
	git(t, root, oldDate, "mv", "alt.txt", "neu.txt")
	l, err := Read(root, Options{Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if c := l.Worktrees[0].ChangedFiles; c == nil || *c != 1 {
		t.Fatalf("offene Dateien nach git mv: %v", c)
	}
}

// Die Textausgabe nennt fehlende und losgelöste Worktrees und lässt keine
// Steuerzeichen aus Commit-Betreffen auf das Terminal.
func TestTextOutput(t *testing.T) {
	root, wt := repo(t)
	write(t, filepath.Join(wt["fresh"], "f.txt"), "f\n")
	git(t, wt["fresh"], newDate, "add", ".")
	git(t, wt["fresh"], newDate, "commit", "-q", "-m", "böse\x1b[2J\x1b]0;Titel\x07 Ende")
	l, err := Read(root, Options{Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if s := byName(l)["fresh"].LastCommit.Subject; !strings.Contains(s, "\x1b") {
		t.Fatalf("JSON soll den Betreff unverändert tragen: %q", s)
	}
	var b bytes.Buffer
	l.Text(&b)
	out := b.String()
	for _, s := range []string{"detached (kein Branch)", "gone (feature/weg) · fehlt", "offene Dateien unbekannt",
		"1 offene Datei ·", "Intent I-0001 ist erledigt, aber 1 offene Datei\n", "böse [2J ]0;Titel  Ende"} {
		if !strings.Contains(out, s) {
			t.Errorf("Text ohne %q:\n%s", s, out)
		}
	}
	for _, r := range out {
		if r != '\n' && (r < 0x20 || (r >= 0x7f && r <= 0x9f)) {
			t.Fatalf("Steuerzeichen %U in der Textausgabe:\n%q", r, out)
		}
	}
}

func TestCountStatus(t *testing.T) {
	cases := map[string]int{
		"":                                  0,
		" M a.txt\x00":                      1,
		"?? a\x00?? b\x00":                  2,
		"R  neu.txt\x00alt.txt\x00 M x\x00": 2,
	}
	for in, want := range cases {
		if got := countStatus(in); got != want {
			t.Errorf("countStatus(%q) = %d, erwartet %d", in, got, want)
		}
	}
}
