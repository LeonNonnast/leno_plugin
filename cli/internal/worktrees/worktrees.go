// Package worktrees liest die Worktrees eines Repos mit ihrem Abstand zur
// Basis, offenen Dateien, letztem Commit und Zustand (Feature
// worktrees-view). Die Ausgabe folgt dem Vertrag leno.worktrees/1
// (smr/contract/README.md).
package worktrees

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/LeonNonnast/my-plugins/cli/internal/check"
	"github.com/LeonNonnast/my-plugins/cli/internal/gitx"
	"github.com/LeonNonnast/my-plugins/cli/internal/intent"
)

// Format ist die Fassung des Vertrags.
const Format = "leno.worktrees/1"

// ActiveHours: Ein Commit, der jünger ist, macht einen Worktree aktiv
// (Grenze: Vorschlag, offen).
const ActiveHours = 24

// Zustände eines Worktrees; Vorrang: erledigt vor aktiv vor ruhend.
const (
	Done    = "done"
	Active  = "active"
	Dormant = "dormant"
)

// Commit ist der letzte Commit eines Worktrees.
type Commit struct {
	Hash    string `json:"hash"`
	Subject string `json:"subject"`
	Time    string `json:"time"` // RFC 3339 in UTC
}

// Worktree ist eine Zeile der Liste.
type Worktree struct {
	Path         string  `json:"path"`
	Name         string  `json:"name"`
	IsMain       bool    `json:"isMain"`
	IsMissing    bool    `json:"isMissing"`
	Branch       *string `json:"branch"`
	Head         string  `json:"head"`
	Ahead        *int    `json:"ahead"`
	Behind       *int    `json:"behind"`
	ChangedFiles *int    `json:"changedFiles"`
	LastCommit   *Commit `json:"lastCommit"`
	Intent       *string `json:"intent"`
	IntentStatus *string `json:"intentStatus"`
	IsMerged     bool    `json:"isMerged"`
	State        string  `json:"state"`
	Reason       string  `json:"reason"`
}

// Finding ist eine Meldung zur ganzen Liste.
type Finding struct {
	Kind    string `json:"kind"`
	Message string `json:"message"`
}

// List ist die Ausgabe von leno worktrees.
type List struct {
	Format      string         `json:"format"`
	Base        string         `json:"base"`
	BaseFound   bool           `json:"baseFound"`
	ActiveHours int            `json:"activeHours"`
	Counts      map[string]int `json:"counts"`
	Worktrees   []Worktree     `json:"worktrees"`
	Findings    []Finding      `json:"findings"`
}

// entry ist ein Eintrag aus git worktree list --porcelain.
type entry struct {
	path, head, branch    string
	detached, bare, prune bool
}

func parsePorcelain(out string) []entry {
	var list []entry
	var cur *entry
	for _, line := range strings.Split(out, "\n") {
		key, val, _ := strings.Cut(line, " ")
		switch key {
		case "worktree":
			list = append(list, entry{path: val})
			cur = &list[len(list)-1]
		case "HEAD":
			if cur != nil {
				cur.head = val
			}
		case "branch":
			if cur != nil {
				cur.branch = strings.TrimPrefix(val, "refs/heads/")
			}
		case "detached":
			if cur != nil {
				cur.detached = true
			}
		case "bare":
			if cur != nil {
				cur.bare = true
			}
		case "prunable":
			if cur != nil {
				cur.prune = true
			}
		}
	}
	return list
}

// countStatus zählt die Einträge von git status --porcelain=v1 -z; bei
// Umbenennen und Kopieren folgt der alte Pfad als eigener Eintrag.
func countStatus(out string) int {
	parts := strings.Split(out, "\x00")
	n := 0
	for i := 0; i < len(parts); i++ {
		p := parts[i]
		if len(p) < 3 {
			continue
		}
		n++
		if p[0] == 'R' || p[0] == 'C' || p[1] == 'R' || p[1] == 'C' {
			i++
		}
	}
	return n
}

// Options steuert Read; Now ist für Tests einstellbar.
type Options struct {
	Now time.Time
}

