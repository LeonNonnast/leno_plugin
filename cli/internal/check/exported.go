package check

import (
	"github.com/LeonNonnast/my-plugins/cli/internal/gitx"
	"github.com/LeonNonnast/my-plugins/cli/internal/intent"
	"github.com/LeonNonnast/my-plugins/cli/internal/pytext"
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

// ResolveBase liefert die Merge-Base von HEAD mit base_branch (lokal, sonst
// origin/…); "" wenn es keine gibt.
func ResolveBase(g gitx.Repo, cfg *intent.Config) string { return resolveBase(g, cfg) }
