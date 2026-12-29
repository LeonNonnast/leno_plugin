// Package check prüft die Leno-Arbeitsweise Intent → Task → Commit
// (Regeln L0–L4, L6, L7). Regeln und Meldungen entsprechen leno_check.py;
// L7 (Bezüge auf Feature und Akzeptanzkriterien) gibt es nur hier (ADR-0004).
package check

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/pytext"
)

// Snapshot ist der Stand eines Commits: geänderte Dateien, Inhalte vorher
// und nachher, Nachricht und Vorgeschichte des Branches.
type Snapshot struct {
	Changed  map[string]bool
	Read     func(path string) (string, bool)
	ReadPrev func(path string) (string, bool)
	Files    map[string]bool
	Message  string
	History  []HistEntry
	// AmendUnknown: Im commit-msg-Hook ließ sich nicht feststellen, ob der
	// Commit mit --amend entsteht. HeadFiles sind dann die Dateien, die HEAD
	// geändert hat; eine Meldung zu L3 nennt den Ausweg nur, wenn die Pflicht
	// mit ihnen erfüllt wäre, der Commit also ein Amend sein könnte.
	AmendUnknown bool
	HeadFiles    map[string]bool
}

// HistEntry ist ein früherer Commit des Branches.
type HistEntry struct {
	Message string
	Files   map[string]bool
}

// Finding ist ein Befund mit Regel, Text und nächstem Schritt.
type Finding struct{ Rule, Text, Hint string }

func (f Finding) String() string {
	return fmt.Sprintf("LENO %s · %s\n  → Weiter: %s", f.Rule, f.Text, f.Hint)
}

var skipPrefixes = []string{"fixup!", "squash!", "amend!"}

var (
	// \s und \S wie in Python (Unicode-Leerraum). Bewusste Abweichung: \d nur ASCII-Ziffern.
	sp, nsp      = pytext.Space, pytext.NonSpace
	taskRE       = regexp.MustCompile(`(?i)^task:` + sp + `*(I-[0-9]+)/(T[0-9]+)` + sp + `*$`)
	exemptRE     = regexp.MustCompile(`(?i)^leno-exempt:` + sp + `*(.*)$`)
	exemptFullRE = regexp.MustCompile(`^(` + nsp + `+)` + sp + `+(?:–|—|-)` + sp + `+(` + nsp + `.*)$`)
)

// CleanMessage entfernt Kommentarzeilen und alles ab der Scissors-Zeile.
func CleanMessage(text string) string {
	var lines []string
	for _, l := range splitLines(text) {
		if strings.HasPrefix(l, "# ------------------------ >8") {
			break
		}
		if !strings.HasPrefix(l, "#") {
			lines = append(lines, pytext.RStrip(l))
		}
	}
	return pytext.Strip(strings.Join(lines, "\n"))
}

func splitLines(text string) []string { return pytext.SplitLines(text) }

type taskRef struct{ Intent, Task string }

func tasksIn(msg string) []taskRef {
	set := map[taskRef]bool{}
	for _, l := range splitLines(msg) {
		if m := taskRE.FindStringSubmatch(l); m != nil {
			set[taskRef{m[1], m[2]}] = true
		}
	}
	out := make([]taskRef, 0, len(set))
	for r := range set {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Intent != out[j].Intent {
			return out[i].Intent < out[j].Intent
		}
		return out[i].Task < out[j].Task
	})
	return out
}

type exemptions struct {
	keys map[string]string
}

func exemptsIn(msg string) (exemptions, []string) {
	found := exemptions{keys: map[string]string{}}
	var bad []string
	for _, l := range splitLines(msg) {
		l = pytext.Strip(l)
		m := exemptRE.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		if full := exemptFullRE.FindStringSubmatch(pytext.Strip(m[1])); full != nil {
			found.keys[full[1]] = full[2]
		} else {
			bad = append(bad, l)
		}
	}
	return found, bad
}

func (e exemptions) has(key string) bool { _, ok := e.keys[key]; return ok }

func (e exemptions) update(o exemptions) {
	for k, v := range o.keys {
		e.keys[k] = v
	}
}

func isExempt(key string, ex exemptions) bool {
	return ex.has("all") || ex.has(key) || ex.has(strings.SplitN(key, ":", 2)[0])
}

