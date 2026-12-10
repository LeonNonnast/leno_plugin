---
id: I-0013
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Workflow-Builder'
status: planned         # planned | in_progress | review | done | cancelled
feature: workflow-builder
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Entscheidung zu Format und Ort der Ablauf-Vorlagen festgehalten
    duties: [adr:ADR-0007]
    status: open
  - id: T2
    title: Abläufe aus dem Leno Guide und docs/workflows laden, repo-eigene ersetzen den Standard; leno workflows --json
    duties: [test]
    covers: [AC-01, AC-02]
    status: open
  - id: T3
    title: leno workflow render mit Feldern, Abschluss-Standard, Regel für den Entwicklungs-Branch und Leitplanken
    duties: [test]
    covers: [AC-03, AC-07, AC-08, AC-09, AC-10]
    status: open
  - id: T4
    title: leno skills --json listet die Skills aus Plugins und .agents/skills
    duties: [test]
    covers: [AC-04]
    status: open
  - id: T5
    title: Start-Abläufe als Standard im Leno Guide geschrieben
    duties: ["file:leno-guide/workflows/*"]
    covers: [AC-11]
    status: open
  - id: T6
    title: Reiter „Abläufe“ im Mod mit Schritten, Kontext mit Vorauswahl, Vorschau und „ins Eingabefeld“
    duties: [test]
    covers: [AC-05, AC-06, AC-12, AC-13]
    status: open
  - id: T7
    title: Befehle im Skill leno-cli und der Reiter in der Beschreibung von smr erklärt
    duties: ["docs:leno-guide/skills/leno-cli/SKILL.md", "docs:smr/README.md"]
    status: open
---

## Bezug und Änderung
Setzt das Feature [Workflow-Builder](../features/workflow-builder.md) um. Branch: `feature/I-0013-workflow-builder`.

Abhängigkeit: beginnt nach [I-0011](I-0011-feature-ids.md), weil die Auswahl aus `leno` Features mit Kennung anbietet. [I-0014](I-0014-inbox.md) baut auf diesem Intent auf (Ablauf „Eingang abarbeiten“).

## Offene Arbeitsfragen
- T1 ist die wesentliche Entscheidung zu Format und Ort der Vorlagen (Vorschlag, offen: Markdown mit YAML-Kopf unter `leno-guide/workflows/`, in `leno` eingebettet wie die Vorlagen nach [ADR-0005](../adr/ADR-0005-templates-in-cli.md)). Die Kennung ADR-0007 ist die nächste freie zum Zeitpunkt der Planung; legt ein anderer Branch vorher ein ADR an, wird die Pflicht angepasst.
- T5 nennt `leno-guide/workflows/*` als Pflicht; ändert T1 den Ort, wird die Pflicht mit angepasst.
- Die Regel „privat oder geschäftlich aus dem Pfad“ braucht eine Nutzereinstellung außerhalb des Repos (Vorschlag, offen, siehe Feature).
