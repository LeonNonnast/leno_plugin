package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/LeonNonnast/leno_plugin/cli/internal/office"
)

func TestOfficeHelpRunsNothing(t *testing.T) {
	e := newOffice(t, true)
	for _, args := range [][]string{nil, {"--help"}, {"-h"}, {"help"}, {"help", "ask"}, {"--json", "-h"},
		{"inbox", "send", "human", "--help"}, {"inbox", "send", "--help"}, {"ask", "--help"}, {"task", "done", "-h"}, {"join", "--new", "--help"}, {"hook", "--help"}} {
		code, out, errOut := e.run(t, args...)
		if code != 0 || errOut != "" || !strings.Contains(out, "leno office inbox send <name|project/name|human> <text>") {
			t.Fatalf("%v: Exit %d, %q %q", args, code, out, errOut)
		}
		for _, line := range strings.Split(out, "\n") {
			if strings.Count(line, "leno ") > 1 || strings.Contains(line, "leno intent") {
				t.Fatalf("%v: Zeile %q", args, line)
			}
		}
	}
	if len(e.server.Log()) != 0 {
		t.Fatalf("Aufrufe: %v", e.server.Log())
	}
	code, _, errOut := e.run(t, "frage")
	if code != 2 || !strings.Contains(errOut, `unbekannter Befehl "frage"`) || strings.Contains(errOut, "leno intent") {
		t.Fatalf("Exit %d, %q", code, errOut)
	}
}

func TestOfficeUnknownRecipientNamesPeers(t *testing.T) {
	e := newOffice(t, true)
	t.Setenv("LENO_OFFICE_SESSION", "other")
	e.run(t, "join")
	t.Setenv("LENO_OFFICE_SESSION", "session-1")
	code, _, errOut := e.run(t, "inbox", "send", "codex", "Hallo")
	if code != 1 || !strings.Contains(errOut, "Da sind: „CLI 1“") {
		t.Fatalf("Exit %d, %q", code, errOut)
	}
}

// codexEnv stellt die Prozesse einer Sitzung auf dem App-Server nach.
type codexEnv struct {
	officeEnv
	transcript string
	procs      []office.Process
	spawned    []office.HookInput
	queued     []string
}

func newCodex(t *testing.T) *codexEnv {
	t.Helper()
	c := &codexEnv{officeEnv: newOffice(t, true)}
	c.transcript = filepath.Join(t.TempDir(), "rollout.jsonl")
	c.originator(t, "codex-tui")
	self := os.Getpid()
	c.procs = []office.Process{
		{PID: self, PPID: 2, Args: []string{"leno", "office", "hook", "stop"}},
		{PID: 2, PPID: 1, Args: []string{"/opt/codex", "app-server", "--listen", "unix://"}},
		{PID: self, PPID: 1, TTY: true, Args: []string{"codex"}, Cwd: c.repo}, // das Fenster; lebt
	}
	// Die Ahnenkette gewinnt gegen den Fenstereintrag mit derselben PID.
	slices.Reverse(c.procs)
	officeWatch.Processes = func() ([]office.Process, error) { return c.procs, nil }
	officeWatch.Spawn = func(in office.HookInput) error { c.spawned = append(c.spawned, in); return nil }
	officeWatch.Queue = func(thread, text string) error { c.queued = append(c.queued, thread+": "+text); return nil }
	officeWatch.MaxLife = 3 * time.Second
	t.Cleanup(func() { officeWatch = office.WatchOptions{} })
	return c
}

