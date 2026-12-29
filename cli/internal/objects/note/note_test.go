package note_test

// Tests zum Objekttyp Eingangseintrag (Feature inbox, AC-01 bis AC-04, AC-11).

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LeonNonnast/leno_plugin/cli/internal/check"
	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	_ "github.com/LeonNonnast/leno_plugin/cli/internal/objects/all"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects/note"
)

var day = time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.invalid",
		"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.invalid", "GIT_CONFIG_GLOBAL=/dev/null")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// repo legt ein Git-Repo mit leerem Commit an; name ist der Ordnername.
func repo(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "commit", "-q", "--allow-empty", "-m", "init")
	return dir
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

// env liefert eine Umgebung mit eigenem HOME (und optional LENO_CONFIG).
func env(home, config string) func(string) string {
	return func(k string) string {
		switch k {
		case "HOME":
			return home
		case "LENO_CONFIG":
			return config
		}
		return ""
	}
}

func notes(ix *objects.Index) map[string]*objects.Object {
	out := map[string]*objects.Object{}
	for _, o := range ix.OfType(note.Type) {
		out[o.ID] = o
	}
	return out
}

func TestAddInRepo(t *testing.T) {
	dir := repo(t, "projekt")
	home := t.TempDir()
	a, err := note.Add(dir, note.AddOptions{Kind: "idee", About: "docs/features/x.md", Text: "Über Größen: Export\nzweite Zeile", Today: day, Getenv: env(home, "")})
	if err != nil {
		t.Fatal(err)
	}
	if a.Where != note.InRepo || a.Path != "docs/inbox/N-0001-ueber-groessen-export-zweite-zeile.md" {
		t.Fatalf("angelegt: %+v", a)
	}
	b, err := note.Add(dir, note.AddOptions{Kind: "fehler", From: "agent", About: "F-0003", Text: "!!!", Today: day, Getenv: env(home, "")})
	if err != nil || b.Path != "docs/inbox/N-0002-eintrag.md" {
		t.Fatalf("zweiter Eintrag: %+v %v", b, err)
	}
	ix := objects.Scan(dir)
	got := notes(ix)
	n1, n2 := got["N-0001"], got["N-0002"]
	if n1 == nil || n2 == nil {
		t.Fatalf("Einträge fehlen: %v", got)
	}
	f1, f2 := n1.Fields.(note.Fields), n2.Fields.(note.Fields)
	if n1.Status != "neu" || f1.Kind != "idee" || f1.From != "mensch" || f1.About != "docs/features/x.md" || f1.Date != "2026-12-10" ||
		f1.Text != "Über Größen: Export\nzweite Zeile" || n1.Title != "Über Größen: Export" || n1.Line != 10 {
		t.Errorf("N-0001: %+v %+v", n1, f1)
	}
	if f2.From != "agent" || f2.Kind != "fehler" {
		t.Errorf("N-0002: %+v", f2)
	}
	// Ein neuer Eintrag ist gültig bis auf Bezüge, die es nicht gibt (Hinweis).
	for _, f := range ix.Findings {
		if f.Kind == objects.Error {
			t.Errorf("unerwarteter Fehler: %s", f)
		}
	}
	// Nichts committet: leno legt nur die Datei an.
	if out := git(t, dir, "status", "--porcelain"); !strings.Contains(out, "?? docs/") {
		t.Errorf("git status: %q", out)
	}
	if n := strings.Count(git(t, dir, "log", "--oneline"), "\n"); n != 1 {
		t.Errorf("Commits: %d", n)
	}
}

func TestAddRejects(t *testing.T) {
	dir := repo(t, "projekt")
	for _, o := range []note.AddOptions{
		{Kind: "wunsch", About: "mod", Text: "x"},
		{Kind: "idee", About: "mod", From: "roboter", Text: "x"},
		{Kind: "idee", About: "", Text: "x"},
		{Kind: "idee", About: "mod", Text: "   "},
		{Kind: "idee", About: `a'b"c`, Text: "x"},
	} {
		o.Getenv = env(t.TempDir(), "")
		if _, err := note.Add(dir, o); err == nil {
			t.Errorf("%+v: angelegt, erwartet Ablehnung", o)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "docs")); err == nil {
		t.Error("Ablage angelegt, obwohl nichts angelegt werden durfte")
	}
}

