package workflows

import (
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/LeonNonnast/my-plugins/cli/internal/yamlsubset"
)

// Kontext eines Repos, abgeleitet aus seinem Pfad.
const (
	ContextPrivate  = "private"
	ContextBusiness = "business"
)

// UserContext sagt, ob ein Repo privat oder geschäftlich ist, und welches
// Muster das ergab. Kind ist leer, wenn es nicht erkennbar ist.
type UserContext struct {
	Kind    string
	Pattern string
}

// UserConfigPath ist der Ort der Nutzereinstellung außerhalb des Repos:
// LENO_CONFIG oder ~/.leno/config.yaml (Vorschlag, offen).
func UserConfigPath(getenv func(string) string) string {
	if p := getenv("LENO_CONFIG"); p != "" {
		return p
	}
	if h := getenv("HOME"); h != "" {
		return filepath.Join(h, ".leno", "config.yaml")
	}
	return ""
}

// ReadUserContext liest private_paths und business_paths aus der
// Nutzereinstellung und prüft den Pfad des Repos dagegen. Ein Muster gilt
// für den Ordner selbst und alles darunter; ~ steht für HOME. Passen beide,
// gilt der Kontext als unklar.
func ReadUserContext(root string, getenv func(string) string) UserContext {
	p := UserConfigPath(getenv)
	if p == "" {
		return UserContext{}
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return UserContext{}
	}
	data, err := yamlsubset.Parse(string(raw))
	if err != nil {
		return UserContext{}
	}
	m, ok := data.(*yamlsubset.Map)
	if !ok {
		return UserContext{}
	}
	home := getenv("HOME")
	root = filepath.ToSlash(filepath.Clean(root))
	match := func(key string) string {
		list, _ := strList(m.Get(key))
		if s, ok := m.Get(key).(string); ok {
			list = []string{s}
		}
		for _, pat := range list {
			if matchesPath(root, expandHome(pat, home)) {
				return pat
			}
		}
		return ""
	}
	priv, biz := match("private_paths"), match("business_paths")
	switch {
	case priv != "" && biz == "":
		return UserContext{ContextPrivate, priv}
	case biz != "" && priv == "":
		return UserContext{ContextBusiness, biz}
	}
	return UserContext{}
}

func expandHome(pat, home string) string {
	if home != "" && (pat == "~" || strings.HasPrefix(pat, "~/")) {
		return filepath.ToSlash(home) + pat[1:]
	}
	return pat
}

// matchesPath prüft den Ordner und jeden übergeordneten Ordner gegen das Muster.
func matchesPath(dir, pat string) bool {
	pat = strings.TrimSuffix(pat, "/")
	if pat == "" {
		return false
	}
	for d := dir; ; d = path.Dir(d) {
		if ok, _ := path.Match(pat, d); ok {
			return true
		}
		if d == "/" || d == "." || path.Dir(d) == d {
			return false
		}
	}
}
