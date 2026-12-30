package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/LeonNonnast/leno_plugin/cli/internal/ask"
)

const askExample = "../../internal/ask/testdata/example.json"

// askFull beantwortet alle Fragen, die example.json danach zeigt.
const askFull = `{"schema":"leno.ask.answers/1","title":"x","status":"submitted","answers":{
 "adr_0009":{"value":"accept","label":"Annehmen","note":""},
 "codex_fallback":{"value":true,"label":"Ja"},
 "timeout":{"value":"30m","label":"30 Minuten","note":""},
 "kinds_first":{"value":null},
 "wizard_rating":{"value":null,"note":""},
 "remarks":{"value":null}}}`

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
		c, o, e := call(append([]string{"ask", "--no-open", "--timeout", "20s"}, args...)...)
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
		if c := postAsk(t, s, "answer", askFull); c != 204 {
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

func TestAskInterruptedAndSignalOrder(t *testing.T) {
	oldNotify := askNotify
	defer func() { askNotify = oldNotify }()
	var order []string
	term := make(chan struct{})
	askNotify = func(ctx context.Context) (context.Context, context.CancelFunc) {
		order = append(order, "notify")
		ctx, cancel := context.WithCancelCause(ctx)
		go func() { <-term; cancel(ask.ErrTerminated) }()
		return ctx, func() { cancel(context.Canceled) }
	}
	code, out, errOut := runAskSession(t, []string{askExample}, func(*ask.Session) {
		order = append(order, "started")
		close(term)
	})
	if code != exitAskInterrupted || !strings.Contains(out, `"status": "interrupted"`) || !strings.Contains(errOut, "Beendet durch Signal") {
		t.Errorf("SIGTERM: code=%d out=%s err=%s", code, out, errOut)
	}
	if strings.Join(order, ",") != "notify,started" {
		t.Errorf("Reihenfolge: %v; Signale müssen vor dem Server abgefangen werden", order)
	}
}

func TestNotifyAskSignals(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Signale an sich selbst nur unter Unix")
	}
	for _, c := range []struct {
		sig  syscall.Signal
		want error
	}{{syscall.SIGTERM, ask.ErrTerminated}, {syscall.SIGINT, context.Canceled}} {
		ctx, stop := notifyAsk(context.Background())
		p, _ := os.FindProcess(os.Getpid())
		if err := p.Signal(c.sig); err != nil {
			t.Fatal(err)
		}
		select {
		case <-ctx.Done():
			if got := context.Cause(ctx); got != c.want {
				t.Errorf("%v: Grund %v, want %v", c.sig, got, c.want)
			}
		case <-time.After(5 * time.Second):
			t.Errorf("%v: nicht abgefangen", c.sig)
		}
		stop()
	}
}
