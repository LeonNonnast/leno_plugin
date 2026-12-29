package check

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/gitx"
	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/report"
)

// Abort ist report.Abort (Abbruch im Leno-Format, Exit-Code 1).
var Abort = report.Abort

func gitDir(g gitx.Repo) (string, error) {
	out, err := g.Must("rev-parse", "--git-dir")
	if err != nil {
		return "", err
	}
	p := strings.TrimSpace(out)
	if !filepath.IsAbs(p) {
		p = filepath.Join(g.Dir, p)
	}
	return p, nil
}

func changedIn(g gitx.Repo, rev string) (map[string]bool, error) {
	return g.Files("diff-tree", "--no-commit-id", "--name-only", "-z", "-r", "--no-renames", "--root", "--end-of-options", rev)
}

func history(g gitx.Repo, revs []string) ([]HistEntry, error) {
	var out []HistEntry
	for _, r := range revs {
		msg, err := g.Must("log", "-1", "--format=%B", r)
		if err != nil {
			return nil, err
		}
		files, err := changedIn(g, r)
		if err != nil {
			return nil, err
		}
		out = append(out, HistEntry{msg, files})
	}
	return out, nil
}

func resolveBase(g gitx.Repo, cfg *intent.Config) string {
	for _, cand := range []string{cfg.BaseBranch, "origin/" + cfg.BaseBranch} {
		if mb, ok := g.Try("merge-base", "--end-of-options", "HEAD", cand); ok && mb != "" {
			return strings.TrimSpace(mb)
		}
	}
	return ""
}

func reader(g gitx.Repo, prefix string) func(string) (string, bool) {
	return func(p string) (string, bool) { return g.Try("show", prefix+p) }
}

func none(string) (string, bool) { return "", false }

// IndexSnapshot liest den Stand des entstehenden Commits aus dem Index.
// Bei `git commit --amend` ersetzt der Commit HEAD: Geändert ist dann, was
// sich gegenüber dem Vorgänger von HEAD unterscheidet, und HEAD zählt nicht
// zur Vorgeschichte (Feature intent-workflow, AC-14).
func IndexSnapshot(g gitx.Repo, cfg *intent.Config, message string) (*Snapshot, error) {
	_, hasHead := g.Try("rev-parse", "--verify", "-q", "HEAD")
	amend, known := false, true
	if hasHead {
		amend, known = Amend()
	}
	parent := "HEAD"
	if amend {
		parent = "HEAD^"
		if _, ok := g.Try("rev-parse", "--verify", "-q", "HEAD^"); !ok {
			parent = "" // Amend des ersten Commits: alles im Index ist neu.
		}
	}
	var changed map[string]bool
	var err error
	switch {
	case !hasHead:
		changed, err = g.Files("diff", "--cached", "--name-only", "-z", "--no-renames")
	case parent == "":
		changed, err = g.Files("ls-files", "-z")
	default:
		changed, err = g.Files("diff", "--cached", "--name-only", "-z", "--no-renames", parent, "--")
	}
	if err != nil {
		return nil, err
	}
	var hist []HistEntry
	readPrev := none
	if hasHead && parent != "" {
		spec := parent
		if b := resolveBase(g, cfg); b != "" {
			spec = b + ".." + parent
		}
		revs, err := g.Must("rev-list", "--reverse", "--no-merges", spec)
		if err != nil {
			return nil, err
		}
		if hist, err = history(g, gitx.Lines(revs)); err != nil {
			return nil, err
		}
		readPrev = reader(g, parent+":")
	}
	files, err := g.Files("ls-files", "-z")
	if err != nil {
		return nil, err
	}
	var headFiles map[string]bool
	if hasHead && !known {
		if headFiles, err = changedIn(g, "HEAD"); err != nil {
			return nil, err
		}
	}
	return &Snapshot{Changed: changed, Read: reader(g, ":"), ReadPrev: readPrev,
		Files: files, Message: message, History: hist, AmendUnknown: hasHead && !known, HeadFiles: headFiles}, nil
}

// CommitSnapshot liest den Stand eines bestehenden Commits.
func CommitSnapshot(g gitx.Repo, rev string, hist []HistEntry) (*Snapshot, error) {
	changed, err := changedIn(g, rev)
	if err != nil {
		return nil, err
	}
	readPrev := none
	if _, ok := g.Try("rev-parse", "--verify", "-q", rev+"^"); ok {
		readPrev = reader(g, rev+"^:")
	}
	files, err := g.Files("ls-tree", "-r", "-z", "--name-only", "--end-of-options", rev)
	if err != nil {
		return nil, err
	}
	msg, err := g.Must("log", "-1", "--format=%B", rev)
	if err != nil {
		return nil, err
	}
	return &Snapshot{Changed: changed, Read: reader(g, rev+":"), ReadPrev: readPrev,
		Files: files, Message: msg, History: hist}, nil
}