func TestSlug(t *testing.T) {
	for in, want := range map[string]string{
		"Äpfel & Öl – schnell!":    "aepfel-oel-schnell",
		"!!! ???":                  "eintrag",
		strings.Repeat("abc ", 20): "abc-abc-abc-abc-abc-abc-abc-abc-abc-abc",
		"Leno validate: Zeile 3":   "leno-validate-zeile-3",
		"Den Ort des Marketplace-Repos für Feedback zum Plugin": "den-ort-des-marketplace-repos-fuer",
		strings.Repeat("x", 50):                                 strings.Repeat("x", 40),
	} {
		if got := note.Slug(in); got != want || len(got) > note.SlugMax {
			t.Errorf("Slug(%q) = %q, erwartet %q", in, got, want)
		}
	}
}

func TestIsPlugin(t *testing.T) {
	for about, want := range map[string]bool{
		"mod": true, "leno": true, "leno validate": true, "leno note add": true, "leno-intent": true, "leno-guide": true,
		"docs/x.md": false, "F-0003": false, "add-object-type": false, "leno validate docs/x.md": false, "lenox": false,
	} {
		if got := note.IsPlugin(about); got != want {
			t.Errorf("IsPlugin(%q) = %v", about, got)
		}
	}
}

func TestValidate(t *testing.T) {
	dir := repo(t, "projekt")
	head := func(id, kind, from, about, status, result string) string {
		return "---\nid: " + id + "\nkind: " + kind + "\nfrom: " + from + "\nabout: " + about + "\nstatus: " + status +
			"\ndate: 2026-12-10\nresult: " + result + "\n---\nText.\n"
	}
	write(t, dir, "docs/features/F-0001-x.md", "---\nid: F-0001\n---\n# Feature: X\n\n## Verhalten und Nutzen\nx\n\n## Akzeptanzkriterien\n- AC-01: x\n")
	write(t, dir, "docs/inbox/N-0001-gut.md", head("N-0001", "idee", "mensch", "F-0001", "übernommen", "F-0001"))
	write(t, dir, "docs/inbox/N-0002-art.md", head("N-0002", "wunsch", "mensch", "mod", "neu", ""))
	write(t, dir, "docs/inbox/N-0003-status.md", head("N-0003", "idee", "mensch", "mod", "offen", ""))
	write(t, dir, "docs/inbox/N-0004-bezug.md", head("N-0004", "idee", "mensch", "", "neu", ""))
	write(t, dir, "docs/inbox/N-0005-uebernommen.md", head("N-0005", "idee", "mensch", "mod", "übernommen", ""))
	write(t, dir, "docs/inbox/N-0006-erledigt.md", head("N-0006", "fehler", "agent", "mod", "erledigt", ""))
	write(t, dir, "docs/inbox/N-0007-verworfen.md", head("N-0007", "idee", "mensch", "mod", "verworfen", ""))
	write(t, dir, "docs/inbox/N-0008-Gross.md", head("N-0008", "idee", "mensch", "mod", "neu", ""))
	write(t, dir, "docs/inbox/N-0009-fehlt.md", head("N-0009", "idee", "mensch", "I-0042", "neu", ""))
	ix := objects.Scan(dir)
	want := map[string]string{
		"docs/inbox/N-0002-art.md:3":         "Art „wunsch“ ist unbekannt",
		"docs/inbox/N-0003-status.md:6":      "Status „offen“ ist unbekannt",
		"docs/inbox/N-0004-bezug.md:5":       "Bezug fehlt",
		"docs/inbox/N-0005-uebernommen.md:6": "Status „übernommen“ ohne Ergebnis",
		"docs/inbox/N-0006-erledigt.md:6":    "Status „erledigt“ ohne Ergebnis",
		"docs/inbox/N-0007-verworfen.md:6":   "Status „verworfen“ ohne Grund",
		"docs/inbox/N-0008-Gross.md:1":       "der Slug besteht nur aus a-z, Ziffern und Bindestrichen",
		"docs/inbox/N-0009-fehlt.md:5":       "Bezug „I-0042“ gibt es im Repo nicht",
	}
	for at, msg := range want {
		found := false
		for _, f := range ix.Findings {
			if f.String() != "" && strings.HasPrefix(f.String(), at+": ") && strings.Contains(f.Message, msg) {
				found = true
			}
		}
		if !found {
			t.Errorf("Meldung %s „%s“ fehlt; da: %v", at, msg, ix.Findings)
		}
	}
	for _, f := range ix.Findings {
		if strings.HasPrefix(f.Path, "docs/inbox/N-0001") {
			t.Errorf("gültiger Eintrag mit Meldung: %s", f)
		}
	}
	rel := false
	for _, r := range ix.Relations {
		if r.From == "note:N-0001" && r.To == "feature:F-0001" && r.Kind == objects.References {
			rel = true
		}
	}
	if !rel {
		t.Errorf("Beziehung note:N-0001 → feature:F-0001 fehlt: %v", ix.Relations)
	}
}

