---
id: I-0037
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Technische Skills llm-evals und llm-judge'
status: in_progress     # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Technischer Skill llm-evals (Evals für eine Anwendung mit LLM aufbauen – Fehleranalyse, drei Stufen, Testfälle, Betrieb), Vorlage für Fehleranalyse und Eval-Plan in references/, Name in TECHNICAL, Zeilen in der Checkliste
    duties: [test]
    covers: []
    status: open
  - id: T2
    title: Technischer Skill llm-judge (LLM als Prüfer – ein Fehlerbild je Judge, binär, gegen menschliche Urteile abgeglichen), Name in TECHNICAL, Zeilen in der Checkliste
    duties: [test]
    covers: []
    status: open
  - id: T3
    title: Eintragen (Leno Guide, README des Plugins, AGENTS.md), Version 0.21.0 in beiden Manifesten, Changelog, Review-Befunde eingearbeitet
    duties: [changelog]
    covers: []
    status: open
---

## Bezug und Änderung
Kleine Änderung ohne Feature, Vorbild [I-0034](I-0034-clean-code-docs-as-skills.md); Ablauf nach dem Repo-Skill `add-skill`. Leon (2026-12-29) möchte aus dem Artikel [Your AI Product Needs Evals](https://hamelhusain.substack.com/p/evals) von Hamel Husain Erkenntnisse ableiten und daraus Skills und Richtlinien erstellen.

Schnitt:
- **llm-evals als technischer Skill:** wie eine Anwendung mit LLM Evals bekommt, von der Fehleranalyse über Prüfungen im Code bis zum A/B-Test.
- **llm-judge als technischer Skill:** eigener Anlass (ein Prüfer wird gebaut oder angezweifelt), eigener Ablauf.
- **Richtlinien** stehen als neuer Abschnitt Q in der Checkliste MUST / SHOULD / COULD.
- **Abgleich mit dem heutigen Stand:** Der Artikel ist von 2024. Wo dieselben Autoren ihre Empfehlung geschärft haben (FAQ 2026, Plugin `ai-evals-course/evals-skills`), gilt der neuere Stand; die Abweichung wird im Skill genannt.
- **Eigene Skills statt Verweis-Skills:** Das Plugin der Autoren hat neun Skills auf Englisch; es wird als Quelle mit festem Commit verlinkt, nicht eingebunden.

Prüfung: `leno-guide/tests/test_skills.py`; `leno validate`.
