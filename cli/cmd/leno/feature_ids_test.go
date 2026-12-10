package main

// Feature-Kennungen (Feature feature-ids): leno new feature vergibt die
// nächste freie Kennung über alle Branches und nie die eines gelöschten
// Features (AC-01, AC-11); leno migrate feature-ids stellt ein Repo um
// (AC-05, AC-06).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const plainFeature = "# Feature: %s\n\n## Verhalten und Nutzen\nx\n\n## Akzeptanzkriterien\n- AC-01: y\n- AC-02: z\n"

func featureText(title string) string { return strings.Replace(plainFeature, "%s", title, 1) }

func TestNewFeatureCountsBranchesAndDeleted(t *testing.T) {
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	write(t, dir, "docs/features/F-0001-a.md", "---\nid: F-0001\n---\n"+featureText("A"))
	write(t, dir, "docs/features/F-0002-b.md", "---\nid: F-0002\n---\n"+featureText("B"))
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "a, b")
	// Ein anderer Branch hat F-0003, noch nicht zusammengeführt.
	gitIn(t, dir, "checkout", "-q", "-b", "other")
	write(t, dir, "docs/features/F-0003-c.md", "---\nid: F-0003\n---\n"+featureText("C"))
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "c")
	gitIn(t, dir, "checkout", "-q", "main")
	// F-0002 wird gelöscht; F-0004 gab es nur kurz und ist ebenfalls weg.
	write(t, dir, "docs/features/F-0004-d.md", "---\nid: F-0004\n---\n"+featureText("D"))
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "d")
	gitIn(t, dir, "rm", "-q", "docs/features/F-0004-d.md", "docs/features/F-0002-b.md")
	gitIn(t, dir, "commit", "-q", "-m", "weg")

	code, out, errOut := call("--root", dir, "new", "feature", "--title", "Neu", "--slug", "neu")
	if code != 0 || out != "docs/features/F-0005-neu.md\n" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "docs", "features", "F-0005-neu.md"))
	if !strings.HasPrefix(string(b), "---\nid: F-0005\n---\n# Feature: Neu\n") {
		t.Errorf("Kopf fehlt:\n%s", b)
	}
	if code, out, _ := call("--root", dir, "validate"); code != 0 || strings.Contains(out, "Kennung") {
		t.Errorf("validate: %d\n%s", code, out)
	}
}

// migrateRepo ist ein Repo ohne Kennungen mit allen Arten von Verweisen.
func migrateRepo(t *testing.T) string {
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	write(t, dir, "docs/features/export.md", featureText("Export")+"\nSiehe [Import](import.md#ablauf).\n")
	write(t, dir, "docs/features/import.md", featureText("Import"))
	write(t, dir, "docs/features/F-0007-alt.md", featureText("Alt"))
	write(t, dir, "docs/intents/I-0001-export.md", "---\nid: I-0001\ntype: feature\ntitle: Export\nstatus: in_progress\nfeature: export   # Name des Features\ntasks:\n  - id: T1\n    title: x\n    status: done\n    covers: [AC-01]\n---\n\nZu [export](../features/export.md).\n")
	write(t, dir, "README.md", "Features: [Export](docs/features/export.md), [Import](/docs/features/import.md).\n\n```\nlink [x](docs/features/export.md)\n```\n\nPfad `docs/features/export.md`, aber nicht docs/features/export.md.bak oder my-docs/features/export.md.\n")
	write(t, dir, ".agents/skills/x/SKILL.md", "[Export](../../../docs/features/export.md)\n")
	write(t, dir, "hooks/hooks.json", "{\"description\": \"siehe docs/features/import.md\"}\n")
	write(t, dir, "cli/testdata/docs/features/export.md", "bleibt\n")
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "start")
	return dir
}

func TestMigrateFeatureIDsPreviewChangesNothing(t *testing.T) {
	dir := migrateRepo(t)
	before := snapshot(t, dir)
	code, out, errOut := call("--root", dir, "migrate", "feature-ids")
	if code != 0 {
		t.Fatalf("code=%d %s", code, errOut)
	}
	for _, want := range []string{
		"Vorschau – noch nichts geändert.",
		"F-0007  docs/features/F-0007-alt.md  (Kopf ergänzt)",
		"docs/features/export.md → F-0008-export.md",
		"docs/features/import.md → F-0009-import.md",
		"docs/intents/I-0001-export.md:6",
		"+ feature: F-0008   # Name des Features",
		"leno migrate feature-ids --yes",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("%q fehlt:\n%s", want, out)
		}
	}
	if after := snapshot(t, dir); after != before {
		t.Error("Vorschau hat Dateien geändert")
	}
}