// Format ist die Kennung der JSON-Ausgabe von `leno check … --json`.
const Format = "leno.check/1"

// Result ist das Ergebnis einer Prüfung als JSON (AC-11 in intent-workflow):
// dieselben Befunde und Hinweise wie im Text, je Commit.
type Result struct {
	Format string `json:"format"`
	Mode   string `json:"mode"`
	// OK: Die Prüfung lässt den Commit bzw. PR zu (mode: warn lässt immer zu).
	OK bool `json:"ok"`
	// Aborted: Die Prüfung brach ab (Meldung auf stderr); OK ist dann false.
	Aborted bool           `json:"aborted"`
	Checked int            `json:"checked"`
	Commits []CommitResult `json:"commits"`
}

// CommitResult sind Befunde und Hinweise eines Commits; Commit ist beim
// entstehenden Commit (commit-msg) leer.
type CommitResult struct {
	Commit   string        `json:"commit"`
	Subject  string        `json:"subject"`
	Findings []FindingJSON `json:"findings"`
	Notes    []string      `json:"notes"`
}

// FindingJSON ist ein Befund mit Regel, Text und nächstem Schritt.
type FindingJSON struct {
	Rule string `json:"rule"`
	Text string `json:"text"`
	Next string `json:"next"`
}

// NewResult legt ein leeres Ergebnis an.
func NewResult() *Result { return &Result{Format: Format, OK: true, Commits: []CommitResult{}} }

func (r *Result) add(commit, subject string, findings []Finding, notes []string, cfg *intent.Config) int {
	r.Checked++
	r.Mode = cfg.Mode
	code := exitFor(findings, cfg)
	if code != 0 {
		r.OK = false
	}
	if len(findings) == 0 && len(notes) == 0 {
		return code
	}
	c := CommitResult{Commit: commit, Subject: subject, Findings: []FindingJSON{}, Notes: []string{}}
	for _, f := range findings {
		c.Findings = append(c.Findings, FindingJSON{f.Rule, f.Text, f.Hint})
	}
	c.Notes = append(c.Notes, notes...)
	r.Commits = append(r.Commits, c)
	return code
}

func exitFor(findings []Finding, cfg *intent.Config) int {
	if len(findings) > 0 && cfg.Mode != "warn" {
		return 1
	}
	return 0
}

// Report gibt Hinweise und Befunde aus und liefert den Exit-Code.
func Report(stderr io.Writer, findings []Finding, notes []string, cfg *intent.Config) int {
	for _, n := range notes {
		fmt.Fprintf(stderr, "LENO Hinweis · %s\n", n)
	}
	for _, f := range findings {
		fmt.Fprintln(stderr, f.String())
	}
	if len(findings) > 0 && cfg.Mode == "warn" {
		fmt.Fprintln(stderr, "LENO · mode: warn – Commit wird trotzdem zugelassen.")
		return 0
	}
	if len(findings) > 0 {
		return 1
	}
	return 0
}

// CurrentBranch liefert den Branch, auch während eines Rebase ("" bei detached HEAD).
func CurrentBranch(g gitx.Repo) string {
	if out, ok := g.Try("symbolic-ref", "--short", "-q", "HEAD"); ok && strings.TrimSpace(out) != "" {
		return strings.TrimSpace(out)
	}
	gdir, err := gitDir(g)
	if err != nil {
		return ""
	}
	for _, name := range []string{"rebase-merge/head-name", "rebase-apply/head-name"} {
		if b, err := os.ReadFile(filepath.Join(gdir, name)); err == nil {
			return strings.TrimPrefix(strings.TrimSpace(string(b)), "refs/heads/")
		}
	}
	return ""
}

// CommitMsg prüft den entstehenden Commit (Git-Hook commit-msg).
// dir ist das Arbeitsverzeichnis, msgFile relativ dazu oder absolut.
// Ist res gesetzt, landen Befunde dort statt auf stderr.
func CommitMsg(dir, msgFile string, res *Result, stderr io.Writer) int {
	root, err := gitx.Root(dir)
	if err != nil {
		return Abort(stderr, err)
	}
	if root == "" {
		return 0
	}
	cfg, err := intent.LoadConfig(root)
	if err != nil {
		return Abort(stderr, err)
	}
	if cfg == nil {
		return 0
	}
	g := gitx.Repo{Dir: root}
	gdir, err := gitDir(g)
	if err != nil {
		return Abort(stderr, err)
	}
	if _, err := os.Stat(filepath.Join(gdir, "MERGE_HEAD")); err == nil {
		return 0
	}
	if !filepath.IsAbs(msgFile) {
		msgFile = filepath.Join(dir, msgFile)
	}
	raw, err := os.ReadFile(msgFile)
	if err != nil {
		return Abort(stderr, err)
	}
	snap, err := IndexSnapshot(g, cfg, string(raw))
	if err != nil {
		return Abort(stderr, err)
	}
	findings, notes := Check(snap, CurrentBranch(g), cfg)
	if res != nil {
		subject := ""
		if m := CleanMessage(snap.Message); m != "" {
			subject = splitLines(m)[0]
		}
		return res.add("", subject, findings, notes, cfg)
	}
	return Report(stderr, findings, notes, cfg)
}

