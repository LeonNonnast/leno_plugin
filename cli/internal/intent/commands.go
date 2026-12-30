package intent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/gitx"
	"github.com/LeonNonnast/leno_plugin/cli/internal/report"
	"github.com/LeonNonnast/leno_plugin/cli/internal/yamlsubset"
)

// Row ist ein Intent in der Übersicht.
type Row struct {
	File   string
	Errors []string
	Intent *Intent
}

// MarshalJSON schreibt {file, errors, …Frontmatter} wie leno_check.py status --json.
func (r Row) MarshalJSON() ([]byte, error) {
	m := yamlsubset.NewMap()
	m.Set("file", r.File)
	errs := make([]any, len(r.Errors))
	for i, e := range r.Errors {
		errs[i] = e
	}
	m.Set("errors", errs)
	if r.Intent != nil {
		for _, k := range r.Intent.FM.Keys() {
			m.Set(k, r.Intent.FM.Get(k))
		}
	}
	return m.MarshalJSON()
}

// All liest alle Intents im Intent-Ordner (nur I-*.md direkt darin).
func All(root string, cfg *Config) ([]Row, error) {
	paths, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(cfg.IntentsDir), "I-*.md"))
	if err != nil {
		return nil, err
	}
	rows := []Row{}
	for _, p := range paths {
		raw, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		in, errs := Parse(string(raw))
		rel, _ := filepath.Rel(root, p)
		rows = append(rows, Row{File: filepath.ToSlash(rel), Errors: errs, Intent: in})
	}
	return rows, nil
}

// errNoConfig ist die Meldung ohne leno.yaml.
const errNoConfig = "Keine leno.yaml im Repository."

func rootAndConfig(dir string, stderr io.Writer) (string, *Config, int) {
	root, err := gitx.Root(dir)
	if err != nil {
		return "", nil, report.Abort(stderr, err)
	}
	if root == "" {
		fmt.Fprintln(stderr, errNoConfig)
		return "", nil, 1
	}
	cfg, err := LoadConfig(root)
	if err != nil {
		return "", nil, report.Abort(stderr, err)
	}
	if cfg == nil {
		fmt.Fprintln(stderr, errNoConfig)
		return "", nil, 1
	}
	return root, cfg, 0
}

// pad füllt wie Pythons f"{s:<n}" (nach Zeichen gezählt).
func pad(s string, n int) string {
	if c := len([]rune(s)); c < n {
		return s + strings.Repeat(" ", n-c)
	}
	return s
}

// Status gibt die Übersicht der Intents aus.
func Status(dir string, asJSON bool, stdout, stderr io.Writer) int {
	root, cfg, code := rootAndConfig(dir, stderr)
	if cfg == nil {
		return code
	}
	rows, err := All(root, cfg)
	if err != nil {
		return report.Abort(stderr, err)
	}
	if asJSON {
		var b bytes.Buffer
		enc := json.NewEncoder(&b)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rows); err != nil {
			return report.Abort(stderr, err)
		}
		stdout.Write(b.Bytes())
		return 0
	}
	if len(rows) == 0 {
		fmt.Fprintln(stdout, "Keine Intents.")
	}
	for _, r := range rows {
		if len(r.Errors) > 0 {
			fmt.Fprintf(stdout, "%s: fehlerhaft – %s\n", r.File, strings.Join(r.Errors, "; "))
			continue
		}
		done := 0
		for _, t := range r.Intent.Tasks {
			if t.StatusIs("done") {
				done++
			}
		}
		title := r.Intent.Get("title")
		if !truthy(title) {
			title = ""
		}
		fmt.Fprintf(stdout, "%s  %s %s %d/%d Tasks  %s\n", r.Intent.Str("id"), pad(r.Intent.Str("type"), 11),
			pad(r.Intent.Str("status"), 11), done, len(r.Intent.Tasks), yamlsubset.Str(title))
	}
	return 0
}

var (
	idRE       = regexp.MustCompile(`^I-([0-9]+)`)
	branchIDRE = regexp.MustCompile(`I-[0-9]+`)
)

// BranchID findet die Intent-ID im Branchnamen (nicht direkt nach Buchstabe oder Ziffer).
func BranchID(branch string) string {
	for _, loc := range branchIDRE.FindAllStringIndex(branch, -1) {
		if loc[0] > 0 {
			c := branch[loc[0]-1]
			if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
				continue
			}
		}
		return branch[loc[0]:loc[1]]
	}
	return ""
}

// NextIDFormat ist die Kennung der JSON-Ausgabe von `leno intent next-id`.
const NextIDFormat = "leno.intent-next-id/1"

// NextID gibt die nächste freie Intent-ID über Arbeitsverzeichnis und alle
// Branches aus; mit asJSON als {"format", "id", "next"}.
func NextID(dir string, asJSON bool, stdout, stderr io.Writer) int {
	root, cfg, code := rootAndConfig(dir, stderr)
	if cfg == nil {
		return code
	}
	id, err := NextFree(root, cfg)
	if err != nil {
		return report.Abort(stderr, err)
	}
	if !asJSON {
		fmt.Fprintln(stdout, id)
		return 0
	}
	m := yamlsubset.NewMap()
	m.Set("format", NextIDFormat)
	m.Set("id", id)
	m.Set("next", `Intent mit Branch und Datei anlegen: leno intent new "Titel".`)
	raw, err := m.MarshalJSON()
	if err != nil {
		return report.Abort(stderr, err)
	}
	var b bytes.Buffer
	if err := json.Indent(&b, raw, "", "  "); err != nil {
		return report.Abort(stderr, err)
	}
	b.WriteByte('\n')
	stdout.Write(b.Bytes())
	return 0
}

// NextFree liefert die nächste freie Intent-ID (I-0012) über
// Arbeitsverzeichnis, Dateien aller Branches und die Branchnamen selbst:
// `leno intent new` legt Branch und Datei ohne Commit an, in einem anderen
// Worktree ist die ID dann nur am Branchnamen zu sehen.
func NextFree(root string, cfg *Config) (string, error) {
	names := map[string]bool{}
	paths, _ := filepath.Glob(filepath.Join(root, filepath.FromSlash(cfg.IntentsDir), "I-*.md"))
	for _, p := range paths {
		names[filepath.Base(p)] = true
	}
	g := gitx.Repo{Dir: root}
	refs, err := g.Must("for-each-ref", "--format=%(refname)", "refs/heads", "refs/remotes")
	if err != nil {
		return "", err
	}
	for _, ref := range gitx.Lines(refs) {
		if id := BranchID(strings.TrimPrefix(strings.TrimPrefix(ref, "refs/heads/"), "refs/remotes/")); id != "" {
			names[id] = true
		}
		files, _ := g.Files("ls-tree", "-r", "-z", "--name-only", "--end-of-options", ref, "--", cfg.IntentsDir)
		for n := range files {
			names[n[strings.LastIndex(n, "/")+1:]] = true
		}
	}
	max := 0
	for n := range names {
		if m := idRE.FindStringSubmatch(n); m != nil {
			if v, err := strconv.Atoi(m[1]); err == nil && v > max {
				max = v
			}
		}
	}
	return fmt.Sprintf("I-%04d", max+1), nil
}
