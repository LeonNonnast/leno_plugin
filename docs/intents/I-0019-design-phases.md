---
id: I-0019
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Design-Phasen als Prompts'
status: in_progress        # planned | in_progress | review | done | cancelled
feature: F-0017
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Planung – Feature F-0017 und Intent I-0019
    duties: ["file:docs/features/F-0017-design-phases.md"]
    status: done
  - id: T2
    title: Entscheidungen zu den Objekttypen Erkundung und Architektur und zum Befehl leno phase als ADR (Kennungen, Abschnitte, Name des Befehls)
    duties: ["adr:ADR-0008"]
    status: done
  - id: T3
    title: Die sieben Prinzipien als Haltung im Skill leno-guide, Double Diamond im Vorgehen, Phasen in der Blickwinkel-Tabelle
    duties: ["docs:leno-guide/skills/leno-guide/SKILL.md"]
    covers: [AC-02]
    status: done
  - id: T4
    title: Objekttyp Erkundung (docs/discovery/) mit Vorlage, Prüfung und leno new discovery
    duties: [test, "docs:leno-guide/skills/leno-cli/SKILL.md"]
    covers: [AC-05]
    status: done
  - id: T5
    title: Objekttyp Architektur (ARCHITECTURE.md mit Leitideen und Qualitätszielen) mit Vorlage, Prüfung gegen Komponentenlisten und leno new architecture
    duties: [test, "docs:leno-guide/skills/leno-cli/SKILL.md"]
    covers: [AC-06]
    status: done
  - id: T6
    title: leno phase leitet die Phase eines Vorhabens mit Grund aus den Objekten ab
    duties: [test, "docs:leno-guide/skills/leno-cli/SKILL.md"]
    covers: [AC-07]
    status: done
  - id: T7
    title: Fünf Phasen-Skills leno-discover bis leno-test mit Methoden-Referenzen, Determinismen, Ergebnis, Wiedereinstieg und Übergabe
    duties: ["docs:AGENTS.md", changelog]
    covers: [AC-01, AC-02, AC-03, AC-04, AC-08]
    status: done
  - id: T8
    title: Je Phase ein Standard-Ablauf; Ablauf „Idee“ anpassen oder entfernen; eingebettete Kopie neu erzeugen
    duties: [test, "docs:leno-guide/workflows/README.md"]
    covers: [AC-09]
    status: done
  - id: T9
    title: Skill add-method für die Arbeit an diesem Repo – neue Methodiken einordnen, nach den sieben Prinzipien rahmen und in der passenden Form ablegen; ADR-0008 an die Regeln von leno phase angleichen
    duties: ["file:.agents/skills/add-method/SKILL.md", "adr:ADR-0008"]
    status: done
  - id: T10
    title: Befunde aus dem Review – Vorlagen-Platzhalter zählt nicht als Kriterium, leno phase mit Intent- und ADR-Kennung, abgelehnte ADRs zählen nicht, Hilfetexte, Skill-Angaben und Frontmatter
    duties: [test, "docs:leno-guide/skills/leno-cli/SKILL.md"]
    covers: [AC-04, AC-07]
    status: open
---

## Bezug und Änderung
Spezifikation: [Design-Phasen als Prompts](../features/F-0017-design-phases.md). Ergebnis eines Brainstormings: Prompts je Phase nach Design Thinking im Rahmen des Double Diamond, gebaut nach sieben Prinzipien (Purpose before Intelligence … Human Value before Automation).

Entschieden im Gespräch: Ergebnisse von Discover bekommen einen eigenen Objekttyp unter `docs/discovery/`; `ARCHITECTURE.md` hält nur Leitideen und Qualitätsziele, Entscheidungen stehen in ADRs, Komponenten werden abgeleitet; „Start with Why“ (Simon Sinek) ist eine Methode von Discover.

Reihenfolge: T1, T2; dann T3 bis T6 unabhängig voneinander; T7 nach T3 bis T6; T8 nach T7.

## Offene Arbeitsfragen
- Kennung der ADR in T2 ist ein Vorschlag; die nächste freie vergibt `leno new adr`.
- Ob Codex Skills eines Plugins genauso aufruft wie Claude Code (`$leno-discover`), in T7 an einer echten Installation prüfen.
