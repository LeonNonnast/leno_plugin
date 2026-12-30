package workflows

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/gitx"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	intentobj "github.com/LeonNonnast/leno_plugin/cli/internal/objects/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/textsafe"
	"github.com/LeonNonnast/leno_plugin/cli/internal/workflow"
)

// RenderFormat ist die Kennung des Vertrags von `leno workflow render --json`.
const RenderFormat = "leno.workflow-render/1"

// empty steht im Prompt für ein leeres optionales Feld.
const empty = "–"

// cleanText macht aus Steuer-, Zeilentrenn- und Richtungszeichen
// Leerzeichen (internal/textsafe); mit keepNewlines bleiben Zeilenumbrüche
// (\n, auch aus \r\n) erhalten.
func cleanText(s string, keepNewlines bool) string {
	if keepNewlines {
		return textsafe.CleanLines(s)
	}
	return textsafe.Clean(strings.ReplaceAll(s, "\r\n", "\n"))
}

// Env ist, was ein Prompt außer den Eingaben braucht: Objekte für die
// Auswahl, Branches, Remote, verfügbare Skills und der Kontext aus dem Pfad.
type Env struct {
	Index       *objects.Index
	Base        string
	Develop     string // Entwicklungs-Branch nach der Regel des Features
	DevelopNote string // Hinweis, wenn develop: einen fehlenden Branch nennt
	BaseNote    string // Hinweis, wenn es den Basis-Branch nicht gibt oder der Name nicht taugt
	HasRemote   bool
	// Skills sind die verfügbaren Skills; nil: nicht geprüft.
	Skills  map[string]bool
	Context UserContext
	// Exists meldet, ob eine Datei im Repo liegt; nil: nicht geprüft.
	Exists func(rel string) bool
}

// NewEnv ermittelt die Umgebung eines Repos.
func NewEnv(ctx *objects.Context, ix *objects.Index, skills map[string]bool, getenv func(string) string) *Env {
	rc := ReadConfig(ctx)
	// base_branch kommt aus leno.yaml und steht im Prompt: bereinigt und geprüft.
	rc.BaseBranch = strings.TrimSpace(cleanText(rc.BaseBranch, false))
	g := gitx.Repo{Dir: ctx.Root}
	e := &Env{Index: ix, Base: rc.BaseBranch, Skills: skills, Context: ReadUserContext(ctx.Root, getenv)}
	e.Develop, e.DevelopNote = DevelopBranch(rc, func(b string) bool { return branchExists(g, b) })
	_, hasCommits := g.Try("rev-parse", "--verify", "--quiet", "HEAD")
	switch {
	case refProblem(e.Base) != "":
		e.BaseNote = fmt.Sprintf("Der Basis-Branch „%s“ aus leno.yaml (base_branch:) taugt nicht als Branchname: %s", e.Base, refProblem(e.Base))
	case hasCommits && !branchExists(g, e.Base):
		e.BaseNote = fmt.Sprintf("Den Basis-Branch „%s“ (base_branch: in leno.yaml, sonst main) gibt es in diesem Repo nicht.", e.Base)
	}
	if out, ok := g.Try("remote"); ok && strings.TrimSpace(out) != "" {
		e.HasRemote = true
	}
	root := ctx.Root
	e.Exists = func(rel string) bool {
		_, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
		return err == nil
	}
	return e
}

// DevelopBranch wendet die Regel an: develop: aus leno.yaml, sonst dev, falls
// es ihn gibt, sonst der Basis-Branch. Nennt develop: einen Branch, den es
// nicht gibt, gilt der Basis-Branch, und der Hinweis sagt es.
func DevelopBranch(rc RepoConfig, exists func(string) bool) (string, string) {
	if rc.Develop != "" {
		if exists(rc.Develop) {
			return rc.Develop, ""
		}
		return rc.BaseBranch, fmt.Sprintf("Den Entwicklungs-Branch „%s“ aus leno.yaml (develop:) gibt es nicht; der Prompt nennt den Basis-Branch „%s“.",
			cleanText(rc.Develop, false), rc.BaseBranch)
	}
	if exists("dev") {
		return "dev", ""
	}
	return rc.BaseBranch, ""
}

