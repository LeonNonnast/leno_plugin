---
id: I-0001
type: feature           # feature | bugfix | refactoring | docs | patch
title: "Arbeiten mit Intents über leno"
status: planned         # planned | in_progress | review | done | cancelled
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Offene Entscheidungen geklärt (Ort der Prüflogik, Sperre oder Warnung, aktiver Intent)
    duties: [adr:ADR-0004, "file:cli/docs/features/intent-workflow.md"]
    status: open
  - id: T2
    title: Intent-Vorlage und Schema kennen Feature-Bezug und abgedeckte Akzeptanzkriterien
    duties: ["file:leno-guide/skills/leno-intent/templates/intent.md", test]
    status: open
  - id: T3
    title: Intent in einem Schritt anlegen, Verweise auf Features und Akzeptanzkriterien geprüft
    duties: [test]
    status: open
  - id: T4
    title: Stand des Branches, Fortschritt je Feature und genutzte Ausnahmen anzeigen
    duties: [test]
    status: open
  - id: T5
    title: Änderungen ohne aktiven Intent vor dem Schreiben abfangen, mit Agenten-Hook und Sitzungshinweis
    duties: [test]
    status: open
  - id: T6
    title: Commit- und CI-Prüfung laufen über leno
    duties: [test]
    status: open
  - id: T7
    title: Nutzung in README und Skills beschrieben
    duties: ["docs:cli/README.md", "docs:leno-guide/skills/leno-intent/SKILL.md", "docs:leno-guide/skills/leno-setup/SKILL.md"]
    status: open
---

## Bezug und Änderung
Setzt das Feature [Arbeiten mit Intents über leno](../features/intent-workflow.md) um. Zuordnung der Tasks zu den Akzeptanzkriterien (bis die Vorlage dafür Felder kennt, nur hier im Text):

| Task | Akzeptanzkriterien |
| --- | --- |
| T1 | – (Entscheidungen) |
| T2 | Voraussetzung für AC-02, AC-03, AC-05 |
| T3 | AC-01, AC-02, AC-03 |
| T4 | AC-04, AC-05, AC-10 |
| T5 | AC-06, AC-07, AC-09 |
| T6 | AC-08 |
| T2–T6 | AC-11, jeweils für ihre Befehle |
| T7 | – (Dokumentation) |

## Offene Arbeitsfragen
- Reihenfolge: T1 vor T2–T6, da die Prüflogik von [ADR-0004](../adr/ADR-0004-intent-logic-in-cli.md) abhängt.
- Prüfung bis T6 (Vorschlag, offen): Bis `leno` prüft, die Python-Prüfung aus `leno-setup` in diesem Repo einrichten, mit `leno.yaml`, die auf `cli/docs/intents`, `cli/docs/features` und `cli/docs/adr` zeigt. Alternative: bis T6 ohne Prüfung arbeiten.
- Mehrere Ablagen: Das Repo hat Features im Stamm (`docs/features/`) und unter `cli/docs/`; die Python-Prüfung kennt nur je eine Ablage. Wie damit und mit möglichen ID-Kollisionen umgegangen wird, ist offen (siehe Feature).
