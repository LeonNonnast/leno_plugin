---
id: I-0060
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Marketing-Skills zusammenführen, Guides für Marketing und Community'
status: in_progress         # planned | in_progress | review | done | cancelled
feature: F-0020           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Marketing-Skills (I-0052 bis I-0054) mit main zusammengeführt, eigenes Thema in der Übersicht, Abschnitt „Verwandte Skills“, Version 0.35.0
    duties: [test, changelog, docs:AGENTS.md]
    covers: [AC-06]
    status: done
  - id: T2
    title: guide-sales-marketing und guide-community nach der Vorlage, in allen Listen
    duties: [test, changelog, 'file:leno-guide/skills/guide-sales-marketing/SKILL.md', 'file:leno-guide/skills/guide-community/SKILL.md']
    covers: []
    status: open
---

## Bezug und Änderung
Leon möchte Guides für „Sales und Marketing“ und „Build a Community“. Grundlage sind die Skills aus [I-0052](I-0052-marketing-growth.md), [I-0053](I-0053-marketing-campaigns.md) und [I-0054](I-0054-marketing-command.md); ihre Inhalte bleiben unverändert, dazu kommt nur der Abschnitt „Verwandte Skills“. Aufbau der Guides wie in [I-0058](I-0058-link-skills.md).

Was die Skills nicht abdecken, steht im Guide als Lücke, vor allem der eigentliche Verkauf.

Prüfung: `leno-guide/tests/test_skills.py`, `leno validate`, Tests der CLI, Review durch einen Subagenten, der nicht geschrieben hat.
