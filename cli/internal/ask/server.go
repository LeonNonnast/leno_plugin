package ask

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// DefaultTimeout ist die Zeitgrenze, nach der leno ask ohne Antworten endet (ADR-0009).
const DefaultTimeout = 30 * time.Minute

// maxBody begrenzt Antworten und Abbruch aus dem Browser.
const maxBody = 1 << 20

// Result ist der Ausgang einer Sitzung: Status und das Ergebnis als JSON
// (leno.ask.answers/1) für stdout.
type Result struct {
	Status string
	Output []byte
}

// Session ist ein laufender Server für einen Fragebogen. Er hört nur auf
// 127.0.0.1, liefert die Seite nur unter /<schlüssel>/ und nimmt genau ein
// Absenden oder einen Abbruch an.
type Session struct {
	form *Form
	key  string
	page []byte
	ln   net.Listener
	srv  *http.Server
	port string

	mu     sync.Mutex
	closed bool
	result Result
	done   chan struct{} // geschlossen, sobald result feststeht
}

// Start öffnet einen Port auf 127.0.0.1 und beginnt zu dienen. Ein Fehler
// heißt meist, dass kein Port geöffnet werden darf (z. B. Sandbox).
func Start(f *Form) (*Session, error) {
	key, err := NewKey()
	if err != nil {
		return nil, fmt.Errorf("Schlüssel nicht erzeugt: %w", err)
	}
	pg, err := Render(f, key)
	if err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("kein lokaler Port: %w", err)
	}
	s := &Session{form: f, key: key, page: pg, ln: ln, done: make(chan struct{})}
	s.port = strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	s.srv = &http.Server{
		Handler:           s,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          log.New(io.Discard, "", 0),
	}
	go func() { _ = s.srv.Serve(ln) }()
	return s, nil
}

// URL ist die Adresse der Seite mit Schlüssel.
func (s *Session) URL() string { return "http://127.0.0.1:" + s.port + "/" + s.key + "/" }

// Key ist der einmalige Schlüssel.
func (s *Session) Key() string { return s.key }

// ErrTerminated ist der Grund (context.Cause), wenn leno von außen beendet
// wird (SIGTERM, SIGHUP) statt per Strg+C; Wait meldet dann interrupted.
var ErrTerminated = errors.New("beendet durch Signal")

// Wait wartet auf Absenden oder Abbruch im Browser, auf ctx (Strg+C:
// cancelled, mit Grund ErrTerminated: interrupted) oder auf die Zeitgrenze (timeout) und fährt den Server danach
// herunter. Eine laufende Antwort an den Browser wird noch zu Ende geschickt.
func (s *Session) Wait(ctx context.Context, timeout time.Duration) Result {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-s.done:
	case <-ctx.Done():
		status := StatusCancelled
		if errors.Is(context.Cause(ctx), ErrTerminated) {
			status = StatusInterrupted
		}
		s.finish(status, nil)
	case <-timer.C:
		s.finish(StatusTimeout, nil)
	}
	s.Close()
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.result
}

// Close fährt den Server herunter; offene Anfragen haben kurz Zeit, fertig zu werden.
func (s *Session) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := s.srv.Shutdown(ctx); err != nil {
		_ = s.srv.Close()
	}
}

// finish legt den Ausgang fest, wenn noch keiner feststeht; das erste
// Absenden gewinnt. Ist schon entschieden, liefert es den alten Ausgang
// nicht erneut, sondern ein leeres Ergebnis.
func (s *Session) finish(status string, output []byte) Result {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return Result{}
	}
	s.closed = true
	if output == nil {
		output = s.form.Closed(status)
	}
	r := Result{Status: status, Output: output}
	s.result = r
	close(s.done)
	return r
}

func (s *Session) isClosed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}

func (s *Session) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	// Nur die eigene Adresse; schützt gegen DNS-Rebinding.
	if r.Host != "127.0.0.1:"+s.port && r.Host != "localhost:"+s.port {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	base := "/" + s.key + "/"
	switch r.URL.Path {
	case "/" + s.key:
		http.Redirect(w, r, base, http.StatusFound)
	case base:
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		if r.Method == http.MethodHead {
			return
		}
		_, _ = w.Write(s.page)
	case base + "answer":
		s.post(w, r, s.answer)
	case base + "cancel":
		s.post(w, r, func(w http.ResponseWriter, _ []byte) {
			if s.finish(StatusCancelled, nil).Status == "" {
				http.Error(w, "already closed", http.StatusConflict)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})
	default:
		http.NotFound(w, r)
	}
}

// post prüft Methode, Schlüssel im Header und Herkunft, liest den Körper
// begrenzt und ruft next.
func (s *Session) post(w http.ResponseWriter, r *http.Request, next func(http.ResponseWriter, []byte)) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Leno-Key")), []byte(s.key)) != 1 {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if o := r.Header.Get("Origin"); o != "" && o != "null" && o != "http://127.0.0.1:"+s.port && o != "http://localhost:"+s.port {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			http.Error(w, "request too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if s.isClosed() {
		http.Error(w, "already closed", http.StatusConflict)
		return
	}
	next(w, body)
}

func (s *Session) answer(w http.ResponseWriter, body []byte) {
	out, err := s.form.Answers(body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if s.finish(StatusSubmitted, out).Status == "" {
		http.Error(w, "already submitted", http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
