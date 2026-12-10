---
id: I-0014
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Eingang für Ideen und Feedback'
status: in_progress     # planned | in_progress | review | done | cancelled
feature: F-0013
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Objekttyp Eingangseintrag mit Kennung N-xxxx, leno note add und Prüfung
    duties: [test, "file:smr/contract/README.md"]
    covers: [AC-01, AC-02, AC-03]
    status: done
  - id: T2
    title: Feedback zum Plugin landet ohne Commit im Eingang des Marketplace-Repos, ohne lokalen Klon unter ~/.leno/inbox; Bezug und Text ohne Inhalte des Ausgangsrepos
    duties: [test]
    covers: [AC-04, AC-11]
    status: open
  - id: T3
    title: Skill leno-guide weist den Agenten an, Behinderungen durch Skill oder leno selbst zu erfassen, Feedback zum Plugin ohne Projektinhalte
    duties: ["file:leno-guide/skills/leno-guide/SKILL.md"]
    covers: [AC-05]
    status: open
  - id: T4
    title: Kennzahl „Eingang n neu“ auf der Startseite und Reiter „Eingang“ im Mod
    duties: [test]
    covers: [AC-06, AC-07, AC-10]
    status: open
  - id: T5
    title: Ablauf „Eingang abarbeiten“ im Workflow-Builder mit Statuswechsel im selben Commit und Push nur mit Remote und Zustimmung
    duties: ["file:leno-guide/workflows/*", test]
    covers: [AC-08, AC-09]
    status: open
  - id: T6
    title: Befehl im Skill leno-cli und Reiter in der Beschreibung von smr erklärt
    duties: ["docs:leno-guide/skills/leno-cli/SKILL.md", "docs:smr/README.md"]
    status: open
---

## Bezug und Änderung
Setzt das Feature [Eingang für Ideen und Feedback](../features/F-0013-inbox.md) um. Branch: `feature/I-0014-inbox`.

Abhängigkeit: beginnt nach [I-0013](I-0013-workflow-builder.md), weil das Abarbeiten ein Ablauf im Workflow-Builder ist, und nutzt das Kennungsmuster aus [I-0011](I-0011-feature-ids.md).

## Offene Arbeitsfragen
- Den Ort des Marketplace-Repos kennt `leno` erst mit der [Installation](../features/F-0004-installation.md); bis dahin eine Nutzereinstellung (Vorschlag, offen, siehe Feature).
- Eingangseinträge als Planungsdateien der Leno-Prüfung (`inbox_dir` wie `intents_dir`) ändern die Prüfregel L1 (Vorschlag, offen; betrifft [intent-workflow](../features/F-0005-intent-workflow.md)).
- T3 braucht die `SKILL.md` des Skills leno-guide, die es noch nicht gibt; T3 legt sie an, falls sie bis dahin fehlt.
