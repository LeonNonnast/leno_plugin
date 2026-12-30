package main

import (
	"testing"
	"time"

	"github.com/LeonNonnast/leno_plugin/cli/internal/office"
)

// waitingFor liefert den Freigabe-Hinweis, den das Büro gerade zeigt.
func (e officeEnv) waitingFor() (got string) {
	e.server.Do(func() {
		for _, s := range e.server.Sessions {
			got = s.WaitingFor
		}
	})
	return got
}

func TestOfficeReportsPermissionOnlyForPermission(t *testing.T) {
	e := newOffice(t, true)
	mustHook(t, e, "session-start", nil)
	waitingFor := e.waitingFor
	// Eine Rückfrage ist keine Freigabe.
	mustHook(t, e, "notification", map[string]any{"notification_type": "elicitation_dialog"})
	if got := waitingFor(); got != "" {
		t.Fatalf("Rückfrage: %q", got)
	}
	// Auch wenn die Sitzung schon wartet, kommt die Erlaubnis-Abfrage an.
	mustHook(t, e, "permission", map[string]any{"tool_name": "Bash"})
	if got := waitingFor(); got != "permission" {
		t.Fatalf("Erlaubnis: %q", got)
	}
	mustHook(t, e, "tool-done", map[string]any{"tool_name": "Bash"})
	if got := waitingFor(); got != "" {
		t.Fatalf("nach dem Werkzeug: %q", got)
	}
}

// age lässt die letzte Meldung so alt aussehen, dass ein Lebenszeichen fällig ist.
func (e officeEnv) age(t *testing.T) {
	t.Helper()
	store, err := office.NewStore(e.home)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := store.Update("session-1", func(s *office.State) { s.KindAt = time.Now().Add(-time.Minute) }); !ok {
		t.Fatal("keine Sitzung gespeichert")
	}
}

// Die Abfrage der Hauptsitzung bleibt offen, was Helfer auch tun.
func TestOfficeHelperKeepsPermission(t *testing.T) {
	e := newOffice(t, true)
	mustHook(t, e, "session-start", nil)
	mustHook(t, e, "prompt", nil)
	mustHook(t, e, "helper-start", map[string]any{"agent_id": "a1"})
	if out := mustHook(t, e, "permission-request", map[string]any{"tool_name": "Bash"}); out != "" {
		t.Fatalf("der Hook darf nichts entscheiden: %q", out)
	}
	if got := e.waitingFor(); got != "" {
		t.Fatalf("vor der Notification: %q", got)
	}
	mustHook(t, e, "notification", map[string]any{"notification_type": "permission_prompt"})
	helper := map[string]any{"agent_id": "a1", "tool_name": "Read"}
	for _, event := range []string{"tool-start", "tool-done"} {
		e.age(t)
		mustHook(t, e, event, helper)
		if got := e.waitingFor(); got != "permission" {
			t.Fatalf("%s eines Helfers: %q", event, got)
		}
	}
	mustHook(t, e, "helper-stop", map[string]any{"agent_id": "a1"})
	if got := e.waitingFor(); got != "permission" {
		t.Fatalf("Ende eines Helfers: %q", got)
	}
	mustHook(t, e, "tool-done", map[string]any{"tool_name": "Bash"})
	if got := e.waitingFor(); got != "" || e.lastKind() != "working" {
		t.Fatalf("beantwortet: %q %v", got, e.server.Kinds())
	}
}

// Die Abfrage eines Helfers endet nur mit ihm, auch wenn die Hauptsitzung
// schon fertig ist.
func TestOfficeHelperPermission(t *testing.T) {
	asking := map[string]any{"agent_id": "a1", "tool_name": "Bash"}
	for _, end := range []string{"tool-start", "tool-done", "helper-stop", "prompt"} {
		e := newOffice(t, true)
		mustHook(t, e, "session-start", nil)
		mustHook(t, e, "prompt", nil)
		mustHook(t, e, "helper-start", map[string]any{"agent_id": "a1"})
		mustHook(t, e, "permission-request", asking)
		mustHook(t, e, "notification", map[string]any{"notification_type": "permission_prompt"})
		for _, other := range []struct {
			event string
			input map[string]any
		}{
			{"stop", map[string]any{"background_tasks": []map[string]any{{"id": "a1", "type": "subagent"}}}},
			{"notification", map[string]any{"notification_type": "idle_prompt"}},
			{"tool-done", map[string]any{"tool_name": "Read"}},
			{"tool-done", map[string]any{"agent_id": "a2", "tool_name": "Read"}},
		} {
			e.age(t)
			mustHook(t, e, other.event, other.input)
			if got := e.waitingFor(); got != "permission" {
				t.Fatalf("%s %v: %q", other.event, other.input, got)
			}
		}
		input := asking
		if end == "prompt" {
			input = nil
		}
		mustHook(t, e, end, input)
		if got := e.waitingFor(); got != "" {
			t.Fatalf("%s: %q", end, got)
		}
	}
}

// Ohne permission-request (älteres Plugin) ist unbekannt, wer fragt: Ein
// Werkzeugstart lässt den Hinweis stehen, ein beendetes Werkzeug nimmt ihn.
func TestOfficePermissionUnknownAsker(t *testing.T) {
	e := newOffice(t, true)
	mustHook(t, e, "session-start", nil)
	mustHook(t, e, "notification", map[string]any{"notification_type": "permission_prompt"})
	e.age(t)
	mustHook(t, e, "tool-start", map[string]any{"agent_id": "a1", "tool_name": "Read"})
	if got := e.waitingFor(); got != "permission" {
		t.Fatalf("Werkzeugstart: %q", got)
	}
	mustHook(t, e, "tool-done", map[string]any{"agent_id": "a1", "tool_name": "Read"})
	if got := e.waitingFor(); got != "" {
		t.Fatalf("beendetes Werkzeug: %q", got)
	}
}

// Fragt ein Helfer, nimmt weder `ask --wait` der Hauptsitzung den Hinweis noch
// bleibt er, wenn der Helfer ohne Ende verschwindet.
func TestOfficeHelperPermissionAskAndSnapshot(t *testing.T) {
	e := newOffice(t, true)
	mustHook(t, e, "session-start", nil)
	mustHook(t, e, "permission-request", map[string]any{"agent_id": "a1", "tool_name": "Bash"})
	mustHook(t, e, "notification", map[string]any{"notification_type": "permission_prompt"})
	e.age(t)
	e.run(t, "ask", "Weiter?", "--wait", "--timeout", "100ms")
	if got := e.waitingFor(); got != "permission" {
		t.Fatalf("nach ask: %q %v", got, e.server.Kinds())
	}
	mustHook(t, e, "stop", map[string]any{"background_tasks": []any{}})
	if got := e.waitingFor(); got != "" {
		t.Fatalf("Helfer weg: %q", got)
	}
}
