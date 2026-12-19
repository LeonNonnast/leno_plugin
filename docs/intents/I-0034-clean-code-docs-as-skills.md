---
id: I-0034
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Technische Skills clean-code und docs-as-skills'
status: in_progress     # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Technischer Skill clean-code (Grundsätze KISS, YAGNI, DRY mit Rule of Three, SRP, Abhängigkeitsrichtung, Erweiterungspunkte, Fehler an Grenzen; Refactoring sicher durchführen; Warnsignale; Katalog Code-Smells → Refactoring in references/), Name in TECHNICAL, Zeilen in der Checkliste
    duties: [test]
    covers: []
    status: done
  - id: T2
    title: Technischer Skill docs-as-skills (Architektur und Erweiterungspunkte eines Repos als Skills dokumentieren, Pflichtgliederung, Pflege im selben Commit, Vorlage in references/template.md), Name in TECHNICAL, Zeilen in der Checkliste
    duties: [test]
    covers: []
    status: done
  - id: T3
    title: Eintragen (Leno Guide, README des Plugins, AGENTS.md), Version 0.18.0 in beiden Manifesten, Changelog, Review-Befunde eingearbeitet
    duties: [changelog]
    covers: []
    status: open
---

## Bezug und Änderung
Kleine Änderung ohne Feature, Vorbild [I-0033](I-0033-skill-healthz-live-commit-checkliste-must-should-could-aus-den-skills-und-meta-skill-add-skill.md); Ablauf nach dem Repo-Skill `add-skill`. Leon (2026-12-19) lässt ein Projekt nach KISS, Modularität und Clean Code umbauen, ohne neue Features, und möchte, dass die Abstraktionen und Erweiterungspunkte als Skills dokumentiert werden, damit spätere Kolleg:innen und Agenten den Code warten, Fehler suchen und erweitern können. Was davon allgemein gilt, gehört in den Leno Guide.

Schnitt:
- **clean-code als technischer Skill:** allgemeine Regeln für wartbaren Code und ein sicherer Ablauf für Refactoring ohne Verhaltensänderung, unabhängig von Sprache und Projekt. Der lange Katalog (Code-Smell → Refactoring) liegt in `references/`.
- **docs-as-skills als technischer Skill:** wie ein Repo seine Architektur und Erweiterungspunkte unter `.agents/skills/` beschreibt (Gliederung, Pflege, Abgrenzung zu Feature und ADR), mit Vorlage in `references/template.md`.
- Checkliste: neuer Abschnitt K – Code und Architektur-Doku.

Prüfung: `leno-guide/tests/test_skills.py`; `leno validate`.
