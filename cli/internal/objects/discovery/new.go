package discovery

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/gitx"
	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects/feature"
)

// NextFree liefert die nächste freie Kennung (D-0002): höchste je vergebene
// Nummer + 1, wie beim Feature (feature-ids, AC-11): Dateien und id: im Kopf
// im Ordner und alle Dateinamen, die es je in discovery_dir gab, auf allen
// Branches. Ohne Git oder wenn git log scheitert, liefert es einen Fehler;
// objects.New zählt dann nur die Dateien im Ordner.
func NextFree(root string, cfg *intent.Config) (string, error) {
	max := highest(root, cfg.DiscoveryDir)
	g := gitx.Repo{Dir: root}
	out, err := g.Must("log", "--all", "--no-renames", "--name-only", "--format=", "--", cfg.DiscoveryDir)
	if err != nil {
		return "", err
	}
	for _, p := range gitx.Lines(out) {
		if n := number(path.Base(p)); n > max {
			max = n
		}
	}
	return fmt.Sprintf("%s-%04d", Prefix, max+1), nil
}

// highest liefert die höchste Nummer im Ordner aus Dateinamen und id: im Kopf.
func highest(root, dir string) int {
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
		if id, _ := head(strings.ReplaceAll(string(raw), "\r\n", "\n")); IDRE.MatchString(id) {
			if n := number(id); n > max {
				max = n
			}
		}
	}
	return max
}

// number liefert die Nummer aus „D-0003…“ (0, wenn es keine ist).
func number(name string) int {
	id, _ := SplitName(name)
	if id == "" && IDRE.MatchString(strings.TrimSuffix(name, ".md")) {
		id = strings.TrimSuffix(name, ".md")
	}
	if id == "" {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimPrefix(id, Prefix+"-"))
	if err != nil {
		return 0
	}
	return n
}

// withID sorgt dafür, dass eine neue Erkundung id: im Kopf trägt, auch wenn
// eine eigene Vorlage aus leno.yaml keinen Kopf hat.
func withID(text, id string) string {
	if got, _ := head(text); got != "" {
		return text
	}
	return feature.SetHead(text, id)
}
