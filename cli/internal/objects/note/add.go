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

	"github.com/LeonNonnast/leno_plugin/cli/internal/gitx"
	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	"github.com/LeonNonnast/leno_plugin/cli/internal/textsafe"
	"github.com/LeonNonnast/leno_plugin/cli/internal/userconfig"
	"github.com/LeonNonnast/leno_plugin/cli/internal/yamlsubset"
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
		o.From = "human"
	}
	o.Kind, o.From = current(oldKinds, o.Kind), current(oldFroms, o.From)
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
		return nil, errors.New("Der Text fehlt; z. B. leno note add --kind idea --about mod \"…\".")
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
	slug := Slug(text)
	today := o.Today
	if today.IsZero() {
		today = time.Now()
	}
	if err := os.MkdirAll(t.dir, 0o755); err != nil {
		return nil, err
	}
	id, full, err := write(t, slug, func(id string) string {
		values := map[string]string{"id": id, "kind": o.Kind, "from": o.From, "about": about, "date": today.Format("2006-01-02"), "text": text}
		return regexp.MustCompile(`{{\s*([a-z]+)\s*}}`).ReplaceAllStringFunc(template, func(m string) string {
			return values[strings.Trim(m, "{} ")]
		})
	})
	if err != nil {
		return nil, err
	}
	name := filepath.Base(full)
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
	// also sind weitere Ordner relativ zu root, in denen der Adapter Einträge
	// erkennt (die Ablage nach Konvention neben inbox_dir); ihre Nummern zählen mit.
	also []string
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
	// Wie bei `leno new`: Der Eingang darf auch über einen Link nicht aus dem Repo hinauszeigen.
	if !objects.InsideRoot(root, rel) {
		return place{}, fmt.Errorf("Der Eingang %s%s zeigt über einen Link aus dem Repo hinaus. Nichts angelegt.", rel, whose)
	}
	t := place{where: where, root: root, rel: rel, dir: filepath.Join(root, filepath.FromSlash(rel))}
	if rel != intent.DefaultInboxDir {
		t.also = []string{intent.DefaultInboxDir}
	}
	return t, nil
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

// write legt den Eintrag mit der nächsten freien Kennung im Eingang an und
// liefert Kennung und Pfad. Die Kennung wird vorher mit einer Sperrdatei
// .N-xxxx.lock reserviert und danach noch einmal gegen die Dateien geprüft;
// so vergeben zwei gleichzeitige Aufrufe (z. B. parallele Agenten) nie
// dieselbe Kennung. Eine Datei wird nie überschrieben.
func write(t place, slug string, body func(id string) string) (string, string, error) {
	n, err := highest(t, true)
	if err != nil {
		return "", "", err
	}
	for tries := 0; tries < 1000; tries++ {
		n++
		id := fmt.Sprintf("N-%04d", n)
		lock := filepath.Join(t.dir, "."+id+".lock")
		l, err := os.OpenFile(lock, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, os.ErrExist) {
			continue // reserviert ein anderer Aufruf gerade
		}
		if err != nil {
			return "", "", err
		}
		l.Close()
		// Hat ein anderer Aufruf die Kennung inzwischen vergeben?
		if m, err := highest(t, false); err != nil || m >= n {
			os.Remove(lock)
			if err != nil {
				return "", "", err
			}
			n = m
			continue
		}
		full := filepath.Join(t.dir, id+"-"+slug+".md")
		err = create(full, body(id))
		os.Remove(lock)
		return id, full, err
	}
	return "", "", fmt.Errorf("Im Eingang %s ist keine Kennung frei (Sperrdateien .N-*.lock prüfen). Nichts angelegt.", t.dir)
}

// create schreibt eine neue Datei; bei einem Fehler bleibt keine zurück.
func create(full, body string) error {
	f, err := os.OpenFile(full, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%s gibt es schon; nichts angelegt.", full)
	}
	if err != nil {
		return err
	}
	if _, err := f.WriteString(body); err != nil {
		f.Close()
		os.Remove(full)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(full)
		return err
	}
	return nil
}

// highest liefert die höchste je vergebene Nummer aus den Dateien im Eingang
// und in den Ordnern, in denen der Adapter sonst noch Einträge erkennt, ihrer
// Kennung im Kopf und, mit history in einem Repo, allen Dateinamen, die es je
// dort gab (alle Branches, Historie). So wird die Kennung eines gelöschten
// Eintrags nicht neu vergeben (wie bei Features).
func highest(t place, history bool) (int, error) {
	max := 0
	see := func(s string) {
		if m := numRE.FindStringSubmatch(s); m != nil {
			if n, err := strconv.Atoi(m[1]); err == nil && n > max {
				max = n
			}
		}
	}
	dirs := []string{t.dir}
	rels := []string{t.rel}
	for _, r := range t.also {
		dirs = append(dirs, filepath.Join(t.root, filepath.FromSlash(r)))
		rels = append(rels, r)
	}
	for _, d := range dirs {
		entries, err := os.ReadDir(d)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return 0, err
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
				continue
			}
			see(e.Name())
			if raw, err := os.ReadFile(filepath.Join(d, e.Name())); err == nil {
				if fm, err := yamlsubset.Frontmatter(string(raw)); err == nil {
					see(str(fm, "id"))
				}
			}
		}
	}
	if history && t.root != "" {
		args := append([]string{"log", "--all", "--no-renames", "--name-only", "--format=", "--"}, rels...)
		if out, ok := (gitx.Repo{Dir: t.root}).Try(args...); ok {
			for _, p := range gitx.Lines(out) {
				see(path.Base(p))
			}
		}
	}
	return max, nil
}

