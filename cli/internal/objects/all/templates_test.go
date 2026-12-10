package all_test

// Übergang nach ADR-0005: Solange die Skills eigene Vorlagen für create.py
// haben, müssen sie den eingebetteten gleichen. Entfällt mit create.py (I-0004 T7).

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEmbeddedTemplatesMatchSkills(t *testing.T) {
	skills := filepath.Join("..", "..", "..", "..", "leno-guide", "skills")
	for typ, skill := range map[string]string{"feature": "leno-core-function", "intent": "leno-intent", "concept": "leno-problem-value"} {
		old, err := os.ReadFile(filepath.Join(skills, skill, "templates", typ+".md"))
		if os.IsNotExist(err) {
			continue
		}
		embedded, _ := os.ReadFile(filepath.Join("..", typ, "template.md"))
		if string(old) != string(embedded) {
			t.Errorf("Vorlage %s weicht von %s/templates/%s.md ab", typ, skill, typ)
		}
	}
}
