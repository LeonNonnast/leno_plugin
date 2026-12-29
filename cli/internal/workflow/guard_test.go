package workflow

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
)

// Planungsdateien sind genau die Menge aus L1 (check.Planning); ein Link im
// Planungsordner gibt Dateien außerhalb nicht frei.
func TestPlanningResolved(t *testing.T) {
	cfg, err := intent.ParseConfig("")
	if err != nil {
		t.Fatal(err)
	}
	for rel, want := range map[string]bool{
		"docs/intents/I-0001-x.md": true, "docs/features/a.md": true, "docs/adr/ADR-0001-x.md": true,
		"docs/trd/TRD-0001.md": true, "CONCEPT.md": true, "app/CONCEPT.md": false, "src/a.go": false, "docs/intentsX/a.md": false,
	} {
		if got := planning(rel, cfg); got != want {
			t.Errorf("planning(%q) = %v", rel, got)
		}
	}
	root := t.TempDir()
	for _, d := range []string{"docs/intents", "cli"} {
		os.MkdirAll(filepath.Join(root, d), 0o755)
	}
	if err := os.Symlink(filepath.Join("..", "..", "cli"), filepath.Join(root, "docs", "intents", "link")); err != nil {
		t.Skip("keine Links möglich:", err)
	}
	for rel, want := range map[string]bool{
		"docs/intents/I-0001-neu.md":     true,
		"docs/intents/neu/tief/x.md":     true,
		"docs/intents/link/go.mod":       false,
		"docs/intents/link/neu/tief.txt": false,
	} {
		if got := planningResolved(root, filepath.Join(root, filepath.FromSlash(rel)), cfg); got != want {
			t.Errorf("planningResolved(%q) = %v", rel, got)
		}
	}
}
