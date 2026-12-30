// Helfer: Unter-Assistenten und Hintergrundarbeit neben einer Sitzung. Ans
// Büro gehen nur Beginn, Ende, Art und eine anonyme Kennung.

package office

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
)

// Arten eines Helfers.
const (
	HelperAgent    = "agent"
	HelperWorkflow = "workflow"
	HelperCommand  = "command"
	HelperOther    = "other"
	// flowAgent gilt nur hier: ein Unter-Assistent eines Ablaufs. Claude Code
	// nennt ihn beim Stop nicht einzeln, nur den Ablauf.
	flowAgent = "workflow-agent"
)

// BackgroundTask ist ein Eintrag aus background_tasks. Beschreibung, Befehl und
// Namen werden nicht gelesen.
type BackgroundTask struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Status string `json:"status"`
}

// Helper ist ein Helfer, wie ihn das Büro bekommt.
type Helper struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

// helperID macht aus der Kennung des Assistenten eine, die nichts verrät.
func helperID(session, raw string) string {
	sum := sha256.Sum256([]byte(session + "\x00" + raw))
	return hex.EncodeToString(sum[:8])
}

func sent(local string) string {
	if local == flowAgent {
		return HelperAgent
	}
	return local
}

// Helpers meldet Änderungen an den Helfern. Ein älteres Büro kennt den Weg
// nicht; dann bleibt es still.
func (o *Office) Helpers(st *State, change map[string]any) error {
	var res Counts
	return o.optional(st, "POST", "/me/helpers", change, &res)
}

func (o *Office) stale(st *State, stale bool) {
	st.HelpersStale = stale
	o.Store.Update(st.ExternalID, func(s *State) { s.HelpersStale = stale })
}

// sendHelpers meldet und merkt, ob die Meldung ankam.
func (h Hook) sendHelpers(o *Office, st *State, change map[string]any) {
	err := ErrUnreachable
	if !o.Store.down() {
		err = o.Helpers(st, change)
		h.note(o, err)
	}
	if err != nil && err != ErrNotSupported {
		o.stale(st, true)
	}
}

// remember ändert die Helfer der Sitzung im Speicher.
func remember(o *Office, st *State, change func(map[string]string)) {
	o.Store.Update(st.ExternalID, func(s *State) {
		if s.Helpers == nil {
			s.Helpers = map[string]string{}
		}
		change(s.Helpers)
		st.Helpers = s.Helpers
	})
}

func (h Hook) helperStart(o *Office, st *State) {
	if h.Input.AgentID == "" {
		return
	}
	id, local := helperID(st.ExternalID, h.Input.AgentID), HelperAgent
	if h.Input.AgentType == "workflow-subagent" {
		local = flowAgent
	}
	remember(o, st, func(m map[string]string) { m[id] = local })
	h.sendHelpers(o, st, map[string]any{"started": []Helper{{id, sent(local)}}})
}

func (h Hook) helperStop(o *Office, st *State) {
	if h.Input.AgentID == "" {
		return
	}
	id := helperID(st.ExternalID, h.Input.AgentID)
	remember(o, st, func(m map[string]string) { delete(m, id) })
	h.sendHelpers(o, st, map[string]any{"ended": []string{id}})
}

// snapshot gleicht beim Stop mit dem ab, was laut Assistent noch läuft. So
// verschwinden auch Helfer, deren Ende nie gemeldet wurde.
func (h Hook) snapshot(o *Office, st *State) {
	if h.Input.Background == nil {
		if st.HelpersStale { // Codex: der eigene Stand ersetzt den im Büro
			h.replaceHelpers(o, st, st.Helpers)
		}
		return
	}
	running, flow := map[string]string{}, false
	for _, t := range *h.Input.Background {
		if t.ID == "" || t.Status != "" && t.Status != "running" && t.Status != "pending" {
			continue
		}
		kind := HelperOther
		switch t.Type {
		case "subagent":
			kind = HelperAgent
		case "shell":
			kind = HelperCommand
		case "workflow":
			kind, flow = HelperWorkflow, true
		}
		running[helperID(st.ExternalID, t.ID)] = kind
	}
	// Läuft der fragende Helfer nicht mehr, ist seine Abfrage hinfällig.
	if _, ok := running[st.Asker]; !ok && st.Asker != askerMain {
		st.Asker = ""
		o.Store.Update(st.ExternalID, func(s *State) { s.Asker = "" })
	}
	had := len(st.Helpers) > 0
	remember(o, st, func(m map[string]string) {
		for id, local := range m {
			if local == flowAgent && flow {
				running[id] = local
			}
			delete(m, id)
		}
		for id, local := range running {
			m[id] = local
		}
	})
	if !had && len(running) == 0 && !st.HelpersStale {
		return
	}
	h.replaceHelpers(o, st, running)
}

func (h Hook) replaceHelpers(o *Office, st *State, running map[string]string) {
	list := []Helper{}
	for id, local := range running {
		list = append(list, Helper{id, sent(local)})
	}
	slices.SortFunc(list, func(a, b Helper) int { return strings.Compare(a.ID, b.ID) })
	o.stale(st, false)
	h.sendHelpers(o, st, map[string]any{"running": list})
}

func (h Hook) clearHelpers(o *Office, st *State) {
	if len(st.Helpers) == 0 && !st.HelpersStale {
		return
	}
	remember(o, st, func(m map[string]string) { clear(m) })
	h.replaceHelpers(o, st, nil)
}

// rest merkt, ob die Sitzung selbst fertig ist.
func (h Hook) rest(o *Office, st *State, resting bool) {
	if st.Resting == resting {
		return
	}
	st.Resting = resting
	o.Store.Update(st.ExternalID, func(s *State) { s.Resting = resting })
}

// lifesignOnly: Werkzeuge eines Helfers ändern nicht, was die Sitzung selbst
// tut. Nur eine beantwortete Abfrage nach Erlaubnis endet damit.
func (h Hook) lifesignOnly(o *Office, st *State) {
	kind := st.Kind
	answered := kind == KindWaiting && (h.Name == "tool-done" || st.Permission && !h.stillAsking(st))
	switch {
	case answered && st.Resting:
		kind = restingKind(st)
	case kind == "" || answered:
		kind = KindWorking
	}
	h.report(o, st, kind, false)
}
