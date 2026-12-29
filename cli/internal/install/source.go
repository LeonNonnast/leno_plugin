// Package install richtet den Marketplace mit seinen Plugins in Claude Code
// und Codex ein, bringt ihn auf den aktuellen Stand, zeigt ihn an und
// entfernt ihn wieder (Feature installation, F-0004).
//
// leno schreibt die Einstellungen der Clients nicht selbst, sondern ruft
// deren eigene Befehle auf (claude plugin …, codex plugin …) und liest den
// Stand aus deren JSON-Ausgabe. Geändert wird nur, wenn der Aufrufer es
// ausdrücklich verlangt (Apply); sonst entsteht nur der Plan.
package install

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects/component"
	"github.com/LeonNonnast/leno_plugin/cli/internal/userconfig"
)

// manifestPath ist das Manifest eines Marketplace, relativ zu seinem Ordner.
const manifestPath = ".claude-plugin/marketplace.json"

// Marketplace ist der Marketplace, aus dem installiert wird.
type Marketplace struct {
	Name    string   `json:"name"`
	Path    string   `json:"path"` // Ordner, absolut
	From    string   `json:"from"` // woher der Ort stammt: option, config, repo
	Plugins []Plugin `json:"-"`
}

// Plugin ist ein Plugin aus dem Manifest des Marketplace.
type Plugin struct {
	Name    string
	Version string // aus plugin.json, sonst aus dem Manifest; leer, wenn unbekannt
	Mod     bool   // nur für Claude Code (ADR-0006)
	Problem string // warum es nicht eingerichtet werden kann; leer, wenn alles passt
}

// Problem ist ein Abbruch mit nächstem Schritt.
type Problem struct {
	Text string
	Next string
}

func (p *Problem) Error() string { return p.Text }

// FindMarketplace bestimmt den Ordner des Marketplace (Vorschlag, offen):
// from, sonst marketplace: aus der Nutzereinstellung, sonst root, wenn es
// ein Marketplace ist. Danach liest es dessen Manifest.
func FindMarketplace(from, root string, getenv func(string) string) (*Marketplace, error) {
	dir, origin := "", ""
	switch {
	case strings.TrimSpace(from) != "":
		dir, origin = userconfig.ExpandHome(strings.TrimSpace(from), getenv("HOME")), "option"
	default:
		if m := userconfig.Read(getenv); m != nil {
			if s, ok := m.Get("marketplace").(string); ok && strings.TrimSpace(s) != "" {
				dir, origin = userconfig.ExpandHome(strings.TrimSpace(s), getenv("HOME")), "config"
			}
		}
		if dir == "" && root != "" && isFile(filepath.Join(root, filepath.FromSlash(manifestPath))) {
			dir, origin = root, "repo"
		}
	}
	if dir == "" {
		return nil, &Problem{
			Text: "Kein Marketplace gefunden: Weder --from noch marketplace: in der Nutzereinstellung (" + userconfig.Path(getenv) + ") ist angegeben, und dieser Ordner ist kein Marketplace.",
			Next: "--from <ordner des Marketplace> angeben oder im Ordner des Marketplace aufrufen",
		}
	}
	abs, err := filepath.Abs(filepath.FromSlash(dir))
	if err != nil {
		return nil, err
	}
	return ReadMarketplace(abs, origin)
}

// ReadMarketplace liest das Manifest eines Marketplace-Ordners.
func ReadMarketplace(dir, origin string) (*Marketplace, error) {
	raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(manifestPath)))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, &Problem{
				Text: fmt.Sprintf("%s ist kein Marketplace: %s fehlt.", dir, manifestPath),
				Next: "--from auf den Ordner richten, der " + manifestPath + " enthält",
			}
		}
		return nil, &Problem{Text: fmt.Sprintf("%s nicht lesbar: %v.", filepath.Join(dir, manifestPath), err), Next: "Rechte des Ordners prüfen"}
	}
	var m struct {
		Name    string `json:"name"`
		Plugins []struct {
			Name    string `json:"name"`
			Source  any    `json:"source"`
			Version string `json:"version"`
		} `json:"plugins"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, &Problem{Text: fmt.Sprintf("%s nicht lesbar: %v.", filepath.Join(dir, manifestPath), err), Next: "Manifest mit claude plugin validate prüfen"}
	}
	if strings.TrimSpace(m.Name) == "" {
		return nil, &Problem{Text: fmt.Sprintf("%s nennt keinen Namen (name).", filepath.Join(dir, manifestPath)), Next: "name im Manifest eintragen"}
	}
	if !ValidName(m.Name) {
		return nil, &Problem{Text: fmt.Sprintf("%s: Der Name %q ist als Name eines Marketplace nicht zulässig (Buchstaben, Ziffern, Punkt, Unterstrich, Bindestrich; vorne Buchstabe oder Ziffer).", filepath.Join(dir, manifestPath), m.Name), Next: "name im Manifest anpassen"}
	}
	mp := &Marketplace{Name: m.Name, Path: dir, From: origin}
	for _, e := range m.Plugins {
		p := Plugin{Name: e.Name, Version: e.Version}
		src, ok := e.Source.(string)
		switch {
		case strings.TrimSpace(e.Name) == "":
			continue
		case !ValidName(e.Name):
			p.Problem = "Name ist nicht zulässig (Buchstaben, Ziffern, Punkt, Unterstrich, Bindestrich; vorne Buchstabe oder Ziffer)."
		case !ok:
			// Quellen außerhalb des Ordners (z. B. Git) kann leno nicht lesen;
			// die Clients richten sie trotzdem ein.
		case path.IsAbs(src) || strings.HasPrefix(path.Clean(src), ".."):
			p.Problem = "Quelle " + src + " liegt außerhalb des Marketplace."
		default:
			rel := path.Clean(src)
			if v := pluginVersion(dir, rel); v != "" {
				p.Version = v
			}
			p.Mod = component.IsMod(dir, rel)
		}
		mp.Plugins = append(mp.Plugins, p)
	}
	sort.SliceStable(mp.Plugins, func(i, j int) bool { return mp.Plugins[i].Name < mp.Plugins[j].Name })
	return mp, nil
}

var nameRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// ValidName meldet, ob name als Name eines Marketplace oder Plugins taugt;
// leno reicht nur solche Namen an die Clients weiter.
func ValidName(name string) bool { return nameRE.MatchString(name) }

// pluginVersion liest version aus plugin.json des Plugin-Ordners.
func pluginVersion(root, rel string) string {
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel), ".claude-plugin", "plugin.json"))
	if err != nil {
		return ""
	}
	var m struct {
		Version string `json:"version"`
	}
	if json.Unmarshal(raw, &m) != nil {
		return ""
	}
	return strings.TrimSpace(m.Version)
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.Mode().IsRegular()
}
