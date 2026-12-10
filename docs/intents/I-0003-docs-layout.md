---
id: I-0003
type: feature           # feature | bugfix | refactoring | docs | patch
title: "Eine Ablage für Dokumente"
status: in_progress     # planned | in_progress | review | done | cancelled
feature: F-0002
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: ADRs, Features und Intents liegen unter docs/, alle Verweise zeigen dorthin
    duties: ["docs:AGENTS.md", "docs:cli/README.md", "docs:smr/contract/README.md", "file:smr/contract/gen_preview.py"]
    covers: [AC-01, AC-02, AC-04]
    status: done
  - id: T2
    title: Entscheidung Vorlagen und Erzeugen in der CLI festgehalten
    duties: [adr:ADR-0005]
    status: done
  - id: T3
    title: Features und Intents für Ablage, Objektmodell und Ansichten angelegt; object-adapters geht in object-model auf
    duties:
      - "file:docs/features/F-0002-docs-layout.md"
      - "file:docs/features/F-0007-object-model.md"
      - "file:docs/features/F-0008-overview-start.md"
      - "file:docs/features/F-0009-work-progress.md"
      - "file:docs/features/F-0001-architecture-view.md"
      - "file:docs/features/F-0003-files-view.md"
      - "file:docs/features/F-0010-worktrees-view.md"
      - "file:docs/features/F-0006-multi-repo.md"
      - "file:docs/intents/I-0004-object-model.md"
      - "file:docs/intents/I-0005-overview-start.md"
      - "file:docs/intents/I-0006-work-progress.md"
      - "file:docs/intents/I-0007-architecture-view.md"
      - "file:docs/intents/I-0008-files-view.md"
      - "file:docs/intents/I-0009-worktrees-view.md"
      - "file:docs/intents/I-0010-multi-repo.md"
    status: done
  - id: T4
    title: Skill add-object-type nennt das feste Paket je Objekttyp als Checkliste
    duties: ["file:.agents/skills/add-object-type/SKILL.md"]
    status: done
  - id: T5
    title: leno.yaml im Repo, Commit-Prüfung über den lokalen Hook (leno setup), Hook-Meldung ohne CI-Versprechen
    duties: ["file:leno.yaml", "file:cli/internal/setup/setup.go", test]
    covers: [AC-03, AC-05]
    status: done
  - id: T6
    title: Vorschau aus den neuen Pfaden erzeugt, alle Prüfungen grün
    duties: ["file:smr/contract/objects.preview.json", test]
    status: done
  - id: T7
    title: CI-Workflow mit leno check range angelegt, seine Befehle lokal grün
    duties: ["file:.github/workflows/ci.yml", "file:docs/features/F-0002-docs-layout.md"]
    status: done
  - id: T8
    title: CI-Workflow auf GitHub einmal grün gelaufen, ein Pull Request mit Commit ohne Task-Trailer schlägt fehl; Links zu beiden Läufen stehen unter „Offene Arbeitsfragen“
    duties: ["file:docs/intents/I-0003-docs-layout.md"]
    covers: [AC-06]
    status: open
---

## Bezug und Änderung
Setzt das Feature [Eine Ablage für Dokumente](../features/F-0002-docs-layout.md) um. Branch: `feature/I-0003-docs-layout`.

Zusätzlich legt dieser Intent die Planung der folgenden Features an, ohne Code dafür zu schreiben: [object-model](../features/F-0007-object-model.md) ([I-0004](I-0004-object-model.md)), [overview-start](../features/F-0008-overview-start.md) ([I-0005](I-0005-overview-start.md)), [work-progress](../features/F-0009-work-progress.md) ([I-0006](I-0006-work-progress.md)), [architecture-view](../features/F-0001-architecture-view.md) ([I-0007](I-0007-architecture-view.md)), [files-view](../features/F-0003-files-view.md) ([I-0008](I-0008-files-view.md)), [worktrees-view](../features/F-0010-worktrees-view.md) ([I-0009](I-0009-worktrees-view.md)) und [multi-repo](../features/F-0006-multi-repo.md) ([I-0010](I-0010-multi-repo.md)).

`feature:` und `covers:` werden hier schon genutzt; beide Prüfungen dulden die Felder, ausgewertet werden sie erst mit [I-0001](I-0001-intent-workflow.md) T2.

## Offene Arbeitsfragen
- T7: Der Workflow [ci.yml](../../.github/workflows/ci.yml) baut `leno` aus dem Repo, führt die Prüfbefehle aus [AGENTS.md](../../AGENTS.md#prüfen) aus und prüft bei Pull Requests alle Commits mit `leno check range` (Branch `feature/I-0003-ci`). Lokal ausgeführt wurden seine Befehle in einem frischen Klon, nicht der Workflow selbst.
- T8: Der Workflow läuft erst, wenn das Repo auf GitHub liegt; bis dahin prüft nur der lokale Hook, und T8 bleibt offen. Nachweis beim Abschluss hier: Link zum ersten grünen Lauf und zum Lauf des Negativ-PR (Commit ohne Task-Trailer), der fehlschlägt. Welcher Dienst prüft, falls das Repo nicht auf GitHub landet, und wie `leno` außerhalb dieses Repos in eine CI kommt ([installation](../features/F-0004-installation.md)), bleibt offen.