func matches(path string, patterns []string) bool {
	for _, p := range patterns {
		if fnmatch(path, p) || (strings.HasPrefix(p, "**/") && fnmatch(path, p[3:])) {
			return true
		}
		if strings.HasSuffix(p, "/**") && strings.HasPrefix(path, p[:len(p)-3]+"/") {
			return true
		}
	}
	return false
}

func under(path, dir string) bool { return strings.HasPrefix(path, dir+"/") }

func base(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}

// IntentFiles liefert die Intent-Dateien einer ID im Intent-Ordner.
func IntentFiles(files map[string]bool, cfg *intent.Config, iid string) []string {
	var out []string
	for f := range files {
		b := base(f)
		if under(f, cfg.IntentsDir) && strings.HasSuffix(f, ".md") &&
			(strings.HasPrefix(b, iid+"-") || b == iid+".md") {
			out = append(out, f)
		}
	}
	sort.Strings(out)
	return out
}

// BranchIntent findet die Intent-ID im Branchnamen (nicht direkt nach Buchstabe oder Ziffer).
func BranchIntent(branch string) string {
	return intent.BranchID(branch)
}

func dutyProblem(duty string, files map[string]bool, snap *Snapshot, cfg *intent.Config) string {
	kind, arg, _ := strings.Cut(duty, ":")
	switch kind {
	case "adr", "trd":
		dir := cfg.Dir(kind)
		if arg == "" {
			return fmt.Sprintf("ID fehlt (z. B. %s:%s-0001).", kind, strings.ToUpper(kind))
		}
		var targets []string
		for f := range snap.Files {
			if under(f, dir) && strings.HasPrefix(base(f), arg) {
				targets = append(targets, f)
			}
		}
		if len(targets) == 0 {
			return fmt.Sprintf("%s liegt nicht in %s/.", arg, dir)
		}
		for _, f := range targets {
			if files[f] {
				return ""
			}
		}
		return fmt.Sprintf("%s wurde in den Commits des Tasks nicht geändert.", arg)
	case "test":
		for f := range files {
			if matches(f, cfg.TestPatterns) {
				return ""
			}
		}
		return "keine Testdatei geändert."
	case "docs", "file":
		if arg == "" {
			return fmt.Sprintf("Pfad fehlt (z. B. %s:docs/manual/*.md).", kind)
		}
		for f := range files {
			if matches(f, []string{arg}) {
				return ""
			}
		}
		return fmt.Sprintf("keine Datei zu „%s“ geändert.", arg)
	case "changelog", "concept":
		if files[cfg.File(kind)] {
			return ""
		}
		return fmt.Sprintf("%s wurde nicht geändert.", cfg.File(kind))
	}
	return "unbekannte Pflicht."
}

