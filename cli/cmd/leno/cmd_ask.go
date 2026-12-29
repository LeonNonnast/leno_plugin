package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/LeonNonnast/leno_plugin/cli/internal/ask"
)

func init() {
	register(command{name: "ask", order: 49, run: runAsk, help: []string{
		"leno ask <datei|-> [--timeout 30m] [--no-open] [--json]\tFragebogen (leno.ask/1) als Wizard im Browser zeigen, Antworten als JSON ausgeben",
		"leno ask --check <datei|-> [--json]\tFragebogen nur prüfen",
	}})
}

// Exit-Codes von leno ask über 0, 1 und 2 hinaus.
const (
	exitAskCancelled = 3 // Abbruch im Browser oder Strg+C
	exitAskTimeout   = 4 // Zeitgrenze erreicht
	// exitAskInterrupted: von außen beendet (SIGTERM, SIGHUP), etwa durch
	// die Zeitgrenze des Werkzeugs, das den Befehl für einen Agenten ausführt.
	exitAskInterrupted = 5
)

const askUsage = "ask <datei|-> [--timeout 30m] [--no-open] [--json] | ask --check <datei|-> [--json]"

// Austauschbar für Tests: Eingabe für „-“, Browser, Signal für Strg+C.
var (
	askStdin       io.Reader = os.Stdin
	askOpenBrowser           = ask.OpenBrowser
	askNotify                = notifyAsk
	// askStarted meldet Tests die laufende Sitzung.
	askStarted = func(*ask.Session) {}
)

// notifyAsk beendet ctx bei Strg+C (Grund context.Canceled: cancelled) und
// bei SIGTERM oder SIGHUP (Grund ask.ErrTerminated: interrupted).
func notifyAsk(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancelCause(parent)
	ch := make(chan os.Signal, 1)
	for _, sig := range []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP} {
		if !signal.Ignored(sig) { // z. B. SIGHUP unter nohup bleibt ignoriert
			signal.Notify(ch, sig)
		}
	}
	go func() {
		select {
		case sig := <-ch:
			if sig == os.Interrupt {
				cancel(context.Canceled)
			} else {
				cancel(ask.ErrTerminated)
			}
		case <-ctx.Done():
		}
	}()
	return ctx, func() {
		signal.Stop(ch)
		cancel(context.Canceled)
	}
}

type askCheckOut struct {
	Format    string        `json:"format"`
	File      string        `json:"file"`
	Valid     bool          `json:"valid"`
	Steps     int           `json:"steps"`
	Questions int           `json:"questions"`
	Findings  []ask.Finding `json:"findings"`
}

func runAsk(_ string, args []string, stdout, stderr io.Writer) int {
	var (
		file              string
		check, asJSON, no bool
		timeout           = ask.DefaultTimeout
	)
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, val, hasVal := strings.Cut(a, "=")
		switch {
		case a == "--check":
			check = true
		case a == "--json":
			asJSON = true
		case a == "--no-open":
			no = true
		case name == "--timeout":
			if !hasVal {
				if i+1 >= len(args) {
					return usageError(stderr, "--timeout braucht eine Dauer, z. B. 30m")
				}
				i++
				val = args[i]
			}
			d, err := time.ParseDuration(val)
			if err != nil || d <= 0 {
				return usageError(stderr, fmt.Sprintf("--timeout %q ist keine positive Dauer (z. B. 90s, 30m, 1h)", val))
			}
			timeout = d
		case a == "-" || !strings.HasPrefix(a, "-"):
			if file != "" {
				return usageError(stderr, "ask erwartet genau eine Datei: "+askUsage)
			}
			file = a
		default:
			return usageError(stderr, fmt.Sprintf("unbekannte Option %q: %s", a, askUsage))
		}
	}
	if file == "" {
		return usageError(stderr, "ask braucht eine Datei (oder - für stdin): "+askUsage)
	}

	var data []byte
	var err error
	if file == "-" {
		data, err = io.ReadAll(askStdin)
	} else {
		data, err = os.ReadFile(file)
	}
	if err != nil {
		fmt.Fprintf(stderr, "leno ask: %v\n", err)
		return 1
	}
	form, findings := ask.Parse(data)

	if check || findings != nil {
		out := askCheckOut{Format: ask.CheckFormat, File: file, Valid: findings == nil, Findings: findings}
		if out.Findings == nil {
			out.Findings = []ask.Finding{}
		}
		if form != nil {
			out.Steps, out.Questions = form.Steps, len(form.Questions)
		}
		switch {
		case asJSON:
			enc := json.NewEncoder(stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(out)
		case check:
			printAskCheck(stdout, out)
		default:
			// Ohne --check gehört stdout den Antworten.
			printAskCheck(stderr, out)
		}
		if findings != nil {
			return 1
		}
		return 0
	}

	// Signale vor dem Server abfangen, damit kein Strg+C oder SIGTERM
	// zwischen Start und Warten verloren geht.
	ctx, stop := askNotify(context.Background())
	defer stop()
	s, err := ask.Start(form)
	if err != nil {
		fmt.Fprintf(stderr, "leno ask: %v – der Fragebogen lässt sich hier nicht im Browser zeigen; frag im Chat per Auswahl, höchstens vier Fragen je Runde.\n", err)
		return 1
	}
	askStarted(s)
	until := time.Now().Add(timeout)
	fmt.Fprintf(stderr, "Fragebogen offen unter %s – warte auf Antworten (bis %s)\n", s.URL(), until.Format("15:04"))
	if !no {
		if err := askOpenBrowser(s.URL()); err != nil {
			fmt.Fprintf(stderr, "Browser ließ sich nicht öffnen (%v); bitte die Adresse oben selbst öffnen.\n", err)
		}
	}
	r := s.Wait(ctx, timeout)
	_, _ = stdout.Write(r.Output)
	switch r.Status {
	case ask.StatusSubmitted:
		return 0
	case ask.StatusTimeout:
		fmt.Fprintf(stderr, "Zeitgrenze von %s erreicht; keine Antworten.\n", timeout)
		return exitAskTimeout
	case ask.StatusInterrupted:
		fmt.Fprintln(stderr, "Beendet durch Signal – Antworten nicht erhalten; leno ask im Hintergrund oder mit einer Zeitgrenze unter der des Werkzeugs (--timeout) starten.")
		return exitAskInterrupted
	default:
		fmt.Fprintln(stderr, "Abgebrochen; keine Antworten.")
		return exitAskCancelled
	}
}

func printAskCheck(w io.Writer, out askCheckOut) {
	if out.Valid {
		fmt.Fprintf(w, "%s: gültig (%d Schritte, %d Fragen)\n", out.File, out.Steps, out.Questions)
		return
	}
	for _, f := range out.Findings {
		fmt.Fprintf(w, "%s: %s\n", out.File, f)
	}
}
