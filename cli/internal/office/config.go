// Package office ist die Seite des Assistenten eines Büros (Feature F-0019,
// ADR-0011): Sitzung anmelden, Tätigkeit melden, fragen, Post lesen und die
// Hooks des Plugins leno-office. Die Schnittstelle gehört dem Server
// (/api/v1); unbekannte Felder werden ignoriert.
//
// Zwei Regeln gelten überall: Ein Projekt bestimmt nie, an welches Büro
// gesendet wird, und der Schlüssel erscheint in keiner Ausgabe.
package office

import (
	"encoding/json"
	"errors"
	"net"
	"net/url"
	"os"
	"path/filepath"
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
}

var (
	// ErrNotConfigured: Ohne Schlüssel und ohne eigene Adresse ist alles stumm.
	ErrNotConfigured = errors.New("kein Büro eingerichtet: OFFICE_KEY mit dem Schlüssel deines Raums setzen (ein eigenes Büro zusätzlich mit OFFICE_URL)")
	// ErrProjectOverride: Ein Projekt versucht, das Büro zu bestimmen.
	ErrProjectOverride = errors.New("die Einstellungen dieses Projekts setzen OFFICE_URL, OFFICE_KEY oder LENO_CONFIG; leno office sendet dann nichts")
	// ErrBadURL: nur HTTPS, Ausnahme ist der eigene Rechner.
	ErrBadURL = errors.New("die Büro-Adresse muss mit https:// beginnen (http:// nur für localhost)")
)

// protected sind die Variablen, die ein Projekt nicht setzen darf.
var protected = []string{"OFFICE_URL", "OFFICE_KEY", "LENO_CONFIG"}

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
	if p := userconfig.Path(getenv); p != "" && filepath.IsAbs(p) && !inside(p, roots) {
		if raw, err := os.ReadFile(p); err == nil {
			if data, err := yamlsubset.Parse(string(raw)); err == nil {
				if m, ok := data.(*yamlsubset.Map); ok {
					if s, ok := m.Get("office_url").(string); ok {
						address = strings.TrimSpace(s)
					}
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
	for _, r := range roots {
		if overrides(r) {
			return Config{}, ErrProjectOverride
		}
	}
	base, err := baseURL(address)
	if err != nil {
		return Config{}, err
	}
	return Config{Base: base, Key: key}, nil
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

// overrides prüft die Projekteinstellungen von Claude Code und Codex.
func overrides(root string) bool {
	for _, name := range []string{"settings.json", "settings.local.json"} {
		raw, err := os.ReadFile(filepath.Join(root, ".claude", name))
		if err != nil {
			continue
		}
		var s struct {
			Env map[string]any `json:"env"`
		}
		if json.Unmarshal(raw, &s) != nil {
			continue
		}
		for _, k := range protected {
			if _, ok := s.Env[k]; ok {
				return true
			}
		}
	}
	if raw, err := os.ReadFile(filepath.Join(root, ".codex", "config.toml")); err == nil {
		for _, k := range protected {
			if strings.Contains(string(raw), k) {
				return true
			}
		}
	}
	return false
}
