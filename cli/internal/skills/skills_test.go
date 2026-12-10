package skills

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func write(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for p, text := range files {
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func skill(name, desc string) string {
	return "---\nname: " + name + "\ndescription: " + desc + "\n---\n# " + name + "\n"
}

// AC-04: Skills aus .agents/skills, aus Plugins im Repo und aus installierten Plugins.
func TestFind(t *testing.T) {
	root, home, inst := t.TempDir(), t.TempDir(), t.TempDir()
	write(t, root, map[string]string{
		".agents/skills/eigen/SKILL.md":        skill("eigen", "Für dieses Repo"),
		"plug/.claude-plugin/plugin.json":      `{"name": "mein-plugin"}`,
		"plug/skills/b/SKILL.md":               skill("b", "Aus dem Plugin‮"),
		"leno-guide/skills/ohne-kopf/SKILL.md": "# kein Kopf\n",
		".versteckt/skills/c/SKILL.md":         skill("c", "versteckt"),
		"a/b/c/skills/d/SKILL.md":              skill("d", "zu tief"),
		"node_modules/x/skills/e/SKILL.md":     skill("e", "Abhängigkeit"),
	})
	write(t, inst, map[string]string{"skills/f/SKILL.md": skill("f", "installiert")})
	data, _ := json.Marshal(map[string]any{"version": 2, "plugins": map[string]any{
		"tool@markt":   []map[string]string{{"installPath": inst}},
		"kaputt@markt": []map[string]string{{"installPath": "relativ"}},
	}})
	write(t, home, map[string]string{".claude/plugins/installed_plugins.json": string(data)})
	env := func(k string) string { return map[string]string{"HOME": home}[k] }
	got := Find(root, env).Skills
	want := []Skill{
		{Name: "eigen", Description: "Für dieses Repo", Origin: OriginRepo, Path: ".agents/skills/eigen/SKILL.md"},
		{Name: "ohne-kopf", Origin: OriginPlugin, Plugin: "leno-guide", Path: "leno-guide/skills/ohne-kopf/SKILL.md"},
		{Name: "b", Description: "Aus dem Plugin", Origin: OriginPlugin, Plugin: "mein-plugin", Path: "plug/skills/b/SKILL.md"},
		{Name: "f", Description: "installiert", Origin: OriginInstalled, Plugin: "tool", Path: filepath.ToSlash(filepath.Join(inst, "skills", "f", "SKILL.md"))},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("\n%+v\n%+v", got, want)
	}
	// CLAUDE_CONFIG_DIR geht vor HOME; ohne Datei keine installierten Plugins.
	env = func(k string) string { return map[string]string{"HOME": home, "CLAUDE_CONFIG_DIR": t.TempDir()}[k] }
	if l := Find(root, env); len(l.Skills) != 3 || !l.Names()["b"] || l.Names()["f"] {
		t.Fatalf("%+v", l.Skills)
	}
}