// needle ist ein Merkmal des Ausgangsrepos, das Feedback zum Plugin nicht
// nennen darf.
type needle struct{ text, what string }

// publicHosts sind Git-Hosts, die nichts über das Projekt verraten.
var publicHosts = map[string]bool{"github.com": true, "gitlab.com": true, "bitbucket.org": true, "codeberg.org": true,
	"dev.azure.com": true, "ssh.dev.azure.com": true, "vs-ssh.visualstudio.com": true}

// needles liefert Pfad und Ordnernamen des Repos und aus jedem Remote die
// Adresse, einen eigenen Host sowie Eigentümer bzw. Organisation, Projekt und
// Namen des Repos. Kürzere als drei Zeichen zählen nicht, sie träfen fast
// jeden Text.
func needles(root string) []needle {
	var out []needle
	addN := func(s, what string) {
		s = strings.TrimSpace(s)
		if len(objects.Slugify(s)) >= 3 {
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
			host, segs := remoteParts(url)
			if host != "" && !publicHosts[strings.ToLower(host)] {
				addN(host, "Host des Remotes")
			}
			for i, seg := range segs {
				if i == len(segs)-1 {
					addN(seg, "Name des Remotes")
				} else {
					addN(seg, "Eigentümer oder Projekt im Remote")
				}
			}
		}
	}
	return out
}

// remoteParts zerlegt eine Remote-Adresse (https://host/a/b.git,
// git@host:a/b.git, ein Pfad) in Host und Pfadteile ohne .git und ohne
// technische Teile wie _git oder v3.
func remoteParts(url string) (string, []string) {
	u := strings.TrimSuffix(strings.TrimRight(url, "/"), ".git")
	host := ""
	if i := strings.Index(u, "://"); i >= 0 {
		u = u[i+3:]
		if j := strings.IndexByte(u, '/'); j >= 0 {
			host, u = u[:j], u[j+1:]
		} else {
			host, u = u, ""
		}
	} else if i := strings.IndexByte(u, ':'); i > 0 && !strings.Contains(u[:i], "/") {
		host, u = u[:i], u[i+1:]
	}
	if i := strings.LastIndexByte(host, '@'); i >= 0 {
		host = host[i+1:]
	}
	if i := strings.IndexByte(host, ':'); i >= 0 {
		host = host[:i]
	}
	var segs []string
	for _, s := range strings.Split(u, "/") {
		if s == "" || s == "_git" || s == "scm" || s == "v3" || s == "~" {
			continue
		}
		segs = append(segs, s)
	}
	return host, segs
}

// leno legt diese Pfade in jedem Repo an oder liest sie; sie zu nennen
// verrät nichts über das Projekt.
var lenoPaths = map[string]bool{"docs": true, "docs/features": true, "docs/intents": true, "docs/inbox": true, "docs/adr": true,
	"leno.yaml": true, "concept.md": true, "agents.md": true, "claude.md": true, "readme.md": true, "skill.md": true,
	".claude": true, ".agents": true, ".claude/skills": true, ".agents/skills": true}

// private lehnt Bezug und Text ab, wenn sie ein Merkmal des Ausgangsrepos
// (needles) oder einen Pfad bzw. Dateinamen nennen, den es dort gibt, und
// nennt die Stelle. Verglichen wird ohne Rücksicht auf Groß- und
// Kleinschreibung und Trennzeichen („Geheim_Repo“ = „geheim-repo“). Das ist
// eine Annäherung, keine vollständige Erkennung (Vorschlag, offen).
func private(root, about, text string) error {
	refuse := func(field, s, hit, what string, at int) error {
		if field == "Bezug" {
			return fmt.Errorf("Der Bezug nennt „%s“ (%s) an Zeichen %d. Feedback zum Plugin beschreibt nur das Verhalten des Plugins, ohne Inhalte des Projekts; bitte allgemein formulieren. Nichts angelegt.", hit, what, at)
		}
		line, col := 1, at
		for _, l := range strings.SplitAfter(s, "\n") {
			if n := utf8.RuneCountInString(l); col > n {
				col -= n
				line++
				continue
			}
			break
		}
		return fmt.Errorf("Der Text nennt „%s“ (%s) in Zeile %d, Zeichen %d. Feedback zum Plugin beschreibt nur das Verhalten des Plugins, ohne Datei- und Projektnamen und ohne Auszüge aus dem Projekt; bitte allgemein formulieren. Nichts angelegt.", hit, what, line, col)
	}
	ns := needles(root)
	files := trackedNames(root)
	for _, f := range []struct{ name, s string }{{"Bezug", about}, {"Text", text}} {
		for _, n := range ns {
			if at, hit := find(f.s, n.text); at > 0 {
				return refuse(f.name, f.s, hit, n.what, at)
			}
		}
		if at, hit := repoPath(root, f.s, files); at > 0 {
			return refuse(f.name, f.s, hit, "Pfad oder Datei im Repo", at)
		}
	}
	return nil
}