func (c *codexEnv) originator(t *testing.T, name string) {
	t.Helper()
	line := `{"type":"session_meta","payload":{"originator":"` + name + `"}}` + "\n"
	if err := os.WriteFile(c.transcript, []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (c *codexEnv) codexHook(t *testing.T, event string, input map[string]any) string {
	t.Helper()
	in := map[string]any{"session_id": "session-1", "cwd": c.repo, "transcript_path": c.transcript}
	for k, v := range input {
		in[k] = v
	}
	raw, _ := json.Marshal(in)
	old := officeStdin
	officeStdin = bytes.NewReader(raw)
	defer func() { officeStdin = old }()
	code, out, errOut := c.run(t, "hook", event, "--agent", "codex")
	if code != 0 || errOut != "" {
		t.Fatalf("Hook %s: Exit %d, %q", event, code, errOut)
	}
	return out
}

func TestOfficeCodexWakeQueuesOnce(t *testing.T) {
	c := newCodex(t)
	c.procs = []office.Process{
		{PID: os.Getpid(), PPID: 2, Args: []string{"leno"}},
		{PID: 2, PPID: 1, Args: []string{"/opt/codex", "app-server"}},
		{PID: os.Getppid(), PPID: 1, TTY: true, Args: []string{"codex"}, Cwd: c.repo},
	}
	c.codexHook(t, "session-start", nil)
	c.codexHook(t, "stop", nil)
	if len(c.spawned) != 1 || !slices.Equal(c.spawned[0].WatchPIDs, []int{os.Getppid()}) {
		t.Fatalf("Wächter: %+v", c.spawned)
	}
	c.server.Deliver("Bitte CSV nehmen")
	c.codexHook(t, "codex-wake", map[string]any{"watch_pids": c.spawned[0].WatchPIDs})
	if len(c.queued) != 1 || !strings.HasPrefix(c.queued[0], "session-1: [Automatischer Hinweis") ||
		!strings.Contains(c.queued[0], "office who") || strings.Contains(c.queued[0], "CSV") {
		t.Fatalf("eingereiht: %v", c.queued)
	}
	// Schon Gemeldetes weckt nicht noch einmal; der Wächter läuft ab.
	officeWatch.MaxLife = 200 * time.Millisecond
	c.codexHook(t, "codex-wake", map[string]any{"watch_pids": c.spawned[0].WatchPIDs})
	if len(c.queued) != 1 {
		t.Fatalf("zweiter Weckruf: %v", c.queued)
	}
}

func TestOfficeCodexWakeLimits(t *testing.T) {
	c := newCodex(t)
	window := office.Process{PID: os.Getppid(), PPID: 1, TTY: true, Args: []string{"codex"}, Cwd: c.repo}
	server := office.Process{PID: 2, PPID: 1, Args: []string{"/opt/codex", "app-server"}}
	hook := office.Process{PID: os.Getpid(), PPID: 2, Args: []string{"leno"}}
	c.procs = []office.Process{hook, server, window}
	c.codexHook(t, "session-start", nil)
	spawns := func(name string, want int) {
		t.Helper()
		c.spawned = nil
		c.codexHook(t, "stop", nil)
		if len(c.spawned) != want {
			t.Fatalf("%s: %d Wächter", name, len(c.spawned))
		}
	}
	spawns("Terminal", 1)
	c.originator(t, "codex_exec")
	spawns("codex exec", 0)
	c.originator(t, "codex-tui")
	c.procs = []office.Process{hook, server}
	spawns("kein Fenster", 0)
	c.procs = []office.Process{hook, {PID: 2, PPID: 1, Args: []string{"codex"}}, window}
	spawns("ohne gemeinsamen App-Server", 0)
	c.procs = []office.Process{hook, server, window}
	t.Setenv("LENO_OFFICE_WAKE", "off")
	spawns("abgeschaltet", 0)
	t.Setenv("LENO_OFFICE_WAKE", "")
	config := filepath.Join(c.home, ".leno", "config.yaml")
	if err := os.WriteFile(config, []byte("office_wake: false\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	spawns("in der Einstellung abgeschaltet", 0)
	if err := os.Remove(config); err != nil {
		t.Fatal(err)
	}
	// Ein geschlossenes Fenster beendet den Wächter, ohne etwas einzureihen.
	c.server.Deliver("Hallo")
	c.codexHook(t, "codex-wake", map[string]any{"watch_pids": []int{1 << 30}})
	if len(c.queued) != 0 {
		t.Fatalf("eingereiht: %v", c.queued)
	}
	store, err := office.NewStore(c.home)
	if err != nil {
		t.Fatal(err)
	}
	store.Update("session-1", func(s *office.State) { s.Wakes = office.MaxWakes })
	spawns("Rundengrenze", 0)
}