func TestMigrateFeatureIDsApply(t *testing.T) {
	dir := migrateRepo(t)
	code, out, errOut := call("--root", dir, "migrate", "feature-ids", "--yes")
	if code != 0 {
		t.Fatalf("code=%d\n%s\n%s", code, out, errOut)
	}
	read := func(rel string) string {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		return string(b)
	}
	for rel, want := range map[string][]string{
		"docs/features/F-0008-export.md":       {"---\nid: F-0008\n---\n# Feature: Export", "[Import](F-0009-import.md#ablauf)"},
		"docs/features/F-0009-import.md":       {"---\nid: F-0009\n---\n"},
		"docs/features/F-0007-alt.md":          {"---\nid: F-0007\n---\n"},
		"docs/intents/I-0001-export.md":        {"feature: F-0008   # Name des Features", "[export](../features/F-0008-export.md)"},
		"README.md":                            {"[Export](docs/features/F-0008-export.md)", "[Import](/docs/features/F-0009-import.md)", "link [x](docs/features/export.md)", "Pfad `docs/features/F-0008-export.md`", "docs/features/export.md.bak", "my-docs/features/export.md"},
		".agents/skills/x/SKILL.md":            {"(../../../docs/features/F-0008-export.md)"},
		"hooks/hooks.json":                     {"siehe docs/features/F-0009-import.md"},
		"cli/testdata/docs/features/export.md": {"bleibt"},
	} {
		got := read(rel)
		for _, w := range want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: %q fehlt:\n%s", rel, w, got)
			}
		}
	}
	for _, gone := range []string{"docs/features/export.md", "docs/features/import.md"} {
		if _, err := os.Stat(filepath.Join(dir, gone)); err == nil {
			t.Errorf("%s gibt es noch", gone)
		}
	}
	if code, out, _ := call("--root", dir, "validate"); code != 0 {
		t.Errorf("validate nach der Umstellung: %d\n%s", code, out)
	}
	// Ein zweiter Aufruf ändert nichts.
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "umgestellt")
	before := snapshot(t, dir)
	code, out, _ = call("--root", dir, "migrate", "feature-ids", "--yes")
	if code != 0 || !strings.Contains(out, "Nichts zu tun") || snapshot(t, dir) != before {
		t.Errorf("zweiter Aufruf: %d\n%s", code, out)
	}
	// leno intent new --feature nimmt Kennung oder Namen und schreibt die Kennung.
	for _, ref := range []string{"import", "F-0009"} {
		code, out, errOut := call("--root", dir, "intent", "new", "Import "+ref, "--feature", ref, "--no-branch")
		if code != 0 {
			t.Fatalf("intent new --feature %s: %d %s %s", ref, code, out, errOut)
		}
	}
	m, _ := filepath.Glob(filepath.Join(dir, "docs", "intents", "I-000[23]-*.md"))
	for _, p := range m {
		if b, _ := os.ReadFile(p); !strings.Contains(string(b), "\nfeature: F-0009 ") {
			t.Errorf("%s:\n%s", p, b)
		}
	}
	if len(m) != 2 {
		t.Errorf("Intents: %v", m)
	}
}

func TestMigrateFeatureIDsRefusesDirtyRepo(t *testing.T) {
	dir := migrateRepo(t)
	write(t, dir, "notiz.txt", "offen\n")
	code, _, errOut := call("--root", dir, "migrate", "feature-ids", "--yes")
	if code != 1 || !strings.Contains(errOut, "offene Änderungen") {
		t.Fatalf("code=%d %s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(dir, "docs", "features", "export.md")); err != nil {
		t.Error("trotz Abbruch umgestellt")
	}
	if code, _, _ := call("--root", dir, "migrate"); code != 2 {
		t.Error("ohne Art: Aufruf falsch")
	}
}

// Übergang: Ohne Kennungen sind fehlende Kennungen Hinweise und der Name in
// feature: gültig; nach der Umstellung ist der Name ein Fehler.
func TestValidateTransition(t *testing.T) {
	dir := migrateRepo(t)
	os.Remove(filepath.Join(dir, "docs", "features", "F-0007-alt.md"))
	code, out, _ := call("--root", dir, "validate")
	if code != 0 || !strings.Contains(out, "docs/features/export.md:1: Feature ohne Kennung") {
		t.Fatalf("vor der Umstellung: %d\n%s", code, out)
	}
	write(t, dir, "docs/features/F-0001-neu.md", "---\nid: F-0001\n---\n"+featureText("Neu"))
	code, out, _ = call("--root", dir, "validate")
	if code != 1 || !strings.Contains(out, "docs/features/export.md:1: Kennung fehlt im Kopf") {
		t.Fatalf("nach der ersten Kennung: %d\n%s", code, out)
	}
}

func snapshot(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			if d != nil && d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		raw, _ := os.ReadFile(p)
		b.WriteString(p + "\n" + string(raw) + "\n")
		return nil
	})
	return b.String()
}