// CIBranch liest den Branch aus den Umgebungsvariablen von GitHub und Azure DevOps.
func CIBranch(getenv func(string) string) string {
	for _, v := range []string{"GITHUB_HEAD_REF", "SYSTEM_PULLREQUEST_SOURCEBRANCH", "GITHUB_REF_NAME", "BUILD_SOURCEBRANCH"} {
		if s := getenv(v); s != "" {
			return strings.TrimPrefix(s, "refs/heads/")
		}
	}
	return ""
}

// ErrUsage meldet fehlende Argumente.
var ErrUsage = errors.New("Aufruf: leno check range <basis>..<kopf> | <basis> [<kopf>] [--branch <name>]")

// ParseRange liest die Argumente von „check range“: base, head, branch.
func ParseRange(args []string) (string, string, string, error) {
	var rest []string
	branch := ""
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--branch":
			if i+1 >= len(args) {
				return "", "", "", ErrUsage
			}
			branch = args[i+1]
			i++
		case strings.HasPrefix(args[i], "--branch="):
			branch = strings.TrimPrefix(args[i], "--branch=")
		default:
			rest = append(rest, args[i])
		}
	}
	switch {
	case len(rest) == 1 && strings.Contains(rest[0], "..") && !strings.Contains(rest[0], "..."):
		b, h, _ := strings.Cut(rest[0], "..")
		if b == "" {
			return "", "", "", ErrUsage
		}
		if h == "" {
			h = "HEAD"
		}
		return b, h, branch, nil
	case len(rest) == 1:
		return rest[0], "HEAD", branch, nil
	case len(rest) == 2:
		return rest[0], rest[1], branch, nil
	}
	return "", "", "", ErrUsage
}

// Range prüft alle Commits zwischen Merge-Base und Kopf (CI).
// Ist res gesetzt, landen Befunde dort statt auf stderr.
func Range(dir, base, head, branch string, getenv func(string) string, res *Result, stderr io.Writer) int {
	root, err := gitx.Root(dir)
	if err != nil {
		return Abort(stderr, err)
	}
	var cfg *intent.Config
	if root != "" {
		if cfg, err = intent.LoadConfig(root); err != nil {
			return Abort(stderr, err)
		}
	}
	if cfg == nil {
		if res != nil {
			return 0
		}
		fmt.Fprintln(stderr, "LENO · keine leno.yaml – nichts zu prüfen.")
		return 0
	}
	if branch == "" {
		branch = CIBranch(getenv)
	}
	g := gitx.Repo{Dir: root}
	mbOut, err := g.Must("merge-base", "--end-of-options", base, head)
	if err != nil {
		return Abort(stderr, err)
	}
	revsOut, err := g.Must("rev-list", "--reverse", "--no-merges", "--end-of-options", strings.TrimSpace(mbOut)+".."+head)
	if err != nil {
		return Abort(stderr, err)
	}
	revs := gitx.Lines(revsOut)
	var hist []HistEntry
	total := 0
	for _, rev := range revs {
		snap, err := CommitSnapshot(g, rev, append([]HistEntry(nil), hist...))
		if err != nil {
			return Abort(stderr, err)
		}
		findings, notes := Check(snap, branch, cfg)
		if res != nil {
			subject, err := g.Must("log", "-1", "--format=%s", rev)
			if err != nil {
				return Abort(stderr, err)
			}
			short, _ := g.Must("rev-parse", "--short", rev)
			total += res.add(strings.TrimSpace(short), strings.TrimSpace(subject), findings, notes, cfg)
			hist = append(hist, HistEntry{snap.Message, snap.Changed})
			continue
		}
		if len(findings) > 0 || len(notes) > 0 {
			subject, err := g.Must("log", "-1", "--format=%h %s", rev)
			if err != nil {
				return Abort(stderr, err)
			}
			fmt.Fprintf(stderr, "── %s\n", strings.TrimSpace(subject))
		}
		total += Report(stderr, findings, notes, cfg)
		hist = append(hist, HistEntry{snap.Message, snap.Changed})
	}
	if res != nil {
		if total > 0 {
			return 1
		}
		return 0
	}
	fmt.Fprintf(stderr, "LENO · %d Commit(s) geprüft, %d mit Befund.\n", len(revs), total)
	if total > 0 {
		return 1
	}
	return 0
}
