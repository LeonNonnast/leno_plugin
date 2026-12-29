---
id: I-0038
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Technischer Skill brand-identity'
status: in_progress          # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Skill brand-identity mit 14 Kapiteln (Methoden je Kapitel mit Wozu, Wann, Wie, Ergebnis, Quelle), Index samt Skript, Marken-Checkliste, Fall Perplexity und Vorlage für das Markendokument
    duties: []
    covers: []
    status: done
  - id: T2
    title: Tests für Methoden-IDs, Pflichtfelder und Aktualität des Index, Name in TECHNICAL, Abschnitt B in der Checkliste
    duties: [test]
    covers: []
    status: done
  - id: T3
    title: Eintragen (Leno Guide, README des Plugins, AGENTS.md), Version 0.22.0 in beiden Manifesten, Changelog
    duties: [changelog]
    covers: []
    status: open
---

## Bezug und Änderung
Kleine Änderung ohne Feature, Vorbild [I-0034](I-0034-clean-code-docs-as-skills.md); Ablauf nach dem Repo-Skill `add-skill`. Leon (2026-12-29) möchte aus dem Artikel von Smith & Diction über die Marke Perplexity lernen, wie man eine Marke aufbaut: viele Methoden je Kapitel (Schrift, Farbe, Logo-Animation usw.), dazu eine Checkliste und eine Indexdatei.

Schnitt:
- **Ein Skill mit Kapiteln statt eines Skills je Thema:** Die Kapitel hängen voneinander ab und werden zusammen gewählt; die `SKILL.md` führt, die Methoden liegen in `references/`.
- **Der Index wird erzeugt** (`scripts/build_index.py`), damit Name, Wann und Ergebnis nur im Kapitel gepflegt werden.
- **Zwei Checklisten mit verschiedenem Zweck:** `references/checklist.md` hakt ein konkretes Markenprojekt ab; Abschnitt B der gemeinsamen Checkliste hält nur, was der Skill verlangt.
- Kennung und Version sind mit den parallelen Vorhaben abgestimmt: I-0037 mit 0.21.0 ist schon auf `main`; I-0035, I-0036, I-0039 und I-0040 liegen auf anderen Branches.

Prüfung: `leno-guide/tests/test_skills.py`; `leno validate`.
