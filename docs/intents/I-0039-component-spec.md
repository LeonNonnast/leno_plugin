---
id: I-0039
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Technischer Skill component-spec'
status: done         # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Technischer Skill component-spec (je UI-Komponente eine Spezifikation mit API, Struktur, Farbe, Screenreader und Verhalten; Extraktion getrennt von Deutung; Abgleich und Probe) mit Vorlage in references/template.md, Name in TECHNICAL, Abschnitt D in der Checkliste
    duties: [test]
    covers: []
    status: done
  - id: T2
    title: Eintragen (Leno Guide, README des Plugins, AGENTS.md), Version 0.23.0 in beiden Manifesten, Changelog
    duties: [changelog]
    covers: []
    status: done
---

## Bezug und Änderung
Kleine Änderung ohne Feature, Vorbild [I-0034](I-0034-clean-code-docs-as-skills.md); Ablauf nach dem Repo-Skill `add-skill`. Leon (2026-12-29) möchte aus dem Artikel [Component.md](https://ianguisard.substack.com/p/componentmd) von Ian Guisard Erkenntnisse, Skills und Richtlinien ableiten.

Schnitt:
- **Ein Skill, nicht mehrere:** Der Artikel beschreibt ein Artefakt (die Spezifikation einer Komponente) und den Weg dorthin (extrahieren, deuten, abgleichen). Beides braucht man zusammen; getrennte Skills für Farbe, Struktur oder Screenreader würden den Abgleich zwischen den Teilen zerreißen.
- **Richtlinien in der Checkliste:** neuer Abschnitt D – Komponenten-Spezifikation; keine zweite Regelsammlung daneben.
- **Keine Übernahme von uSpec:** Das Werkzeug aus dem Artikel setzt Figma und ein eigenes Plugin voraus. Der Skill beschreibt das Vorgehen werkzeugneutral, auch ohne Entwurfswerkzeug, und nennt uSpec als Option.

Prüfung: `leno-guide/tests/test_skills.py`; `leno validate`.