// trackedNames liefert die Dateinamen (ohne Ordner, klein geschrieben) aller
// Dateien, die Git im Repo verfolgt.
func trackedNames(root string) map[string]bool {
	names := map[string]bool{}
	if out, ok := (gitx.Repo{Dir: root}).Try("ls-files"); ok {
		for _, p := range gitx.Lines(out) {
			names[strings.ToLower(path.Base(p))] = true
		}
	}
	return names
}

// lineSuffix ist eine angehängte Zeilen- oder Spaltenangabe am Wortende.
var lineSuffix = regexp.MustCompile(`(:[0-9]+(:[0-9]+)?|#L[0-9]+(-L?[0-9]+)?)$`)

// repoPath sucht im Text ein Wort, das ein Pfad im Repo ist (mit /, das es
// unter root gibt, oder dessen letzter Teil der Name einer verfolgten Datei
// ist) oder der Name einer Datei im Repo (mit Endung), auch mit Zeilenangabe
// wie datei.go:12. Pfade, die leno selbst anlegt (docs/inbox, leno.yaml …),
// zählen nicht. Liefert Stelle (Zeichen ab 1) und Wort; 0: keins.
func repoPath(root, s string, files map[string]bool) (int, string) {
	rs := []rune(s)
	for i := 0; i < len(rs); {
		if unicode.IsSpace(rs[i]) {
			i++
			continue
		}
		j := i
		for j < len(rs) && !unicode.IsSpace(rs[j]) {
			j++
		}
		start, tok := i, string(rs[i:j])
		i = j
		// Satzzeichen und Klammern um das Wort weglassen.
		trimmed := strings.TrimLeft(tok, "\"'`(<[{„‚»«")
		start += utf8.RuneCountInString(tok) - utf8.RuneCountInString(trimmed)
		const closing = "\"'`)>]}“‘»«.,;:!?"
		tok = strings.TrimRight(trimmed, closing)
		// Zeilen- und Spaltenangabe (datei.go:12, pfad:12:5, x.go#L12) weglassen;
		// \ zählt wie /.
		rel := strings.TrimRight(lineSuffix.ReplaceAllString(tok, ""), closing)
		rel = strings.ReplaceAll(rel, "\\", "/")
		if strings.HasPrefix(rel, "./") {
			rel, tok, start = rel[2:], tok[2:], start+2
		}
		rel = strings.TrimRight(rel, "/")
		if rel == "" || lenoPaths[strings.ToLower(rel)] {
			continue
		}
		name := rel
		if strings.Contains(rel, "/") {
			if c, ok := cleanRel(rel); ok {
				if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(c))); err == nil {
					return start + 1, tok
				}
			}
			name = path.Base(rel)
			if lenoPaths[strings.ToLower(name)] {
				continue
			}
		}
		if strings.Contains(strings.Trim(name, "."), ".") && files[strings.ToLower(name)] {
			return start + 1, tok
		}
	}
	return 0, ""
}

// word ist ein Wort eines Textes, vereinheitlicht wie im Slug (klein,
// Umlaute umschrieben), mit seiner Stelle (Zeichen ab 1) im Text.
type word struct {
	w     string
	at, n int // Stelle und Länge in Zeichen im Original
}

// words zerlegt s in Wörter aus Buchstaben und Ziffern; alles andere (- _ .
// / Leerzeichen …) trennt.
func words(s string) []word {
	var out []word
	rs := []rune(s)
	isW := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	for i := 0; i < len(rs); {
		if !isW(rs[i]) {
			i++
			continue
		}
		j := i
		for j < len(rs) && isW(rs[j]) {
			j++
		}
		for _, w := range strings.Split(objects.Slugify(string(rs[i:j])), "-") {
			if w != "" {
				out = append(out, word{w, i + 1, j - i})
			}
		}
		i = j
	}
	return out
}

// find liefert Stelle (Zeichen ab 1) und Wortlaut des ersten Vorkommens von
// needle als ganze Wortfolge, ohne Rücksicht auf Groß- und Kleinschreibung,
// Umlaute und Trennzeichen; 0: keins.
func find(s, needle string) (int, string) {
	hay, nw := words(s), words(needle)
	if len(nw) == 0 {
		return 0, ""
	}
	rs := []rune(s)
outer:
	for i := 0; i+len(nw) <= len(hay); i++ {
		for k := range nw {
			if hay[i+k].w != nw[k].w {
				continue outer
			}
		}
		last := hay[i+len(nw)-1]
		return hay[i].at, string(rs[hay[i].at-1 : last.at-1+last.n])
	}
	return 0, ""
}
