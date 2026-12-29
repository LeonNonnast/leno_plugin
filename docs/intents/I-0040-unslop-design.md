---
id: I-0040
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Technischer Skill unslop-design: Seiten, die sagen, was das Produkt ist'
status: in_progress         # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Technischer Skill unslop-design (Kernsatz, eine Aufgabe je Abschnitt, Fremdentest, eine Bewegung, Prüfungen mit Gegenprobe) mit Vorlagen in references/, Name in TECHNICAL, Checkliste Abschnitt D
    duties: [test]
    covers: []
    status: open
  - id: T2
    title: Fremdentest als Methode der Phase Test, Verweis auf den Skill
    duties: []
    covers: []
    status: open
  - id: T3
    title: Eintragen (Leno Guide, README des Plugins, AGENTS.md), Version 0.24.0 in beiden Manifesten, Changelog, Review-Befunde eingearbeitet
    duties: [changelog]
    covers: []
    status: open
---

## Bezug und Änderung
Kleine Änderung ohne Feature, Vorbild [I-0034](I-0034-clean-code-docs-as-skills.md); Ablauf nach dem Repo-Skill `add-skill`. Leon (2026-12-29) möchte aus dem Artikel [How to unslop your design with AI](https://codemeetai.substack.com/p/how-to-unslop-your-design-with-ai) Erkenntnisse ableiten und daraus Skill und Richtlinien machen.

Kern des Artikels: „Slop“ ist dort eine Seite, die fertig aussieht und nichts sagt. Die Seite des Autors bestand 18 von 18 Prüfungen und erklärte das Produkt trotzdem nicht.

Schnitt:
- **unslop-design als technischer Skill** für Landingpages, Produkt- und Startseiten: Ablauf, Regeln, Warnsignale; Vorlagen für Fremdentest und Seitenprüfung in `references/`. Nichts davon wird wörtlich aus dem Prompt des Artikels übernommen.
- **Richtlinien** als Abschnitt D der Checkliste.
- **Fremdentest als Methode der Phase Test**, weil er für jeden Text und jede Oberfläche gilt.
- Nicht enthalten: Markenaufbau, schriftliche Spezifikation einzelner Komponenten und dekorative Effekte (eigene Intents: I-0038, I-0039, I-0035).

Version 0.24.0 und Kennung I-0040 sind mit den parallelen Intents I-0037 bis I-0039 abgestimmt.

Prüfung: `leno-guide/tests/test_skills.py`; `leno validate`; Review durch einen Subagenten, der nicht geschrieben hat.
