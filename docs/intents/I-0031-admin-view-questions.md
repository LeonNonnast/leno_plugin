---
id: I-0031
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Technischer Skill: Fragen, die eine Admin-Sicht beantworten soll'
status: done            # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Skill admin-view mit Grundsatz „Fragen vor Kacheln“, Ablauf, Regeln für Zugang über Admin-Adressen in einer Umgebungsvariable und Datenschutz; Katalog der Fragen mit Kennzahl, Definition, Daten, Entscheidung und Fallstrick; Referenz zum Feedback der Nutzer mit Datenmodell und Abwägung öffentliches Board oder nur Admin; Test kennt den Skill
    duties: [test]
    covers: []
    status: done
  - id: T2
    title: Skill eintragen (Skill leno-guide, README des Plugins, AGENTS.md), Version 0.15.0 in beiden Manifesten, Changelog
    duties: [changelog]
    covers: []
    status: done
---

## Bezug und Änderung
Kleine Änderung ohne Feature, Vorbild [I-0028](I-0028-mcp-public-docs.md). Leon (2026-12-16) möchte für eine eigene Web-App eine Admin-Sicht, Zugang über eine Umgebungsvariable mit Admin-Adressen, und dazu einen Skill: „welche Fragen sollten wir im Admin beantworten“, etwa Nutzer und zahlende Nutzer. Dazu kommt Feedback der Nutzer über ein MCP-Werkzeug oder die Oberfläche, das ein Admin liest, bündelt und korrigiert, mit der offenen Wahl zwischen öffentlichem Board und Admin-Bereich.

Schnitt:
- **Technischer Skill mit allgemeinem Wissen**, ohne App-Namen, Adressen oder Kunden; die erste Anwendung liegt im Repo der App.
- **Fragen vor Kacheln:** Jede Kennzahl beantwortet eine Frage, die zu einer Entscheidung führt; Definitionen (aktiv, zahlend, eigene Konten) vor dem Zählen.
- **Feedback als eigene Referenz**, weil es Bearbeitung braucht (Status, Duplikate, Korrektur mit erhaltenem Originaltext). Die Abwägung öffentliches Board oder nur Admin steht als Tabelle; die Wahl trifft der Mensch.

Prüfung: `leno-guide/tests/test_skills.py` kennt den Skill und prüft Links; `leno validate`.

## Offene Arbeitsfragen
- Gehören technische Skills dauerhaft in `leno-guide` oder in ein eigenes Plugin? (aus I-0024, weiter offen)
