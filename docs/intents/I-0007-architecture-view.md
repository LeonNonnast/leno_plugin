---
id: I-0007
type: feature           # feature | bugfix | refactoring | docs | patch
title: "Architektur in zwei Ebenen"
status: planned         # planned | in_progress | review | done | cancelled
feature: architecture-view
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Objekttyp Komponente mit Art, Kindern und Beziehungen aus Manifesten und uses
    duties: [test]
    covers: [AC-03, AC-04, AC-05, AC-06, AC-07]
    status: open
  - id: T2
    title: Reiter „Architektur“ im Mod mit zwei Ebenen, nach Art gruppiert, öffnen und zurück
    duties: [test]
    covers: [AC-01, AC-02, AC-08]
    status: open
  - id: T3
    title: kind und uses im Konzeptkopf und der Reiter beschrieben
    duties: ["docs:leno-guide/skills/leno-problem-value/SKILL.md", "docs:smr/README.md"]
    status: open
---

## Bezug und Änderung
Setzt das Feature [Architektur in zwei Ebenen](../features/architecture-view.md) um. Branch: `feature/I-0007-architecture-view`.

Abhängigkeit: beginnt nach [I-0004](I-0004-object-model.md) und nach [I-0005](I-0005-overview-start.md) T1, weil die Beziehung der Clients zur CLI als `uses:` in deren Konzepten steht.

## Offene Arbeitsfragen
- Woher kommen die Kinder einer CLI, und welche Beziehungen lassen sich aus Manifesten verlässlich ableiten? Bei Alternativen mit Gewicht ein ADR in T1.