func head(s []string, n int) []string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// Check prüft einen Commit-Stand. branch ist leer bei detached HEAD.
func Check(snap *Snapshot, branch string, cfg *intent.Config) ([]Finding, []string) {
	var out []Finding
	var notes []string
	msg := CleanMessage(snap.Message)
	subject := ""
	if msg != "" {
		subject = splitLines(msg)[0]
	}
	exempts, bad := exemptsIn(msg)
	for _, l := range bad {
		out = append(out, Finding{"L0", fmt.Sprintf("Ausnahme ohne Begründung: „%s“.", l),
			"Form 'Leno-Exempt: <schlüssel> – <grund>', z. B. 'Leno-Exempt: test – nur Kommentar geändert'."})
	}
	if exempts.has("all") {
		notes = append(notes, "Prüfung per Ausnahme übersprungen: "+exempts.keys["all"])
		return out, notes
	}
	if branch == "" {
		notes = append(notes, "Kein Branch erkennbar (detached HEAD); Prüfung übersprungen, die CI prüft nach.")
		return out, notes
	}
	for _, p := range cfg.ExemptBranches {
		if fnmatch(branch, p) {
			return out, notes
		}
	}

	iid := BranchIntent(branch)
	if iid == "" {
		hint := "Auf einem Intent-Branch wie feature/I-0012-kurztitel arbeiten; freie ID: " +
			"'leno intent next-id'. Begründete Ausnahme: 'Leno-Exempt: all – <grund>'."
		// Nennt die Task-Zeile einen erledigten Intent, ist es Nacharbeit (intent-workflow, AC-12).
		if closed := closedIntents(tasksIn(msg), snap, cfg); len(closed) > 0 {
			hint = followupHint(closed[0].id, closed[0].status)
		}
		out = append(out, Finding{"L1", fmt.Sprintf("Branch „%s“ enthält keine Intent-ID.", branch), hint})
		return out, notes
	}
	paths := IntentFiles(snap.Files, cfg, iid)
	if len(paths) == 0 {
		out = append(out, Finding{"L1", fmt.Sprintf("Intent-Datei für %s fehlt in %s/.", iid, cfg.IntentsDir),
			fmt.Sprintf("Datei %s/%s-kurztitel.md aus der Vorlage (Skill leno-intent) anlegen und mitcommitten.", cfg.IntentsDir, iid)})
		return out, notes
	}
	if len(paths) > 1 {
		out = append(out, Finding{"L1", fmt.Sprintf("Intent-ID %s ist mehrfach vergeben: %s.", iid, strings.Join(paths, ", ")),
			"Eine Datei umbenennen; freie ID: 'leno intent next-id'."})
		return out, notes
	}
	path := paths[0]
	text, _ := snap.Read(path)
	in, errs := intent.Parse(text)
	for _, e := range errs {
		out = append(out, Finding{"L1", fmt.Sprintf("%s: %s", path, e), "Intent-Datei nach der Vorlage korrigieren."})
	}
	if in == nil || len(errs) > 0 {
		return out, notes
	}
	if !in.Is("id", iid) {
		out = append(out, Finding{"L1", fmt.Sprintf("%s: id „%s“ passt nicht zum Branch (%s).", path, in.Str("id"), iid),
			"id im Frontmatter oder Branchnamen angleichen."})
		return out, notes
	}

	// L7 – Bezüge auf Feature und Akzeptanzkriterien
	out = append(out, references(path, text, snap, cfg)...)

	var prev *intent.Intent
	if prevText, ok := snap.ReadPrev(path); ok && prevText != "" {
		prev, _ = intent.Parse(prevText)
	}
	prevStatus := ""
	prevTasks := map[string]intent.Task{}
	if prev != nil {
		prevStatus = statusStr(prev.Get("status"))
		for _, t := range prev.Tasks {
			prevTasks[t.ID] = t
		}
	}
	tasks := map[string]intent.Task{}
	var taskOrder []string
	for _, t := range in.Tasks {
		if _, ok := tasks[t.ID]; !ok {
			taskOrder = append(taskOrder, t.ID)
		}
		tasks[t.ID] = t
	}
	status, itype := in.Str("status"), in.Str("type")

	var others []string
	for f := range snap.Changed {
		if f != path {
			others = append(others, f)
		}
	}
	sort.Strings(others)
	var work, planning []string
	for _, f := range others {
		if f != cfg.Changelog {
			work = append(work, f)
		}
		if !Planning(f, cfg) {
			planning = append(planning, f)
		}
	}

	// L1 – Lebenszyklus
	if status == "planned" && len(planning) > 0 {
		out = append(out, Finding{"L1", fmt.Sprintf("Intent %s ist planned; erlaubt sind nur Planungsdateien (Intent, Feature, ADR, TRD, Eingang, %s). Betroffen: %s.",
			iid, cfg.Concept, strings.Join(head(planning, 5), ", ")),
			"Im selben Commit 'status: in_progress' setzen, sobald die Umsetzung beginnt."})
	}
	if (status == "done" || status == "cancelled") && prevStatus == status && len(others) > 0 {
		out = append(out, Finding{"L1", fmt.Sprintf("Intent %s ist bereits %s.", iid, status), followupHint(iid, status)})
	}

	// L2 – Task-Trailer
	commitTasks := map[string]bool{}
	refs := tasksIn(msg)
	for _, r := range refs {
		t, known := tasks[r.Task]
		switch {
		case r.Intent != iid:
			hint := fmt.Sprintf("Trailer auf %s ändern oder auf dem Branch des anderen Intents arbeiten.", iid)
			if closed := closedIntents([]taskRef{r}, snap, cfg); len(closed) > 0 {
				hint = fmt.Sprintf("Trailer auf einen Task von %s ändern; ", iid) + followupHint(r.Intent, closed[0].status)
			}
			out = append(out, Finding{"L2", fmt.Sprintf("Trailer Task: %s/%s gehört nicht zum Intent dieses Branches (%s).", r.Intent, r.Task, iid), hint})
		case !known:
			out = append(out, Finding{"L2", fmt.Sprintf("Task %s/%s steht nicht in %s.", iid, r.Task, path),
				"Task in der Intent-Datei ergänzen (IDs nie wiederverwenden) oder Trailer korrigieren."})
		case t.StatusIs("cancelled"):
			out = append(out, Finding{"L2", fmt.Sprintf("Task %s/%s ist cancelled.", iid, r.Task),
				"Task wieder öffnen oder einen neuen Task anlegen."})
		default:
			commitTasks[r.Task] = true
		}
	}
	skip := false
	for _, p := range skipPrefixes {
		if strings.HasPrefix(subject, p) {
			skip = true
		}
	}
	allIntents := true
	for _, f := range work {
		if !under(f, cfg.IntentsDir) {
			allIntents = false
		}
	}
	needsTrailer := status != "planned" && len(work) > 0 && !skip && !allIntents
	if needsTrailer && len(refs) == 0 && !isExempt("trailer", exempts) {
		example := "T1"
		for _, id := range taskOrder {
			if t := tasks[id]; t.StatusIs("open") || t.StatusIs("in_progress") {
				example = id
				break
			}
		}
		out = append(out, Finding{"L2", "Commit ohne Task-Trailer.",
			fmt.Sprintf("Zeile 'Task: %s/%s' an das Ende der Nachricht setzen (mehrere erlaubt). ", iid, example) +
				"Begründete Ausnahme: 'Leno-Exempt: trailer – <grund>'."})
	}

	// L4 – Umfang nach Typ
	if (itype == "docs" || itype == "patch") && !isExempt("scope", exempts) {
		allowed := cfg.DocsPatterns
		what := "Dokumentation"
		if itype == "patch" {
			allowed = append(append([]string{}, cfg.DependencyPatterns...), cfg.TestPatterns...)
			what = "Abhängigkeits- und Testdateien"
		}
		var stray []string
		for _, f := range work {
			if !under(f, cfg.IntentsDir) && !matches(f, allowed) {
				stray = append(stray, f)
			}
		}
		if len(stray) > 0 {
			out = append(out, Finding{"L4", fmt.Sprintf("Intent-Typ %s umfasst nur %s; geändert: %s.", itype, what, strings.Join(head(stray, 5), ", ")),
				"Typ im Intent anpassen (z. B. bugfix, feature) oder 'Leno-Exempt: scope – <grund>'."})
		}
	}

	// L5 entfällt: Der Bedarf für ein ADR ist eine inhaltliche Reviewfrage.

	// Vorgeschichte je Task sammeln
	filesByTask := map[string]map[string]bool{}
	exByTask := map[string]exemptions{}
	branchEx := exemptions{keys: map[string]string{}}
	branchEx.update(exempts)
	addFiles := func(t string, files map[string]bool) {
		if filesByTask[t] == nil {
			filesByTask[t] = map[string]bool{}
		}
		for f := range files {
			filesByTask[t][f] = true
		}
	}
	addEx := func(t string, ex exemptions) {
		if _, ok := exByTask[t]; !ok {
			exByTask[t] = exemptions{keys: map[string]string{}}
		}
		exByTask[t].update(ex)
	}
	for _, h := range snap.History {
		hmsg := CleanMessage(h.Message)
		hex, _ := exemptsIn(hmsg)
		branchEx.update(hex)
		for _, r := range tasksIn(hmsg) {
			if r.Intent == iid {
				addFiles(r.Task, h.Files)
				addEx(r.Task, hex)
			}
		}
	}
	for t := range commitTasks {
		addFiles(t, snap.Changed)
		addEx(t, exempts)
	}

	// L3 – Task abgeschlossen → Pflichten erfüllt
	for _, t := range in.Tasks {
		if !t.StatusIs("done") || prevTasks[t.ID].StatusIs("done") {
			continue
		}
		files := filesByTask[t.ID]
		if files == nil {
			files = map[string]bool{}
		}
		exs, ok := exByTask[t.ID]
		if !ok {
			exs = exemptions{keys: map[string]string{}}
		}
		if len(files) == 0 && len(t.Duties) > 0 {
			notes = append(notes, fmt.Sprintf("Task %s/%s wird ohne eigene Commits abgeschlossen.", iid, t.ID))
		}
		for _, duty := range t.Duties {
			if isExempt(duty, exs) {
				continue
			}
			if problem := dutyProblem(duty, files, snap, cfg); problem != "" {
				hint := fmt.Sprintf("Pflicht im Rahmen des Tasks erfüllen (Commit mit 'Task: %s/%s'), ", iid, t.ID) +
					fmt.Sprintf("Pflicht im Intent korrigieren oder 'Leno-Exempt: %s – <grund>'.", duty)
				if snap.AmendUnknown && dutyProblem(duty, union(files, snap.HeadFiles), snap, cfg) == "" {
					hint += " Bei 'git commit --amend' erkennt leno hier nicht, was der ursprüngliche Commit schon geändert hat; " +
						"dann die Änderung als eigenen Commit mit der Task-Zeile machen."
				}
				out = append(out, Finding{"L3", fmt.Sprintf("Task %s/%s abgeschlossen, Pflicht %s: %s", iid, t.ID, duty, problem), hint})
			}
		}
	}

	// L6 – Intent abgeschlossen
	if status == "done" && prevStatus != "done" {
		var unfinished []string
		anyDone := false
		hasTest := false
		for _, t := range in.Tasks {
			if !t.StatusIs("done") && !t.StatusIs("cancelled") {
				unfinished = append(unfinished, t.ID)
			}
			if t.StatusIs("done") {
				anyDone = true
				for _, d := range t.Duties {
					if d == "test" {
						hasTest = true
					}
				}
			}
		}
		if len(unfinished) > 0 {
			out = append(out, Finding{"L6", fmt.Sprintf("Intent %s auf done, offene Tasks: %s.", iid, strings.Join(unfinished, ", ")),
				"Tasks abschließen, auf cancelled setzen oder in einen Folge-Intent verschieben."})
		}
		if !anyDone {
			out = append(out, Finding{"L6", fmt.Sprintf("Intent %s hat keinen erledigten Task.", iid),
				"Ohne erledigte Arbeit 'status: cancelled' verwenden."})
		}
		if itype == "bugfix" && !hasTest && !isExempt("test", branchEx) {
			out = append(out, Finding{"L4", fmt.Sprintf("Bugfix %s ohne Test-Pflicht in einem erledigten Task.", iid),
				"Regressionstest ergänzen und 'test' als Pflicht eintragen, oder 'Leno-Exempt: test – <grund>'."})
		}
	}
	return out, notes
}