func TestInboxDirOutsideRepo(t *testing.T) {
	for _, bad := range []string{"/tmp/inbox", "../inbox", "docs/../../x"} {
		dir := repo(t, "projekt")
		write(t, dir, "leno.yaml", "mode: strict\ninbox_dir: "+bad+"\n")
		ix := objects.Scan(dir)
		found := false
		for _, f := range ix.Findings {
			if f.Path == "leno.yaml" && f.Line == 2 && f.Kind == objects.Error && strings.Contains(f.Message, "inbox_dir") {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: keine Meldung zu inbox_dir mit Zeile: %v", bad, ix.Findings)
		}
		if _, err := note.Add(dir, note.AddOptions{Kind: "idee", About: "README.md", Text: "x", Getenv: env(t.TempDir(), "")}); err == nil || !strings.Contains(err.Error(), "inbox_dir") {
			t.Errorf("%s: Add legt trotzdem an (%v)", bad, err)
		}
	}
}

func TestInboxDirFromConfig(t *testing.T) {
	dir := repo(t, "projekt")
	write(t, dir, "leno.yaml", "inbox_dir: notes/eingang\n")
	a, err := note.Add(dir, note.AddOptions{Kind: "idee", About: "README.md", Text: "Hallo", Getenv: env(t.TempDir(), "")})
	if err != nil || a.Path != "notes/eingang/N-0001-hallo.md" {
		t.Fatalf("%+v %v", a, err)
	}
	if notes(objects.Scan(dir))["N-0001"] == nil {
		t.Error("Eintrag in inbox_dir nicht erkannt")
	}
}

func TestIDNotReused(t *testing.T) {
	dir := repo(t, "projekt")
	a, err := note.Add(dir, note.AddOptions{Kind: "idee", About: "README.md", Text: "eins", Getenv: env(t.TempDir(), "")})
	if err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "eins")
	git(t, dir, "rm", "-q", a.Path)
	git(t, dir, "commit", "-q", "-m", "weg")
	b, err := note.Add(dir, note.AddOptions{Kind: "idee", About: "README.md", Text: "zwei", Getenv: env(t.TempDir(), "")})
	if err != nil || b.ID != "N-0002" {
		t.Fatalf("Kennung eines gelöschten Eintrags neu vergeben: %+v %v", b, err)
	}
}

// marketplaceRepo legt einen Klon des Marketplace-Repos an (Manifest und Leno Guide).
func marketplaceRepo(t *testing.T) string {
	t.Helper()
	m := repo(t, "my-plugins")
	write(t, m, ".claude-plugin/marketplace.json", "{}\n")
	write(t, m, "leno-guide/skills/leno-cli/SKILL.md", "---\nname: leno-cli\n---\n")
	git(t, m, "add", "-A")
	git(t, m, "commit", "-q", "-m", "marketplace")
	return m
}

