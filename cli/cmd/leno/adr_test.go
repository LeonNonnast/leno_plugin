package main

// leno adr accept (Feature work-progress, AC-04 und AC-06): ändert nur die
// Statuszeile, prüft danach, lässt die Datei bei jedem Abbruch unverändert.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// adrRepo legt ein Repo ohne Git mit den angegebenen ADR-Dateien an.
func adrRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "docs", "adr"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, "docs", "adr", name), []byte(text), 0o640); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func readADR(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "docs", "adr", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestAdrAcceptChangesOnlyTheStatusLine(t *testing.T) {
	before := "# ADR-0003 – Erkennen\r\n\r\nEntscheidungsstatus: vorgeschlagen (Agent) · Datum: 2026-12-10\r\n\r\n## Entscheidungsfrage und Kontext\r\nStatus: bleibt, weil nur die erste Statuszeile zählt.\r\n"
	dir := adrRepo(t, map[string]string{"ADR-0003-detect.md": before})
	code, out, errOut := call("--root", dir, "adr", "accept", "ADR-0003")
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q out=%q", code, errOut, out)
	}
	want := strings.Replace(before, "vorgeschlagen (Agent) ·", "angenommen ·", 1)
	if got := readADR(t, dir, "ADR-0003-detect.md"); got != want {
		t.Errorf("Datei:\n%q\nerwartet:\n%q", got, want)
	}
	if !strings.Contains(out, "ADR-0003 angenommen: Statuszeile docs/adr/ADR-0003-detect.md:3 von „vorgeschlagen“ auf „angenommen“ gesetzt") ||
		!strings.Contains(out, "Prüfung: keine Meldungen.") {
		t.Errorf("Ausgabe:\n%s", out)
	}
	info, _ := os.Stat(filepath.Join(dir, "docs", "adr", "ADR-0003-detect.md"))
	if info.Mode().Perm() != 0o640 {
		t.Errorf("Rechte geändert: %v", info.Mode().Perm())
	}
	// Danach liest leno den neuen Status.
	if _, list, _ := call("--root", dir, "objects", "--type", "adr"); !strings.Contains(list, "[angenommen]") {
		t.Errorf("objects:\n%s", list)
	}
	// Zweimal annehmen ändert nichts mehr.
	code, out, _ = call("--root", dir, "adr", "accept", "adr-0003")
	if code != 0 || !strings.Contains(out, "ADR-0003 ist schon angenommen; nichts geändert.") {
		t.Errorf("code=%d out=%q", code, out)
	}
	if got := readADR(t, dir, "ADR-0003-detect.md"); got != want {
		t.Errorf("zweiter Aufruf hat die Datei geändert:\n%q", got)
	}
}

func TestAdrAcceptReportsFindings(t *testing.T) {
	dir := adrRepo(t, map[string]string{"ADR-0007-x.md": "Status: vorgeschlagen\n\nOhne Titel.\n"})
	code, out, _ := call("--root", dir, "adr", "accept", "ADR-0007")
	if code != 0 {
		t.Fatalf("code=%d out=%q", code, out)
	}
	if got := readADR(t, dir, "ADR-0007-x.md"); got != "Status: angenommen\n\nOhne Titel.\n" {
		t.Errorf("Datei: %q", got)
	}
	if !strings.Contains(out, "Prüfung: 1 Meldung(en).\ndocs/adr/ADR-0007-x.md: Titel fehlt") {
		t.Errorf("Ausgabe:\n%s", out)
	}
}

func TestAdrAcceptKeepsBOMOnFirstLine(t *testing.T) {
	before := "\ufeffStatus: vorgeschlagen · Datum: 2026-12-10\r\n\r\nOhne Titel.\r\n"
	dir := adrRepo(t, map[string]string{"ADR-0002-b.md": before})
	code, out, errOut := call("--root", dir, "adr", "accept", "ADR-0002")
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q out=%q", code, errOut, out)
	}
	want := "\ufeffStatus: angenommen · Datum: 2026-12-10\r\n\r\nOhne Titel.\r\n"
	if got := readADR(t, dir, "ADR-0002-b.md"); got != want {
		t.Errorf("Datei:\n%q\nerwartet:\n%q", got, want)
	}
}

// Leser und accept meinen dieselbe Zeile: Prosa mit „Entscheidungsstatus“ oder
// „Status :“ vor der Statuszeile zählt für beide nicht.
func TestAdrAcceptUsesTheLineTheReaderShows(t *testing.T) {
	before := "# ADR-0004 – D\n\nEntscheidungsstatus wird unten gesetzt.\nStatus : x\nEntscheidungsstatus: vorgeschlagen · Datum: 2026-12-10\n"
	dir := adrRepo(t, map[string]string{"ADR-0004-d.md": before})
	if _, list, _ := call("--root", dir, "objects", "--type", "adr"); !strings.Contains(list, "[vorgeschlagen]") {
		t.Fatalf("objects:\n%s", list)
	}
	code, out, errOut := call("--root", dir, "adr", "accept", "ADR-0004")
	if code != 0 || !strings.Contains(out, "ADR-0004-d.md:5") {
		t.Fatalf("code=%d err=%q out=%q", code, errOut, out)
	}
	if got := readADR(t, dir, "ADR-0004-d.md"); got != strings.Replace(before, ": vorgeschlagen", ": angenommen", 1) {
		t.Errorf("Datei: %q", got)
	}
	// Ohne lesbare Statuszeile nennen beide dieselbe Zeile.
	dir = adrRepo(t, map[string]string{"ADR-0005-e.md": "# ADR-0005 – E\n\nEntscheidungsstatus vorgeschlagen\n"})
	if _, list, _ := call("--root", dir, "objects"); !strings.Contains(list, "ADR-0005-e.md:3") || !strings.Contains(list, "keine lesbare Statuszeile") {
		t.Errorf("Prüfung nennt die Zeile nicht:\n%s", list)
	}
}