// Read liest die Worktrees des Repos, in dem root liegt.
func Read(root string, opt Options) (*List, error) {
	if opt.Now.IsZero() {
		opt.Now = time.Now()
	}
	cfg, err := intent.LoadConfig(root)
	if err != nil {
		return nil, err
	}
	if cfg == nil {
		cfg, _ = intent.ParseConfig("")
	}
	g := gitx.Repo{Dir: root}
	out, err := g.Must("worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	l := &List{Format: Format, Base: cfg.BaseBranch, ActiveHours: ActiveHours,
		Counts: map[string]int{Active: 0, Dormant: 0, Done: 0}, Worktrees: []Worktree{}, Findings: []Finding{}}

	baseRev := ""
	for _, cand := range []string{cfg.BaseBranch, "origin/" + cfg.BaseBranch} {
		if rev, ok := g.Try("rev-parse", "--verify", "-q", "--end-of-options", cand+"^{commit}"); ok && strings.TrimSpace(rev) != "" {
			baseRev = strings.TrimSpace(rev)
			break
		}
	}
	l.BaseFound = baseRev != ""
	if !l.BaseFound {
		l.Findings = append(l.Findings, Finding{Kind: "hint", Message: fmt.Sprintf(
			"Basis-Branch „%s“ (base_branch in leno.yaml) gibt es nicht; Vorsprung und Rückstand sind unbekannt.", cfg.BaseBranch)})
	}
	// Commits auf der Hauptlinie der Basis: Ein Branch, dessen Spitze dort
	// liegt, wurde nur abgezweigt, nicht gemergt (Vorschlag, offen).
	firstParent := map[string]bool{}
	if baseRev != "" {
		if revs, ok := g.Try("rev-list", "--first-parent", baseRev); ok {
			for _, r := range gitx.Lines(revs) {
				firstParent[r] = true
			}
		}
	}

	entries := parsePorcelain(out)
	for i, e := range entries {
		if e.bare {
			continue
		}
		w := readOne(g, e, i == 0, cfg, root, baseRev, firstParent, opt.Now)
		l.Counts[w.State]++
		l.Worktrees = append(l.Worktrees, w)
	}
	// Haupt-Worktree zuerst, dann nach Pfad: auf jedem Rechner dieselbe Reihenfolge.
	sort.SliceStable(l.Worktrees, func(a, b int) bool {
		if l.Worktrees[a].IsMain != l.Worktrees[b].IsMain {
			return l.Worktrees[a].IsMain
		}
		return l.Worktrees[a].Path < l.Worktrees[b].Path
	})
	return l, nil
}

func intp(n int) *int       { return &n }
func strp(s string) *string { return &s }

func readOne(g gitx.Repo, e entry, isMain bool, cfg *intent.Config, root, baseRev string, firstParent map[string]bool, now time.Time) Worktree {
	w := Worktree{Path: filepath.ToSlash(e.path), Name: filepath.Base(e.path), IsMain: isMain, Head: e.head}
	if !e.detached && e.branch != "" {
		w.Branch = strp(e.branch)
	}
	if st, err := os.Stat(e.path); e.prune || err != nil || !st.IsDir() {
		w.IsMissing = true
	}
	if !w.IsMissing {
		if s, err := (gitx.Repo{Dir: e.path}).Must("status", "--porcelain=v1", "-z", "--untracked-files=all"); err == nil {
			w.ChangedFiles = intp(countStatus(s))
		}
	}
	if e.head != "" {
		if s, ok := g.Try("log", "-1", "--format=%H%x00%ct%x00%s", "--end-of-options", e.head); ok {
			parts := strings.SplitN(strings.TrimRight(s, "\n"), "\x00", 3)
			if len(parts) == 3 {
				if sec, err := strconv.ParseInt(parts[1], 10, 64); err == nil {
					w.LastCommit = &Commit{Hash: parts[0], Subject: parts[2], Time: time.Unix(sec, 0).UTC().Format(time.RFC3339)}
				}
			}
		}
	}
	if baseRev != "" && e.head != "" {
		if s, ok := g.Try("rev-list", "--left-right", "--count", baseRev+"..."+e.head); ok {
			f := strings.Fields(s)
			if len(f) == 2 {
				behind, err1 := strconv.Atoi(f[0])
				ahead, err2 := strconv.Atoi(f[1])
				if err1 == nil && err2 == nil {
					w.Ahead, w.Behind = intp(ahead), intp(behind)
				}
			}
		}
		isBase := w.Branch != nil && *w.Branch == cfg.BaseBranch
		if !isBase && !firstParent[e.head] {
			if _, ok := g.Try("merge-base", "--is-ancestor", e.head, baseRev); ok {
				w.IsMerged = true
			}
		}
	}
	if w.Branch != nil {
		if id := check.BranchIntent(*w.Branch); id != "" {
			w.Intent = strp(id)
			if s := intentStatus(e.path, root, w.IsMissing, cfg, id); s != "" {
				w.IntentStatus = strp(s)
			}
		}
	}
	w.State, w.Reason = stateOf(w, now)
	return w
}