func TestPluginFeedbackToMarketplace(t *testing.T) {
	m := marketplaceRepo(t)
	headBefore := git(t, m, "rev-parse", "HEAD")
	home := t.TempDir()
	cfg := filepath.Join(home, "config.yaml")
	write(t, home, "config.yaml", "marketplace: "+m+"\n")
	src := repo(t, "kunde-alpha")
	git(t, src, "remote", "add", "origin", "git@example.invalid:firma/kunden-portal.git")
	a, err := note.Add(src, note.AddOptions{Kind: "feedback", From: "agent", About: "leno validate", Text: "Die Meldung nennt keine Zeile.", Today: day, Getenv: env(home, cfg)})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(m, "docs", "inbox", "N-0001-die-meldung-nennt-keine-zeile.md")
	if a.Where != note.InMarketplace || a.Path != want {
		t.Fatalf("angelegt: %+v, erwartet %s", a, want)
	}
	// Nur die Datei: kein Commit im Marketplace-Repo, nichts im Ausgangsrepo.
	if git(t, m, "rev-parse", "HEAD") != headBefore {
		t.Error("im Marketplace-Repo wurde committet")
	}
	if out := git(t, m, "status", "--porcelain"); out != "?? docs/\n" {
		t.Errorf("Marketplace-Repo: %q", out)
	}
	if out := git(t, src, "status", "--porcelain"); out != "" {
		t.Errorf("Ausgangsrepo verändert: %q", out)
	}
	// Ein Skill des Leno Guide ist ebenfalls Feedback zum Plugin.
	b, err := note.Add(src, note.AddOptions{Kind: "idee", About: "leno-intent", Text: "Beispiel für covers fehlt.", Getenv: env(home, cfg)})
	if err != nil || b.Where != note.InMarketplace || b.ID != "N-0002" {
		t.Fatalf("Skill: %+v %v", b, err)
	}
}

func TestPluginFeedbackWithoutClone(t *testing.T) {
	home := t.TempDir()
	src := repo(t, "kunde-alpha")
	// marketplace: nennt einen Ordner, den es nicht gibt: wie ohne Klon.
	cfg := filepath.Join(home, "config.yaml")
	write(t, home, "config.yaml", "marketplace: ~/gibt-es-nicht\n")
	a, err := note.Add(src, note.AddOptions{Kind: "fehler", About: "mod", Text: "Reiter bleibt leer.", Getenv: env(home, cfg)})
	if err != nil {
		t.Fatal(err)
	}
	if a.Where != note.InHome || a.Path != filepath.Join(home, ".leno", "inbox", "N-0001-reiter-bleibt-leer.md") {
		t.Fatalf("angelegt: %+v", a)
	}
	if out := git(t, src, "status", "--porcelain"); out != "" {
		t.Errorf("Ausgangsrepo verändert: %q", out)
	}
}

func TestPluginFeedbackKeepsProjectPrivate(t *testing.T) {
	home := t.TempDir()
	src := repo(t, "kunde-alpha")
	git(t, src, "remote", "add", "origin", "https://example.invalid/firma/kunden-portal.git")
	for text, want := range map[string]string{
		"Im Kunden-Portal hakt die Meldung": "„Kunden-Portal“ (Name des Remotes) in Zeile 1, Zeichen 4",
		"Zeile eins\nOrdner kunde-alpha":    "„kunde-alpha“ (Ordnername des Repos) in Zeile 2, Zeichen 8",
		"Pfad " + src + "/docs":             "(Pfad des Repos)",
	} {
		_, err := note.Add(src, note.AddOptions{Kind: "feedback", About: "leno validate", Text: text, Getenv: env(home, "")})
		if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "Nichts angelegt") {
			t.Errorf("%q: %v, erwartet %s", text, err, want)
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".leno")); err == nil {
		t.Error("trotz Ablehnung etwas angelegt")
	}
	// Im Wort enthalten zählt nicht („alpha“ ≠ „kunde-alpha“).
	if _, err := note.Add(src, note.AddOptions{Kind: "feedback", About: "mod", Text: "alpha und portal sind Wörter", Getenv: env(home, "")}); err != nil {
		t.Errorf("allgemeiner Text abgelehnt: %v", err)
	}
}

