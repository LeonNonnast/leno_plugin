// Package skills findet die Skills, die einem Agenten in einem Repo zur
// Verfügung stehen (Feature workflow-builder): aus .agents/skills des Repos,
// aus Plugins im Repo (Ordner mit skills/<name>/SKILL.md, z. B. leno-guide)
// und aus den für Claude Code installierten Plugins
// (installed_plugins.json). Gelesen werden nur Name und Beschreibung aus dem
// Kopf der SKILL.md.
package skills

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/LeonNonnast/my-plugins/cli/internal/objects"
	"github.com/LeonNonnast/my-plugins/cli/internal/yamlsubset"
)

// Format ist die Kennung des Vertrags von `leno skills --json`.
const Format = "leno.skills/1"

// Herkunft eines Skills.
const (
	OriginRepo      = "repo"      // .agents/skills des Repos
	OriginPlugin    = "plugin"    // Plugin im Repo
	OriginInstalled = "installed" // installiertes Plugin von Claude Code
)

// Skill ist ein gefundener Skill.
type Skill struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Origin      string `json:"origin"`
	// Plugin ist der Name des Plugins (leer bei .agents/skills).
	Plugin string `json:"plugin"`
	// Path: relativ zum Repo, bei installierten Plugins absolut.
	Path string `json:"path"`
}

// List ist das Ergebnis von Find.
type List struct {
	Format string  `json:"format"`
	Skills []Skill `json:"skills"`
}

// Names liefert die Namen aller Skills als Menge.
func (l *List) Names() map[string]bool {
	m := map[string]bool{}
	for _, s := range l.Skills {
		m[s.Name] = true
	}
	return m
}

// maxDepth: wie tief im Repo nach Plugins mit skills/ gesucht wird.
const maxDepth = 3

// Find sucht die Skills eines Repos und der installierten Plugins.
// getenv liefert HOME und CLAUDE_CONFIG_DIR.
func Find(root string, getenv func(string) string) *List {
	l := &List{Format: Format, Skills: []Skill{}}
	// .agents/skills des Repos.
	l.Skills = append(l.Skills, inDir(root, filepath.Join(root, ".agents", "skills"), OriginRepo, "")...)
	// Plugins im Repo: jeder Ordner skills/ bis maxDepth, außer in versteckten Ordnern.
	var plugins []string
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() || p == root {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		if objects.SkipDir(d.Name()) || strings.Count(filepath.ToSlash(rel), "/") >= maxDepth {
			return filepath.SkipDir
		}
		if d.Name() == "skills" {
			plugins = append(plugins, filepath.Dir(p))
			return filepath.SkipDir
		}
		return nil
	})
	sort.Strings(plugins)
	for _, p := range plugins {
		l.Skills = append(l.Skills, inDir(root, filepath.Join(p, "skills"), OriginPlugin, pluginName(p))...)
	}
	// Installierte Plugins von Claude Code.
	for _, ip := range installed(getenv) {
		l.Skills = append(l.Skills, inDir("", filepath.Join(ip.path, "skills"), OriginInstalled, ip.name)...)
	}
	return l
}

// pluginName: name aus .claude-plugin/plugin.json, sonst der Ordnername.
func pluginName(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, ".claude-plugin", "plugin.json"))
	if err == nil {
		var m struct{ Name string }
		if json.Unmarshal(b, &m) == nil && m.Name != "" {
			return clean(m.Name)
		}
	}
	return filepath.Base(dir)
}

// inDir liest <dir>/<name>/SKILL.md; root leer: absolute Pfade.
func inDir(root, dir, origin, plugin string) []Skill {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []Skill
	for _, e := range entries {
		if !e.IsDir() && e.Type()&fs.ModeSymlink == 0 {
			continue
		}
		file := filepath.Join(dir, e.Name(), "SKILL.md")
		b, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		name, desc := e.Name(), ""
		if h, err := yamlsubset.Frontmatter(string(b)); err == nil {
			if s, ok := h.Get("name").(string); ok && strings.TrimSpace(s) != "" {
				name = s
			}
			if s, ok := h.Get("description").(string); ok {
				desc = s
			}
		}
		p := file
		if root != "" {
			if rel, err := filepath.Rel(root, file); err == nil {
				p = rel
			}
		}
		out = append(out, Skill{Name: clean(name), Description: clean(desc), Origin: origin, Plugin: plugin, Path: filepath.ToSlash(p)})
	}
	return out
}

type plugin struct{ name, path string }

// installed liest installed_plugins.json von Claude Code: CLAUDE_CONFIG_DIR
// oder ~/.claude. Fehlt die Datei, gibt es keine installierten Plugins.
func installed(getenv func(string) string) []plugin {
	dir := getenv("CLAUDE_CONFIG_DIR")
	if dir == "" {
		h := getenv("HOME")
		if h == "" {
			return nil
		}
		dir = filepath.Join(h, ".claude")
	}
	b, err := os.ReadFile(filepath.Join(dir, "plugins", "installed_plugins.json"))
	if err != nil {
		return nil
	}
	var data struct {
		Plugins map[string][]struct {
			InstallPath string `json:"installPath"`
		} `json:"plugins"`
	}
	if json.Unmarshal(b, &data) != nil {
		return nil
	}
	var keys []string
	for k := range data.Plugins {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []plugin
	for _, k := range keys {
		name, _, _ := strings.Cut(k, "@")
		for _, inst := range data.Plugins[k] {
			if filepath.IsAbs(inst.InstallPath) {
				out = append(out, plugin{clean(name), inst.InstallPath})
				break
			}
		}
	}
	return out
}

// clean: Steuer-, Zeilentrenn- und Richtungszeichen zu Leerzeichen, Leerraum zusammengefasst.
func clean(s string) string {
	s = strings.Map(func(r rune) rune {
		if r <= 0x1f || (r >= 0x7f && r <= 0x9f) || r == 0x200e || r == 0x200f || r == 0x2028 || r == 0x2029 ||
			(r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) {
			return ' '
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}