// Statuszeilen in Code-Blöcken und HTML-Kommentaren sind Beispieltext: Weder
// die Liste noch accept treffen sie.
func TestAdrStatusIgnoresCodeBlocksAndComments(t *testing.T) {
	rejected := "# ADR-0008 – F\n\n```markdown\nStatus: vorgeschlagen\n```\n<!--\nStatus: vorgeschlagen\n-->\nEntscheidungsstatus: abgelehnt · Datum: 2026-12-10\n"
	accepted := "# ADR-0009 – G\n\n~~~\nStatus: angenommen\n~~~\n<!-- Status: angenommen -->\nEntscheidungsstatus: vorgeschlagen · Datum: 2026-12-10\n"
	dir := adrRepo(t, map[string]string{"ADR-0008-f.md": rejected, "ADR-0009-g.md": accepted})
	_, list, _ := call("--root", dir, "objects", "--type", "adr")
	if !strings.Contains(list, "[abgelehnt]") || !strings.Contains(list, "[vorgeschlagen]") || strings.Contains(list, "[angenommen]") {
		t.Fatalf("objects:\n%s", list)
	}
	code, out, errOut := call("--root", dir, "adr", "accept", "ADR-0008")
	if code == 0 || !strings.Contains(errOut, "ADR-0008-f.md:9") || !strings.Contains(errOut, "„abgelehnt“") {
		t.Errorf("code=%d err=%q out=%q", code, errOut, out)
	}
	if got := readADR(t, dir, "ADR-0008-f.md"); got != rejected {
		t.Errorf("abgelehnter ADR geändert: %q", got)
	}
	code, out, errOut = call("--root", dir, "adr", "accept", "ADR-0009")
	if code != 0 || !strings.Contains(out, "ADR-0009-g.md:7") {
		t.Fatalf("code=%d err=%q out=%q", code, errOut, out)
	}
	if got := readADR(t, dir, "ADR-0009-g.md"); got != strings.Replace(accepted, ": vorgeschlagen", ": angenommen", 1) {
		t.Errorf("Datei: %q", got)
	}
}

func TestAdrAcceptAbortsWithoutChange(t *testing.T) {
	cases := []struct {
		name, file, text, id, want string
	}{
		{"abgelehnt", "ADR-0001-a.md", "# ADR-0001 – A\n\nEntscheidungsstatus: abgelehnt · Datum: 2026-12-10\n", "ADR-0001",
			"docs/adr/ADR-0001-a.md:3: ADR-0001 ist „abgelehnt“; annehmen geht nur bei „vorgeschlagen“"},
		{"ersetzt", "ADR-0001-a.md", "# ADR-0001 – A\n\nEntscheidungsstatus: ersetzt durch ADR-0002\n", "ADR-0001",
			"ist „ersetzt durch ADR-0002“"},
		{"ohne Statuszeile", "ADR-0001-a.md", "# ADR-0001 – A\n\nNur Text.\n", "ADR-0001",
			"docs/adr/ADR-0001-a.md: keine Statuszeile gefunden"},
		{"unlesbare Statuszeile", "ADR-0001-a.md", "# ADR-0001 – A\n\nEntscheidungsstatus vorgeschlagen\n", "ADR-0001",
			"docs/adr/ADR-0001-a.md:3: „Entscheidungsstatus vorgeschlagen“ ist keine lesbare Statuszeile"},
		{"leerer Status", "ADR-0001-a.md", "# ADR-0001 – A\n\nEntscheidungsstatus:  · Datum: 2026-12-10\n", "ADR-0001",
			"docs/adr/ADR-0001-a.md:3:"},
		{"gibt es nicht", "ADR-0001-a.md", "# ADR-0001 – A\n\nEntscheidungsstatus: vorgeschlagen\n", "ADR-0009",
			"ADR-0009 gibt es nicht."},
		{"keine Kennung", "ADR-0001-a.md", "# ADR-0001 – A\n\nEntscheidungsstatus: vorgeschlagen\n", "--all",
			"ist keine ADR-Kennung"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := adrRepo(t, map[string]string{c.file: c.text})
			code, out, errOut := call("--root", dir, "adr", "accept", c.id)
			if code != 1 || out != "" || !strings.Contains(errOut, c.want) {
				t.Errorf("code=%d out=%q err=%q", code, out, errOut)
			}
			if got := readADR(t, dir, c.file); got != c.text {
				t.Errorf("Datei geändert: %q", got)
			}
			if c.name != "gibt es nicht" && c.name != "keine Kennung" && !strings.Contains(errOut, "Datei unverändert") {
				t.Errorf("Meldung sagt nicht, dass die Datei unverändert ist: %q", errOut)
			}
		})
	}
}

func TestAdrAcceptUsage(t *testing.T) {
	for _, args := range [][]string{{"adr"}, {"adr", "reject", "ADR-0001"}, {"adr", "accept"}, {"adr", "accept", "ADR-1", "ADR-2"}} {
		if code, _, errOut := call(args...); code != 2 || !strings.Contains(errOut, "leno help") {
			t.Errorf("%v: code=%d err=%q", args, code, errOut)
		}
	}
	if _, out, _ := call("help"); !strings.Contains(out, "leno adr accept <id>") {
		t.Errorf("Hilfe nennt adr accept nicht:\n%s", out)
	}
}
