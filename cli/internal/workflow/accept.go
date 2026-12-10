package workflow

import (
	"errors"
	"fmt"
	"strings"

	"github.com/LeonNonnast/my-plugins/cli/internal/objects"
)

// Arten des nächsten Schritts nach dem Annehmen einer Entscheidung.
const (
	StepCommit = "commit" // auf diesem Branch committen (aktiver Intent oder ausgenommen)
	StepBranch = "branch" // kurzer Branch mit begründeter Ausnahme
	StepNone   = "none"   // nichts zu committen (kein Git-Repository)
	// StepUnknown: Stand des Branches nicht ermittelt (z. B. leno.yaml nicht
	// lesbar); der Text nennt den Grund.
	StepUnknown = "unknown"
)

// Step ist der nächste Schritt nach `leno adr accept` (Feature
// feature-tree, AC-12). leno committet nie selbst; der Schritt sagt, wie die
// Änderung zu einem Commit kommt, ohne die Leno-Prüfung zu umgehen.
type Step struct {
	Kind string `json:"kind"`
	// Text ist der Schritt in einer Zeile.
	Text string `json:"text"`
	// Branch ist bei StepBranch der vorgeschlagene kurze Branch, sonst leer.
	Branch string `json:"branch"`
	// Instruction ist bei StepBranch die Anweisung für den Chat (z. B. über
	// den Knopf im Mod), sonst leer.
	Instruction string `json:"instruction"`
}

// AcceptedBranch ist der kurze Branch für eine angenommene Entscheidung.
func AcceptedBranch(id string) string { return "docs/" + id + "-accepted" }

// AcceptedExempt ist die begründete Ausnahme für den Commit auf diesem Branch.
func AcceptedExempt(id string) string {
	return fmt.Sprintf("Leno-Exempt: all – Entscheidung %s angenommen, nur die Statuszeile, gehört zu keinem Intent", id)
}

// AfterAccept liefert den nächsten Schritt, nachdem die Entscheidung id in
// der Datei rel (relativ zum Repo) angenommen wurde. Den Branch ordnet es wie
// `leno intent current` zu.
func AfterAccept(dir, id, rel string) Step {
	st, err := current(dir, false)
	if errors.Is(err, ErrNoRepo) {
		return Step{Kind: StepNone, Text: "Kein Git-Repository: Die Änderung an " + rel + " bleibt, wie sie ist; es gibt nichts zu committen."}
	}
	if err != nil {
		return Step{Kind: StepUnknown, Text: objects.Clean(fmt.Sprintf(
			"Stand des Branches nicht ermittelt (%v): Änderung an %s von Hand committen, ohne die Leno-Prüfung zu umgehen.", err, rel))}
	}
	if st.State == Active && st.Intent != nil {
		return Step{Kind: StepCommit, Text: commitText(st, rel)}
	}
	if st.State == Exempt || !st.Configured {
		why := "der Branch ist ausgenommen (exempt_branches)"
		if !st.Configured {
			why = "ohne leno.yaml gibt es keine Commit-Prüfung"
		}
		return Step{Kind: StepCommit, Text: fmt.Sprintf("Änderung an %s committen; %s.", rel, why)}
	}
	base := st.cfg.BaseBranch
	branch := AcceptedBranch(id)
	exempt := AcceptedExempt(id)
	where := "auf der Basis „" + base + "“"
	switch {
	case st.Branch == nil:
		where = "im losgelösten Stand"
	case *st.Branch != base:
		where = "auf „" + *st.Branch + "“"
	}
	return Step{
		Kind:   StepBranch,
		Branch: branch,
		Text: fmt.Sprintf("Kein aktiver Intent %s: Änderung an %s auf den kurzen Branch %s bringen, dort nur diese Datei mit „%s“ committen und in %s mergen.",
			where, rel, branch, exempt, base),
		Instruction: fmt.Sprintf("Entscheidung %s ist angenommen; die Änderung an %s gehört zu keinem Intent. "+
			"Bringe nur diese Datei von %s aus auf den kurzen Branch %s, committe sie dort mit der Zeile „%s“, "+
			"merge den Branch in %s und lösche ihn. Andere offene Änderungen im Ordner bleiben, wo sie sind; die Leno-Prüfung nicht umgehen.",
			id, rel, base, branch, exempt, base),
	}
}

// commitText: Task in Arbeit nennen; gibt es keinen oder mehrere, die
// offenen Tasks zur Wahl.
func commitText(st *State, rel string) string {
	iid := st.Intent.ID
	var working, open []string
	for _, t := range st.OpenTasks {
		open = append(open, t.ID)
		if t.Status == "in_progress" {
			working = append(working, t.ID)
		}
	}
	if len(working) == 1 {
		return fmt.Sprintf("Änderung an %s committen mit der Zeile 'Task: %s/%s'.", rel, iid, working[0])
	}
	if len(open) == 0 {
		return fmt.Sprintf("Änderung an %s committen; Task wählen: %s hat keine offenen Tasks (Zeile 'Task: %s/<Task>').", rel, iid, iid)
	}
	return fmt.Sprintf("Änderung an %s committen; Task wählen: %s (Zeile 'Task: %s/<Task>').", rel, strings.Join(open, ", "), iid)
}
