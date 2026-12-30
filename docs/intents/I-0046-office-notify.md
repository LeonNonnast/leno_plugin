---
id: I-0046
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Leno Office: Hinweise zum Büro, Office-Hilfe und Wecken wartender Codex-Sitzungen'
status: in_progress       # planned | in_progress | review | done | cancelled
feature: F-0019          # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Hinweise zu anderen Assistenten, Namen bei unbekanntem Empfänger, lesbare Office-Hilfe
    duties: [test, changelog, "docs:leno-office/skills/leno-office/SKILL.md", "docs:docs/features/F-0019-*.md"]
    covers: [AC-15, AC-16]
    status: done
  - id: T2
    title: Wartende Codex-Sitzungen mit codex queue wecken
    duties: [test, changelog, "docs:leno-office/README.md", "docs:docs/adr/ADR-0011-office-client.md"]
    covers: [AC-06]
    status: done
---

## Bezug und Änderung
Ergänzt [F-0019](../features/F-0019-buero-sitzungen-anmelden-fragen-und-post-ueber-leno-office.md) (AC-06, AC-15, AC-16); Entscheidung in [ADR-0011](../adr/ADR-0011-office-client.md). Plugin `leno-office` 0.3.0.
