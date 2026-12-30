package note

import (
	"path"
	"sort"

	"github.com/LeonNonnast/leno_plugin/cli/internal/gitx"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
)

// Pending ist ein Eintrag im Eingang des Repos, der noch nicht committet ist
// (Feature inbox, „Nach dem Erfassen“).
type Pending struct {
	ID string `json:"id"`
	// Path ist relativ zum Repo.
	Path string `json:"path"`
}

// PendingIn liefert die Einträge im Eingang des Repos root, die neu und noch
// nicht committet sind: von Git nicht verfolgt oder nur im Index angelegt.
// Geänderte Einträge zählen nicht; sie werden beim Abarbeiten mit der
// Korrektur committet. Ohne Git-Repository: keine. Sortiert nach Kennung.
func PendingIn(root string) ([]Pending, error) {
	out := []Pending{}
	top, err := gitx.Root(root)
	if err != nil || top == "" {
		return out, err
	}
	t, err := repoPlace(top, InRepo, "")
	if err != nil {
		return out, err
	}
	dirs := append([]string{t.rel}, t.also...)
	g := gitx.Repo{Dir: top}
	args := func(head ...string) []string { return append(append(head, "--"), dirs...) }
	untracked, err := g.Files(args("ls-files", "-z", "--others", "--exclude-standard")...)
	if err != nil {
		return out, err
	}
	added, err := g.Files(args("diff", "--cached", "--name-only", "-z", "--no-renames", "--diff-filter=A")...)
	if err != nil {
		return out, err
	}
	seen := map[string]bool{}
	for _, set := range []map[string]bool{untracked, added} {
		for p := range set {
			m := fileRE.FindStringSubmatch(path.Base(p))
			if m == nil || seen[p] || !inAny(p, dirs) {
				continue
			}
			seen[p] = true
			out = append(out, Pending{ID: m[1], Path: p})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ID != out[j].ID {
			return out[i].ID < out[j].ID
		}
		return out[i].Path < out[j].Path
	})
	return out, nil
}

// inAny: liegt p direkt in einem der Ordner (wie die Erkennung des Typs)?
func inAny(p string, dirs []string) bool {
	for _, d := range dirs {
		if objects.InDir(p, d, nameRE) {
			return true
		}
	}
	return false
}
