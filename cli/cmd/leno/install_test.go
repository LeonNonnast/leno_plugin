package main

// leno install, doctor und uninstall (Feature installation, F-0004) über den
// echten Programmaufruf: Claude Code ist ein Skript in einem temporären
// PATH, Codex fehlt, HOME ist temporär. Kein echter Client wird berührt.

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// fakeClaude spielt claude plugin … mit Zustand in Dateien nach.
const fakeClaude = `#!/usr/bin/env sh
d="$FAKE_STATE"
mkdir -p "$d"
echo "$*" >> "$d/log"
case "$1 $2 $3" in
"plugin marketplace list")
  if [ -f "$d/mp" ]; then printf '[{"name":"my-plugins","source":"directory","path":"%s"}]\n' "$(cat "$d/mp")"; else echo '[]'; fi ;;
"plugin marketplace add") printf '%s' "$4" > "$d/mp"; echo '{}' ;;
"plugin marketplace remove") rm -f "$d/mp"; echo '{}' ;;
"plugin list --json")
  if [ -f "$d/p" ]; then printf '[{"id":"%s","version":"0.3.0","enabled":true}]\n' "$(cat "$d/p")"; else echo '[]'; fi ;;
"plugin install "*) printf '%s' "$3" > "$d/p"; echo '{}' ;;
"plugin uninstall "*) rm -f "$d/p"; echo '{}' ;;
*) echo "unbekannt: $*" >&2; exit 2 ;;
esac
`

func installWorld(t *testing.T) (mp, state string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("gespielter Client ist ein Shell-Skript")
	}
	bin, home := t.TempDir(), t.TempDir()
	state = filepath.Join(t.TempDir(), "state")
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte(fakeClaude), 0o755); err != nil {
		t.Fatal(err)
	}
	// PATH ist hermetisch: nur der gespielte Client und Links auf die
	// Werkzeuge, die sein Skript braucht – kein echter claude oder codex.
	tools := t.TempDir()
	for _, name := range []string{"sh", "mkdir", "cat", "rm", "printf"} {
		p, err := exec.LookPath(name)
		if err != nil {
			if name == "printf" {
				continue // eingebaut in sh
			}
			t.Skipf("%s fehlt", name)
		}
		if err := os.Symlink(p, filepath.Join(tools, name)); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+tools)
	t.Setenv("HOME", home)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("CODEX_HOME", "")
	t.Setenv("LENO_CONFIG", "")
	t.Setenv("FAKE_STATE", state)
	mp = filepath.Join(t.TempDir(), "mein marketplace") // Leerzeichen im Pfad
	write := func(rel, text string) {
		p := filepath.Join(mp, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(".claude-plugin/marketplace.json", `{"name": "my-plugins", "plugins": [{"name": "guide", "source": "./guide"}]}`)
	write("guide/.claude-plugin/plugin.json", `{"name": "guide", "version": "0.3.0"}`)
	return mp, state
}

func TestInstallCommand(t *testing.T) {
	mp, state := installWorld(t)
	// Vorschau: nur gelesen.
	code, out, errOut := call("--root", mp, "install")
	if code != 0 || !strings.Contains(out, "guide: wird installiert (0.3.0)") || !strings.Contains(out, "Codex – nicht gefunden") || !strings.Contains(out, "→ Weiter: leno install --yes") {
		t.Fatalf("code=%d out=%s err=%s", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(state, "mp")); err == nil {
		t.Fatal("Vorschau hat den Marketplace eingetragen")
	}
	// Ausführen.
	code, out, errOut = call("--root", mp, "install", "--yes", "--json")
	if code != 0 {
		t.Fatalf("code=%d out=%s err=%s", code, out, errOut)
	}
	var r struct {
		Format  string
		OK      bool
		Applied bool
		Message string
	}
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if r.Format != "leno.install/1" || !r.OK || !r.Applied || !strings.Contains(r.Message, "Claude Code: Marketplace eingetragen, 1 Plugin installiert.") || !strings.Contains(r.Message, "Codex ist auf diesem Rechner nicht installiert") {
		t.Fatalf("%+v", r)
	}
	log, _ := os.ReadFile(filepath.Join(state, "log"))
	if !strings.Contains(string(log), "plugin marketplace add "+mp+" --json\n") || !strings.Contains(string(log), "plugin install guide@my-plugins --json\n") {
		t.Fatalf("Aufrufe:\n%s", log)
	}
	// doctor zeigt die Version.
	code, out, _ = call("--root", mp, "doctor")
	if code != 0 || !strings.Contains(out, "guide: 0.3.0 installiert, aktuell") {
		t.Fatalf("doctor: code=%d\n%s", code, out)
	}
	// uninstall räumt auf.
	code, out, _ = call("--root", mp, "uninstall", "--yes")
	if code != 0 || !strings.Contains(out, "Claude Code: Marketplace ausgetragen, 1 Plugin entfernt.") {
		t.Fatalf("uninstall: code=%d\n%s", code, out)
	}
}

func TestInstallUsage(t *testing.T) {
	for _, args := range [][]string{
		{"install", "--client", "vim"},
		{"install", "--from"},
		{"doctor", "--yes"},
		{"uninstall", "--bogus"},
		{"install", "--name", "my-plugins"},
		{"uninstall", "--from", "/tmp", "--name", "my-plugins"},
	} {
		if code, _, _ := call(args...); code != 2 {
			t.Errorf("%v: code=%d, erwartet 2", args, code)
		}
	}
}

func TestInstallNoMarketplace(t *testing.T) {
	installWorld(t)
	code, _, errOut := call("--root", t.TempDir(), "install")
	if code != 1 || !strings.Contains(errOut, "Kein Marketplace gefunden") || !strings.Contains(errOut, "→ Weiter: --from") {
		t.Fatalf("code=%d err=%s", code, errOut)
	}
}

// fakeCodex antwortet auf die Liste der Marketplaces, hängt aber bei
// plugin list wie codex-cli 0.168.0 auf manchen Rechnern.
const fakeCodex = `#!/usr/bin/env sh
case "$1 $2 $3" in
"plugin marketplace list") echo '{"marketplaces":[]}' ;;
"plugin list --json") sleep 30; echo '{"installed":[]}' ;;
*) echo "unbekannt: $*" >&2; exit 2 ;;
esac
`

// AC-09: Ein hängender Client hält leno nicht auf; die Zeitgrenze kommt
// im Test aus LENO_CLIENT_TIMEOUT.
func TestInstallHangingCodex(t *testing.T) {
	p, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("sleep fehlt")
	}
	mp, _ := installWorld(t)
	dirs := filepath.SplitList(os.Getenv("PATH"))
	if err := os.WriteFile(filepath.Join(dirs[0], "codex"), []byte(fakeCodex), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(p, filepath.Join(dirs[1], "sleep")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LENO_CLIENT_TIMEOUT", "1")
	start := time.Now()
	code, out, _ := call("--root", mp, "doctor")
	if d := time.Since(start); d > 15*time.Second {
		t.Fatalf("doctor dauerte %s", d)
	}
	want := "Codex antwortet nicht auf `codex plugin list` (nach 1 s abgebrochen) – Stand nicht lesbar; Einrichten von Hand: `codex plugin marketplace add " + shellQuoteTest(mp) + "` und `codex plugin add guide@my-plugins`."
	if code != 1 || !strings.Contains(out, want) || !strings.Contains(out, "Claude Code ist nicht auf dem aktuellen Stand.") {
		t.Fatalf("code=%d\n%s", code, out)
	}
}

func shellQuoteTest(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
