package workflow

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
)

// Agenten-Hooks (Claude Code; Plugin leno-guide, hooks/hooks.json): Der Hook
// reicht seine Eingabe als JSON auf stdin weiter; die Antwort ist JSON auf
// stdout. Exit 0 auch beim Sperren – gesperrt wird über die Antwort. Bricht
// leno ab (Exit 1), zeigt Claude Code die Meldung und lässt durch: Warnen
// statt Sperren, wenn das Werkzeug selbst scheitert (Vorschlag, offen).

// hookInput sind die Felder der Hook-Eingabe, die leno braucht.
type hookInput struct {
	Cwd       string `json:"cwd"`
	ToolName  string `json:"tool_name"`
	ToolInput struct {
		FilePath     string `json:"file_path"`
		NotebookPath string `json:"notebook_path"`
	} `json:"tool_input"`
}

func readHook(stdin io.Reader) (*hookInput, error) {
	raw, err := io.ReadAll(stdin)
	if err != nil {
		return nil, err
	}
	in := &hookInput{}
	if strings.TrimSpace(string(raw)) == "" {
		return in, nil
	}
	if err := json.Unmarshal(raw, in); err != nil {
		return nil, errors.New("Die Eingabe des Hooks ist kein JSON: " + err.Error())
	}
	return in, nil
}

// SessionStart gibt den Stand des Branches als Hinweis zum Sitzungsstart
// aus (AC-09): als Meldung für den Menschen und als Kontext für den Agenten.
// Ohne Repo oder ohne leno.yaml bleibt es still.
func SessionStart(dir string, stdin io.Reader, stdout io.Writer) error {
	in, err := readHook(stdin)
	if err != nil {
		return err
	}
	if in.Cwd != "" {
		dir = in.Cwd
	}
	st, err := Current(dir)
	if errors.Is(err, ErrNoRepo) {
		return nil
	}
	if err != nil {
		return err
	}
	if !st.Configured {
		return nil
	}
	var ctx strings.Builder
	st.Text(&ctx)
	out := map[string]any{
		"systemMessage": "Leno: " + st.Short(),
		"hookSpecificOutput": map[string]any{
			"hookEventName": "SessionStart",
			"additionalContext": "Stand des Branches laut leno (leno intent current):\n" + ctx.String() +
				"Ohne aktiven Intent sperrt leno Änderungen an Dateien, die keine Planungsdateien sind.",
		},
	}
	return writeJSON(stdout, out)
}

// PreWrite prüft vor dem Schreiben einer Datei, ob ein Intent aktiv ist
// (AC-06, AC-07). Gesperrt wird mit permissionDecision „deny“ und einem
// Grund, der den nächsten Schritt nennt.
func PreWrite(dir string, stdin io.Reader, stdout io.Writer) error {
	in, err := readHook(stdin)
	if err != nil {
		return err
	}
	file := in.ToolInput.FilePath
	if file == "" {
		file = in.ToolInput.NotebookPath
	}
	if file == "" {
		return nil // nichts zu prüfen
	}
	if in.Cwd != "" {
		dir = in.Cwd
	}
	d, err := Guard(dir, file)
	if err != nil {
		return err
	}
	switch {
	case !d.Allowed:
		return writeJSON(stdout, map[string]any{
			"hookSpecificOutput": map[string]any{
				"hookEventName":            "PreToolUse",
				"permissionDecision":       "deny",
				"permissionDecisionReason": objects.Clean(fmt.Sprintf("LENO · %s → Weiter: %s", d.Reason, d.Next)),
			},
		})
	case d.Warn:
		return writeJSON(stdout, map[string]any{"systemMessage": objects.Clean(fmt.Sprintf("LENO · %s → Weiter: %s", d.Reason, d.Next))})
	}
	return nil
}
