package changelog_test

// „Noch nicht im Changelog“ mit echten Git-Repos (Feature changelog-view,
// AC-02 und AC-05, Grenzfälle): c..HEAD ohne Merge-Commits, Gruppen je
// Intent nach der Regel der Commit-Prüfung, kein Changelog, Obergrenze,
// Seiten-Branch, flacher Klon, Repo ohne Commits.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeonNonnast/leno_plugin/cli/internal/changelog"
	_ "github.com/LeonNonnast/leno_plugin/cli/internal/objects/all"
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

// tick: jeder Aufruf eine Minute später, damit die Reihenfolge der Commits fest ist.
var tick = 0

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	tick++
	date := fmt.Sprintf("@%d +0000", 1764547200+60*tick)
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, dir, rel, text string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func commit(t *testing.T, dir, msg string) string {
	t.Helper()
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "--allow-empty", "-m", msg)
	return git(t, dir, "rev-parse", "HEAD")
}

func intentFile(id, title, status string) string {
	return fmt.Sprintf("---\nid: %s\ntitle: '%s'\nstatus: %s\ntasks: []\n---\n", id, title, status)
}

func newRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	write(t, dir, "docs/intents/I-0011-feature-ids.md", intentFile("I-0011", "Feature-IDs", "done"))
	write(t, dir, "docs/intents/I-0012-changelog-view.md", intentFile("I-0012", "Changelog im Mod", "in_progress"))
	return dir
}