// followupHint: nächster Schritt für Nacharbeit an einem erledigten oder
// abgebrochenen Intent (Feature intent-workflow, AC-12, Vorschlag, offen).
func followupHint(iid, status string) string {
	return fmt.Sprintf("%s ist %s und bleibt es; Nacharbeit bekommt einen Folge-Intent: "+
		"'leno intent new --followup %s --type bugfix \"Titel\"' (Typ nach Art der Nacharbeit, z. B. docs oder refactoring), "+
		"dort committen und mergen. Notausgang nur mit Grund: 'Leno-Exempt: all – <grund>'.", iid, status, iid)
}

type closedIntent struct{ id, status string }

// closedIntents liefert die Intents aus den Task-Zeilen, die im Stand des
// Commits erledigt oder abgebrochen sind, in der Reihenfolge der Zeilen.
func closedIntents(refs []taskRef, snap *Snapshot, cfg *intent.Config) []closedIntent {
	var out []closedIntent
	seen := map[string]bool{}
	for _, r := range refs {
		if seen[r.Intent] {
			continue
		}
		seen[r.Intent] = true
		paths := IntentFiles(snap.Files, cfg, r.Intent)
		if len(paths) != 1 {
			continue
		}
		text, _ := snap.Read(paths[0])
		in, errs := intent.Parse(text)
		if in == nil || len(errs) > 0 {
			continue
		}
		if st := in.Str("status"); st == "done" || st == "cancelled" {
			out = append(out, closedIntent{r.Intent, st})
		}
	}
	return out
}

func union(a, b map[string]bool) map[string]bool {
	out := make(map[string]bool, len(a)+len(b))
	for f := range a {
		out[f] = true
	}
	for f := range b {
		out[f] = true
	}
	return out
}

func statusStr(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
