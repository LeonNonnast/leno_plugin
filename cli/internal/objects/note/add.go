package note

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/LeonNonnast/my-plugins/cli/internal/gitx"
	"github.com/LeonNonnast/my-plugins/cli/internal/objects"
	"github.com/LeonNonnast/my-plugins/cli/internal/textsafe"
	"github.com/LeonNonnast/my-plugins/cli/internal/userconfig"
	"github.com/LeonNonnast/my-plugins/cli/internal/yamlsubset"
)

//go:embed template.md
var template string

// Wohin ein Eintrag geschrieben wurde.
const (
	InRepo        = "repo"        // Eingang des aktuellen Repos
	InMarketplace = "marketplace" // Eingang des Marketplace-Repos (Feedback zum Plugin)
	InHome        = "home"        // ~/.leno/inbox, ohne lokalen Klon des Marketplace-Repos
)

// SlugMax ist die größte Länge des Slugs im Dateinamen (Vorschlag, offen).
const SlugMax = 40

// AddOptions sind die Angaben für `leno note add`.
type AddOptions struct {
	Kind, From, About, Text string
	Today                   time.Time
	// Getenv liest die Umgebung (HOME, LENO_CONFIG); nil: os.Getenv.
	Getenv func(string) string
}

// Added beschreibt den angelegten Eintrag.
type Added struct {
	ID string
	// Path ist der Pfad der Datei: relativ zum Repo bei InRepo, sonst absolut.
	Path string
	// Where ist InRepo, InMarketplace oder InHome.
	Where string
	// Dir ist der Ordner des Eingangs (absolut).
	Dir string
}

var (
	// pluginRE: Bezug auf Leno selbst – der Mod, leno oder ein leno-Befehl
	// mit bis zu drei Wörtern (leno note add), oder ein Skill des Leno Guide (leno-…).
	pluginRE = regexp.MustCompile(`^(?:mod|leno(?: [a-z][a-z-]*){0,3}|leno-[a-z0-9]+(?:-[a-z0-9]+)*)$`)
)

// IsPlugin meldet, ob ein Bezug Leno selbst meint: den Mod (mod), leno oder
// einen leno-Befehl (leno validate) oder einen Skill des Leno Guide
// (leno-intent). Solche Einträge sind Feedback zum Plugin (Vorschlag, offen).
func IsPlugin(about string) bool { return pluginRE.MatchString(strings.TrimSpace(about)) }

// IsMarketplace meldet, ob root das Marketplace-Repo von Leno selbst ist: Es
// hat ein Marketplace-Manifest und den Leno Guide (Vorschlag, offen).
func IsMarketplace(root string) bool {
	for _, p := range []string{".claude-plugin/marketplace.json", "leno-guide/skills/leno-cli/SKILL.md"} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(p))); err != nil {
			return false
		}
	}
	return true
}

// Slug bildet den Namen im Dateinamen aus dem Text: a-z, Ziffern und
// Bindestriche, Umlaute umschrieben, höchstens SlugMax Zeichen (wenn möglich
// am Wortende gekürzt); bleibt nichts übrig, „eintrag“.
func Slug(text string) string {
	s := objects.Slugify(text)
	if len(s) > SlugMax {
		cut := s[:SlugMax]
		// Lieber am Wortende kürzen, solange genug übrig bleibt.
		if s[SlugMax] != '-' {
			if i := strings.LastIndexByte(cut, '-'); i >= SlugMax/2 {
				cut = cut[:i]
			}
		}
		s = strings.TrimRight(cut, "-")
	}
	if s == "" {
		return "eintrag"
	}
	return s
}

