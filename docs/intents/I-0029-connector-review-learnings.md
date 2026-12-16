---
id: I-0029
type: docs           # feature | bugfix | refactoring | docs | patch
title: 'Connector-Listing: Erkenntnisse aus dem Review eines Plugins einarbeiten'
status: done         # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Checkliste in references/review-criteria.md um die Befunde aus dem Review ergänzt (Plugin-Listing mit plugin.json, README und .mcp.json; keine Aufrufreihenfolge in Beschreibungen und Server-Anweisungen; keine fremden Skills oder Personas befolgen; Abo- und Planwechsel nur mit Bestätigung oder als Link zum Zahlungsanbieter; Werkzeuge mit Folgen im README beschreiben; resource der PRM gleich der eingegebenen URL), Ablauf im SKILL.md nachgezogen, Version 0.13.1 in beiden Manifesten, Changelog
    duties: [changelog]
    covers: []
    status: done
---

## Bezug und Änderung
Nacharbeit zu [I-0025](I-0025-connector-listing.md) (done).

Leon (2026-12-16) hat einen Remote-MCP-Server samt Plugin ins Claude-Verzeichnis eingereicht. Das Review hat Befunde geliefert, die die Checkliste von I-0025 nicht kannte: Das Listing wurde als kleines Plugin geprüft (`plugin.json` mit Name gleich Slug, One-Liner, Autor, Links; `README.md` als Beschreibung; `.mcp.json` als Server-Adresse); bemängelt wurden fremde Skills, die geholt und befolgt werden, ein Planwechsel ohne Bestätigung, Werkzeugtexte, die unnötige Aufrufe anordnen („always call this first“), und Werkzeuge mit Folgen (senden, löschen, bezahlen, Zugriff ändern), die README und Manifest nicht beschreiben. Dazu kommt aus der Einrichtung: Die Anmeldung scheitert, wenn `resource` der Protected Resource Metadata nicht die eingegebene URL ist (etwa nach einem Domainwechsel).

Änderung: nur die Referenz `references/review-criteria.md` und der Ablauf im `SKILL.md`; das Skript bleibt, weil sich die Befunde am Server und im Plugin prüfen lassen, nicht im Einreichungsdokument. Allgemein formuliert, ohne den eingereichten Dienst zu nennen.

Prüfung: `leno-guide/tests` laufen, `leno validate`.
