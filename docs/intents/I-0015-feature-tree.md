---
id: I-0015
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Arbeit als Baum je Feature'
status: planned         # planned | in_progress | review | done | cancelled
feature: F-0016
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Planung angelegt – Feature F-0016 und Intent I-0015 aus Leons Ideen (docs/ideas.md), Lücke „annehmen auf main“ als Kriterium, Verweise in work-progress und nested-overview
    duties:
      - "file:docs/features/F-0016-feature-tree.md"
      - "file:docs/features/F-0009-work-progress.md"
      - "file:docs/features/F-0014-nested-overview.md"
    status: done
  - id: T2
    title: leno show <kennung> [--json] liefert Details zu Entscheidung, Intent und Feature; Vertrag leno.show/1 in smr/contract/README.md
    duties: [test, "file:smr/contract/README.md"]
    covers: [AC-11]
    status: open
  - id: T3
    title: leno adr accept nennt nach dem Annehmen den nächsten Schritt (Branch mit aktivem Intent oder Basis), im Text und mit --json im Feld next; committet nie selbst
    duties: [test]
    covers: [AC-12]
    status: open
  - id: T4
    title: Reiter „Arbeit“ als Baum je Feature mit den Gruppen Kriterien, Fragen und Entscheidungen, Tasks; „ohne Feature“, Gruppe Prüfmeldungen, Liste „Zu erledigen“ entfällt, Erledigtes ausgegraut; Tests aus der echten Ausgabe von leno
    duties: [test]
    covers: [AC-01, AC-02, AC-03, AC-04, AC-05, AC-06, AC-14]
    status: open
  - id: T5
    title: Filter „Offen“/„Alle“ mit der Taste f, Anzeige des geltenden Filters
    duties: [test]
    covers: [AC-07]
    status: open
  - id: T6
    title: Details per Klick aus leno show mit den Knöpfen [annehmen], [bearbeiten] und [@ in den Chat]; der Verweis kommt nur noch über den Knopf
    duties: [test]
    covers: [AC-08, AC-09, AC-10]
    status: open
  - id: T7
    title: Mod zeigt nach dem Annehmen den nächsten Schritt aus leno und den Knopf [Commit-Anweisung in den Chat]
    duties: [test]
    covers: [AC-13]
    status: open
  - id: T8
    title: leno show, nächster Schritt nach dem Annehmen und der neue Reiter „Arbeit“ in den Beschreibungen erklärt
    duties:
      - "docs:leno-guide/skills/leno-cli/SKILL.md"
      - "docs:smr/README.md"
      - "docs:cli/README.md"
    status: open
---

## Bezug und Änderung
Setzt das Feature [Arbeit als Baum je Feature](../features/F-0016-feature-tree.md) um. Branch: `feature/I-0015-feature-tree`. Die Ideen stammen aus Leons Sammlung vom 2026-12-10 (bisher `docs/ideas.md`); T1 hat sie ins Feature überführt und die Lücke vom selben Tag aufgenommen: „annehmen“ im Mod änderte ADR-0003 und ADR-0006 auf `main` ohne Commit, und die Leno-Prüfung ließ dort keinen Commit zu (von Hand nachgeholt mit Commit `d9ea44b` auf einem eigenen Branch mit `Leno-Exempt`).

Baut auf [I-0011](I-0011-feature-ids.md) (Baum, Kennungen) und [I-0006](I-0006-work-progress.md) (Fortschritt, Annehmen) auf. Die dort offene Frage, ob die Liste „Zu erledigen“ unter dem Baum bleibt, beantwortet das Feature: Sie geht im Baum auf.

Reihenfolge: T2 vor T6; T3 vor T7; T4 vor T5 und T6.

## Offene Arbeitsfragen
- Form von `leno.show/1`: ein Format für alle drei Typen mit `type`, Kopfangaben und `sections[]` (`name`, `text`, `line`), dazu je Typ Zusatzfelder (Intent: `tasks[]`, `branch`, `done`/`total`) (Vorschlag, offen).
- Ob der Mod `leno show` beim Aufklappen einzeln aufruft oder die Details beim Laden für alle sichtbaren Entscheidungen und Intents holt (Vorschlag, offen: einzeln beim Aufklappen, Ergebnis bis zum nächsten Neuladen behalten).