// refProblem prüft einfache Regeln für Branchnamen (wie git check-ref-format,
// dazu kein Backtick, weil der Name im Prompt in Backticks steht); leer: taugt.
func refProblem(b string) string {
	switch {
	case b == "":
		return "Der Name ist leer."
	case strings.ContainsAny(b, " \t"):
		return "Ein Branchname enthält keine Leerzeichen."
	case strings.ContainsAny(b, "`~^:?*[\\"):
		return "Ein Branchname enthält keines der Zeichen ` ~ ^ : ? * [ \\."
	case strings.Contains(b, "..") || strings.Contains(b, "@{") || strings.Contains(b, "//"):
		return "Ein Branchname enthält weder „..“ noch „@{“ noch „//“."
	case strings.HasPrefix(b, "-") || strings.HasPrefix(b, "/") || strings.HasPrefix(b, "."):
		return "Ein Branchname beginnt nicht mit „-“, „/“ oder „.“."
	case strings.HasSuffix(b, "/") || strings.HasSuffix(b, ".") || strings.HasSuffix(b, ".lock") || b == "@":
		return "Ein Branchname endet nicht auf „/“, „.“ oder „.lock“."
	}
	for _, r := range b {
		if textsafe.Unsafe(r) {
			return "Ein Branchname enthält keine Steuerzeichen."
		}
	}
	return ""
}

// branchExists: lokaler Branch oder Branch eines Remotes.
func branchExists(g gitx.Repo, b string) bool {
	if _, ok := g.Try("rev-parse", "--verify", "--quiet", "refs/heads/"+b); ok {
		return true
	}
	out, ok := g.Try("for-each-ref", "--format=%(refname)", "refs/remotes")
	if !ok {
		return false
	}
	for _, l := range gitx.Lines(out) {
		if strings.HasSuffix(l, "/"+b) && strings.Count(strings.TrimPrefix(l, "refs/remotes/"), "/") >= 1 {
			rest := strings.TrimPrefix(l, "refs/remotes/")
			if rest[strings.Index(rest, "/")+1:] == b {
				return true
			}
		}
	}
	return false
}

var statusText = map[string]string{"planned": "geplant", "in_progress": "in Arbeit", "review": "in Prüfung"}

var closedText = map[string]string{"done": "erledigt", "cancelled": "abgebrochen"}

func isOpenIntent(o *objects.Object) bool {
	return o.Status != "done" && o.Status != "cancelled"
}

func intentTasks(o *objects.Object) []intentobj.Task {
	if f, ok := o.Fields.(intentobj.Fields); ok {
		return f.Tasks
	}
	return nil
}

// Options füllt die Möglichkeiten der Auswahlfelder aus den Objekten des
// Repos; ohne Möglichkeiten sagt Hint, warum.
func Options(l *List, ix *objects.Index) {
	for i := range l.Workflows {
		for j := range l.Workflows[i].Fields {
			f := &l.Workflows[i].Fields[j]
			if !isSelection(f.Kind) {
				continue
			}
			f.Options = selectionOptions(f.Kind, ix)
			if len(f.Options) == 0 {
				f.Hint = map[string]string{
					KindFeature: "Es gibt noch keine Features.",
					KindIntent:  "Es gibt keine offenen Intents.",
					KindTask:    "Es gibt keine offenen Tasks.",
					KindNote:    "Im Eingang gibt es keine neuen Einträge.",
				}[f.Kind]
			}
		}
	}
}

