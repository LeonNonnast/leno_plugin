package main

// leno adr accept (Feature work-progress, AC-04 und AC-06): ändert nur die
// Statuszeile, prüft danach, lässt die Datei bei jedem Abbruch unverändert.

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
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

// Nach dem Annehmen nennt leno den nächsten Schritt und committet nie selbst
// (Feature feature-tree, AC-12).

type acceptJSON struct {
	Format, ID, Path, From, Message string
	Changed                         bool
	Line                            int
	Findings                        []struct{ Path, Kind, Message string }
	Next                            *struct{ Kind, Text, Branch, Instruction string }
}

func acceptRun(t *testing.T, dir, id string) (int, acceptJSON, string) {
	t.Helper()
	code, out, errOut := call("--root", dir, "adr", "accept", id, "--json")
	var a acceptJSON
	if err := json.Unmarshal([]byte(out), &a); err != nil {
		t.Fatalf("kein JSON (%v): %q err=%q", err, out, errOut)
	}
	return code, a, out
}

const proposedADR = "# ADR-0003 – Erkennen\n\nEntscheidungsstatus: vorgeschlagen · Datum: 2026-12-10\n\n## Entscheidungsfrage und Kontext\nText.\n\n## Erwogene Alternativen\nA.\n\n## Entscheidung und Gründe\nA.\n\n## Folgen und Neubewertung\nKeine.\n"

// acceptGitRepo: Repo mit leno.yaml, ADR und Intent I-0001 (Tasks nach tasks) auf main, alles committet.
func acceptGitRepo(t *testing.T, tasks string) string {
	t.Helper()
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q", "-b", "main")
	write(t, dir, "leno.yaml", intent.DefaultConfigText)
	write(t, dir, "docs/adr/ADR-0003-detect.md", proposedADR)
	write(t, dir, "docs/intents/I-0001-x.md", "---\nid: I-0001\ntype: docs\ntitle: X\nstatus: in_progress\ntasks:\n"+tasks+"---\n\n## Bezug und Änderung\nX.\n")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "start")
	return dir
}

func headOf(t *testing.T, dir string) string {
	t.Helper()
	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestAdrAcceptOnBaseSuggestsShortBranch(t *testing.T) {
	dir := acceptGitRepo(t, "  - id: T1\n    title: A\n    status: open\n")
	before := headOf(t, dir)
	code, a, raw := acceptRun(t, dir, "ADR-0003")
	if code != 0 || a.Format != "leno.adr-accept/1" || !a.Changed || a.Path != "docs/adr/ADR-0003-detect.md" || a.Line != 3 || a.Next == nil {
		t.Fatalf("code=%d %s", code, raw)
	}
	n := a.Next
	exempt := "Leno-Exempt: all – Entscheidung ADR-0003 angenommen, nur die Statuszeile, gehört zu keinem Intent"
	if n.Kind != "branch" || n.Branch != "docs/ADR-0003-accepted" || !strings.Contains(n.Text, "auf der Basis „main“") ||
		!strings.Contains(n.Text, exempt) || !strings.Contains(n.Instruction, "docs/adr/ADR-0003-detect.md") ||
		!strings.Contains(n.Instruction, exempt) || !strings.Contains(n.Instruction, "merge den Branch in main") {
		t.Errorf("next: %+v", n)
	}
	// Kein Commit, kein Branchwechsel: leno committet nie selbst.
	if headOf(t, dir) != before {
		t.Error("HEAD hat sich geändert")
	}
	cmd := exec.Command("git", "symbolic-ref", "--short", "HEAD")
	cmd.Dir = dir
	if out, _ := cmd.Output(); strings.TrimSpace(string(out)) != "main" {
		t.Errorf("Branch gewechselt: %q", out)
	}
	// Schon angenommen: nichts geändert, kein nächster Schritt.
	code, a, raw = acceptRun(t, dir, "ADR-0003")
	if code != 0 || a.Changed || a.Next != nil || a.Message != "ADR-0003 ist schon angenommen; nichts geändert." {
		t.Errorf("zweiter Aufruf: code=%d %s", code, raw)
	}
	if _, out, _ := call("--root", dir, "adr", "accept", "ADR-0003"); strings.Contains(out, "Weiter") {
		t.Errorf("Text ohne Änderung nennt einen Schritt:\n%s", out)
	}
}

func TestAdrAcceptOnIntentBranchSuggestsTask(t *testing.T) {
	cases := []struct{ name, tasks, want string }{
		{"ein Task in Arbeit", "  - id: T1\n    title: A\n    status: done\n  - id: T2\n    title: B\n    status: in_progress\n  - id: T3\n    title: C\n    status: open\n",
			"committen mit der Zeile 'Task: I-0001/T2'"},
		{"keiner in Arbeit", "  - id: T1\n    title: A\n    status: open\n  - id: T2\n    title: B\n    status: open\n",
			"Task wählen: T1, T2 (Zeile 'Task: I-0001/<Task>')"},
		{"zwei in Arbeit", "  - id: T1\n    title: A\n    status: in_progress\n  - id: T2\n    title: B\n    status: in_progress\n",
			"Task wählen: T1, T2"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := acceptGitRepo(t, c.tasks)
			gitIn(t, dir, "switch", "-q", "-c", "feature/I-0001-x")
			code, a, raw := acceptRun(t, dir, "ADR-0003")
			if code != 0 || a.Next == nil || a.Next.Kind != "commit" || !strings.Contains(a.Next.Text, c.want) || a.Next.Instruction != "" {
				t.Errorf("code=%d %s", code, raw)
			}
			// Text: derselbe Schritt hinter „→ Weiter:“.
			gitIn(t, dir, "checkout", "-q", "--", ".")
			_, out, _ := call("--root", dir, "adr", "accept", "ADR-0003")
			if !strings.Contains(out, "→ Weiter: Änderung an docs/adr/ADR-0003-detect.md committen") {
				t.Errorf("Text:\n%s", out)
			}
		})
	}
}

