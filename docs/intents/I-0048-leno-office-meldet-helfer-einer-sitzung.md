---
id: I-0048
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'leno office meldet Helfer einer Sitzung'
status: done            # planned | in_progress | review | done | cancelled
feature: F-0019          # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Plugin und leno office melden Helfer anonym; Werkzeuge eines Helfers ändern die Tätigkeit der Sitzung nicht
    duties: [test, changelog, "docs:leno-office/README.md", "docs:docs/adr/ADR-0011-office-client.md", "docs:docs/features/F-0019-*.md"]
    covers: [AC-18]
    status: done
---

## Bezug und Änderung
[F-0019](../features/F-0019-buero-sitzungen-anmelden-fragen-und-post-ueber-leno-office.md), AC-18; Entscheidung in [ADR-0011](../adr/ADR-0011-office-client.md). Plugin `leno-office` 0.5.0. Speichern und Anzeigen macht der Büro-Server (Repo office.nonnast.dev, `POST /me/helpers`).
