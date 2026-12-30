package main

import "testing"

func TestOfficeReportsPermissionOnlyForPermission(t *testing.T) {
	e := newOffice(t, true)
	mustHook(t, e, "session-start", nil)
	waitingFor := func() (got string) {
		e.server.Do(func() {
			for _, s := range e.server.Sessions {
				got = s.WaitingFor
			}
		})
		return got
	}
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