// Add legt einen Eintrag an. root ist das aktuelle Repo. Ein Eintrag zu Leno
// selbst (IsPlugin) landet im Eingang des Marketplace-Repos bzw. unter
// ~/.leno/inbox; dort wird nur die Datei geschrieben, nie committet. Bei
// einem Fehler entsteht keine Datei.
func Add(root string, o AddOptions) (*Added, error) {
	getenv := o.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	o.Kind, o.From, o.About = strings.TrimSpace(o.Kind), strings.TrimSpace(o.From), strings.TrimSpace(o.About)
	if o.From == "" {
		o.From = "mensch"
	}
	if !contains(Kinds, o.Kind) {
		return nil, fmt.Errorf("--kind „%s“ ist unbekannt; erlaubt: %s.", o.Kind, strings.Join(Kinds, ", "))
	}
	if !contains(Froms, o.From) {
		return nil, fmt.Errorf("--from „%s“ ist unbekannt; erlaubt: %s.", o.From, strings.Join(Froms, ", "))
	}
	if o.About == "" || strings.ContainsAny(o.About, "\n\r") {
		return nil, errors.New("--about braucht einen Bezug in einer Zeile, z. B. einen Pfad, eine Kennung wie F-0003, einen Skill, einen leno-Befehl oder mod.")
	}
	about, ok := objects.QuoteYAML(textsafe.Clean(o.About))
	if !ok {
		return nil, errors.New(`--about lässt sich so nicht im Kopf speichern: ' zusammen mit " oder \ geht nicht; eines davon weglassen.`)
	}
	text := strings.TrimSpace(textsafe.CleanLines(o.Text))
	if text == "" {
		return nil, errors.New("Der Text fehlt; z. B. leno note add --kind idee --about mod \"…\".")
	}

	t, err := target(root, o.About, getenv)
	if err != nil {
		return nil, err
	}
	if t.where != InRepo {
		// Feedback zum Plugin verlässt das Repo: nichts aus dem Projekt mitnehmen.
		if err := private(root, o.About, text); err != nil {
			return nil, err
		}
	}
	id, err := nextFree(t)
	if err != nil {
		return nil, err
	}
	name := id + "-" + Slug(text) + ".md"
	today := o.Today
	if today.IsZero() {
		today = time.Now()
	}
	values := map[string]string{"id": id, "kind": o.Kind, "from": o.From, "about": about, "date": today.Format("2006-01-02"), "text": text}
	body := regexp.MustCompile(`{{\s*([a-z]+)\s*}}`).ReplaceAllStringFunc(template, func(m string) string {
		return values[strings.Trim(m, "{} ")]
	})
	if err := os.MkdirAll(t.dir, 0o755); err != nil {
		return nil, err
	}
	full := filepath.Join(t.dir, name)
	f, err := os.OpenFile(full, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		return nil, fmt.Errorf("%s gibt es schon; nichts angelegt.", full)
	}
	if err != nil {
		return nil, err
	}
	if _, err := f.WriteString(body); err != nil {
		f.Close()
		os.Remove(full)
		return nil, err
	}
	if err := f.Close(); err != nil {
		os.Remove(full)
		return nil, err
	}
	shown := full
	if t.where == InRepo {
		shown = path.Join(t.rel, name)
	}
	return &Added{ID: id, Path: shown, Where: t.where, Dir: t.dir}, nil
}

// place ist der Eingang, in den geschrieben wird.
type place struct {
	where string
	root  string // Repo des Eingangs; leer unter ~/.leno/inbox
	rel   string // Eingang relativ zu root
	dir   string // Eingang absolut
}

// target bestimmt den Eingang: das aktuelle Repo, bei Feedback zum Plugin das
// Marketplace-Repo (das aktuelle, wenn es selbst das Marketplace-Repo ist,
// sonst marketplace: aus der Nutzereinstellung), ohne lokalen Klon
// ~/.leno/inbox (Vorschlag, offen).
func target(root, about string, getenv func(string) string) (place, error) {
	if !IsPlugin(about) || IsMarketplace(root) {
		return repoPlace(root, InRepo, "")
	}
	if m := marketplace(getenv); m != "" && IsMarketplace(m) {
		if sameRepo(root, m) {
			return repoPlace(root, InRepo, "")
		}
		return repoPlace(m, InMarketplace, " des Marketplace-Repos")
	}
	home := getenv("HOME")
	if home == "" {
		return place{}, errors.New("HOME ist nicht gesetzt; ohne Marketplace-Repo gibt es keinen Ort für Feedback zum Plugin. Nichts angelegt.")
	}
	return place{where: InHome, dir: filepath.Join(home, ".leno", "inbox")}, nil
}

func repoPlace(root, where, whose string) (place, error) {
	ctx, findings := objects.Open(root)
	if len(findings) > 0 {
		return place{}, fmt.Errorf("leno.yaml%s: %s Nichts angelegt.", whose, findings[0].Message)
	}
	if p := ctx.Config.InboxProblem; p != "" {
		return place{}, fmt.Errorf("leno.yaml%s: %s Nichts angelegt.", whose, p)
	}
	rel := ctx.Config.InboxDir
	return place{where: where, root: root, rel: rel, dir: filepath.Join(root, filepath.FromSlash(rel))}, nil
}

// marketplace liefert den Ort des lokalen Klons aus marketplace: in der
// Nutzereinstellung; leer, wenn er fehlt oder es den Ordner nicht gibt.
func marketplace(getenv func(string) string) string {
	m := userconfig.Read(getenv)
	if m == nil {
		return ""
	}
	s, ok := m.Get("marketplace").(string)
	if !ok || strings.TrimSpace(s) == "" {
		return ""
	}
	p := filepath.FromSlash(userconfig.ExpandHome(strings.TrimSpace(s), getenv("HOME")))
	if fi, err := os.Stat(p); err != nil || !fi.IsDir() {
		return ""
	}
	return p
}

// sameRepo meldet, ob zwei Ordner zum selben Git-Repo gehören (auch als
// verschiedene Worktrees).
func sameRepo(a, b string) bool {
	common := func(dir string) string {
		out, ok := gitx.Repo{Dir: dir}.Try("rev-parse", "--path-format=absolute", "--git-common-dir")
		if !ok {
			return ""
		}
		p, err := filepath.EvalSymlinks(strings.TrimSpace(out))
		if err != nil {
			return ""
		}
		return p
	}
	ca, cb := common(a), common(b)
	return ca != "" && ca == cb
}

