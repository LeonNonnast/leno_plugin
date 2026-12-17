---
id: I-0033
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Skill healthz-live-commit, Checkliste MUST/SHOULD/COULD aus den Skills und Meta-Skill add-skill'
status: done            # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Technischer Skill healthz-live-commit (Vertrag von /healthz, Commit aus Build oder Plattform, Anzeige in serverInfo.version, Fußzeile und Vertrauensseite, Tests, Quellen); Checkliste MUST / SHOULD / COULD aus allen Skills in leno-guide/skills/leno-guide/references/checklist.md; Repo-Skill add-skill, der die Checkliste bei jeder Änderung an Skills mitpflegt; Test prüft Abdeckung, IDs und Stufen
    duties: [test]
    covers: []
    status: done
  - id: T2
    title: Eintragen (Leno Guide, README des Plugins, AGENTS.md, add-method), Version 0.17.0 in beiden Manifesten, Changelog
    duties: [changelog]
    covers: []
    status: done
---

## Bezug und Änderung
Kleine Änderung ohne Feature, Vorbild [I-0032](I-0032-external-agent-skills.md). Leon (2026-12-17) möchte (1) `/healthz` so, wie es in ask me umgesetzt ist (Pull Request 5 dort: Commit aus `RAILWAY_GIT_COMMIT_SHA`, sonst „unbekannt“, sichtbar auf der Seite „Vertrauen“), als Skill im Leno Guide, (2) eine Checkliste COULD / SHOULD / MUST, abgeleitet aus den vorhandenen Skills, und (3) einen Skill, der diese Liste bei neuen Skills immer mitpflegt.

Schnitt:
- **Checkliste als Referenz von leno-guide**, nicht als eigener Skill: Sie ist eine Übersicht über alle Skills, die Regel bleibt im jeweiligen Skill (eine Information, ein Ort). Jede Zeile hat ID, Stufe und Quelle; ein Test prüft, dass jeder Skill als Quelle vorkommt.
- **Meta-Skill als Repo-Skill** `.agents/skills/add-skill`, wie add-method und add-object-type: Er gilt für die Arbeit an diesem Repo, nicht für Projekte, in denen das Plugin installiert ist.
- **healthz-live-commit als technischer Skill:** allgemein für Web-Apps und MCP-Server, mit Variablen für Railway, Render und Vercel und dem Vorbild aus ask me als Quelle.

Prüfung: `leno-guide/tests/test_skills.py`; `leno validate`.

## Offene Arbeitsfragen
- Soll die Checkliste später auch als Objekttyp in `leno` erscheinen (etwa offene MUST-Punkte je Repo)? (Vorschlag, offen)
