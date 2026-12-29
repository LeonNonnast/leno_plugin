package feature

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/gitx"
	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
)

// NextFree liefert die nächste freie Feature-Kennung (F-0004): höchste je
// vergebene Nummer + 1. Gezählt werden die Dateien im Arbeitsverzeichnis
// samt Kennung im Kopf und alle Dateinamen, die es je in features_dir gab,
// auf allen Branches und in der Historie. So wird die Kennung eines
// gelöschten Features nicht neu vergeben (AC-11). Ohne Git ein Fehler;
// dann zählt nur der Ordner.
func NextFree(root string, cfg *intent.Config) (string, error) {
	max := Highest(root, cfg.FeaturesDir)
	g := gitx.Repo{Dir: root}
	out, err := g.Must("log", "--all", "--no-renames", "--name-only", "--format=", "--", cfg.FeaturesDir)
	if err != nil {
		return "", err
	}
	for _, p := range gitx.Lines(out) {
		if n := number(path.Base(p)); n > max {
			max = n
		}
	}
	return fmt.Sprintf("F-%04d", max+1), nil
}

// Highest liefert die höchste Nummer im Ordner: aus Dateinamen und aus
// id: im Kopf (0, wenn es keine gibt).
func Highest(root, dir string) int {
	max := 0
	entries, _ := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		if n := number(e.Name()); n > max {
			max = n
		}
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(dir), e.Name()))
		if err != nil {
			continue
		}
		if id, _ := head(strings.ReplaceAll(string(raw), "\r\n", "\n")); intent.IsFeatureID(id) {
			if n := number(id); n > max {
				max = n
			}
		}
	}
	return max
}

// number liefert die Nummer aus „F-0003…“ (0, wenn es keine ist).
func number(name string) int {
	id, _ := SplitName(name)
	if id == "" && intent.IsFeatureID(strings.TrimSuffix(name, ".md")) {
		id = strings.TrimSuffix(name, ".md")
	}
	if id == "" {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimPrefix(id, "F-"))
	if err != nil {
		return 0
	}
	return n
}

// withID sorgt dafür, dass ein neues Feature id: im Kopf trägt, auch wenn
// eine eigene Vorlage aus leno.yaml keinen Kopf hat (Vorschlag, offen).
func withID(text, id string) string {
	if got, _ := head(text); got != "" {
		return text
	}
	return SetHead(text, id)
}

// SetHead setzt id: im Kopf: ersetzt eine vorhandene Zeile id:, ergänzt
// sie in einem vorhandenen Kopf oder stellt einen Kopf voran. Ein BOM bleibt
// vorn, das Zeilenende (LF oder CRLF) folgt der ersten Zeile der Datei.
func SetHead(text, id string) string {
	bom := ""
	if strings.HasPrefix(text, "\ufeff") {
		bom, text = "\ufeff", strings.TrimPrefix(text, "\ufeff")
	}
	cr := ""
	if i := strings.IndexByte(text, '\n'); i > 0 && text[i-1] == '\r' {
		cr = "\r"
	}
	set := "id: " + id + cr
	lines := strings.Split(text, "\n")
	if len(lines) > 1 && strings.TrimRight(lines[0], " \t\r") == "---" {
		for i := 1; i < len(lines); i++ {
			l := lines[i]
			if strings.TrimRight(l, " \t\r") == "---" {
				out := append([]string{}, lines[:1]...)
				out = append(out, set)
				out = append(out, lines[1:]...)
				return bom + strings.Join(out, "\n")
			}
			if strings.HasPrefix(l, "id:") || strings.HasPrefix(l, "id ") {
				lines[i] = set
				return bom + strings.Join(lines, "\n")
			}
		}
	}
	return bom + "---" + cr + "\n" + set + "\n---" + cr + "\n" + text
}
