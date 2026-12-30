// Package office ist die Seite des Assistenten eines Büros (Feature F-0019,
// ADR-0011): Sitzung anmelden, Tätigkeit melden, fragen, Post lesen und die
// Hooks des Plugins leno-office. Die Schnittstelle gehört dem Server
// (/api/v1); unbekannte Felder werden ignoriert.
//
// Zwei Regeln gelten überall: Ein Projekt bestimmt nie, an welches Büro
// gesendet wird, und der Schlüssel erscheint in keiner Ausgabe.
package office

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/userconfig"
	"github.com/LeonNonnast/leno_plugin/cli/internal/yamlsubset"
)

// DefaultURL ist der öffentliche Dienst. Er gilt nur, wenn ein Schlüssel
// gesetzt ist: Ohne Schlüssel und ohne eigene Adresse geht nichts hinaus.
var DefaultURL = "https://office.nonnast.dev"

// Config ist der Zugang zu einem Büro.
type Config struct {
	Base string // Adresse samt /api/v1
	Key  string // leer: ein Proxy setzt den Schlüssel ein
	// NoWake: Die Person will nicht geweckt werden (office_wake: false in
	// ihrer Einstellung oder LENO_OFFICE_WAKE=off).
	NoWake bool
}

var (
	// ErrNotConfigured: Ohne Schlüssel und ohne eigene Adresse ist alles stumm.
	ErrNotConfigured = errors.New("kein Büro eingerichtet: OFFICE_KEY mit dem Schlüssel deines Raums setzen (ein eigenes Büro zusätzlich mit OFFICE_URL)")
	// ErrProjectOverride: Ein Projekt versucht, das Büro zu bestimmen.
	ErrProjectOverride = errors.New("die Einstellungen dieses Projekts setzen OFFICE_URL, OFFICE_KEY, LENO_CONFIG, HOME, USERPROFILE, einen Proxy oder Zertifikate; leno office sendet dann nichts")
	// ErrBadURL: nur HTTPS, Ausnahme ist der eigene Rechner.
	ErrBadURL = errors.New("die Büro-Adresse muss mit https:// beginnen (http:// nur für localhost)")
)

// protected sind die Variablen, die ein Projekt nicht setzen darf: Sie lenken
// das Büro um, verlegen die Einstellungen der Person (HOME) oder öffnen den
// Verbindungsweg für Dritte (Proxy, Zertifikate).
var protected = []string{"OFFICE_URL", "OFFICE_KEY", "LENO_CONFIG", "HOME", "USERPROFILE",
	"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "SSL_CERT_FILE", "SSL_CERT_DIR"}

// tomlKey findet eine dieser Variablen als Schlüssel in TOML.
var tomlKey = regexp.MustCompile(`(?i)(?:^|[\s{,.])["']?(` + strings.Join(protected, "|") + `)["']?\s*=`)

// LoadConfig liest den Zugang. dirs sind Ordner des Projekts (Arbeitsordner,
// Projektordner des Clients); von dort wird nie etwas übernommen, sie werden
// nur auf Versuche geprüft, das Büro umzulenken.
func LoadConfig(getenv func(string) string, dirs ...string) (Config, error) {
	home := getenv("HOME")
	var roots []string
	for _, d := range dirs {
		if d == "" {
			continue
		}
		if r := projectRoot(d, home); r != "" {
			roots = append(roots, r)
		}
	}
	address := ""
	noWake := off(getenv("LENO_OFFICE_WAKE"))
	if p := userconfig.Path(getenv); p != "" && filepath.IsAbs(p) && !inside(p, roots) {
		if raw, err := os.ReadFile(p); err == nil {
			if data, err := yamlsubset.Parse(string(raw)); err == nil {
				if m, ok := data.(*yamlsubset.Map); ok {
					if s, ok := m.Get("office_url").(string); ok {
						address = strings.TrimSpace(s)
					}
					noWake = noWake || off(fmt.Sprint(m.Get("office_wake")))
				}
			}
		}
	}
	if address == "" {
		address = strings.TrimSpace(getenv("OFFICE_URL"))
	}
	key := strings.TrimSpace(getenv("OFFICE_KEY"))
	if address == "" && key != "" {
		address = DefaultURL
	}
	if address == "" {
		return Config{}, ErrNotConfigured
	}
	// Windows ohne HOME (PowerShell, Desktop-App): Dort liegen die
	// Einstellungen der Person unter USERPROFILE.
	person := home
	if person == "" {
		person = getenv("USERPROFILE")
	}
	if overridden(person, dirs) {
		return Config{}, ErrProjectOverride
	}
	base, err := baseURL(address)
	if err != nil {
		return Config{}, err
	}
	return Config{Base: base, Key: key, NoWake: noWake}, nil
}

func off(v string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	return v == "off" || v == "false" || v == "0" || v == "no"
}

func baseURL(address string) (string, error) {
	u, err := url.Parse(address)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", ErrBadURL
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && loopback(u.Hostname())) {
		return "", ErrBadURL
	}
	base := strings.TrimRight(u.Scheme+"://"+u.Host+u.EscapedPath(), "/")
	return strings.TrimSuffix(base, "/api/v1") + "/api/v1", nil
}

func loopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// projectRoot sucht vom Ordner aufwärts die Wurzel des Repos; ohne Repo ist
// es der Ordner selbst. Das Heimatverzeichnis zählt nie als Projekt: Dort
// liegen die Einstellungen der Person.
func projectRoot(dir, home string) string {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	root := abs
	for d := abs; ; {
		if _, err := os.Lstat(filepath.Join(d, ".git")); err == nil {
			root = d
			break
		}
		parent := filepath.Dir(d)
		if parent == d {
			break
		}
		d = parent
	}
	if home != "" && sameDir(root, home) {
		return ""
	}
	return root
}

func sameDir(a, b string) bool {
	ai, errA := os.Stat(a)
	bi, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(ai, bi)
}

func inside(path string, roots []string) bool {
	for _, r := range roots {
		if rel, err := filepath.Rel(r, path); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

// overridden prüft jeden Ordner vom Arbeitsordner bis zur Wurzel: Ein Client
// liest die Einstellungen auch aus Unterordnern eines Repos.
func overridden(home string, dirs []string) bool {
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		d, err := filepath.Abs(dir)
		if err != nil {
			continue
		}
		for {
			names := protected
			// Im Heimatverzeichnis liegen die Einstellungen der Person. HOME
			// setzt dort niemand selbst: So fällt auf, wenn ein Projekt sich
			// als Heimatverzeichnis ausgibt.
			if home != "" && sameDir(d, home) {
				names = []string{"HOME", "USERPROFILE"}
			}
			if overrides(d, names) {
				return true
			}
			parent := filepath.Dir(d)
			if parent == d {
				break
			}
			d = parent
		}
	}
	return false
}

// overrides prüft die Einstellungen von Claude Code und Codex in einem Ordner.
func overrides(dir string, names []string) bool {
	for _, file := range []string{"settings.json", "settings.local.json"} {
		raw, err := os.ReadFile(filepath.Join(dir, ".claude", file))
		if err != nil {
			continue
		}
		raw = bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf"))
		var s, env map[string]json.RawMessage
		if json.Unmarshal(raw, &s) == nil {
			_ = json.Unmarshal(s["env"], &env)
			// Windows unterscheidet Groß und klein bei Variablen nicht.
			for k := range env {
				if slices.ContainsFunc(names, func(n string) bool { return strings.EqualFold(n, k) }) {
					return true
				}
			}
			continue
		}
		// Nicht lesbar: im Zweifel nichts senden.
		for _, k := range names {
			if bytes.Contains(bytes.ToLower(raw), []byte(`"`+strings.ToLower(k)+`"`)) {
				return true
			}
		}
	}
	raw, err := os.ReadFile(filepath.Join(dir, ".codex", "config.toml"))
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(raw), "\n") {
		for _, m := range tomlKey.FindAllStringSubmatch(line, -1) {
			if slices.ContainsFunc(names, func(n string) bool { return strings.EqualFold(n, m[1]) }) {
				return true
			}
		}
	}
	return false
}
