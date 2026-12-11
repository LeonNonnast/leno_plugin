---
id: I-0023
type: bugfix           # feature | bugfix | refactoring | docs | patch
title: 'Mod-Test mit echtem Baum zu langsam für die CI'
status: done               # planned | in_progress | review | done | cancelled
feature: F-0016    # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Mod-Test mit echtem Baum klappt alles über den gespeicherten Stand auf statt Knoten für Knoten
    duties: [test]
    covers: [AC-14]
    status: done
---

## Bezug und Änderung
[feature-tree](../features/F-0016-feature-tree.md), AC-14. Der Test „Reiter Arbeit zeigt den Baum aus der echten Ausgabe für dieses Repo (AC-14)“ in `smr/claude-mod/tests/work.test.tsx` klappte jeden Knoten einzeln auf (rund 80 Drücke, dazu zwei Suchen je Knoten). Jeder Druck zeichnet den ganzen Baum neu (rund 500 Zeilen); lokal ~3,4 s, in der CI über der Zeitgrenze von 5000 ms je Test (PR #1), mit jedem Intent langsamer.

Änderung: Das Auf- und Zuklappen per Druck prüft der Test an einem Feature, einer Gruppe und einem Intent, unabhängig von ihrem Stand beim Start; danach steht der gespeicherte Stand der Schalter (`expanded`) im Test auf „alle auf“, und der Bereich wird einmal neu gezeichnet. Geprüft wird weiter: jeder Knoten mit Kindern hat genau einen Schalter, alle stehen auf aufgeklappt, Zeilenzahl gleich der Knoten im Modell, keine doppelten Schlüssel, Zeile zu I-0011. Lokal danach ~0,45 s. Die Zeitgrenze bleibt.
