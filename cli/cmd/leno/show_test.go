package main

// leno show (Feature feature-tree, AC-11): Details einer Entscheidung, eines
// Intents oder eines Features nach dem Vertrag leno.show/1.

import (
	"encoding/json"
	"strings"
	"testing"
)

type showOut struct {
	Format   string
	Found    bool
	Message  string
	Type     string
	ID       string
	Title    string
	Path     string
	Line     int
	Status   string
	Sections []struct {
		Name string
		Line int
		Text string
	}
	Intent *struct {
		Kind     string
		Feature  *string
		Branches []string
		Done     int
		Total    int
		Tasks    []struct {
			ID, Title, Status string
			Line              int
			Covers, Duties    []string
		}
	}
}

func showJSON(t *testing.T, dir, id string) (int, showOut, string) {
	t.Helper()
	code, out, errOut := call("--root", dir, "show", id, "--json")
	var s showOut
	if err := json.Unmarshal([]byte(out), &s); err != nil {
		t.Fatalf("kein JSON (%v): %q err=%q", err, out, errOut)
	}
	return code, s, out
}

const showADR = `# ADR-0003 – Erkennen

Entscheidungsstatus: vorgeschlagen · Datum: 2026-12-10

<!-- Kommentar der Vorlage -->

## Entscheidungsfrage und Kontext
Woran erkennt man ein **Konzept**? Siehe [Feature](../features/F-0001-x.md).
<!-- mehrzeiliger
Kommentar -->
Zweiter Absatz.

## Erwogene Alternativen

## Entscheidung und Gründe
[Gewählte Alternative und warum.]

## Nachtrag
Eigener Abschnitt.
`

const showIntent = `---
id: I-0004
type: feature
title: 'Export bauen'
status: in_progress
feature: F-0001
tasks:
  - id: T1
    title: Erster Schritt
    duties: [test, "docs:README.md"]
    covers: [AC-01]
    status: done
  - id: T2
    title: Zweiter Schritt
    duties: []
    status: in_progress
  - id: T3
    title: Verworfen
    duties: []
    status: cancelled
---

## Bezug und Änderung
Setzt den Export um.
`

const showFeature = `---
id: F-0001
---
# Feature: Export

## Verhalten und Nutzen
Als Nutzer exportiere ich.

## Akzeptanzkriterien
- AC-01: Export läuft.
`

func showRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, "docs/adr/ADR-0003-detect.md", showADR)
	write(t, dir, "docs/intents/I-0004-export.md", showIntent)
	write(t, dir, "docs/features/F-0001-export.md", showFeature)
	return dir
}

func TestShowDecision(t *testing.T) {
	dir := showRepo(t)
	code, s, raw := showJSON(t, dir, "adr-0003")
	if code != 0 || s.Format != "leno.show/1" || !s.Found || s.Type != "adr" || s.ID != "ADR-0003" ||
		s.Title != "Erkennen" || s.Status != "vorgeschlagen" || s.Path != "docs/adr/ADR-0003-detect.md" || s.Intent != nil {
		t.Fatalf("code=%d %s", code, raw)
	}
	var names []string
	for _, x := range s.Sections {
		names = append(names, x.Name)
	}
	// Erst die Abschnitte der Vorlage (auch der fehlende), dann weitere aus der Datei.
	want := []string{"Entscheidungsfrage und Kontext", "Erwogene Alternativen", "Entscheidung und Gründe", "Folgen und Neubewertung", "Nachtrag"}
	if strings.Join(names, "|") != strings.Join(want, "|") {
		t.Fatalf("Abschnitte: %v", names)
	}
	ctx := s.Sections[0]
	if ctx.Line != 7 || ctx.Text != "Woran erkennt man ein Konzept? Siehe Feature.\n\nZweiter Absatz." {
		t.Errorf("Kontext: %d %q", ctx.Line, ctx.Text)
	}
	// Leer, nur Platzhalter, fehlt: leerer Text; fehlt: Zeile 0.
	if s.Sections[1].Text != "" || s.Sections[2].Text != "" || s.Sections[3].Line != 0 || s.Sections[3].Text != "" {
		t.Errorf("leere Abschnitte: %+v", s.Sections)
	}
	// Gleiche Dateien, gleiche Ausgabe.
	if _, _, again := showJSON(t, dir, "ADR-0003"); again != raw {
		t.Errorf("Ausgabe nicht gleich:\n%s\n%s", raw, again)
	}
	// Lesbar: fehlende Abschnitte als „nicht beschrieben“.
	code, out, _ := call("--root", dir, "show", "ADR-0003")
	if code != 0 || !strings.Contains(out, "ADR-0003 – Erkennen (vorgeschlagen)") || !strings.Contains(out, "## Folgen und Neubewertung\n(nicht beschrieben)") {
		t.Errorf("Text:\n%s", out)
	}
}

