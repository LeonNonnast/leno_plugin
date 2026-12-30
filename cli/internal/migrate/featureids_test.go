package migrate

// Randfälle der Umstellung auf Feature-Kennungen (Feature feature-ids,
// AC-05, AC-06). Den ganzen Durchlauf über die CLI prüft
// cmd/leno/feature_ids_test.go.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	_ "github.com/LeonNonnast/leno_plugin/cli/internal/objects/all"
)

const body = "# Feature: %s\n\n## Verhalten und Nutzen\nx\n\n## Akzeptanzkriterien\n- AC-01: y\n"

func featureBody(title string) string { return strings.Replace(body, "%s", title, 1) }

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.invalid",
		"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.invalid",
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, dir, rel, text string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// migrate plant und führt aus; danach muss ein zweiter Plan leer sein.
func migrate(t *testing.T, dir string) *Plan {
	t.Helper()
	p, err := FeatureIDs(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Apply(dir); err != nil {
		t.Fatal(err)
	}
	again, err := FeatureIDs(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !again.Empty() {
		t.Errorf("zweiter Aufruf nicht leer:\n%s", again.Text(false))
	}
	return p
}

func gitRepo(t *testing.T) string {
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	return dir
}

func commitAll(t *testing.T, dir string) {
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "x")
}

func TestMentions(t *testing.T) {
	moved := map[string]string{"docs/features/x.md": "docs/features/F-0001-x.md"}
	for _, c := range []struct{ in, want string }{
		{"docs/features/x.md am Zeilenanfang", "docs/features/F-0001-x.md am Zeilenanfang"},
		{"a docs/features/x.md, b docs/features/x.md", "a docs/features/F-0001-x.md, b docs/features/F-0001-x.md"},
		{"Siehe docs/features/x.md.", "Siehe docs/features/F-0001-x.md."},
		{"`docs/features/x.md`", "`docs/features/F-0001-x.md`"},
		{"docs/features/x.md.bak bleibt", "docs/features/x.md.bak bleibt"},
		{"my-docs/features/x.md bleibt", "my-docs/features/x.md bleibt"},
		{"./docs/features/x.md bleibt", "./docs/features/x.md bleibt"},
		{"docs/features/x.mdx bleibt", "docs/features/x.mdx bleibt"},
		{"ohne Pfad", "ohne Pfad"},
	} {
		if got := mentions(c.in, moved); got != c.want {
			t.Errorf("mentions(%q) = %q, erwartet %q", c.in, got, c.want)
		}
	}
}

func TestRetarget(t *testing.T) {
	moved := map[string]string{"docs/features/x.md": "docs/features/F-0001-x.md"}
	for _, c := range []struct {
		rel, target, want string
		ok                bool
	}{
		{"docs/features/y.md", "x.md", "F-0001-x.md", true},
		{"docs/features/y.md", "x.md#ablauf", "F-0001-x.md#ablauf", true},
		{"docs/features/y.md", "x.md#", "F-0001-x.md#", true},
		{"README.md", "docs/features/x.md", "docs/features/F-0001-x.md", true},
		{"README.md", "/docs/features/x.md", "/docs/features/F-0001-x.md", true},
		{"a/b/SKILL.md", "../../docs/features/x.md", "../../docs/features/F-0001-x.md", true},
		{"README.md", "x.md", "", false},
		{"README.md", "https://example.invalid/docs/features/x.md", "", false},
		{"README.md", "#x.md", "", false},
		{"README.md", "mailto:x.md", "", false},
	} {
		got, ok := retarget(c.rel, c.target, moved)
		if got != c.want || ok != c.ok {
			t.Errorf("retarget(%q, %q) = %q, %v; erwartet %q, %v", c.rel, c.target, got, ok, c.want, c.ok)
		}
	}
}

func TestMarkdownLeavesFencesAlone(t *testing.T) {
	moved := map[string]string{"docs/features/x.md": "docs/features/F-0001-x.md"}
	in := strings.Join([]string{
		"[X](docs/features/x.md)",
		"```",
		"[X](docs/features/x.md)",
		"```",
		"~~~",
		"docs/features/x.md",
		"~~~",
		"[X]: docs/features/x.md \"Titel\"",
	}, "\n")
	want := strings.Join([]string{
		"[X](docs/features/F-0001-x.md)",
		"```",
		"[X](docs/features/x.md)",
		"```",
		"~~~",
		"docs/features/x.md",
		"~~~",
		"[X]: docs/features/F-0001-x.md \"Titel\"",
	}, "\n")
	got, changes := markdown("README.md", in, moved)
	if got != want {
		t.Errorf("markdown:\n%s\nerwartet:\n%s", got, want)
	}
	if len(changes) != 2 || changes[0].Line != 1 || changes[1].Line != 8 {
		t.Errorf("Stellen: %+v", changes)
	}
}

func TestFeatureLine(t *testing.T) {
	slugs := map[string]string{"export": "F-0001", "twin": ""}
	for _, c := range []struct{ in, want string }{
		{"---\nid: I-0001\nfeature: export   # Kommentar\n---\n", "---\nid: I-0001\nfeature: F-0001   # Kommentar\n---\n"},
		{"---\nfeature: \"export\"\n---\n", "---\nfeature: F-0001\n---\n"},
		{"---\r\nfeature: export\r\n---\r\n", "---\r\nfeature: F-0001\r\n---\r\n"},
		// Mehrdeutig: bleibt, validate meldet es.
		{"---\nfeature: twin\n---\n", "---\nfeature: twin\n---\n"},
		// Unbekannt oder schon Kennung: bleibt.
		{"---\nfeature: fremd\n---\n", "---\nfeature: fremd\n---\n"},
		{"---\nfeature: F-0002\n---\n", "---\nfeature: F-0002\n---\n"},
		// Außerhalb des Kopfs: bleibt.
		{"---\nid: I-0001\n---\nfeature: export\n", "---\nid: I-0001\n---\nfeature: export\n"},
		{"feature: export\n", "feature: export\n"},
	} {
		if got, _ := featureLine("x.md", c.in, slugs); got != c.want {
			t.Errorf("featureLine(%q) = %q, erwartet %q", c.in, got, c.want)
		}
	}
}

// Die Kennung im Kopf gilt; die Datei folgt ihr.
func TestHeadDecidesOverFileName(t *testing.T) {
	dir := gitRepo(t)
	write(t, dir, "docs/features/F-0003-x.md", "---\nid: F-0005\n---\n"+featureBody("X"))
	write(t, dir, "README.md", "[X](docs/features/F-0003-x.md)\n")
	commitAll(t, dir)
	p := migrate(t, dir)
	if len(p.Renames) != 1 || p.Renames[0].To != "docs/features/F-0005-x.md" || p.Renames[0].ID != "F-0005" {
		t.Fatalf("Umbenennung: %+v", p.Renames)
	}
	if got := read(t, dir, "README.md"); got != "[X](docs/features/F-0005-x.md)\n" {
		t.Errorf("README: %q", got)
	}
}

// CRLF und BOM: Der Kopf kommt in die Datei, nicht davor; Zeilenenden und
// BOM bleiben, und validate findet den Titel.
func TestHeadKeepsLineEndingsAndBOM(t *testing.T) {
	crlf := func(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") }
	dir := gitRepo(t)
	write(t, dir, "docs/features/a.md", crlf("---\nfoo: 1\n---\n"+featureBody("A")))
	write(t, dir, "docs/features/b.md", crlf(featureBody("B")))
	write(t, dir, "docs/features/c.md", "\ufeff"+featureBody("C"))
	write(t, dir, "docs/features/d.md", "\ufeff---\nfoo: 1\n---\n"+featureBody("D"))
	write(t, dir, "docs/features/e.md", "\ufeff"+crlf("---\nid: x\n---\n"+featureBody("E")))
	commitAll(t, dir)
	migrate(t, dir)
	want := map[string]string{
		"docs/features/F-0001-a.md": crlf("---\nid: F-0001\nfoo: 1\n---\n" + featureBody("A")),
		"docs/features/F-0002-b.md": crlf("---\nid: F-0002\n---\n" + featureBody("B")),
		"docs/features/F-0003-c.md": "\ufeff---\nid: F-0003\n---\n" + featureBody("C"),
		"docs/features/F-0004-d.md": "\ufeff---\nid: F-0004\nfoo: 1\n---\n" + featureBody("D"),
		"docs/features/F-0005-e.md": "\ufeff" + crlf("---\nid: F-0005\n---\n"+featureBody("E")),
	}
	for rel, text := range want {
		if got := read(t, dir, rel); got != text {
			t.Errorf("%s:\n%q\nerwartet:\n%q", rel, got, text)
		}
	}
	for _, f := range objects.Scan(dir).Findings {
		if f.Kind == objects.Error {
			t.Errorf("Meldung: %s:%d %s", f.Path, f.Line, f.Message)
		}
	}
}

// Nur Dateien unter Versionskontrolle ändern sich: ignorierte Dateien und
// eingebettete fremde Repos bleiben, wie sie sind.
func TestOnlyTrackedFiles(t *testing.T) {
	dir := gitRepo(t)
	mention := "siehe docs/features/x.md\n"
	write(t, dir, "docs/features/x.md", featureBody("X"))
	write(t, dir, "notes.txt", mention)
	write(t, dir, ".gitignore", "*.log\nsub/\n")
	write(t, dir, "secret.log", mention)
	commitAll(t, dir)
	write(t, dir, "sub/r.txt", mention)
	gitIn(t, filepath.Join(dir, "sub"), "init", "-q", "-b", "main")
	commitAll(t, filepath.Join(dir, "sub"))
	migrate(t, dir)
	if got := read(t, dir, "notes.txt"); got != "siehe docs/features/F-0001-x.md\n" {
		t.Errorf("notes.txt: %q", got)
	}
	for _, rel := range []string{"secret.log", "sub/r.txt"} {
		if got := read(t, dir, rel); got != mention {
			t.Errorf("%s geändert: %q", rel, got)
		}
	}
}

// Ohne Git ändern sich nur Markdown-Dateien.
func TestWithoutGitOnlyMarkdown(t *testing.T) {
	dir := t.TempDir()
	mention := "siehe docs/features/x.md\n"
	write(t, dir, "docs/features/x.md", featureBody("X"))
	write(t, dir, "README.md", mention)
	write(t, dir, "notes.txt", mention)
	migrate(t, dir)
	if got := read(t, dir, "README.md"); got != "siehe docs/features/F-0001-x.md\n" {
		t.Errorf("README.md: %q", got)
	}
	if got := read(t, dir, "notes.txt"); got != mention {
		t.Errorf("notes.txt geändert: %q", got)
	}
}

// Pfade in Fehlermeldungen kommen ohne Steuerzeichen an.
func TestErrorsCleanPaths(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "docs/features/a\x1b[31m.md", featureBody("A"))
	// Das Ziel der Umbenennung ist schon belegt (hier durch einen Ordner).
	if err := os.MkdirAll(filepath.Join(dir, "docs", "features", "F-0001-a\x1b[31m.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := FeatureIDs(dir)
	if err == nil || !strings.Contains(err.Error(), "gibt es schon") {
		t.Fatalf("Fehler erwartet: %v", err)
	}
	if strings.ContainsRune(err.Error(), '\x1b') {
		t.Errorf("Steuerzeichen in der Meldung: %q", err.Error())
	}
}
