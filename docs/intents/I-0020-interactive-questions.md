---
id: I-0020
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Interaktive Fragen mit Kontext'
status: in_progress     # planned | in_progress | review | done | cancelled
feature: F-0018
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Planung – Feature F-0018, ADR-0009 mit Schema, Intent; Rückmeldungen zu I-0019 (ADR-0008 angenommen, N-0007 eingeordnet)
    duties: ["file:docs/features/F-0018-interactive-questions.md", "adr:ADR-0009"]
    status: done
  - id: T2
    title: Wizard als eine HTML-Datei (CSS und JS eingebettet), die einen Fragebogen leno.ask/1 darstellt, mit Kontext hinter „?“, Übersicht vor dem Absenden; Beispiel-Fragebogen
    duties: ["file:cli/internal/ask/page.html"]
    covers: [AC-04, AC-05]
    status: done
  - id: T3
    title: leno ask und leno ask --check – Prüfung des Schemas, lokaler Server mit Schlüssel, Browser öffnen, Antworten als JSON, Zeitgrenze und Abbruch
    duties: [test, "docs:leno-guide/skills/leno-cli/SKILL.md"]
    covers: [AC-02, AC-03, AC-06, AC-07]
    status: done
  - id: T4
    title: Regel „wann welche Form“ und Kontextpflicht im Skill leno-guide; Verweis in den Phasen-Skills
    duties: ["docs:leno-guide/skills/leno-guide/SKILL.md", changelog]
    covers: [AC-01]
    status: done
  - id: T5
    title: Befunde aus dem Review – Antworten serverseitig vollständig gegen den Vertrag prüfen und neu ausgeben, leere Mehrfachauswahl, Abbruch durch Werkzeug-Zeitgrenze, Hinweise in leno-cli
    duties: [test, "docs:leno-guide/skills/leno-cli/SKILL.md"]
    covers: [AC-03, AC-06, AC-07]
    status: done
---

## Bezug und Änderung
Spezifikation: [Interaktive Fragen](../features/F-0018-interactive-questions.md), Entscheidung: [ADR-0009](../adr/ADR-0009-ask-schema.md).

Anlass: Offene Entscheidungen standen am Ende von I-0019 als Fließtext; zu ADR-0008 fehlte die Erinnerung, worum es ging. Fragen sollen interaktiv gestellt werden und ihren Kontext mitbringen.

Reihenfolge: T1; T2 zuerst als Entwurf zum Ansehen, dann T3 und T4.

## Offene Arbeitsfragen
- Werkzeug zum Fragen in Codex (Name, Grenzen) und ob Codex einen lokalen Port öffnen darf: an einer echten Sitzung prüfen.
