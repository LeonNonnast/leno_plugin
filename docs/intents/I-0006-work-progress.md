---
id: I-0006
type: feature           # feature | bugfix | refactoring | docs | patch
title: "Arbeit und Fortschritt"
status: done            # planned | in_progress | review | done | cancelled
feature: F-0009
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Fortschritt je Feature aus den abgedeckten Akzeptanzkriterien
    duties: [test]
    covers: [AC-01]
    status: done
  - id: T2
    title: Liste „Zu erledigen“ aus Entscheidungen, Tasks, Vorschlägen und Prüfmeldungen
    duties: [test]
    covers: [AC-02]
    status: done
  - id: T3
    title: leno adr accept ändert nur die Statuszeile und prüft danach
    duties: [test]
    covers: [AC-04, AC-06]
    status: done
  - id: T4
    title: Reiter „Arbeit“ im Mod mit Kette, Klick, annehmen und bearbeiten
    duties: [test]
    covers: [AC-01, AC-02, AC-03, AC-04, AC-05]
    status: done
  - id: T5
    title: Reiter „Arbeit“ in der Beschreibung von smr erklärt
    duties: ["docs:smr/README.md"]
    status: done
---

## Bezug und Änderung
Setzt das Feature [Arbeit und Fortschritt](../features/F-0009-work-progress.md) um. Branch: `feature/I-0006-work-progress`.

Abhängigkeit: beginnt nach [I-0004](I-0004-object-model.md) und zusätzlich nach [I-0001](I-0001-intent-workflow.md) T2, weil der Fortschritt `feature:` und `covers:` auswertet. Abgeschlossen nach dem Review (Commit `f0160e6`); alle Tasks erledigt.

## Offene Arbeitsfragen
- Erkennungsregel für ungeklärte Vorschläge: umgesetzt wie im Feature vorgeschlagen, beschrieben im [Vertrag](../../smr/contract/README.md) unter „Fortschritt und offene Fragen“; die Entscheidung im Feature bleibt offen (Vorschlag, offen).
- Statuszeile für `leno adr accept`: die erste Zeile nach dem Kopf außerhalb von Code-Blöcken und HTML-Kommentaren, die mit `Entscheidungsstatus:` oder `Status:` beginnt (dieselbe Regel für Liste und Annehmen); Wert bis „·“, Zusatz in Klammern entfällt beim Annehmen, das Datum dahinter bleibt unverändert. Ob das Datum beim Annehmen auf heute gesetzt werden soll, ist offen (Vorschlag, offen: bleibt, weil AC-04 „sonst nichts“ verlangt).
- Ungemergte Tasks im Fortschritt: gezählt wird der ausgecheckte Stand, also auch die erledigten Tasks des aktuellen, noch nicht gemergten Branches (beschrieben im [Vertrag](../../smr/contract/README.md) unter „Fortschritt und offene Fragen“). Das weicht vom Vorschlag in [intent-workflow](../features/F-0005-intent-workflow.md) ab, dass Tasks auf ungemergten Branches nicht zählen; die Frage im [Feature](../features/F-0009-work-progress.md) unter „Verweise und offene Fachfragen“ bleibt offen (Vorschlag, offen).