// intentStatus liest den Status des Intents aus dem Worktree selbst, weil er
// dort fortgeschrieben wird; fehlt er dort, aus dem Haupt-Checkout.
func intentStatus(wt, root string, missing bool, cfg *intent.Config, id string) string {
	dirs := []string{root}
	if !missing {
		dirs = []string{wt, root}
	}
	for _, d := range dirs {
		rows, err := intent.All(d, cfg)
		if err != nil {
			continue
		}
		for _, r := range rows {
			if r.Intent == nil {
				continue
			}
			if v, ok := r.Intent.Get("id").(string); ok && v == id {
				return r.Intent.Str("status")
			}
		}
	}
	return ""
}

func stateOf(w Worktree, now time.Time) (string, string) {
	open := ""
	if w.ChangedFiles != nil && *w.ChangedFiles > 0 {
		open = fmt.Sprintf(", aber %d offene Dateien", *w.ChangedFiles)
	}
	switch {
	case w.IntentStatus != nil && *w.IntentStatus == "done":
		return Done, fmt.Sprintf("Intent %s ist erledigt%s", *w.Intent, open)
	case w.IsMerged:
		return Done, "Branch ist in die Basis gemergt" + open
	case w.ChangedFiles != nil && *w.ChangedFiles > 0:
		return Active, "offene Änderungen"
	}
	if w.LastCommit != nil {
		if t, err := time.Parse(time.RFC3339, w.LastCommit.Time); err == nil && now.Sub(t) < ActiveHours*time.Hour {
			return Active, fmt.Sprintf("Commit in den letzten %d Stunden", ActiveHours)
		}
	}
	return Dormant, fmt.Sprintf("keine offenen Änderungen und kein Commit in den letzten %d Stunden", ActiveHours)
}

// JSON schreibt die Liste als JSON.
func (l *List) JSON(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(l)
}

var stateText = map[string]string{Active: "aktiv", Dormant: "ruhend", Done: "erledigt"}

// StateText liefert den Zustand in Alltagssprache.
func StateText(s string) string { return stateText[s] }

// Text schreibt die Liste für Menschen.
func (l *List) Text(w io.Writer) {
	fmt.Fprintf(w, "Basis: %s · %d aktiv, %d ruhend, %d erledigt\n", l.Base, l.Counts[Active], l.Counts[Dormant], l.Counts[Done])
	for _, wt := range l.Worktrees {
		branch := "kein Branch"
		if wt.Branch != nil {
			branch = *wt.Branch
		}
		dist := "Abstand unbekannt"
		if wt.Ahead != nil && wt.Behind != nil {
			dist = fmt.Sprintf("%d vor, %d zurück", *wt.Ahead, *wt.Behind)
		}
		files := "offene Dateien unbekannt"
		if wt.ChangedFiles != nil {
			files = fmt.Sprintf("%d offene Dateien", *wt.ChangedFiles)
		}
		missing := ""
		if wt.IsMissing {
			missing = " · fehlt"
		}
		fmt.Fprintf(w, "\n%s (%s)%s\n  %s · %s · %s · %s\n", wt.Name, branch, missing, StateText(wt.State), dist, files, wt.Reason)
		if c := wt.LastCommit; c != nil {
			fmt.Fprintf(w, "  letzter Commit %s %s: %s\n", short(c.Hash), c.Time, c.Subject)
		}
		fmt.Fprintf(w, "  %s\n", wt.Path)
	}
	for _, f := range l.Findings {
		fmt.Fprintf(w, "\nHinweis: %s\n", f.Message)
	}
}

func short(h string) string {
	if len(h) > 7 {
		return h[:7]
	}
	return h
}
