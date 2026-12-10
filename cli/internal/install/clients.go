package install

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Env ist die Umgebung, in der leno die Clients findet und aufruft; Tests
// ersetzen sie, damit nie die echten Einstellungen berührt werden.
type Env struct {
	Getenv   func(string) string
	LookPath func(string) (string, error)
	// Run ruft ein Programm auf und liefert stdout; err enthält stderr.
	Run func(prog string, args ...string) (string, error)
	// Writable meldet, ob leno im Ordner schreiben darf (nil = ja).
	Writable func(dir string) error
}

// DefaultTimeout begrenzt einen Aufruf eines Clients. Antwortet er nicht
// rechtzeitig (z. B. hängt codex plugin list bei manchen Installationen),
// bricht leno ab und meldet das, statt minutenlang zu warten. Die Variable
// LENO_CLIENT_TIMEOUT ändert die Grenze (z. B. 45s oder 45).
const DefaultTimeout = 20 * time.Second

// TimeoutError meldet einen Client, der nicht rechtzeitig geantwortet hat.
type TimeoutError struct {
	Cmd   string        // Aufruf ohne Pfad, z. B. „codex plugin list --json“
	After time.Duration // Zeitgrenze
}

func (e *TimeoutError) Error() string {
	return fmt.Sprintf("keine Antwort auf %s nach %s, abgebrochen", e.Cmd, seconds(e.After))
}

// seconds schreibt eine Dauer als Sekunden, z. B. „20 s“.
func seconds(d time.Duration) string {
	return strings.Replace(strconv.FormatFloat(d.Seconds(), 'f', -1, 64), ".", ",", 1) + " s"
}

// clientTimeout liest LENO_CLIENT_TIMEOUT; ungültig, leer oder nicht
// positiv ergibt DefaultTimeout.
func clientTimeout(getenv func(string) string) time.Duration {
	v := strings.TrimSpace(getenv("LENO_CLIENT_TIMEOUT"))
	if v == "" {
		return DefaultTimeout
	}
	if _, err := strconv.ParseFloat(v, 64); err == nil {
		v += "s" // reine Zahl: Sekunden
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return DefaultTimeout
	}
	return d
}

// DefaultEnv nutzt die echte Umgebung.
func DefaultEnv() Env {
	return Env{
		Getenv:   os.Getenv,
		LookPath: exec.LookPath,
		Run:      runner(clientTimeout(os.Getenv)),
		Writable: writable,
	}
}

// runner ruft ein Programm mit Zeitgrenze auf. stdin bleibt leer (nil heißt
// bei os/exec: das Null-Gerät), damit kein Client auf Eingaben wartet.
func runner(limit time.Duration) func(prog string, args ...string) (string, error) {
	return func(prog string, args ...string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), limit)
		defer cancel()
		cmd := exec.CommandContext(ctx, prog, args...)
		var out, errb bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errb
		// Hält ein Kindprozess die Ausgabe offen, wartet Wait nach dem
		// Abbruch nicht länger als das.
		cmd.WaitDelay = 2 * time.Second
		killGroup(cmd)
		err := cmd.Start()
		if err == nil {
			stop := onInterrupt(cmd)
			err = cmd.Wait()
			stop()
		}
		if errors.Is(err, exec.ErrWaitDelay) && cmd.ProcessState != nil && cmd.ProcessState.Success() {
			// Fertig, nur ein Kindprozess hielt die Ausgabe noch offen.
			return out.String(), nil
		}
		if err != nil {
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return out.String(), &TimeoutError{Cmd: strings.Join(append([]string{filepath.Base(prog)}, args...), " "), After: limit}
			}
			msg := lastLines(errb.String(), 3)
			if msg == "" {
				msg = lastLines(out.String(), 3)
			}
			if msg == "" {
				msg = err.Error()
			}
			return out.String(), errors.New(msg)
		}
		return out.String(), nil
	}
}

// lastLines liefert die letzten n nicht leeren Zeilen, durch „ · “ getrennt.
func lastLines(s string, n int) string {
	var lines []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "WARNING:") {
			lines = append(lines, l)
		}
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, " · ")
}

// Client ist ein Assistent, in dem leno den Marketplace einrichtet.
type Client struct {
	ID      string // claude, codex
	Name    string // Claude Code, Codex
	Program string
	confEnv string // Umgebungsvariable für den Einstellungsordner
	confDir string // Standard unter HOME
	Mods    bool   // lädt Mods
}

// Clients sind die unterstützten Clients in fester Reihenfolge.
var Clients = []Client{
	{ID: "claude", Name: "Claude Code", Program: "claude", confEnv: "CLAUDE_CONFIG_DIR", confDir: ".claude", Mods: true},
	{ID: "codex", Name: "Codex", Program: "codex", confEnv: "CODEX_HOME", confDir: ".codex"},
}

// ConfigDir ist der Einstellungsordner des Clients.
func (c Client) ConfigDir(getenv func(string) string) string {
	if d := getenv(c.confEnv); d != "" {
		return d
	}
	if h := getenv("HOME"); h != "" {
		return filepath.Join(h, c.confDir)
	}
	return ""
}

// installed ist ein installiertes Plugin im Client.
type installed struct {
	Version string
	Enabled bool
}