// Schreibweisen, Eigentümer im Remote und Pfade im Repo (Review zu I-0014).
func TestPluginFeedbackPrivateVariants(t *testing.T) {
	home := t.TempDir()
	src := repo(t, "kunde-acme")
	git(t, src, "remote", "add", "origin", "git@git.acme.example:acme/geheim-repo.git")
	write(t, src, "src/intern/foo.go", "package intern\n")
	write(t, src, "vertrag.go", "package x\n")
	git(t, src, "add", "-A")
	git(t, src, "commit", "-q", "-m", "code")
	for text, want := range map[string]string{
		"Im Geheim_Repo klappt X nicht":                         "„Geheim_Repo“ (Name des Remotes) in Zeile 1, Zeichen 4",
		"Im GEHEIM REPO klappt X nicht":                         "„GEHEIM REPO“ (Name des Remotes)",
		"Firma ACME hat Problem":                                "„ACME“ (Eigentümer oder Projekt im Remote) in Zeile 1, Zeichen 7",
		"Push nach git.acme.example hängt":                      "(Host des Remotes)",
		"Kunde.Acme hat Problem":                                "(Ordnername des Repos)",
		"Meldung unklar in (src/other/x.go)":                    "",
		"Meldung unklar bei ./src/intern/foo.go.":               "„src/intern/foo.go“ (Pfad oder Datei im Repo) in Zeile 1, Zeichen 22",
		"Fehler in Vertrag.go":                                  "„Vertrag.go“ (Pfad oder Datei im Repo)",
		"leno note add legt docs/inbox/ und leno.yaml nicht an": "",
		// Mit Zeilen- und Spaltenangabe, wie leno validate sie ausgibt.
		"Fehler bei vertrag.go:3":                      "„vertrag.go:3“ (Pfad oder Datei im Repo)",
		"Fehler bei src/intern/foo.go:12:5":            "„src/intern/foo.go:12:5“ (Pfad oder Datei im Repo)",
		"Meldung (src/intern:3) unklar":                "„src/intern:3“ (Pfad oder Datei im Repo)",
		"Siehe vertrag.go#L4.":                         "„vertrag.go#L4“ (Pfad oder Datei im Repo)",
		"Pfad src\\intern\\foo.go klappt nicht":        "(Pfad oder Datei im Repo)",
		"Fehler in anderes/modul/vertrag.go:7":         "„anderes/modul/vertrag.go:7“ (Pfad oder Datei im Repo)",
		"leno validate meldet in docs/inbox:12 nichts": "",
	} {
		_, err := note.Add(src, note.AddOptions{Kind: "feedback", About: "leno validate", Text: text, Getenv: env(home, "")})
		if want == "" {
			if err != nil {
				t.Errorf("%q: abgelehnt: %v", text, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "Nichts angelegt") {
			t.Errorf("%q: %v, erwartet %s", text, err, want)
		}
	}
	// Bekannte Git-Hosts verraten nichts: github.com darf genannt werden.
	other := repo(t, "projekt")
	git(t, other, "remote", "add", "origin", "https://github.com/acme/web-shop.git")
	if _, err := note.Add(other, note.AddOptions{Kind: "feedback", About: "mod", Text: "Remote auf github.com wird nicht erkannt", Getenv: env(home, "")}); err != nil {
		t.Errorf("github.com abgelehnt: %v", err)
	}
	if _, err := note.Add(other, note.AddOptions{Kind: "feedback", About: "mod", Text: "Bei Acme bricht es ab", Getenv: env(home, "")}); err == nil {
		t.Error("Eigentümer aus https-Remote nicht erkannt")
	}
}

// Ein Eingang, der über einen Link aus dem Repo hinauszeigt, nimmt nichts an.
func TestInboxSymlinkOutside(t *testing.T) {
	dir := repo(t, "projekt")
	outside := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "docs", "inbox")); err != nil {
		t.Skip("keine Links:", err)
	}
	_, err := note.Add(dir, note.AddOptions{Kind: "idee", About: "x", Text: "symlink", Getenv: env(t.TempDir(), "")})
	if err == nil || !strings.Contains(err.Error(), "Nichts angelegt") {
		t.Fatalf("angelegt trotz Link nach außen: %v", err)
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 0 {
		t.Errorf("außerhalb angelegt: %v", entries)
	}
}

// Mit inbox_dir zählen auch Einträge in der Ablage nach Konvention (docs/inbox) mit.
func TestIDCountsConventionDir(t *testing.T) {
	dir := repo(t, "projekt")
	write(t, dir, "leno.yaml", "inbox_dir: notes\n")
	write(t, dir, "docs/inbox/N-0001-alt.md", "---\nid: N-0001\nkind: idee\nfrom: mensch\nabout: x\nstatus: neu\ndate: 2026-12-10\nresult:\n---\nalt\n")
	a, err := note.Add(dir, note.AddOptions{Kind: "idee", About: "x", Text: "neu", Getenv: env(t.TempDir(), "")})
	if err != nil || a.ID != "N-0002" || a.Path != "notes/N-0002-neu.md" {
		t.Fatalf("%+v %v", a, err)
	}
	for _, f := range objects.Scan(dir).Findings {
		if f.Kind == objects.Error {
			t.Errorf("Fehler nach dem Anlegen: %s", f)
		}
	}
}

// Gleichzeitige Aufrufe vergeben nie dieselbe Kennung.
func TestAddConcurrent(t *testing.T) {
	dir := repo(t, "projekt")
	const n = 12
	ids := make(chan string, n)
	errs := make(chan error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			a, err := note.Add(dir, note.AddOptions{Kind: "idee", About: "x", Text: fmt.Sprintf("Text %d", i), Getenv: env(t.TempDir(), "")})
			if err != nil {
				errs <- err
				return
			}
			ids <- a.ID
		}(i)
	}
	wg.Wait()
	close(ids)
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	seen := map[string]bool{}
	for id := range ids {
		if seen[id] {
			t.Errorf("Kennung %s doppelt vergeben", id)
		}
		seen[id] = true
	}
	entries, _ := os.ReadDir(filepath.Join(dir, "docs", "inbox"))
	if len(entries) != n {
		t.Errorf("%d Dateien im Eingang (Sperrdateien übrig?), erwartet %d", len(entries), n)
	}
}

