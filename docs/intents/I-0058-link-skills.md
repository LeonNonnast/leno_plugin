---
id: I-0058
type: docs           # feature | bugfix | refactoring | docs | patch
title: 'Skills ordnen und untereinander verlinken'
status: done         # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Skill payment-integration (Pull Request 22, I-0044) mit main zusammengeführt, Version 0.33.0
    duties: [test, changelog]
    covers: []
    status: done
  - id: T2
    title: Abschnitt „Verwandte Skills“ in der Skill-Vorlage, in docs-as-skills, add-skill und allen Skills, Zeile S-15 in der Checkliste, Test
    duties: [test, changelog, 'file:leno-guide/skills/docs-as-skills/references/template.md', 'file:.agents/skills/add-skill/SKILL.md']
    covers: []
    status: done
  - id: T3
    title: Technische Skills im Leno Guide nach Themen geordnet, Index der Marken-Methoden vollständig, Test für die Skill-Listen
    duties: [test, changelog, 'file:leno-guide/skills/brand-identity/references/index.md']
    covers: []
    status: done
  - id: T4
    title: Guides als Sammlungen von Skills, Vorlage in docs-as-skills, Vorgabe in AGENTS.md, zwei erste Guides, Checkliste S-16, Test
    duties: [test, changelog, 'file:leno-guide/skills/docs-as-skills/references/guide-template.md', 'docs:AGENTS.md']
    covers: []
    status: done
  - id: T5
    title: Fünf Guides nach Themen (Agent Loop, Connector, Payment, Mobile, Design-Awards) statt der zwei ersten, Befunde aus dem Review, leno-office 0.5.3
    duties: [test, changelog, docs:leno-guide/README.md]
    covers: []
    status: done
---

## Bezug und Änderung
Kleine Änderung ohne Feature, Ablauf nach dem Repo-Skill [add-skill](../../.agents/skills/add-skill/SKILL.md). Leon (2027-01-02) möchte alles am richtigen Platz, im Skill-Template einen Abschnitt mit Links auf andere Skills (im selben Ordner oder anderswo) und vollständige `index.md`.

- **Ordner bleiben flach:** `skills/<name>/` ist der Ort, an dem Claude Code und Codex Skills finden. Geordnet wird deshalb die Übersicht in [leno-guide](../../leno-guide/skills/leno-guide/SKILL.md), nach Themen.
- **Verwandte Skills** stehen in jedem Skill an einer Stelle, mit einem Halbsatz, wann man dorthin geht. Links im Fließtext bleiben, wo sie gebraucht werden.
- **Kein zweiter Index der Skills:** Die Übersicht in leno-guide ist er; ein Test prüft, dass dort, im README des Plugins und in AGENTS.md kein Skill fehlt.
- **Guides** (Wunsch von Leon am selben Tag): Sammlungen von Skills aus verschiedenen Ordnern sind selbst Skills (`guide-<thema>`), damit Claude Code und Codex sie ohne neuen Mechanismus finden. Sie ordnen und verlinken nur. Die Themen hat Leon genannt; Awards, Kriterien und Fristen nennt `guide-design-awards` nicht, das steht dort als Lücke.

Prüfung: `leno-guide/tests/test_skills.py`, `leno validate`, Tests der CLI, Review durch einen Subagenten, der nicht geschrieben hat.
