package main

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// helpers liefert die Arten der Helfer, die das Büro gerade kennt.
func (e officeEnv) helpers() (kinds string) {
	e.server.Do(func() {
		for _, x := range e.server.Sessions {
			kinds = strings.Join(slices.Sorted(maps.Values(x.Helpers)), " ")
		}
	})
	return kinds
}

func (e officeEnv) lastKind() string {
	k := e.server.Kinds()
	return k[len(k)-1]
}

func TestOfficeHelpers(t *testing.T) {
	e := newOffice(t, true)
	mustHook(t, e, "session-start", map[string]any{"source": "startup"})
	mustHook(t, e, "prompt", nil)
	expect := func(want string) {
		t.Helper()
		if got := e.helpers(); got != want {
			t.Fatalf("Helfer %q, erwartet %q", got, want)
		}
	}
	mustHook(t, e, "helper-start", map[string]any{"agent_id": "agent-geheim", "agent_type": "kunde-x-pruefer"})
	mustHook(t, e, "helper-start", map[string]any{"agent_id": "flow-1", "agent_type": "workflow-subagent"})
	expect("agent agent")

	// Beim Stop zählt, was weiterläuft; Befehle und Beschreibungen bleiben hier.
	background := []map[string]any{
		{"id": "agent-geheim", "type": "subagent", "status": "running", "description": "geheimer Auftrag"},
		{"id": "sh-1", "type": "shell", "status": "running", "command": "geheim.sh"},
		{"id": "wf-1", "type": "workflow", "status": "running", "name": "geheimer Ablauf"},
		{"id": "sh-2", "type": "shell", "status": "completed"},
	}
	mustHook(t, e, "stop", map[string]any{"background_tasks": background})
	expect("agent agent command workflow")
	if e.lastKind() != "idle" {
		t.Fatalf("Art: %v", e.server.Kinds())
	}
	// Werkzeuge eines Helfers machen die fertige Sitzung nicht wieder tätig.
	mustHook(t, e, "tool-start", map[string]any{"agent_id": "flow-1", "tool_name": "Read"})
	mustHook(t, e, "tool-done", map[string]any{"agent_id": "flow-1", "tool_name": "Read"})
	if e.lastKind() != "idle" {
		t.Fatalf("Art: %v", e.server.Kinds())
	}
	// Eine Erlaubnisfrage des Helfers endet mit seinem Werkzeug.
	mustHook(t, e, "notification", map[string]any{"notification_type": "permission_prompt"})
	mustHook(t, e, "tool-done", map[string]any{"agent_id": "flow-1", "tool_name": "Bash"})
	if got := e.server.Kinds(); got[len(got)-2] != "waiting" || got[len(got)-1] != "idle" {
		t.Fatalf("Art: %v", got)
	}
	mustHook(t, e, "helper-stop", map[string]any{"agent_id": "flow-1"})
	mustHook(t, e, "helper-stop", map[string]any{"agent_id": "agent-geheim"})
	expect("command workflow")
	mustHook(t, e, "stop", map[string]any{"background_tasks": []any{}})
	expect("")

	// Ohne background_tasks (Codex) bleibt der Stand.
	mustHook(t, e, "helper-start", map[string]any{"agent_id": "a2", "agent_type": "default"})
	mustHook(t, e, "stop", nil)
	mustHook(t, e, "session-start", map[string]any{"source": "compact"})
	expect("agent")
	mustHook(t, e, "session-start", map[string]any{"source": "resume"})
	expect("")

	for _, r := range e.server.Requests {
		for _, secret := range []string{"geheim", "kunde-x", "flow-1", "sh-1", "wf-1", "default"} {
			if strings.Contains(r.Body, secret) {
				t.Fatalf("%s %s sendet %q: %s", r.Method, r.Path, secret, r.Body)
			}
		}
	}
}

func TestOfficeHelpersOldOffice(t *testing.T) {
	e := newOffice(t, true)
	e.server.Old = true
	mustHook(t, e, "session-start", nil)
	mustHook(t, e, "helper-start", map[string]any{"agent_id": "a1"})
	mustHook(t, e, "stop", map[string]any{"background_tasks": []any{}})
	mustHook(t, e, "helper-stop", map[string]any{"agent_id": "a1"})
	if e.lastKind() != "idle" {
		t.Fatalf("Art: %v", e.server.Kinds())
	}
}

// Kommt ein Ende nicht an, holt der nächste Stop es nach, auch ohne
// background_tasks (Codex).
func TestOfficeHelpersCatchUp(t *testing.T) {
	for _, input := range []map[string]any{nil, {"background_tasks": []any{}}} {
		e := newOffice(t, true)
		mustHook(t, e, "session-start", nil)
		mustHook(t, e, "helper-start", map[string]any{"agent_id": "a1"})
		down := filepath.Join(e.home, ".leno", "office", "down")
		if err := os.WriteFile(down, []byte("1"), 0o600); err != nil {
			t.Fatal(err)
		}
		mustHook(t, e, "helper-stop", map[string]any{"agent_id": "a1"})
		if e.helpers() != "agent" {
			t.Fatalf("trotz Ausfall gemeldet: %q", e.helpers())
		}
		if err := os.Remove(down); err != nil {
			t.Fatal(err)
		}
		mustHook(t, e, "stop", input)
		if e.helpers() != "" {
			t.Fatalf("%v: nicht nachgeholt: %q", input, e.helpers())
		}
	}
}

// Wer nicht geweckt werden will, bekommt trotzdem Lebenszeichen, solange Helfer
// laufen, und nie einen Weckruf.
func TestOfficeHelpersKeepAliveWithoutWake(t *testing.T) {
	e := newOffice(t, true)
	t.Setenv("LENO_OFFICE_WAKE", "off")
	mustHook(t, e, "session-start", nil)
	lifesigns := func() (n int) {
		for _, l := range e.server.Log() {
			if l == "GET /me" {
				n++
			}
		}
		return n
	}
	before := lifesigns()
	mustHook(t, e, "wake", nil) // ohne Helfer sofort zu Ende
	if lifesigns() != before {
		t.Fatal("Lebenszeichen ohne Helfer")
	}
	mustHook(t, e, "helper-start", map[string]any{"agent_id": "a1"})
	e.server.Deliver("Post")
	officeWatch.MaxLife = 900 * time.Millisecond
	defer func() { officeWatch.MaxLife = 0 }()
	if code, _, errOut := e.hook(t, "wake", nil); code != 0 || errOut != "" {
		t.Fatalf("wake: %d %q", code, errOut)
	}
	if lifesigns() == before {
		t.Fatal("kein Lebenszeichen")
	}
}
