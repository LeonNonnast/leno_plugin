---
id: I-0050
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'leno office meldet Erlaubnis-Abfragen als Freigabe-Hinweis'
status: done              # planned | in_progress | review | done | cancelled
feature: F-0019          # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Erlaubnis-Abfragen gehen als waitingFor permission ans Büro
    duties: [test, changelog]
    status: done
---

## Bezug und Änderung
[F-0019](../features/F-0019-buero-sitzungen-anmelden-fragen-und-post-ueber-leno-office.md). Nur bei einer Erlaubnis-Abfrage sendet der Hook zusätzlich `waitingFor: "permission"`, damit die Figur im Büro das zeigt; Inhalte gehen nicht mit, freigeben lässt sich dort nichts. Baut auf I-0048 (PR 27) auf.
