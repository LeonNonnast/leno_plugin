---
id: I-0047
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'leno office: Einzelheiten zum Entscheiden an Frage und Brief'
status: in_progress         # planned | in_progress | review | done | cancelled
feature: F-0019          # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: leno office sendet den Büro-Katalog an Frage und Brief, Skill und Plugin 0.4.0
    duties: [test, "docs:leno-office/skills/leno-office/SKILL.md", changelog]
    covers: [AC-17]
    status: done
---

## Bezug und Änderung
[F-0019](../features/F-0019-buero-sitzungen-anmelden-fragen-und-post-ueber-leno-office.md) AC-17. Katalog und Schnittstelle legt das Büro fest (`office.nonnast.dev`: ADR-0009, `docs/api.md`, Intent I-0011 dort); live geht zuerst das Büro.
