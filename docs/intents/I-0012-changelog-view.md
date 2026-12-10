---
id: I-0012
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Changelog im Mod'
status: planned         # planned | in_progress | review | done | cancelled
feature: changelog-view
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Objekttyp Changelog-Eintrag aus CHANGELOG.md und die Commits seit dem letzten Eintrag je Intent
    duties: [test]
    covers: [AC-02, AC-05]
    status: open
  - id: T2
    title: leno changelog mit lesbarer Ausgabe und --json nach Vertrag leno.changelog/1
    duties: [test, "file:smr/contract/README.md"]
    covers: [AC-04]
    status: open
  - id: T3
    title: Reiter „Changelog“ im Mod mit Einträgen, offenen Gruppen und Klick ins Eingabefeld
    duties: [test]
    covers: [AC-01, AC-03, AC-06, AC-07]
    status: open
  - id: T4
    title: Reiter und Befehl in der Beschreibung von smr und im Skill leno-cli erklärt
    duties: ["docs:smr/README.md", "docs:leno-guide/skills/leno-cli/SKILL.md"]
    status: open
  - id: T5
    title: Pflicht changelog folgt dem Ort aus changelog in leno.yaml (leno_check.py, leno_common.py und cli/internal/intent)
    duties: [test, "docs:leno-guide/skills/leno-intent/SKILL.md"]
    covers: [AC-08]
    status: open
---

## Bezug und Änderung
Setzt das Feature [Changelog im Mod](../features/changelog-view.md) um. Branch: `feature/I-0012-changelog-view`.

Abhängigkeit: beginnt nach [I-0011](I-0011-feature-ids.md), weil die Gruppen Intents und Features mit Kennung zeigen und der Reiter neben dem Baum aus nested-overview steht.

## Offene Arbeitsfragen
- Dieses Repo hat noch kein `CHANGELOG.md`; die Tests auf den echten Ausgaben zeigen also zuerst den Fall „kein Changelog“. Ob T3 einen ersten Eintrag anlegt (Pflicht `changelog`), ist offen (Vorschlag, offen: ja, mit den Intents I-0001 bis I-0011).
- Obergrenze der Commits ohne Changelog: 200 (Vorschlag, offen, siehe Feature AC-05).
- T5 gilt nur, wenn Feature AC-08 angenommen wird; sonst entfällt `changelog:` in `leno.yaml`, und der Reiter liest fest `CHANGELOG.md` (Vorschlag, offen).
