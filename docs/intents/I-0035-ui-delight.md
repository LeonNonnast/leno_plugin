---
id: I-0035
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Technischer Skill ui-delight: Easter Eggs, Jahreszeiten-Effekte und Gimmicks'
status: done                # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Technischer Skill ui-delight mit gemeinsamen Regeln und je Effekt einer Referenz (Winterschnee, Weihnachten, Ostern, Sommer), Name in TECHNICAL, Checkliste Abschnitt U
    duties: [test]
    covers: []
    status: done
  - id: T2
    title: Eintragen (Leno Guide, README des Plugins, AGENTS.md), Version 0.36.0 in beiden Manifesten, Changelog
    duties: [changelog]
    covers: []
    status: done
---

## Bezug und Änderung
Kleine Änderung ohne Feature, Vorbild [I-0034](I-0034-clean-code-docs-as-skills.md); Ablauf nach dem Repo-Skill `add-skill`. Der Leno Guide bekommt unter dem Oberbegriff UI-Delight einen technischen Skill für Easter Eggs, Jahreszeiten-Effekte und Gimmicks, so aufgebaut, dass weitere dazukommen können; unabhängig von Framework und Design-System.

Am 2027-01-02 auf den Stand von `main` gebracht: Version 0.36.0 statt 0.19.0, Abschnitt „Verwandte Skills“, Link aus `guide-design-awards`. Inhalt des Skills unverändert.

Prüfung: `leno-guide/tests/test_skills.py`; `leno validate`.
