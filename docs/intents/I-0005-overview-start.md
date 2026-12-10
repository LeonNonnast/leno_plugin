---
id: I-0005
type: feature           # feature | bugfix | refactoring | docs | patch
title: "Startseite der Projektübersicht"
status: in_progress     # planned | in_progress | review | done | cancelled
feature: overview-start
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Konzepte für smr, Mod und VS-Code-Ansicht angelegt (Vision, Mission, Problem, Ziel, Strategie knapp)
    duties: ["file:smr/CONCEPT.md", "file:smr/claude-mod/CONCEPT.md", "file:smr/vscode/CONCEPT.md"]
    covers: [AC-09]
    status: done
  - id: T2
    title: Objekttyp Konzept vollständig, mit Titelregel, Ordnertiefe und Idee
    duties: [test]
    covers: [AC-03, AC-06, AC-08]
    status: done
  - id: T3
    title: leno overview --json liefert Kennzahlen und Konzepte in einem Aufruf
    duties: [test, "file:smr/contract/README.md"]
    covers: [AC-01, AC-05]
    status: done
  - id: T4
    title: Startseite im Mod mit Kennzahlen und auf- und zuklappbaren Konzepten
    duties: [test]
    covers: [AC-01, AC-02, AC-03, AC-04, AC-07]
    status: done
  - id: T5
    title: Startseite in der Beschreibung von smr erklärt
    duties: ["docs:smr/README.md"]
    status: done
---

## Bezug und Änderung
Setzt das Feature [Startseite der Projektübersicht](../features/overview-start.md) um. Branch: `feature/I-0005-overview-start`.

Abhängigkeit: beginnt nach [I-0004](I-0004-object-model.md) (Adapter-Muster, Vertrag, Mod liest `leno`). Kennzahlen aus [I-0006](I-0006-work-progress.md), [I-0008](I-0008-files-view.md) und [I-0009](I-0009-worktrees-view.md) kommen hinzu, sobald diese umgesetzt sind.

## Offene Arbeitsfragen
- T1 nutzt `leno new concept` (I-0004); die Client-Konzepte tragen `kind:`/`uses:` nur, wo [architecture-view](../features/architecture-view.md) sie braucht: Mod und VS-Code-Ansicht `uses: [cli]` (Ordnerpfad; Form offen in architecture-view), der Mod zusätzlich `kind: client`, weil sich seine Art noch nicht ableiten lässt.
- Regel für den Satz „Idee“: umgesetzt wie im Feature vorgeschlagen – erster Punkt von „Problem“ (sein fett gesetzter Anfang, sonst sein erster Satz), dann „→“, dann der erste Satz von „Ziel“; jeder Teil auf 160 Zeichen gekürzt. (Vorschlag, offen)
- Pflichtabschnitte: Jeder fehlende Abschnitt der Vorlage ist ein Hinweis, keiner ein Fehler; doppelte Abschnitte sind ein Fehler. (Vorschlag, offen)
- Kennzahl „Features mit erledigten und gesamten Akzeptanzkriterien“: vorerst nur die gesamten (`criteria`); die erledigten kommen mit I-0006. (Vorschlag, offen)
- Die übrigen Gruppen (Features, Entscheidungen, offene Arbeit, Prüfmeldungen) stehen vorerst unter den Vorhaben, bis ihre Reiter sie übernehmen. (Vorschlag, offen)
- Grenzfall „Konzept nicht lesbar“: `leno` meldet die Datei als Prüfmeldung; ein eigener Eintrag auf der Startseite fehlt noch. (offen)