// state ist der Stand des Marketplace in einem Client.
type state struct {
	Source  string               // Ort, aus dem der Marketplace eingetragen ist; leer: nicht eingetragen
	Known   bool                 // Marketplace ist eingetragen
	Read    bool                 // Liste der Marketplaces gelesen; Known gilt nur dann
	Plugins map[string]installed // Plugins dieses Marketplace nach Name
}

// markets liest die eingetragenen Marketplaces des Clients: Name → Ort.
func (c Client) markets(env Env, prog string) (map[string]string, error) {
	out, err := env.Run(prog, "plugin", "marketplace", "list", "--json")
	if err != nil {
		return nil, fmt.Errorf("Eingetragene Marketplaces nicht lesbar: %w", err)
	}
	m := map[string]string{}
	switch c.ID {
	case "claude":
		var l []struct {
			Name, Path, Repo, URL, InstallLocation string
		}
		if err := json.Unmarshal([]byte(out), &l); err != nil {
			return nil, fmt.Errorf("Antwort von %s plugin marketplace list unverständlich: %v", c.Program, err)
		}
		for _, x := range l {
			m[x.Name] = first(x.Path, x.Repo, x.URL, x.InstallLocation)
		}
	case "codex":
		var l struct {
			Marketplaces []struct {
				Name              string
				Root              string
				MarketplaceSource struct{ Source string } `json:"marketplaceSource"`
			}
		}
		if err := json.Unmarshal([]byte(out), &l); err != nil {
			return nil, fmt.Errorf("Antwort von %s plugin marketplace list unverständlich: %v", c.Program, err)
		}
		for _, x := range l.Marketplaces {
			m[x.Name] = first(x.MarketplaceSource.Source, x.Root)
		}
	}
	return m, nil
}

// read liest den Stand des Marketplace name im Client.
func (c Client) read(env Env, prog, name string) (state, error) {
	st := state{Plugins: map[string]installed{}}
	ms, err := c.markets(env, prog)
	if err != nil {
		return st, err
	}
	st.Source, st.Known = ms[name]
	st.Read = true
	out, err := env.Run(prog, "plugin", "list", "--json")
	if err != nil {
		return st, fmt.Errorf("Installierte Plugins nicht lesbar: %w", err)
	}
	suffix := "@" + name
	switch c.ID {
	case "claude":
		var l []struct {
			ID      string `json:"id"`
			Version string `json:"version"`
			Enabled bool   `json:"enabled"`
		}
		if err := json.Unmarshal([]byte(out), &l); err != nil {
			return st, fmt.Errorf("Antwort von %s plugin list unverständlich: %v", c.Program, err)
		}
		for _, p := range l {
			if n, ok := strings.CutSuffix(p.ID, suffix); ok && n != "" {
				st.Plugins[n] = installed{Version: p.Version, Enabled: p.Enabled}
			}
		}
	case "codex":
		var l struct {
			Installed []struct {
				PluginID  string `json:"pluginId"`
				Version   string `json:"version"`
				Enabled   bool   `json:"enabled"`
				Installed *bool  `json:"installed"`
			} `json:"installed"`
		}
		if err := json.Unmarshal([]byte(out), &l); err != nil {
			return st, fmt.Errorf("Antwort von %s plugin list unverständlich: %v", c.Program, err)
		}
		for _, p := range l.Installed {
			if p.Installed != nil && !*p.Installed {
				continue
			}
			if n, ok := strings.CutSuffix(p.PluginID, suffix); ok && n != "" {
				st.Plugins[n] = installed{Version: p.Version, Enabled: p.Enabled}
			}
		}
	}
	return st, nil
}

// Aufrufe der Clients je Schritt.
func (c Client) addMarketplace(dir string) []string {
	return []string{"plugin", "marketplace", "add", dir, "--json"}
}

func (c Client) removeMarketplace(name string) []string {
	return []string{"plugin", "marketplace", "remove", name, "--json"}
}

func (c Client) installPlugin(id string) []string {
	if c.ID == "codex" {
		return []string{"plugin", "add", id, "--json"}
	}
	return []string{"plugin", "install", id, "--json"}
}

// updatePlugin: Codex aktualisiert über ein erneutes plugin add.
func (c Client) updatePlugin(id string) []string {
	if c.ID == "codex" {
		return []string{"plugin", "add", id, "--json"}
	}
	return []string{"plugin", "update", id, "--json"}
}

func (c Client) removePlugin(id string) []string {
	if c.ID == "codex" {
		return []string{"plugin", "remove", id, "--json"}
	}
	return []string{"plugin", "uninstall", id, "--json"}
}

func first(s ...string) string {
	for _, x := range s {
		if strings.TrimSpace(x) != "" {
			return x
		}
	}
	return ""
}

// samePlace meldet, ob zwei Angaben denselben Ordner meinen; andere Quellen
// (z. B. Git) müssen wörtlich gleich sein.
func samePlace(a, b string) bool {
	if a == b {
		return true
	}
	ca, ea := canon(a)
	cb, eb := canon(b)
	return ea == nil && eb == nil && ca == cb
}

func canon(p string) (string, error) {
	if !filepath.IsAbs(p) {
		return "", errors.New("kein Pfad")
	}
	r, err := filepath.EvalSymlinks(p)
	if err != nil {
		return filepath.Clean(p), nil
	}
	return r, nil
}