var numRE = regexp.MustCompile(`^N-([0-9]+)`)

// nextFree liefert die nächste freie Kennung: höchste je vergebene Nummer + 1,
// aus den Dateien im Eingang, ihrer Kennung im Kopf und, in einem Repo, allen
// Dateinamen, die es je im Eingang gab (alle Branches, Historie). So wird die
// Kennung eines gelöschten Eintrags nicht neu vergeben (wie bei Features).
func nextFree(t place) (string, error) {
	max := 0
	see := func(s string) {
		if m := numRE.FindStringSubmatch(s); m != nil {
			if n, err := strconv.Atoi(m[1]); err == nil && n > max {
				max = n
			}
		}
	}
	entries, err := os.ReadDir(t.dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		see(e.Name())
		if raw, err := os.ReadFile(filepath.Join(t.dir, e.Name())); err == nil {
			if fm, err := yamlsubset.Frontmatter(string(raw)); err == nil {
				see(str(fm, "id"))
			}
		}
	}
	if t.root != "" {
		if out, ok := (gitx.Repo{Dir: t.root}).Try("log", "--all", "--no-renames", "--name-only", "--format=", "--", t.rel); ok {
			for _, p := range gitx.Lines(out) {
				see(path.Base(p))
			}
		}
	}
	return fmt.Sprintf("N-%04d", max+1), nil
}

// needle ist ein Merkmal des Ausgangsrepos, das Feedback zum Plugin nicht
// nennen darf.
type needle struct{ text, what string }

// needles liefert Pfad, Ordnernamen und Remotes des Repos (Name und Adresse).
// Kürzere als drei Zeichen zählen nicht, sie träfen fast jeden Text.
func needles(root string) []needle {
	var out []needle
	addN := func(s, what string) {
		s = strings.TrimSpace(s)
		if utf8.RuneCountInString(s) >= 3 {
			out = append(out, needle{s, what})
		}
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		abs = root
	}
	addN(filepath.ToSlash(abs), "Pfad des Repos")
	addN(filepath.Base(abs), "Ordnername des Repos")
	if ctx, _ := objects.Open(root); ctx != nil && ctx.RepoName != filepath.Base(abs) {
		addN(ctx.RepoName, "Ordnername des Repos")
	}
	if out2, ok := (gitx.Repo{Dir: root}).Try("remote", "-v"); ok {
		seen := map[string]bool{}
		for _, l := range gitx.Lines(out2) {
			f := strings.Fields(l)
			if len(f) < 2 || seen[f[1]] {
				continue
			}
			seen[f[1]] = true
			url := f[1]
			addN(url, "Adresse des Remotes")
			name := strings.TrimSuffix(strings.TrimRight(url, "/"), ".git")
			if i := strings.LastIndexAny(name, "/:"); i >= 0 {
				name = name[i+1:]
			}
			addN(name, "Name des Remotes")
		}
	}
	return out
}

// private lehnt Bezug und Text ab, wenn sie Pfad, Ordnernamen oder Remote
// des Ausgangsrepos nennen, und nennt die Stelle (Vorschlag, offen).
func private(root, about, text string) error {
	for _, n := range needles(root) {
		if at := find(about, n.text); at > 0 {
			return fmt.Errorf("Der Bezug nennt „%s“ (%s) an Zeichen %d. Feedback zum Plugin beschreibt nur das Verhalten des Plugins, ohne Inhalte des Projekts; bitte allgemein formulieren. Nichts angelegt.", n.text, n.what, at)
		}
		if at := find(text, n.text); at > 0 {
			line, col := 1, at
			for _, l := range strings.SplitAfter(text, "\n") {
				if n := utf8.RuneCountInString(l); col > n {
					col -= n
					line++
					continue
				}
				break
			}
			return fmt.Errorf("Der Text nennt „%s“ (%s) in Zeile %d, Zeichen %d. Feedback zum Plugin beschreibt nur das Verhalten des Plugins, ohne Datei- und Projektnamen und ohne Auszüge aus dem Projekt; bitte allgemein formulieren. Nichts angelegt.", n.text, n.what, line, col)
		}
	}
	return nil
}

// find liefert die Stelle (Zeichen ab 1) des ersten Vorkommens von needle als
// ganzes Wort, ohne Rücksicht auf Groß- und Kleinschreibung; 0: keins.
func find(s, needle string) int {
	ls, ln := []rune(strings.ToLower(s)), []rune(strings.ToLower(needle))
	word := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	for i := 0; i+len(ln) <= len(ls); i++ {
		if string(ls[i:i+len(ln)]) != string(ln) {
			continue
		}
		if i > 0 && word(ls[i-1]) && word(ln[0]) {
			continue
		}
		if e := i + len(ln); e < len(ls) && word(ls[e]) && word(ln[len(ln)-1]) {
			continue
		}
		return i + 1
	}
	return 0
}
