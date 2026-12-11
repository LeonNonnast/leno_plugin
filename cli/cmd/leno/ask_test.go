package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeonNonnast/my-plugins/cli/internal/ask"
)

const askExample = "../../internal/ask/testdata/example.json"

func TestAskCheck(t *testing.T) {
	code, out, errOut := call("ask", "--check", askExample)
	if code != 0 || !strings.Contains(out, "gültig (4 Schritte, 8 Fragen)") || errOut != "" {
		t.Errorf("code=%d out=%q err=%q", code, out, errOut)
	}

	bad := filepath.Join(t.TempDir(), "bad.json")
	os.WriteFile(bad, []byte(`{"schema":"leno.ask/1","title":"T","steps":[{"id":"s","questions":[
		{"id":"a","kind":"single","label":"A","context":{},"options":[{"value":"x","label":"X"},{"value":"y","label":"Y"}]}]}]}`), 0o644)
	code, out, _ = call("ask", "--check", bad)
	if code != 1 || !strings.Contains(out, "bad.json: steps[0].questions[0].context.why fehlt") {
		t.Errorf("code=%d out=%q", code, out)
	}
	code, out, _ = call("ask", "--check", "--json", bad)
	var res struct {
		Format   string
		Valid    bool
		Findings []ask.Finding
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 1 || res.Format != "leno.ask-check/1" || res.Valid ||
		len(res.Findings) != 1 || res.Findings[0].Path != "steps[0].questions[0].context.why" {
		t.Errorf("code=%d out=%s err=%v", code, out, err)
	}
	// Ohne --check: Befunde auf stderr, stdout bleibt leer.
	code, out, errOut = call("ask", "--no-open", bad)
	if code != 1 || out != "" || !strings.Contains(errOut, "context.why fehlt") {
		t.Errorf("ask ungültig: code=%d out=%q err=%q", code, out, errOut)
	}
	// stdin
	old := askStdin
	defer func() { askStdin = old }()
	data, _ := os.ReadFile(askExample)
	askStdin = bytes.NewReader(data)
	if code, out, _ := call("ask", "--check", "-"); code != 0 || !strings.HasPrefix(out, "-: gültig") {
		t.Errorf("stdin: code=%d out=%q", code, out)
	}
}

func TestAskUsage(t *testing.T) {
	for _, args := range [][]string{
		{"ask"},
		{"ask", "a.json", "b.json"},
		{"ask", "--timeout", "x", "a.json"},
		{"ask", "--timeout", "-1m", "a.json"},
		{"ask", "--timeout"},
		{"ask", "--gibtsnicht", "a.json"},
	} {
		if code, _, _ := call(args...); code != 2 {
			t.Errorf("%v: code=%d", args, code)
		}
	}
	if code, _, errOut := call("ask", "gibtsnicht.json"); code != 1 || !strings.Contains(errOut, "gibtsnicht.json") {
		t.Errorf("fehlende Datei: code=%d err=%q", code, errOut)
	}
}

// runAskSession startet leno ask im Hintergrund und ruft act mit der Sitzung.
func runAskSession(t *testing.T, args []string, act func(s *ask.Session)) (int, string, string) {
	t.Helper()
	oldStarted, oldOpen := askStarted, askOpenBrowser
	defer func() { askStarted, askOpenBrowser = oldStarted, oldOpen }()
	askOpenBrowser = func(string) error { t.Error("Browser geöffnet trotz --no-open"); return nil }
	started := make(chan *ask.Session, 1)
	askStarted = func(s *ask.Session) { started <- s }
	type res struct {
		code     int
		out, err string
	}
	done := make(chan res, 1)
	go func() {
		c, o, e := call(append([]string{"ask", "--no-open"}, args...)...)
		done <- res{c, o, e}
	}()
	select {
	case s := <-started:
		act(s)
	case r := <-done:
		t.Fatalf("beendet ohne Sitzung: %d %s", r.code, r.err)
	}
	r := <-done
	return r.code, r.out, r.err
}

func postAsk(t *testing.T, s *ask.Session, path, body string) int {
	t.Helper()
	req, _ := http.NewRequest("POST", s.URL()+path, strings.NewReader(body))
	req.Header.Set("X-Leno-Key", s.Key())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

func TestAskSubmit(t *testing.T) {
	code, out, errOut := runAskSession(t, []string{askExample}, func(s *ask.Session) {
		resp, err := http.Get(s.URL())
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("GET: %v", err)
		}
		resp.Body.Close()
		if c := postAsk(t, s, "answer", `{"schema":"leno.ask.answers/1","status":"submitted","answers":{"adr_0009":{"value":"accept","label":"Annehmen","note":""}}}`); c != 204 {
			t.Errorf("answer: %d", c)
		}
	})
	if code != 0 || !strings.Contains(errOut, "Fragebogen offen unter http://127.0.0.1:") || !strings.Contains(errOut, "warte auf Antworten (bis ") {
		t.Errorf("code=%d err=%q", code, errOut)
	}
	var res struct {
		Schema, Status string
		Answers        map[string]struct{ Value any }
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil || res.Schema != "leno.ask.answers/1" || res.Status != "submitted" || res.Answers["adr_0009"].Value != "accept" {
		t.Errorf("out=%s err=%v", out, err)
	}
}

func TestAskCancelTimeoutInterrupt(t *testing.T) {
	code, out, _ := runAskSession(t, []string{askExample}, func(s *ask.Session) {
		postAsk(t, s, "cancel", "{}")
	})
	if code != exitAskCancelled || !strings.Contains(out, `"status": "cancelled"`) {
		t.Errorf("cancel: code=%d out=%s", code, out)
	}

	code, out, errOut := runAskSession(t, []string{"--timeout", "100ms", askExample}, func(*ask.Session) {})
	if code != exitAskTimeout || !strings.Contains(out, `"status": "timeout"`) || !strings.Contains(errOut, "Zeitgrenze") {
		t.Errorf("timeout: code=%d out=%s err=%s", code, out, errOut)
	}

	oldNotify := askNotify
	defer func() { askNotify = oldNotify }()
	interrupt := make(chan struct{})
	askNotify = func(ctx context.Context) (context.Context, context.CancelFunc) {
		ctx, cancel := context.WithCancel(ctx)
		go func() { <-interrupt; cancel() }()
		return ctx, cancel
	}
	code, out, _ = runAskSession(t, []string{askExample}, func(*ask.Session) { close(interrupt) })
	if code != exitAskCancelled || !strings.Contains(out, `"status": "cancelled"`) {
		t.Errorf("Strg+C: code=%d out=%s", code, out)
	}
}
