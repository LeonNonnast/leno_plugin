package office

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPersonSettingsAndSpelling(t *testing.T) {
	home := t.TempDir()
	project := filepath.Join(home, "repo")
	write := func(dir, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(dir, ".claude"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, ".claude", "settings.json"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// Ohne HOME (Windows): Der Schlüssel in den eigenen Einstellungen gilt.
	write(home, `{"env":{"OFFICE_KEY":"k"}}`)
	write(project, `{}`)
	env := map[string]string{"USERPROFILE": home, "OFFICE_KEY": "k"}
	load := func() error {
		_, err := LoadConfig(func(k string) string { return env[k] }, project)
		return err
	}
	if err := load(); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{`{"env":{"Office_Url":"https://example.org"}}`, `{"env":{"userprofile":"."}}`} {
		write(project, body)
		if err := load(); !errors.Is(err, ErrProjectOverride) {
			t.Fatalf("%s: %v", body, err)
		}
	}
}