func TestAdrAcceptOnBranchWithoutActiveIntent(t *testing.T) {
	dir := acceptGitRepo(t, "  - id: T1\n    title: A\n    status: open\n")
	gitIn(t, dir, "switch", "-q", "-c", "spike/ohne-intent")
	_, a, raw := acceptRun(t, dir, "ADR-0003")
	if a.Next == nil || a.Next.Kind != "branch" || !strings.Contains(a.Next.Text, "auf „spike/ohne-intent“") || !strings.Contains(a.Next.Text, "in main mergen") {
		t.Errorf("%s", raw)
	}
}

func TestAdrAcceptWithoutGit(t *testing.T) {
	dir := adrRepo(t, map[string]string{"ADR-0003-detect.md": proposedADR})
	_, a, raw := acceptRun(t, dir, "ADR-0003")
	if a.Next == nil || a.Next.Kind != "none" || !strings.Contains(a.Next.Text, "Kein Git-Repository") {
		t.Errorf("%s", raw)
	}
	// Abbruch mit --json: Meldung im JSON, Exit 1, Datei unverändert.
	code, a, raw := acceptRun(t, dir, "ADR-0099")
	if code != 1 || a.Changed || a.Message != "ADR-0099 gibt es nicht." || a.Next != nil || a.Findings == nil {
		t.Errorf("code=%d %s", code, raw)
	}
}

func TestAdrAcceptOtherBranchStates(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, dir string)
		kind  string
		want  string
	}{
		{"ausgenommener Branch", func(t *testing.T, dir string) {
			write(t, dir, "leno.yaml", strings.Replace(intent.DefaultConfigText, "exempt_branches: []", "exempt_branches: [release/*]", 1))
			gitIn(t, dir, "commit", "-q", "-am", "ausnahme")
			gitIn(t, dir, "switch", "-q", "-c", "release/1")
		}, "commit", "der Branch ist ausgenommen (exempt_branches)"},
		{"ohne leno.yaml", func(t *testing.T, dir string) {
			gitIn(t, dir, "rm", "-q", "leno.yaml")
			gitIn(t, dir, "commit", "-q", "-m", "ohne")
		}, "commit", "ohne leno.yaml gibt es keine Commit-Prüfung"},
		{"losgelöster Stand", func(t *testing.T, dir string) {
			gitIn(t, dir, "switch", "-q", "--detach")
		}, "branch", "Kein aktiver Intent im losgelösten Stand"},
		{"leno.yaml nicht lesbar", func(t *testing.T, dir string) {
			write(t, dir, "leno.yaml", "- a\n- b\n")
		}, "unknown", "Stand des Branches nicht ermittelt (leno.yaml muss aus Schlüssel/Wert-Paaren bestehen.): Änderung an docs/adr/ADR-0003-detect.md von Hand committen"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := acceptGitRepo(t, "  - id: T1\n    title: A\n    status: open\n")
			c.setup(t, dir)
			_, a, raw := acceptRun(t, dir, "ADR-0003")
			if a.Next == nil || a.Next.Kind != c.kind || !strings.Contains(a.Next.Text, c.want) {
				t.Fatalf("%s", raw)
			}
			if c.kind != "branch" && (a.Next.Instruction != "" || a.Next.Branch != "") {
				t.Errorf("Anweisung oder Branch gesetzt: %s", raw)
			}
		})
	}
}
