---
id: I-0045
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'leno office: Briefe an den Menschen'
status: done           # planned | in_progress | review | done | cancelled
feature: F-0019          # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Brief an den Menschen senden, Antwort mit Bezug lesen, Hinweise im Plugin
    duties: [test, changelog, "docs:docs/features/F-0019-*.md"]
    covers: [AC-13]
    status: done
  - id: T2
    title: Englisches Schlüsselwort human und Post über Projekte hinweg
    duties: [test, changelog, "docs:leno-office/skills/leno-office/SKILL.md", "docs:docs/features/F-0019-*.md"]
    covers: [AC-10, AC-13]
    status: done
  - id: T3
    title: Link an Frage und Nachricht mitgeben
    duties: [test, changelog, "docs:leno-office/skills/leno-office/SKILL.md", "docs:docs/adr/ADR-0011-office-client.md"]
    covers: [AC-14]
    status: done
---

## Bezug und Änderung
Ergänzt [F-0019](../features/F-0019-buero-sitzungen-anmelden-fragen-und-post-ueber-leno-office.md) (AC-13). Schnittstelle: `docs/api.md` des Büros (`office.nonnast.dev`, I-0007): `to: "user"` in `POST /me/messages`, `inReplyTo` in `GET /me/inbox`.
