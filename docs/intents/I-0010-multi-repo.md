---
id: I-0010
type: feature           # feature | bugfix | refactoring | docs | patch
title: "Mehrere Repos in einem Arbeitsordner"
status: done            # planned | in_progress | review | done | cancelled
feature: F-0006
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: leno overview --workspace liefert die Übersicht je Repo und als Summe
    duties: [test]
    covers: [AC-01, AC-03, AC-04]
    status: done
  - id: T2
    title: Auswahl der Repos oben rechts im Mod, gilt für alle Reiter
    duties: [test]
    covers: [AC-02, AC-03, AC-04]
    status: done
  - id: T3
    title: Arbeit mit mehreren Repos in der Beschreibung von smr erklärt
    duties: ["docs:smr/README.md"]
    status: done
---

## Bezug und Änderung
Setzt das Feature [Mehrere Repos in einem Arbeitsordner](../features/F-0006-multi-repo.md) um. Branch: `feature/I-0010-multi-repo`.

Abhängigkeit: beginnt nach [I-0005](I-0005-overview-start.md), [I-0006](I-0006-work-progress.md), [I-0007](I-0007-architecture-view.md), [I-0008](I-0008-files-view.md) und [I-0009](I-0009-worktrees-view.md), weil die Auswahl für alle Reiter gilt. Abgeschlossen nach dem Review (Commit `df33aaa`); alle Tasks erledigt.
