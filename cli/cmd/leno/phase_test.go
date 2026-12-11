package main

// leno phase (Feature design-phases, AC-07): Aufruf, Exit-Codes, Hilfe. Die
// Regeln prüft internal/phase.

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPhase(t *testing.T) {
	dir := fixture(t, "design")
	code, out, errOut := call("--root", dir, "phase", "F-0007")
	if code != 0 || errOut != "" || out != "F-0007  test       Erinnerungen – Kein Task deckt AC-02 ab.\n" {
		t.Fatalf("code=%d err=%q\n%s", code, errOut, out)
	}
	code, out, _ = call("--root", dir, "phase", "--json")
	var r struct {
		Format string
		Query  *string
		Items  []struct{ ID, Phase, Reason string }
	}
	if code != 0 || json.Unmarshal([]byte(out), &r) != nil || r.Format != "leno.phase/1" || r.Query != nil || len(r.Items) != 11 {
		t.Fatalf("code=%d\n%s", code, out)
	}
	for _, it := range r.Items {
		if it.Phase == "done" || it.Reason == "" {
			t.Errorf("Zeile ohne Grund oder erledigt: %+v", it)
		}
	}
	if code, out, _ := call("--root", dir, "phase", "D-0099"); code != 1 || out != "D-0099 gibt es nicht.\n" {
		t.Errorf("code=%d out=%q", code, out)
	}
	if code, _, _ := call("--root", dir, "phase", "F-0001", "F-0002"); code != 2 {
		t.Errorf("zwei Kennungen: code=%d", code)
	}
	if code, _, _ := call("--root", dir, "phase", "--gibtsnicht"); code != 2 {
		t.Errorf("unbekannte Option: code=%d", code)
	}
	if _, out, _ := call("help"); !strings.Contains(out, "leno phase [kennung] [--json]") {
		t.Errorf("Hilfe ohne phase:\n%s", out)
	}
}
