---
id: I-0043
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'leno office und Plugin leno-office'
status: review              # planned | in_progress | review | done | cancelled
feature: F-0019    # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Verhalten und Entscheidung zum Büro-Client festgehalten
    duties: [adr:ADR-0011, "docs:docs/features/F-0019-*.md"]
    covers: []
    status: done
  - id: T2
    title: leno office meldet an, fragt, liest Post und bedient die Hooks
    duties: [test]
    covers: [AC-01, AC-02, AC-03, AC-04, AC-05, AC-07, AC-08]
    status: done
  - id: T3
    title: Plugin leno-office für Claude Code und Codex
    duties: [test]
    covers: [AC-06]
    status: done
  - id: T4
    title: Einrichtung, Bedienung und Changelog beschrieben
    duties: [changelog, "docs:README.md"]
    covers: []
    status: done
  - id: T5
    title: Anwesenheit, Post zwischen Assistenten und Hausregeln
    duties: [test]
    covers: [AC-09, AC-10]
    status: done
  - id: T6
    title: Zugeteilte Aufgaben ansehen, übernehmen, fertig melden und ankündigen
    duties: [test, changelog, "docs:leno-office/README.md"]
    covers: [AC-11, AC-12]
    status: done
---

## Bezug und Änderung
[F-0019](../features/F-0019-buero-sitzungen-anmelden-fragen-und-post-ueber-leno-office.md), [ADR-0011](../adr/ADR-0011-office-client.md). Setzt auf der Reparatur des Modulpfads (I-0041) auf. `leno ask` bleibt unverändert; dessen Umstellung auf A2UI ist I-0042.

## Offene Arbeitsfragen
- Die Schnittstelle nennt noch keine Standardadresse (ADR-0011): Ohne `OFFICE_URL` gilt mit Schlüssel der öffentliche Dienst.
- Nicht erprobt: Hooks in Codex, Claude Code und Codex in der Cloud.
