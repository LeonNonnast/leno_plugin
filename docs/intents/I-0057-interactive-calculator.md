---
id: I-0057
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Technischer Skill interactive-calculator: Was-wäre-wenn-Rechner, die man versteht'
status: done      # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Skill interactive-calculator mit Fragenkatalog und Vorlage in references/, Test der Vorlage, Checkliste Abschnitt R
    duties: [test]
    covers: []
    status: done
  - id: T2
    title: Eintragen (Leno Guide, README des Plugins, AGENTS.md), Version 0.31.0 in beiden Manifesten, Changelog
    duties: [changelog]
    covers: []
    status: done
---

## Bezug und Änderung
Kleine Änderung ohne Feature, Vorbild [I-0040](I-0040-unslop-design.md); Ablauf nach dem Repo-Skill `add-skill`. Leon (2027-01-01) möchte einen Skill samt Vorlage und typischen Fragen für interaktive Rechner, nach dem Muster eines Kostenrechners, dessen Fassung er freigegeben hat.

Aus seinen Rückmeldungen: Die erste Fassung mit mehreren Linien war nicht verständlich; zu einem Prozentwert fehlten Zusammensetzung und absolute Zahl direkt am Regler. Beides ist als Regel im Skill und in der Vorlage umgesetzt.

Abgrenzung: Die Vorlage enthält nur erfundene Zahlen und eine neutrale Gestaltung, nichts aus dem Ausgangsprojekt.

Prüfung: `leno-guide/tests/test_skills.py`, `leno validate`, Vorlage im Browser (390 und 1200 px, hell und dunkel) und unabhängig gegengerechnet; Review durch einen Subagenten, der nicht geschrieben hat.

Die ersten beiden Commits tragen noch `Task: I-0055/T1` und `I-0055/T2`; die Nummer ging beim Mergen an das Skill-Set für mobile PWAs, deshalb heißt dieser Intent jetzt I-0057.
