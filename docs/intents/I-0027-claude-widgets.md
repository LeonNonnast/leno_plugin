---
id: I-0027
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Technischer Skill: Connector für Claude-Widgets vorbereiten'
status: review          # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Skill claude-widgets mit Einordnung als Konsumentenebene, Antwort „Tools oder UI“, Tools für Widgets und Referenz widget-tools.md; Fakten gegen die Claude-Doku geprüft; Test kennt den Skill
    duties: [test]
    covers: []
    status: done
  - id: T2
    title: Skill eintragen (Skill leno-guide, README des Plugins, AGENTS.md, Beschreibung der Manifeste), Querverweis aus claude-connector-listing, Version 0.12.0 in beiden Manifesten, Changelog
    duties: [changelog]
    covers: []
    status: done
---

## Bezug und Änderung
Kleine Änderung ohne Feature, Vorbild [I-0025](I-0025-connector-listing.md) und [I-0026](I-0026-alexa-skill.md). Leon (2026-12-16) wünscht einen technischen Skill zu Claude-Widgets: Widgets als Konsumentenebene für schnelle Infos („Fast Track“), wie man das technisch umsetzt, ob Tools reichen oder UI nötig ist und welche Tools ein Connector dafür braucht.

- **Schnitt wie bei `claude-connector-listing`:** `SKILL.md` hält Einordnung, Antwort, Ablauf und Grenzen; `references/widget-tools.md` die Checkliste je Tool mit Beispiel.
- **Fakten geprüft** am 2026-12-16 an den Hilfeseiten für iOS und Android, der Ankündigung, den Review-Kriterien und der Doku zu MCP Apps. Nicht belegte Punkte aus einer Vorrecherche (Zeit- und Größenlimit je Lauf, Zahl der Aufrufe, Formulare im Widget, Reihenfolge der Refreshes) stehen im Skill unter „Was die Doku offenlässt“, nicht als Fakt. Hintergrundladen nur mit `readOnlyHint` belegt ein Erfahrungsbericht eines Anbieters; Anthropic sagt nur, dass Änderungen erst nach einem Tippen laufen.
- **Allgemein gehalten:** keine Namen eigener Apps, Beispiel mit `app.example.com`.

Prüfung: `leno-guide/tests/test_skills.py` kennt den Skill (Frontmatter, Quellen mit Prüfdatum, Verweis auf die Referenz); `leno validate`.
