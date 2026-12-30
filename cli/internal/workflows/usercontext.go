package workflows

import (
	"path"
	"path/filepath"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/userconfig"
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

// UserConfigPath ist der Ort der Nutzereinstellung außerhalb des Repos
// (userconfig.Path).
func UserConfigPath(getenv func(string) string) string { return userconfig.Path(getenv) }

// ReadUserContext liest private_paths und business_paths aus der
// Nutzereinstellung und prüft den Pfad des Repos dagegen. Ein Muster gilt
// für den Ordner selbst und alles darunter; ~ steht für HOME. Passen beide,
// gilt der Kontext als unklar.
func ReadUserContext(root string, getenv func(string) string) UserContext {
	m := userconfig.Read(getenv)
	if m == nil {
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

func expandHome(pat, home string) string { return userconfig.ExpandHome(pat, home) }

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
