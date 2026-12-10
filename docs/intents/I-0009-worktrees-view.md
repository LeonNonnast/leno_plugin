---
id: I-0009
type: feature           # feature | bugfix | refactoring | docs | patch
title: "Worktrees im Blick"
status: done            # planned | in_progress | review | done | cancelled
feature: worktrees-view
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: leno worktrees --json mit Branch, Abstand zur Basis, offenen Dateien, letztem Commit und Zustand
    duties: [test]
    covers: [AC-01, AC-02, AC-03, AC-04, AC-05]
    status: done
  - id: T2
    title: Reiter „Worktrees“ im Mod und Kennzahl aktiver Worktrees
    duties: [test]
    covers: [AC-01, AC-06]
    status: done
  - id: T3
    title: Reiter „Worktrees“ in der Beschreibung von smr erklärt
    duties: ["docs:smr/README.md"]
    status: done
---

## Bezug und Änderung
Setzt das Feature [Worktrees im Blick](../features/worktrees-view.md) um. Branch: `feature/I-0009-worktrees-view`.

Abhängigkeit: beginnt nach [I-0004](I-0004-object-model.md); der Zustand „erledigt“ liest den Intent-Status über dessen Index. Abgeschlossen nach dem Review (Commit `ff06727`); alle Tasks erledigt.
