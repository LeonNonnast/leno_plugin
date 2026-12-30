package office

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"time"
)

// WatchOptions sind die Zeiten des Weck-Hooks; Null heißt Standard.
type WatchOptions struct {
	MaxLife time.Duration // unter der Zeitgrenze im Hook (43200 s)
	Appear  time.Duration // auf die Anmeldung beim Sitzungsstart warten
	Pause   time.Duration // zwischen zwei Nachfragen ohne Neues

	// Nur für Codex und nur in Tests ersetzt: Prozessliste, Start des
	// losgelösten Wächters, Nachricht in die Sitzung einreihen.
	Processes func() ([]Process, error)
	Spawn     func(HookInput) error
	Queue     func(thread, text string) error
}

func (w WatchOptions) withDefaults() WatchOptions {
	if w.MaxLife == 0 {
		w.MaxLife = 11*time.Hour + 50*time.Minute
	}
	if w.Appear == 0 {
		w.Appear = 15 * time.Second
	}
	if w.Pause == 0 {
		w.Pause = 10 * time.Second
	}
	return w
}

const longPoll = 50 // Sekunden

// wake ist der Weck-Hook für Claude Code: Er wartet im Hintergrund, bis Neues
// da ist, und meldet es mit ExitWake. Wer nicht geweckt werden will, bekommt
// nur Lebenszeichen, solange Helfer laufen.
func (h Hook) wake(o *Office, id string) int {
	client, _ := strconv.Atoi(h.Getenv("CLAUDE_PID"))
	parent := os.Getppid()
	connected := func() bool { return os.Getppid() == parent && (client <= 0 || alive(client)) }
	code := 0
	deliver := func(text string) {
		o.Store.setWatch(id, "woken")
		fmt.Fprintln(h.Stderr, text)
		code = ExitWake
	}
	if o.Config.NoWake {
		deliver = nil
	}
	h.watch(o, id, connected, deliver)
	return code
}

// watch wartet, bis Neues da ist, und übergibt den Hinweis einmal an deliver.
// Ohne deliver hält es die Sitzung nur am Leben, solange Helfer laufen.
// Es gilt immer nur der zuletzt gestartete Wächter einer Sitzung; die übrigen
// beenden sich, ebenso jeder, dessen Sitzung nicht mehr da ist.
func (h Hook) watch(o *Office, id string, connected func() bool, deliver func(text string)) {
	opt := h.Watch.withDefaults()
	raw := make([]byte, 8)
	_, _ = rand.Read(raw)
	nonce := hex.EncodeToString(raw)
	o.Store.setWatch(id, nonce)

	start := time.Now()
	current := func() bool {
		return o.Store.watching(id, nonce) && connected() && time.Since(start) < opt.MaxLife
	}
	st, ok := o.Load(id)
	for !ok && current() && time.Since(start) < opt.Appear {
		time.Sleep(min(opt.Pause, 500*time.Millisecond))
		st, ok = o.Load(id)
	}
	if !ok {
		return
	}
	failures := 0
	if deliver == nil {
		// Die Hooks, die Helfer merken, laufen nebenher: kurz warten.
		time.Sleep(min(opt.Pause, 2*time.Second))
	}
	for current() {
		if deliver == nil {
			if st, ok = o.Load(id); !ok || len(st.Helpers) == 0 {
				return
			}
		}
		asked := time.Now()
		var res SessionResponse
		ctx, cancel := context.WithTimeout(context.Background(), longPoll*time.Second+o.Timeout+8*time.Second)
		err := o.Config.request(ctx, "GET", "/me?wait="+strconv.Itoa(longPoll), st.Token, nil, &res)
		cancel()
		if !current() {
			return
		}
		if err != nil {
			if isStatus(err, 401) {
				// Ein anderer Aufruf hat die Sitzung neu angemeldet, oder sie
				// ist weg: neu lesen, sonst selbst neu anmelden.
				if again, ok := o.Load(id); ok && again.Token != st.Token {
					st = again
					continue
				}
				if o.Refresh(st) == nil {
					continue
				}
				return
			}
			if isStatus(err, 404) || isStatus(err, 409) {
				return
			}
			failures++
			time.Sleep(min(time.Duration(failures)*3*opt.Pause, 30*opt.Pause))
			continue
		}
		failures = 0
		if deliver == nil {
			time.Sleep(min(6*opt.Pause, time.Minute))
			continue
		}
		text := ""
		st, ok = o.Store.Update(id, func(s *State) {
			s.apply(res.Counts)
			if s.news() {
				text = hint(s)
				s.seen()
			}
		})
		if !ok {
			return
		}
		if text != "" {
			deliver(text)
			return
		}
		// Schon Gemeldetes lässt das Büro sofort antworten: nicht kreiseln.
		if time.Since(asked) < opt.Pause {
			time.Sleep(opt.Pause)
		}
	}
}