func selectionOptions(kind string, ix *objects.Index) []Option {
	out := []Option{}
	if ix == nil {
		return out
	}
	switch kind {
	case KindFeature:
		for _, o := range ix.OfType("feature") {
			out = append(out, Option{o.ID, cleanText(o.ID+" "+o.Title, false)})
		}
	case KindIntent:
		for _, o := range ix.OfType("intent") {
			if isOpenIntent(o) {
				out = append(out, Option{o.ID, cleanText(fmt.Sprintf("%s %s · %s", o.ID, o.Title, statusText[o.Status]), false)})
			}
		}
	case KindTask:
		for _, o := range ix.OfType("intent") {
			if !isOpenIntent(o) {
				continue
			}
			for _, t := range intentTasks(o) {
				if t.Status == "open" || t.Status == "in_progress" {
					id := o.ID + "/" + t.ID
					out = append(out, Option{id, cleanText(id+" "+t.Title, false)})
				}
			}
		}
	case KindNote:
		// Nur neue Einträge: übernommene, erledigte und verworfene sind abgearbeitet.
		for _, o := range ix.OfType("note") {
			if o.Status == "neu" {
				out = append(out, Option{o.ID, cleanText(o.ID+" "+o.Title, false)})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Value < out[j].Value })
	return out
}

// Input sind die Eingaben eines Prompts.
type Input struct {
	// Set sind die Feldwerte (--set name=wert); doppelte Schlüssel prüft der Aufrufer.
	Set map[string]string
	// Skills und Objects ersetzen die Vorauswahl, wenn nicht nil.
	Skills  []string
	Objects []string
}

// Result ist ein fertiger Prompt.
type Result struct {
	Format string   `json:"format"`
	Name   string   `json:"name"`
	Prompt string   `json:"prompt"`
	Notes  []string `json:"notes"`
}

// refOf beschreibt ein gewähltes Objekt im Prompt: Kennung, Titel, @Datei.
func refOf(id, title, rel string, line int) string {
	at := "@" + rel
	if line > 1 {
		at += fmt.Sprintf(", Zeile %d", line)
	}
	return fmt.Sprintf("%s „%s“ (%s)", id, cleanText(strings.TrimSpace(title), false), at)
}

// resolve setzt eine Kennung aus leno in den Text des Prompts um.
func resolve(f *Field, v string, ix *objects.Index) (string, *objects.Object, error) {
	unknown := fmt.Errorf("Feld „%s“: „%s“ gibt es nicht.", f.Name, cleanText(v, false))
	if ix == nil {
		return "", nil, unknown
	}
	switch f.Kind {
	case KindFeature, KindIntent:
		o := ix.Get(f.Kind, v)
		if o == nil {
			return "", nil, unknown
		}
		// Wie die Möglichkeiten: nur offene Intents.
		if f.Kind == KindIntent && !isOpenIntent(o) {
			return "", nil, fmt.Errorf("Feld „%s“: %s ist %s; zur Wahl stehen nur offene Intents.", f.Name, o.ID, closedText[o.Status])
		}
		return refOf(o.ID, o.Title, o.Path, 1), o, nil
	case KindNote:
		o := ix.Get("note", v)
		if o == nil {
			return "", nil, unknown
		}
		// Wie die Möglichkeiten: nur neue Einträge.
		if o.Status != "neu" {
			return "", nil, fmt.Errorf("Feld „%s“: %s ist schon %s; zur Wahl stehen nur neue Einträge.", f.Name, o.ID, cleanText(o.Status, false))
		}
		return refOf(o.ID, o.Title, o.Path, 1), o, nil
	case KindTask:
		iid, tid, ok := strings.Cut(v, "/")
		o := ix.Get("intent", iid)
		if !ok || o == nil {
			return "", nil, unknown
		}
		for _, t := range intentTasks(o) {
			if t.ID == tid {
				// Wie die Möglichkeiten: nur offene Tasks offener Intents.
				if !isOpenIntent(o) || (t.Status != "open" && t.Status != "in_progress") {
					return "", nil, fmt.Errorf("Feld „%s“: %s ist nicht mehr offen; zur Wahl stehen nur offene Tasks.", f.Name, cleanText(v, false))
				}
				return refOf(v, t.Title, o.Path, t.Line), o, nil
			}
		}
		return "", nil, unknown
	}
	return v, nil, nil
}

// suggestedBranch ist der Branch eines Intents nach leno intent new:
// <art>/<Dateiname ohne .md>.
func suggestedBranch(o *objects.Object) string {
	f, ok := o.Fields.(intentobj.Fields)
	if !ok {
		return ""
	}
	prefix, ok := workflow.BranchPrefix[f.Kind]
	if !ok {
		return ""
	}
	return prefix + "/" + strings.TrimSuffix(path.Base(o.Path), ".md")
}

// Render setzt den Prompt eines Ablaufs zusammen. Gleiche Eingaben und
// gleiche Umgebung ergeben Zeichen für Zeichen denselben Text.
func Render(l *List, env *Env, name string, in Input) (*Result, error) {
	w := l.Get(name)
	if w == nil {
		return nil, fmt.Errorf("Einen Ablauf „%s“ gibt es nicht; vorhanden: %s.", cleanText(name, false), strings.Join(l.Names(), ", "))
	}
	if l.guardrails == nil {
		return nil, errors.New("Die Bausteine der Leitplanken (guardrails.md) sind nicht lesbar.")
	}
	var keys []string
	for k := range in.Set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if w.Field(k) == nil {
			return nil, fmt.Errorf("Feld „%s“ kennt der Ablauf „%s“ nicht; Felder: %s.", cleanText(k, false), w.Name, fieldNames(w))
		}
	}
	res := &Result{Format: RenderFormat, Name: w.Name, Notes: []string{}}
	vals := map[string]string{}
	var intents []*objects.Object
	type taskRef struct{ field, value, intent string }
	var tasks []taskRef
	shared := ""
	// Setzt der Auftrag etwas um? Ein Feld mit implements (z. B. Art) schränkt das auf
	// bestimmte Werte ein; bei „planen“ oder „prüfen“ entfallen Abschluss und „fertig“.
	implements := w.Implements
	for _, f := range w.Fields {
		if len(f.ImplementsOn) == 0 {
			continue
		}
		v, set := in.Set[f.Name]
		if !set {
			v = f.Default
		}
		if !contains(f.ImplementsOn, strings.TrimSpace(cleanText(v, false))) {
			implements = false
		}
	}
	for i := range w.Fields {
		f := &w.Fields[i]
		v, set := in.Set[f.Name]
		if !set {
			v = f.Default
		}
		v = strings.TrimSpace(cleanText(v, f.Kind == KindText))
		if v == "" {
			if f.Required {
				return nil, fmt.Errorf("Pflichtfeld „%s“ (%s) fehlt.", f.Name, f.Label)
			}
			vals[f.Name] = empty
			continue
		}
		switch {
		case f.Kind == KindChoice:
			if !hasOption(f.Options, v) {
				return nil, fmt.Errorf("Feld „%s“: „%s“ ist keine der Möglichkeiten (%s).", f.Name, v, optionValues(f.Options))
			}
		case f.Kind == KindExecution:
			switch v {
			case ExecSelf:
				v = l.guardrails.text[secExecSelf]
			case ExecSubagents:
				v = l.guardrails.text[secExecSubagents]
				if implements {
					v += " " + l.guardrails.text[secExecSubagentsImpl]
				}
			default:
				return nil, fmt.Errorf("Feld „%s“: „%s“ ist keine der Möglichkeiten (%s).", f.Name, v, optionValues(f.Options))
			}
		case f.Kind == KindBranch:
			if p := refProblem(v); p != "" {
				return nil, fmt.Errorf("Feld „%s“: %s", f.Name, p)
			}
			// Der gemeinsame Branch ist ein eigener Branch; nur „Release“ führt auf den Basis-Branch.
			if v == env.Base || v == env.Develop {
				return nil, fmt.Errorf("Feld „%s“: „%s“ ist der Basis- oder Entwicklungs-Branch; der gemeinsame Branch ist ein eigener Branch.", f.Name, v)
			}
			shared = v
		case isSelection(f.Kind):
			parts := []string{v}
			if f.Multiple {
				parts = nil
				for _, p := range strings.Split(v, ",") {
					if p = strings.TrimSpace(p); p != "" {
						parts = append(parts, p)
					}
				}
			} else if strings.Contains(v, ",") {
				return nil, fmt.Errorf("Feld „%s“ nimmt nur einen Wert.", f.Name)
			}
			var texts []string
			for _, p := range parts {
				t, o, err := resolve(f, p, env.Index)
				if err != nil {
					return nil, err
				}
				texts = append(texts, t)
				if f.Kind == KindIntent && o != nil {
					intents = append(intents, o)
				}
				if f.Kind == KindTask && o != nil {
					tasks = append(tasks, taskRef{f.Name, p, o.ID})
				}
			}
			v = strings.Join(texts, "; ")
		}
		vals[f.Name] = v
	}
	// Ein Task gehört zu einem der gewählten Intents, sonst widerspricht sich der Prompt.
	if len(intents) > 0 {
		chosen := map[string]bool{}
		var ids []string
		for _, o := range intents {
			chosen[o.ID] = true
			ids = append(ids, o.ID)
		}
		for _, t := range tasks {
			if !chosen[t.intent] {
				return nil, fmt.Errorf("Feld „%s“: %s gehört nicht zum gewählten Intent (%s).", t.field, t.value, strings.Join(ids, ", "))
			}
		}
	}
	// Text des Ablaufs: ein Durchgang, eingesetzte Werte werden nicht erneut ausgewertet.
	body := placeholderRE.ReplaceAllStringFunc(w.Body, func(m string) string {
		return vals[strings.TrimSpace(m[2:len(m)-2])]
	})
	blocks := []string{body}

	// Kontext: Skills mit Namen, Dateien als @Datei.
	skills := w.Skills
	if in.Skills != nil {
		skills = in.Skills
	}
	objs := w.Objects
	if in.Objects != nil {
		objs = in.Objects
	}
	skills, err := uniqueSkills(skills)
	if err != nil {
		return nil, err
	}
	var refs []string
	seen := map[string]bool{}
	for _, o := range objs {
		c, err := CleanObject(o)
		if err != nil {
			return nil, err
		}
		if seen[c] {
			continue
		}
		seen[c] = true
		refs = append(refs, "@"+c)
		if env.Exists != nil && !env.Exists(c) {
			res.Notes = append(res.Notes, fmt.Sprintf("Die Datei „%s“ gibt es im Repo nicht; sie bleibt genannt, wenn du sie nicht abwählst.", c))
		}
	}
	for _, s := range skills {
		if env.Skills != nil && !env.Skills[s] {
			res.Notes = append(res.Notes, fmt.Sprintf("Der Skill „%s“ ist nicht installiert; er bleibt genannt, wenn du ihn nicht abwählst.", s))
		}
	}
	if len(skills) > 0 || len(refs) > 0 {
		blocks = append(blocks, l.guardrails.fill(secContext, map[string]string{
			"skills": strings.Join(skills, ", "), "objects": strings.Join(refs, " "),
		}))
	}
	if env.BaseNote != "" {
		res.Notes = append(res.Notes, env.BaseNote)
	}
	if env.DevelopNote != "" {
		res.Notes = append(res.Notes, env.DevelopNote)
	}
	g := l.guardrails
	bv := map[string]string{"base": env.Base, "develop": env.Develop, "shared": shared}

	// Abschluss-Standard bei Umsetzung.
	if implements && w.Release {
		merge := secReleaseNoDevelop
		if env.Develop != env.Base {
			merge = map[bool]string{true: secReleaseRemote, false: secReleaseNoRemote}[env.HasRemote]
		}
		bv["merge"] = g.fill(merge, bv)
		blocks = append(blocks, g.fill(secFinishRelease, bv))
	} else if implements {
		switch {
		case shared != "":
			bv["branch"] = g.fill(secSharedBranch, bv)
		case len(intents) == 1 && suggestedBranch(intents[0]) != "":
			bv["suggested"] = suggestedBranch(intents[0])
			bv["branch"] = g.fill(secOwnBranch, bv)
		default:
			bv["branch"] = g.fill(secOwnBranchNoIntent, bv)
		}
		bv["merge"] = g.fill(map[bool]string{true: secRemote, false: secNoRemote}[env.HasRemote], bv)
		blocks = append(blocks, g.fill(secFinish, bv))
	}

	// Leitplanken: immer am Ende, gehen dem Text des Ablaufs vor.
	switch env.Context.Kind {
	case ContextPrivate:
		bv["account"] = g.fill(secPrivate, map[string]string{"pattern": cleanText(env.Context.Pattern, false)})
	case ContextBusiness:
		bv["account"] = g.fill(secBusiness, map[string]string{"pattern": cleanText(env.Context.Pattern, false)})
	default:
		bv["account"] = g.text[secUnclear]
	}
	bv["target"] = g.fill(map[bool]string{true: secTargetRelease, false: secTarget}[w.Release], bv)
	rails := []string{g.text[secPrecedence], g.fill(secGuardrails, bv)}
	if implements {
		rails = append(rails, g.text[secGuardrailsImpl])
	}
	rails = append(rails, l.extra...)
	blocks = append(blocks, strings.Join(rails, "\n"))
	res.Prompt = strings.Join(blocks, "\n\n") + "\n"
	return res, nil
}

func uniqueSkills(in []string) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		if !skillNameRE.MatchString(s) {
			return nil, fmt.Errorf("Skill „%s“: kein gültiger Name.", cleanText(s, false))
		}
		seen[s] = true
		out = append(out, s)
	}
	return out, nil
}

func fieldNames(w *Workflow) string {
	if len(w.Fields) == 0 {
		return "keine"
	}
	var n []string
	for _, f := range w.Fields {
		n = append(n, f.Name)
	}
	return strings.Join(n, ", ")
}

func optionValues(o []Option) string {
	var v []string
	for _, x := range o {
		v = append(v, x.Value)
	}
	return strings.Join(v, ", ")
}
