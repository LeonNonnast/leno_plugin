---
id: I-0024
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Technische Skills: Agent-Laufzeit und Agent-UI-Protokolle'
status: done            # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Skill agent-runtime-copilot-sdk – wann und wie eine Agent-Laufzeit mit dem Copilot SDK einbetten, Regeln für die Steuerung von Läufen; Test kennt den Skill
    duties: [test]
    covers: []
    status: done
  - id: T2
    title: Skill agent-ui-protocols – AG-UI und A2UI, Entscheidungstabelle, Zusammenspiel, Sicherheitsgrenzen, schrittweise Einführung
    duties: [test]
    covers: []
    status: done
  - id: T3
    title: Skills eintragen (Skill leno-guide, README des Plugins, AGENTS.md), Version 0.9.0 in beiden Manifesten, Changelog
    duties: [changelog]
    covers: []
    status: done
---

## Bezug und Änderung
Kleine Änderung ohne Feature. Leon (2026-12-14) wünscht zwei technische Skills im Plugin `leno-guide`: `agent-runtime-copilot-sdk` und `agent-ui-protocols`. Inhalt nur allgemein: keine Kunden, keine Arbeitgeberprojekte, keine Namen interner Pakete. Exakte Namen (Pakete, API, Ereignisse) sind am 2026-12-14 an den offiziellen Quellen geprüft; jeder Skill nennt sie unter „Quellen“.

Prüfung: `leno-guide/tests/test_skills.py` kennt die neuen Skills (Frontmatter, Links); `leno validate`.

## Offene Arbeitsfragen
- Gehören technische Skills dauerhaft in `leno-guide` (Haltung und Vorgehen) oder in ein eigenes Plugin? (Vorschlag, offen)