func read(t *testing.T, dir string) *changelog.Output {
	t.Helper()
	o, err := changelog.Read(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

// groups fasst die Gruppen als Text zusammen: „Kennung Anzahl“, unbekannte mit „?“.
func groups(o *changelog.Output) string {
	var out []string
	for _, g := range o.Pending.Groups {
		name := "ohne"
		if g.Intent != nil {
			name = *g.Intent
			if !g.IsKnown {
				name += "?"
			}
		}
		out = append(out, fmt.Sprintf("%s %d", name, g.Count))
	}
	return strings.Join(out, ", ")
}

func TestPendingSinceLastChangelogCommit(t *testing.T) {
	dir := newRepo(t)
	commit(t, dir, "chore: Anfang")
	write(t, dir, "CHANGELOG.md", "# Changelog\n\n## 2026-12-10\n- Feature-IDs (I-0011)\n")
	since := commit(t, dir, "docs: Changelog\n\nTask: I-0011/T9")
	commit(t, dir, "feat: Objekttyp\n\nTask: I-0012/T1")
	// Task-Zeile mitten im Text, klein geschrieben, durch eine Leerzeile getrennt: zählt.
	commit(t, dir, "feat: Befehl\n\ntask: I-0012/T2\n\nWeitere Zeilen.\n\nCo-Authored-By: X <x@example.invalid>")
	// Zwei Intents in einem Commit: in beiden Gruppen.
	commit(t, dir, "fix: beides\n\nTask: I-0011/T1\nTask: I-0012/T3")
	// Text in derselben Zeile: kein Task-Commit, also ohne Intent.
	commit(t, dir, "docs: Notiz\n\nSiehe Task: I-0012/T4")
	// Kennung in anderer Form: eigene Gruppe, Intent nicht gefunden.
	commit(t, dir, "chore: alt\n\nTask: I-11/T1")
	// Merge-Commits zählen nicht selbst, nur was sie zusammenführen.
	git(t, dir, "checkout", "-q", "-b", "side")
	commit(t, dir, "feat: Seitenarbeit\n\nTask: I-0012/T5")
	git(t, dir, "checkout", "-q", "main")
	git(t, dir, "merge", "-q", "--no-ff", "-m", "merge: side\n\nTask: I-0099/T1", "side")

	o := read(t, dir)
	if !o.Exists || o.Path != "CHANGELOG.md" || len(o.Entries) != 1 || o.Pending.Since == nil || o.Pending.Since.Hash != since {
		t.Fatalf("%+v", o)
	}
	if o.Pending.Count != 6 || o.Pending.IsLimited || o.Pending.IsShallow {
		t.Errorf("Anzahl %d, begrenzt %v", o.Pending.Count, o.Pending.IsLimited)
	}
	// Reihenfolge: jüngster Commit zuerst; ohne Intent am Ende.
	if got := groups(o); got != "I-0012 4, I-11? 1, I-0011 1, ohne 1" {
		t.Errorf("Gruppen: %s", got)
	}
	g := o.Pending.Groups[0]
	if g.Title != "Changelog im Mod" || *g.Path != "docs/intents/I-0012-changelog-view.md" || *g.Status != "in_progress" || g.Commits[0].Subject != "feat: Seitenarbeit" {
		t.Errorf("Gruppe I-0012: %+v", g)
	}
	if g := o.Pending.Groups[1]; g.Path != nil || g.Title != "" || g.Status != nil {
		t.Errorf("unbekannter Intent: %+v", g)
	}

	var b bytes.Buffer
	if err := o.JSON(&b); err != nil {
		t.Fatal(err)
	}
	var d map[string]any
	if err := json.Unmarshal(b.Bytes(), &d); err != nil || d["format"] != "leno.changelog/1" {
		t.Fatalf("JSON: %v\n%s", err, b.String())
	}
	b.Reset()
	o.Text(&b)
	for _, want := range []string{"Changelog: CHANGELOG.md\n", "Noch nicht im Changelog (6 Commits seit " + since[:7], "  I-0012  Changelog im Mod  [in Arbeit]  4 Commits\n",
		"  I-11  Intent nicht gefunden  1 Commit\n", "  ohne Intent  1 Commit\n", "Einträge (1)\n  2026-12-10  (Zeile 3)\n    - Feature-IDs (I-0011)\n"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("Text ohne %q:\n%s", want, b.String())
		}
	}
}

func TestPendingWithoutChangelog(t *testing.T) {
	dir := newRepo(t)
	commit(t, dir, "chore: Anfang")
	commit(t, dir, "feat: x\n\nTask: I-0012/T1")
	// Nur in der Arbeitskopie: maßgeblich ist der letzte Commit, der sie geändert hat (keiner).
	write(t, dir, "CHANGELOG.md", "# Changelog\n\n## 2026-12-10\n- neu\n")
	o := read(t, dir)
	if !o.Exists || o.Pending.Since != nil || o.Pending.Count != 2 || groups(o) != "I-0012 1, ohne 1" {
		t.Errorf("%+v %s", o.Pending, groups(o))
	}
	if n := strings.Join(o.Pending.Notes, " "); n != "CHANGELOG.md ist noch in keinem Commit: Gezählt wird seit Beginn." {
		t.Errorf("Hinweis bei nicht committeter Datei: %q", n)
	}
	os.Remove(filepath.Join(dir, "CHANGELOG.md"))
	o = read(t, dir)
	if o.Exists || len(o.Entries) != 0 || o.Pending.Count != 2 || len(o.Pending.Notes) != 0 {
		t.Errorf("ohne Datei: %+v", o)
	}
	var b bytes.Buffer
	o.Text(&b)
	if !strings.Contains(b.String(), "Kein Changelog: CHANGELOG.md gibt es noch nicht.") || !strings.Contains(b.String(), "(2 Commits seit Beginn)") {
		t.Errorf("Text:\n%s", b.String())
	}
}

func TestPendingFollowsConfiguredPath(t *testing.T) {
	dir := newRepo(t)
	write(t, dir, "leno.yaml", "changelog: docs/HISTORY.md\n")
	write(t, dir, "docs/HISTORY.md", "# Verlauf\n\n## 1.0\n- erstes\n")
	since := commit(t, dir, "docs: Verlauf")
	write(t, dir, "CHANGELOG.md", "# Andere Datei\n")
	commit(t, dir, "docs: andere Datei")
	o := read(t, dir)
	if o.Path != "docs/HISTORY.md" || o.Pending.Since == nil || o.Pending.Since.Hash != since || o.Pending.Count != 1 {
		t.Errorf("%+v", o.Pending)
	}
}

func TestPendingSideBranch(t *testing.T) {
	// Changelog auf einem Seiten-Branch geändert, auf main parallel weitere Commits, dann gemergt:
	// c ist der Commit auf dem Seiten-Branch; die parallelen Commits bleiben offen.
	dir := newRepo(t)
	commit(t, dir, "chore: Anfang")
	git(t, dir, "checkout", "-q", "-b", "side")
	write(t, dir, "CHANGELOG.md", "# Changelog\n\n## 1.0\n- eins\n")
	since := commit(t, dir, "docs: Changelog")
	git(t, dir, "checkout", "-q", "main")
	commit(t, dir, "feat: parallel\n\nTask: I-0011/T1")
	git(t, dir, "merge", "-q", "--no-ff", "-m", "merge: side", "side")
	o := read(t, dir)
	if o.Pending.Since == nil || o.Pending.Since.Hash != since || groups(o) != "I-0011 1" {
		t.Errorf("%+v %s", o.Pending, groups(o))
	}
}

func TestPendingLimit(t *testing.T) {
	dir := newRepo(t)
	// Schnell viele Commits: einen Baum, viele Commits darauf.
	commit(t, dir, "chore: Anfang")
	tree := git(t, dir, "rev-parse", "HEAD^{tree}")
	head := git(t, dir, "rev-parse", "HEAD")
	for i := 0; i < changelog.Limit+5; i++ {
		head = git(t, dir, "commit-tree", tree, "-p", head, "-m", fmt.Sprintf("chore: %d", i))
	}
	git(t, dir, "update-ref", "refs/heads/main", head)
	o := read(t, dir)
	if o.Pending.Count != changelog.Limit || !o.Pending.IsLimited || len(o.Pending.Notes) != 1 || o.Pending.Groups[0].Commits[0].Subject != fmt.Sprintf("chore: %d", changelog.Limit+4) {
		t.Errorf("%d %v %v", o.Pending.Count, o.Pending.IsLimited, o.Pending.Notes)
	}
	// Die Kopfzeile nennt die Zahl nicht, als wäre sie vollständig.
	var b bytes.Buffer
	o.Text(&b)
	if want := fmt.Sprintf("(mehr als %d Commits seit Beginn)", changelog.Limit); !strings.Contains(b.String(), want) {
		t.Errorf("Text ohne %q:\n%s", want, b.String())
	}
}

func TestPendingLiteralPath(t *testing.T) {
	// Zeichen wie [ und * im Pfad aus leno.yaml gelten wörtlich, nicht als Muster:
	// docs/log[1].md passte sonst auch auf docs/log1.md.
	dir := newRepo(t)
	write(t, dir, "leno.yaml", "changelog: docs/log[1].md\n")
	write(t, dir, "docs/log[1].md", "# Changelog\n")
	since := commit(t, dir, "docs: Changelog")
	write(t, dir, "docs/log1.md", "# Andere Datei\n")
	commit(t, dir, "docs: andere Datei")
	o := read(t, dir)
	if o.Path != "docs/log[1].md" || o.Pending.Since == nil || o.Pending.Since.Hash != since || o.Pending.Count != 1 {
		t.Errorf("%s %+v", o.Path, o.Pending)
	}
}

func TestPendingDirectory(t *testing.T) {
	// changelog: zeigt auf einen Ordner: keine Zählung über den ganzen Ordner, sondern ein Hinweis.
	dir := newRepo(t)
	write(t, dir, "leno.yaml", "changelog: docs\n")
	commit(t, dir, "chore: Anfang")
	o := read(t, dir)
	if o.Exists || o.Pending.Since != nil || o.Pending.Count != 0 || len(o.Pending.Groups) != 0 ||
		!strings.Contains(strings.Join(o.Pending.Notes, " "), "docs ist ein Ordner, keine Datei") {
		t.Errorf("%+v", o.Pending)
	}
}

func TestPendingLowerCaseTask(t *testing.T) {
	// „task: i-0012/t1“ gehört zu I-0012, wie die Commit-Prüfung Groß- und Kleinschreibung ignoriert.
	dir := newRepo(t)
	commit(t, dir, "chore: Anfang")
	commit(t, dir, "feat: klein\n\ntask: i-0012/t1")
	commit(t, dir, "feat: groß\n\nTask: I-0012/T2\ntask: i-0012/t2")
	o := read(t, dir)
	if got := groups(o); got != "I-0012 2, ohne 1" || !o.Pending.Groups[0].IsKnown {
		t.Errorf("Gruppen: %s", got)
	}
}

func TestPendingShallowAndEmpty(t *testing.T) {
	dir := newRepo(t)
	commit(t, dir, "chore: eins")
	commit(t, dir, "chore: zwei\n\nTask: I-0012/T1")
	clone := filepath.Join(t.TempDir(), "flach")
	git(t, dir, "clone", "-q", "--depth", "1", "file://"+dir, clone)
	o := read(t, clone)
	if !o.Pending.IsShallow || o.Pending.Count != 1 || !strings.Contains(strings.Join(o.Pending.Notes, " "), "Flacher Klon") {
		t.Errorf("flach: %+v", o.Pending)
	}

	empty := t.TempDir()
	git(t, empty, "init", "-q", "-b", "main")
	o = read(t, empty)
	if o.Pending.Count != 0 || len(o.Pending.Groups) != 0 || strings.Join(o.Pending.Notes, "") != "Das Repo hat noch keine Commits." {
		t.Errorf("leer: %+v", o.Pending)
	}

	o, err := changelog.Read(t.TempDir(), false)
	if err != nil || !strings.Contains(strings.Join(o.Pending.Notes, ""), "Kein Git-Repo") {
		t.Errorf("ohne Git: %v %+v", err, o)
	}
}
