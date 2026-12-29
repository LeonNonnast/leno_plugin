package check

import (
	"sort"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/gitx"
	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/pytext"
)

// Bausteine der Prüfung für den Stand des Branches und die Sperre (Paket
// workflow): dieselben Regeln wie bei Commit und CI, nur an einem Ort.

// Exemption ist eine Ausnahme „Leno-Exempt: <schlüssel> – <grund>“.
type Exemption struct {
	Key    string `json:"key"`
	Reason string `json:"reason"`
}

// ExemptionsIn liefert die gültigen Ausnahmen einer Commit-Nachricht in
// ihrer Reihenfolge; Ausnahmen ohne Begründung gelten nicht (L0).
func ExemptionsIn(msg string) []Exemption {
	var out []Exemption
	for _, l := range splitLines(CleanMessage(msg)) {
		m := exemptRE.FindStringSubmatch(pytext.Strip(l))
		if m == nil {
			continue
		}
		if full := exemptFullRE.FindStringSubmatch(pytext.Strip(m[1])); full != nil {
			out = append(out, Exemption{full[1], full[2]})
		}
	}
	return out
}

// ExemptBranch liefert das Muster aus exempt_branches, unter das der Branch
// fällt ("" wenn keines).
func ExemptBranch(branch string, cfg *intent.Config) string {
	for _, p := range cfg.ExemptBranches {
		if fnmatch(branch, p) {
			return p
		}
	}
	return ""
}

// Planning meldet, ob rel (relativ zum Repo, mit „/“) eine Planungsdatei
// ist: Intent, Feature, ADR, TRD, Eintrag im Eingang (inbox_dir; Vorschlag,
// offen, Feature inbox), Erkundung (discovery_dir, Feature design-phases),
// das Konzept aus leno.yaml (concept) oder die Architektur (architecture).
// Einzige Quelle dieser Menge: L1 erlaubt bei planned nur sie, die Sperre
// gibt sie immer frei (Feature intent-workflow, AC-07).
func Planning(rel string, cfg *intent.Config) bool {
	return under(rel, cfg.IntentsDir) || under(rel, cfg.AdrDir) || under(rel, cfg.TrdDir) ||
		under(rel, cfg.FeaturesDir) || (cfg.InboxDir != "" && under(rel, cfg.InboxDir)) || rel == cfg.Concept ||
		(cfg.DiscoveryDir != "" && under(rel, cfg.DiscoveryDir)) || (cfg.Architecture != "" && rel == cfg.Architecture)
}

// ResolveBase liefert die Merge-Base von HEAD mit base_branch (lokal, sonst
// origin/…); "" wenn es keine gibt.
func ResolveBase(g gitx.Repo, cfg *intent.Config) string { return resolveBase(g, cfg) }

// TaskIntents liefert die Intents der Task-Zeilen „Task: I-xxxx/Tn“ einer
// Commit-Nachricht, jeden einmal und sortiert. Dieselbe Regel wie die
// Commit-Prüfung (eigene Zeile an beliebiger Stelle, Groß- und
// Kleinschreibung egal); der Reiter „Changelog“ ordnet Commits danach zu.
// Die Kennung kommt groß geschrieben zurück („task: i-0001/t1“ ergibt
// I-0001), so wie sie in den Intents steht.
func TaskIntents(msg string) []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range tasksIn(CleanMessage(msg)) {
		if id := strings.ToUpper(r.Intent); !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}