func TestMarketplaceItself(t *testing.T) {
	m := marketplaceRepo(t)
	a, err := note.Add(m, note.AddOptions{Kind: "feedback", About: "leno validate", Text: "my-plugins darf genannt werden.", Getenv: env(t.TempDir(), "")})
	if err != nil || a.Where != note.InRepo || a.Path != "docs/inbox/N-0001-my-plugins-darf-genannt-werden.md" {
		t.Fatalf("%+v %v", a, err)
	}
	// Ein Worktree des Marketplace-Repos, auf das marketplace: zeigt, ist dasselbe Repo.
	wt := filepath.Join(t.TempDir(), "wt")
	git(t, m, "worktree", "add", "-q", "-b", "x", wt)
	home := t.TempDir()
	write(t, home, "c.yaml", "marketplace: "+m+"\n")
	b, err := note.Add(wt, note.AddOptions{Kind: "idee", About: "mod", Text: "Im Worktree", Getenv: env(home, filepath.Join(home, "c.yaml"))})
	if err != nil || b.Where != note.InRepo {
		t.Fatalf("Worktree: %+v %v", b, err)
	}
}

func TestInboxIsPlanning(t *testing.T) {
	cfg, err := intent.ParseConfig("")
	if err != nil {
		t.Fatal(err)
	}
	if !check.Planning("docs/inbox/N-0001-x.md", cfg) {
		t.Error("Eintrag im Eingang ist keine Planungsdatei")
	}
	bad, _ := intent.ParseConfig("inbox_dir: ../x\n")
	if bad == nil || bad.InboxProblem == "" || check.Planning("docs/inbox/N-0001-x.md", bad) {
		t.Errorf("ungültiges inbox_dir: %+v", bad)
	}
}
