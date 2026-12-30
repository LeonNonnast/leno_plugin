package office

import (
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"regexp"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/gitx"
)

var scpForm = regexp.MustCompile(`^(?:[^@/]+@)?([^/:]{2,}):(.*)$`)

// normalizeRemote bringt die Adresse von origin in die Form host/owner/name:
// klein geschrieben, ohne Schema, Benutzer, Port und .git.
func normalizeRemote(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	var host, path string
	if strings.Contains(raw, "://") {
		u, err := url.Parse(raw)
		if err != nil || u.Scheme == "file" {
			return "", false
		}
		host, path = u.Hostname(), u.Path
	} else if m := scpForm.FindStringSubmatch(raw); m != nil {
		host, path = m[1], m[2]
	}
	host = strings.ToLower(host)
	path = strings.ToLower(strings.Trim(path, "/"))
	path = strings.Trim(strings.TrimSuffix(path, ".git"), "/")
	// Cloud-Sitzungen klonen über einen Proxy auf dem eigenen Rechner
	// (…/git/owner/name); gemeint ist das Repo auf GitHub (nicht erprobt).
	if loopback(host) {
		rest, ok := strings.CutPrefix(path, "git/")
		if !ok || strings.Count(rest, "/") != 1 {
			return "", false
		}
		host, path = "github.com", rest
	}
	if host == "" || path == "" {
		return "", false
	}
	return host + "/" + path, true
}

// RepoInfo liefert repoKey und repoName des Repos in dir; ohne origin leer.
func RepoInfo(dir string) (key, name string) {
	if dir == "" {
		return "", ""
	}
	out, ok := gitx.Repo{Dir: dir}.Try("remote", "get-url", "origin")
	if !ok {
		return "", ""
	}
	norm, ok := normalizeRemote(out)
	if !ok {
		return "", ""
	}
	sum := sha256.Sum256([]byte(norm))
	return hex.EncodeToString(sum[:]), norm[strings.LastIndex(norm, "/")+1:]
}
