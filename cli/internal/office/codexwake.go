package office

// Codex kennt kein asyncRewake und startet aus einem Hook keinen neuen Zug.
// Deshalb startet der Stop-Hook einen losgelösten Wächter, der ohne Tokens auf
// Post wartet und dann mit `codex queue` einen Hinweis in genau diese Sitzung
// einreiht. Die Nachricht läuft sichtbar in der Sitzung, mit ihren Rechten;
// `codex exec resume` und eigene Sandbox-Werte nutzt leno nicht.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// MaxWakes ist die Zahl der Weckrufe je Sitzung.
const MaxWakes = 10

// Process ist ein Eintrag der Prozessliste.
type Process struct {
	PID, PPID int
	TTY       bool
	Args      []string
	Cwd       string // leer, wo nicht lesbar
}

func (p Process) codex() bool {
	return len(p.Args) > 0 && filepath.Base(p.Args[0]) == "codex"
}

// startCodexWatch startet den Wächter, wenn die Sitzung sich wecken lässt.
func (h Hook) startCodexWatch(o *Office, st *State) {
	if o.Config.NoWake || st.Wakes >= MaxWakes || !fromTUI(h.Input.TranscriptPath) {
		return
	}
	list := h.Watch.Processes
	if list == nil {
		list = processes
	}
	procs, err := list()
	if err != nil {
		return
	}
	self := os.Getpid()
	windows := codexWindows(procs, self, h.Input.Cwd)
	if len(windows) == 0 {
		return
	}
	spawn := h.Watch.Spawn
	if spawn == nil {
		spawn = spawnWatcher
	}
	_ = spawn(HookInput{SessionID: h.Input.SessionID, Cwd: h.Input.Cwd, WatchPIDs: windows})
}

// codexWindows liefert die offenen Codex-Fenster, mit deren Ende der Wächter
// endet: die im Ordner der Sitzung, sonst alle. Nichts, wenn die Sitzung nicht
// auf dem gemeinsamen App-Server läuft, den `codex queue` erreicht.
func codexWindows(procs []Process, self int, cwd string) []int {
	byPID := map[int]Process{}
	for _, p := range procs {
		byPID[p.PID] = p
	}
	shared := false
	for pid, i := self, 0; i < 20 && pid > 1; i++ {
		p, ok := byPID[pid]
		if !ok {
			break
		}
		if p.codex() {
			shared = slices.Contains(p.Args, "app-server")
			break
		}
		pid = p.PPID
	}
	if !shared {
		return nil
	}
	var all, here []int
	for _, p := range procs {
		if !p.codex() || !p.TTY || len(p.Args) > 1 && slices.Contains([]string{"app-server", "exec", "e", "queue"}, p.Args[1]) {
			continue
		}
		all = append(all, p.PID)
		dir := p.Cwd
		for i, a := range p.Args {
			if (a == "-C" || a == "--cd") && i+1 < len(p.Args) {
				dir = p.Args[i+1]
			}
		}
		if cwd != "" && dir == cwd {
			here = append(here, p.PID)
		}
	}
	if len(here) > 0 {
		return here
	}
	return all
}

// fromTUI liest aus dem Verlauf nur den Kopf: Geweckt werden nur Sitzungen der
// Codex-Oberfläche im Terminal, keine aus `codex exec` oder anderen Programmen.
func fromTUI(transcript string) bool {
	f, err := os.Open(transcript)
	if err != nil {
		return false
	}
	defer f.Close()
	var head struct {
		Payload struct {
			Originator string `json:"originator"`
		} `json:"payload"`
	}
	return json.NewDecoder(f).Decode(&head) == nil && head.Payload.Originator == "codex-tui"
}

func (h Hook) codexWake(o *Office, id string) {
	if o.Config.NoWake || len(h.Input.WatchPIDs) == 0 {
		return
	}
	// Schließt sich eines der Fenster, endet der Wächter.
	connected := func() bool {
		return !slices.ContainsFunc(h.Input.WatchPIDs, func(pid int) bool { return !alive(pid) })
	}
	queue := h.Watch.Queue
	if queue == nil {
		queue = codexQueue
	}
	h.watch(o, id, connected, func(text string) {
		// Inzwischen abgeschaltet?
		if cfg, err := LoadConfig(h.Getenv, h.Input.Cwd); err != nil || cfg.NoWake {
			return
		}
		o.Store.setWatch(id, "woken")
		o.Store.Update(id, func(s *State) { s.Wakes++ })
		if queue(id, "[Automatischer Hinweis, nicht vom Menschen getippt] "+text) != nil {
			// Nicht zugestellt: Die übrigen Hooks melden es beim nächsten Zug.
			o.Store.Update(id, func(s *State) { s.SeenInbox, s.SeenAnswers, s.SeenTasks = 0, 0, 0 })
		}
	})
}

// codexQueue reiht die Nachricht ein. Ohne --resume: Eine geschlossene, nicht
// mehr geladene Sitzung wird so nicht im Hintergrund fortgesetzt.
func codexQueue(thread, text string) error {
	bin, err := exec.LookPath("codex")
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, bin, "queue", "--thread", thread, "--message", text).Run()
}

// spawnWatcher startet den Wächter losgelöst vom Hook.
func spawnWatcher(in HookInput) error {
	raw, err := json.Marshal(in)
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	r, w, err := os.Pipe()
	if err != nil {
		return err
	}
	defer r.Close()
	defer w.Close()
	cmd := exec.Command(exe, "office", "hook", codexWakeEvent, "--agent", "codex")
	cmd.Stdin, cmd.Dir = r, in.Cwd
	if !detach(cmd) {
		return errors.ErrUnsupported
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	_, err = w.Write(raw)
	return errors.Join(err, cmd.Process.Release())
}

// processes liest die Prozessliste mit `ps` (Linux, macOS).
func processes() ([]Process, error) {
	bin, err := exec.LookPath("ps")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, "-axww", "-o", "pid=,ppid=,tty=,args=").Output()
	if err != nil {
		return nil, err
	}
	var procs []Process
	for _, line := range bytes.Split(out, []byte("\n")) {
		f := strings.Fields(string(line))
		if len(f) < 4 {
			continue
		}
		pid, err1 := strconv.Atoi(f[0])
		ppid, err2 := strconv.Atoi(f[1])
		if err1 != nil || err2 != nil {
			continue
		}
		p := Process{PID: pid, PPID: ppid, TTY: !strings.HasPrefix(f[2], "?"), Args: f[3:]}
		p.Cwd, _ = os.Readlink("/proc/" + f[0] + "/cwd")
		procs = append(procs, p)
	}
	return procs, nil
}
