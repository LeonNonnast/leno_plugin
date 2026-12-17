---
id: I-0032
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Externe Skills von Robin-Manuel Thiel als Verweis-Skills'
status: done            # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Verweis-Skills ci-optimization, setup-agent-environment und youtube-transcript-downloader mit deutscher Beschreibung, Vorgehen und Quellen; Regeln für Laden, Sicherheit und Aktualisieren in leno-guide/references/external-skills.md; Test prüft einen gemeinsamen Commit je Repo
    duties: [test]
    covers: []
    status: done
  - id: T2
    title: Skills eintragen (Skill leno-guide, README des Plugins, AGENTS.md), Version 0.16.0 in beiden Manifesten, Changelog
    duties: [changelog]
    covers: []
    status: done
---

## Bezug und Änderung
Kleine Änderung ohne Feature, Vorbild [I-0031](I-0031-admin-view-questions.md). Leon (2026-12-17) möchte die Skills aus [robinmanuelthiel/agent-skills](https://github.com/robinmanuelthiel/agent-skills) als eigene Skills im Leno Guide verweisen.

Schnitt:
- **Verweisen statt kopieren:** Die Lizenz (MIT) erlaubt eine Kopie, aber eine Kopie müsste bei jeder Änderung der Autoren abgeglichen werden. Jeder Verweis-Skill trägt eine deutsche Beschreibung, damit er im richtigen Moment geladen wird, und lädt die englischen Anweisungen aus dem Upstream-Repo.
- **Festgehaltener Commit statt `main`:** Fremde Anweisungen können sich ändern; geladen wird nur ein geprüfter Stand. Ein neuer Stand wird bewusst übernommen (Ablauf in `leno-guide/skills/leno-guide/references/external-skills.md`).
- **Name wie im Upstream**, damit die Person den Skill wiedererkennt; wer Robins Plugin selbst installiert, nutzt den Verweis nicht zusätzlich.

Prüfung: `leno-guide/tests/test_skills.py` kennt die Skills und prüft den Commit; `leno validate`.

## Offene Arbeitsfragen
- Gehören Verweis-Skills dauerhaft in `leno-guide` oder in ein eigenes Plugin, das nur fremde Skills bündelt? (Vorschlag, offen; verwandt mit der Frage aus I-0024)
