package workflow

import (
	"errors"
	"fmt"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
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
// feature-tree, AC-12) und `leno note add` (Feature inbox, AC-12). leno committet nie selbst; der Schritt sagt, wie die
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
	return NextStep(dir, Change{
		Files:  []string{rel},
		Branch: AcceptedBranch(id),
		Exempt: AcceptedExempt(id),
		Done:   "Entscheidung " + id + " ist angenommen",
	})
}

// Change ist eine Änderung an Planungsdateien, die leno selbst geschrieben
// hat (Entscheidung angenommen, Eintrag im Eingang erfasst) und die zu
// keinem Intent gehören muss.
type Change struct {
	// Files sind die geänderten Dateien relativ zum Repo.
	Files []string
	// Branch ist der kurze Branch, falls kein Intent aktiv ist.
	Branch string
	// Exempt ist die ganze Zeile der begründeten Ausnahme für diesen Branch.
	Exempt string
	// Done ist der Satz am Anfang der Anweisung, z. B. „Entscheidung
	// ADR-0003 ist angenommen“.
	Done string
}

// NextStep liefert den nächsten Schritt für eine Änderung, die leno
// geschrieben, aber nicht committet hat (Variante A in feature-tree: leno
// committet nie selbst). Auf einem Branch mit aktivem Intent: committen mit
// Task-Zeile; ohne aktiven Intent: kurzer Branch mit begründeter Ausnahme.
// Den Branch ordnet es wie `leno intent current` zu.
func NextStep(dir string, c Change) Step {
	rel := strings.Join(c.Files, ", ")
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
	where := "auf der Basis „" + base + "“"
	switch {
	case st.Branch == nil:
		where = "im losgelösten Stand"
	case *st.Branch != base:
		where = "auf „" + *st.Branch + "“"
	}
	these := "diese Datei"
	if len(c.Files) > 1 {
		these = "diese Dateien"
	}
	return Step{
		Kind:   StepBranch,
		Branch: c.Branch,
		Text: fmt.Sprintf("Kein aktiver Intent %s: Änderung an %s auf den kurzen Branch %s bringen, dort nur %s mit „%s“ committen und in %s mergen.",
			where, rel, c.Branch, these, c.Exempt, base),
		Instruction: fmt.Sprintf("%s; die Änderung an %s gehört zu keinem Intent. "+
			"Bringe nur %s von %s aus auf den kurzen Branch %s, committe sie dort mit der Zeile „%s“, "+
			"merge den Branch in %s und lösche ihn. Andere offene Änderungen im Ordner bleiben, wo sie sind; die Leno-Prüfung nicht umgehen.",
			c.Done, rel, these, base, c.Branch, c.Exempt, base),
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

// InboxBranch ist der kurze Branch für neue Einträge im Eingang: nach der
// Kennung, bei mehreren nach der ersten und der letzten (ids sortiert).
func InboxBranch(ids []string) string {
	if len(ids) == 1 {
		return "docs/" + ids[0] + "-inbox"
	}
	return "docs/" + ids[0] + "-" + ids[len(ids)-1] + "-inbox"
}

// InboxExempt ist die begründete Ausnahme für den Commit neuer Einträge.
func InboxExempt(ids []string) string {
	if len(ids) == 1 {
		return fmt.Sprintf("Leno-Exempt: all – Eingangseintrag %s erfasst, nur die Eingangsdatei, gehört zu keinem Intent", ids[0])
	}
	return fmt.Sprintf("Leno-Exempt: all – Eingangseinträge %s erfasst, nur die Eingangsdateien, gehören zu keinem Intent", strings.Join(ids, ", "))
}

// AfterNotes liefert den nächsten Schritt für neue, noch nicht committete
// Einträge im Eingang (Feature inbox, AC-12): dieselbe Regel wie nach dem
// Annehmen einer Entscheidung. ids und files gehören paarweise zusammen,
// sortiert nach Kennung; leer ergibt StepNone.
func AfterNotes(dir string, ids, files []string) Step {
	if len(ids) == 0 {
		return Step{Kind: StepNone, Text: "Im Eingang ist nichts, das noch committet werden muss."}
	}
	done := "Eingangseintrag " + ids[0] + " ist erfasst"
	if len(ids) > 1 {
		done = "Eingangseinträge " + strings.Join(ids, ", ") + " sind erfasst"
	}
	return NextStep(dir, Change{Files: files, Branch: InboxBranch(ids), Exempt: InboxExempt(ids), Done: done})
}