func TestShowIntentWithTasksAndBranches(t *testing.T) {
	dir := showRepo(t)
	// Ohne Git: kein Branch.
	_, s, raw := showJSON(t, dir, "I-0004")
	if !s.Found || s.Type != "intent" || s.Status != "in_progress" || s.Intent == nil || len(s.Intent.Branches) != 0 {
		t.Fatalf("%s", raw)
	}
	in := s.Intent
	if in.Kind != "feature" || in.Feature == nil || *in.Feature != "F-0001" || in.Done != 1 || in.Total != 2 || len(in.Tasks) != 3 {
		t.Fatalf("Intent: %s", raw)
	}
	t1 := in.Tasks[0]
	if t1.ID != "T1" || t1.Status != "done" || t1.Line != 8 || strings.Join(t1.Covers, ",") != "AC-01" || strings.Join(t1.Duties, ",") != "test,docs:README.md" {
		t.Errorf("T1: %+v", t1)
	}
	if t2 := in.Tasks[1]; t2.Covers == nil || len(t2.Covers) != 0 || t2.Duties == nil {
		t.Errorf("T2: leere Listen statt null erwartet: %+v", t2)
	}
	if len(s.Sections) != 2 || s.Sections[0].Name != "Bezug und Änderung" || s.Sections[0].Text != "Setzt den Export um." || s.Sections[1].Line != 0 {
		t.Errorf("Abschnitte: %+v", s.Sections)
	}
	_, out, _ := call("--root", dir, "show", "I-0004")
	if !strings.Contains(out, "Branch: kein Branch") || !strings.Contains(out, "Stand: in Arbeit, 1 von 2 Tasks erledigt") ||
		!strings.Contains(out, "deckt AC-01 · Pflichten: test, docs:README.md") {
		t.Errorf("Text:\n%s", out)
	}
	// Abgebrochene Tasks zählen nicht mit (wie im Baum des Mods), stehen aber in der Liste.
	if !strings.Contains(out, "T3   abgebrochen") {
		t.Errorf("abgebrochener Task fehlt:\n%s", out)
	}
	// Statuswörter wie im Mod: review heißt „in Prüfung“.
	write(t, dir, "docs/intents/I-0004-export.md", strings.Replace(showIntent, "status: in_progress\nfeature", "status: review\nfeature", 1))
	if _, out, _ = call("--root", dir, "show", "I-0004"); !strings.Contains(out, "I-0004 – Export bauen (in Prüfung)") || !strings.Contains(out, "Stand: in Prüfung, 1 von 2") {
		t.Errorf("Statuswort:\n%s", out)
	}
	write(t, dir, "docs/intents/I-0004-export.md", showIntent)
	// Mit Git: Branches, deren Name die Kennung nennt, sortiert; I-00041 zählt nicht.
	gitIn(t, dir, "init", "-q", "-b", "main")
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "commit", "-q", "-m", "start")
	for _, b := range []string{"feature/I-0004-export", "fix/I-0004-nachtrag", "feature/I-00041-anders", "xI-0004"} {
		gitIn(t, dir, "branch", b)
	}
	_, s, raw = showJSON(t, dir, "I-0004")
	if strings.Join(s.Intent.Branches, ",") != "feature/I-0004-export,fix/I-0004-nachtrag" {
		t.Errorf("Branches: %s", raw)
	}
}

func TestShowFeature(t *testing.T) {
	_, s, raw := showJSON(t, showRepo(t), "F-0001")
	if !s.Found || s.Type != "feature" || s.Title != "Export" || s.Intent != nil || len(s.Sections) != 5 ||
		s.Sections[0].Text != "Als Nutzer exportiere ich." || s.Sections[2].Text != "- AC-01: Export läuft." {
		t.Errorf("%s", raw)
	}
}

func TestShowNotFound(t *testing.T) {
	dir := showRepo(t)
	code, s, raw := showJSON(t, dir, "ADR-0099")
	if code != 1 || s.Found || s.Message != "ADR-0099 gibt es nicht." || s.Sections == nil {
		t.Errorf("code=%d %s", code, raw)
	}
	code, s, raw = showJSON(t, dir, "X; rm")
	if code != 1 || s.Found || !strings.Contains(s.Message, "ist keine Kennung") {
		t.Errorf("code=%d %s", code, raw)
	}
}

func TestShowUsage(t *testing.T) {
	for _, args := range [][]string{{"show"}, {"show", "A", "B"}, {"show", "ADR-0001", "--yaml"}} {
		if code, _, errOut := call(args...); code != 2 || !strings.Contains(errOut, "leno:") {
			t.Errorf("%v: code=%d err=%q", args, code, errOut)
		}
	}
}
