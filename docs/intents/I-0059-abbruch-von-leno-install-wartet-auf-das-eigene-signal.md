---
id: I-0059
type: bugfix           # feature | bugfix | refactoring | docs | patch
title: 'Abbruch von leno install wartet auf das eigene Signal'
status: done         # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Nach Strg+C endet leno durch das Signal, statt nach dem Tod des Clients weiterzulaufen
    duties: [test, changelog]
    covers: []
    status: done
---

## Bezug und Änderung
Wird `leno install` abgebrochen, während ein Client läuft, beendet `leno` erst dessen Prozessgruppe und dann sich selbst mit demselben Signal. Bisher konnte der Hauptablauf nach dem Tod des Clients schon weiterlaufen, bevor das eigene Signal ankam. In der CI fiel das als seltener Fehlschlag von `TestInterruptKillsGroup` auf („exit status 3“), nachgestellt in 2 von 400 Läufen, mit der Korrektur in 0 von 400.

Das Ende der Überwachung wartet jetzt, bis ein begonnener Abbruch fertig ist, höchstens eine Sekunde.

Prüfung: `TestStopWaitsForInterrupt` hält den Abbruch an und prüft, dass die Überwachung so lange nicht endet; `TestInterruptKillsGroup` prüft weiter den ganzen Ablauf.
