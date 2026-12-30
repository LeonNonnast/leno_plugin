---
id: I-0036
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Technischer Skill first-run-wizard'
status: done          # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Skill first-run-wizard ist angelegt, eingetragen und in der Checkliste
    duties: [test, changelog, 'file:leno-guide/skills/first-run-wizard/SKILL.md']
    status: done            # open | in_progress | done | cancelled
---

## Bezug und Änderung
Neuer technischer Skill `first-run-wizard` nach [add-skill](../../.agents/skills/add-skill/SKILL.md): die Ersteinrichtung durch den Betreiber als geführter Wizard. Prüfung: Tests des Plugins und `leno validate`. Version 0.26.0 nach dem Zusammenführen mit main; Abschnitt U der Checkliste ist für einen offenen Branch reserviert.
