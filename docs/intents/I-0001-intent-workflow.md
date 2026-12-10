---
id: I-0001
type: feature           # feature | bugfix | refactoring | docs | patch
title: "Arbeiten mit Intents über leno"
status: review          # planned | in_progress | review | done | cancelled
feature: F-0005
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Offene Entscheidungen geklärt (Ort der Prüflogik, Sperre oder Warnung, aktiver Intent)
    duties: [adr:ADR-0004, "file:docs/features/F-0005-intent-workflow.md"]
    status: done
  - id: T2
    title: Intent-Vorlage und Schema kennen Feature-Bezug und abgedeckte Akzeptanzkriterien
    duties: ["file:cli/internal/objects/intent/template.md", test]
    status: done
  - id: T3
    title: Intent in einem Schritt anlegen, Verweise auf Features und Akzeptanzkriterien geprüft
    duties: [test]
    covers: [AC-01, AC-02, AC-03, AC-11]
    status: done
  - id: T4
    title: Stand des Branches, Fortschritt je Feature und genutzte Ausnahmen anzeigen
    duties: [test]
    covers: [AC-04, AC-05, AC-10, AC-11]
    status: done
  - id: T5
    title: Sperre und Sitzungshinweis in leno (leno intent guard, leno intent hook) und Hook-Datei des Plugins leno-guide
    duties: [test]
    covers: [AC-07, AC-11]
    status: done
  - id: T6
    title: Commit- und CI-Prüfung laufen über leno
    duties: [test]
    covers: [AC-08, AC-11]
    status: done
  - id: T7
    title: Nutzung in README und Skills beschrieben; leno-setup beschreibt die Einrichtung über leno statt über leno_check.py (zusammen mit I-0004 T11)
    duties: ["docs:cli/README.md", "docs:leno-guide/skills/leno-intent/SKILL.md", "docs:leno-guide/skills/leno-setup/SKILL.md"]
    status: done
  - id: T8
    title: Plugin leno-guide bekommt Manifest und Eintrag im Marketplace, damit Sperre und Sitzungshinweis in Claude Code wirken
    duties: [test, "file:leno-guide/.claude-plugin/plugin.json"]
    covers: [AC-06, AC-09]
    status: done
---

## Bezug und Änderung
Setzt das Feature [Arbeiten mit Intents über leno](../features/F-0005-intent-workflow.md) um. Welche Akzeptanzkriterien ein Task abdeckt, steht in `covers:` am Task; T2 macht diese Felder zum Teil von Vorlage und Schema, T1 und T7 decken keine Kriterien ab.

## Offene Arbeitsfragen
- Reihenfolge: T1 vor T2–T6, da die Prüflogik von [ADR-0004](../adr/ADR-0004-intent-logic-in-cli.md) abhängt. Ort der Prüflogik ist entschieden (ADR-0004 angenommen). Sperre oder Warnung, „aktiver Intent“ und das Verhalten ohne `leno` sind mit T1 als Vorschlag im [Feature](../features/F-0005-intent-workflow.md) festgehalten und so umgesetzt; Leon entscheidet (Vorschlag, offen).
- Übergang: Die Ablage liegt seit [I-0003](I-0003-docs-layout.md) unter `docs/`; dort wird auch `leno.yaml` angelegt und die Commit-Prüfung eingerichtet.
- Versionsbindung je Repo (offen, siehe [ADR-0004](../adr/ADR-0004-intent-logic-in-cli.md)): Wie legt ein Repo fest, welche `leno`-Version prüft?
- Aus Leons Ideensammlung vom 2026-12-10 (Punkt 7) gehören hierher: `feature:` und `covers:` in Vorlage und Schema (T2; ausgewertet für den Fortschrittsbalken wird schon seit [I-0006](I-0006-work-progress.md)), Intent in einem Schritt anlegen (T3) und Skills auf `leno` statt Python umstellen (T7, für leno-setup zusammen mit [I-0004](I-0004-object-model.md) T11).
- Mehrere Ablagen: In diesem Repo gibt es seit [I-0003](I-0003-docs-layout.md) nur noch `docs/`; für andere Repos bleibt die Frage im Feature offen.
- Umgesetzt als Vorschlag, offen: `leno intent new` zweigt vom aktuellen Stand ab (nicht von `base_branch`) und lehnt ungesicherte Änderungen an bekannten Dateien ab; neue, noch nicht erfasste Dateien gehen mit. Wo Features gesucht werden, steht im [Feature](../features/F-0005-intent-workflow.md) (offene Fachfragen).
- T8: leno-guide hat Manifeste für Claude Code und Codex (Version 0.4.0, in beiden gleich, unabhängig von `leno_common.py`) und steht in beiden Marketplaces (`.claude-plugin/marketplace.json`, `.agents/plugins/marketplace.json`); Installation und Regel zum Erhöhen der Version im [README](../../leno-guide/README.md). Die Hooks finden `leno` wie der Mod auch in `$GOBIN`, `$GOPATH/bin` und `~/go/bin`; fehlt es, meldet nur der Sitzungsstart das in Repos mit `leno.yaml`, Schreiben bleibt still frei (Vorschlag, offen). Beobachtet wurden AC-06 und AC-09 in einer echten Sitzung noch nicht, weil das Plugin nicht in Leons Sitzung installiert wurde. Ob Codex die Hooks lädt und die Sperre dort greift, ist ungeprüft ([N-0004](../inbox/N-0004-pruefen-ob-codex-die-hooks-des-plugins.md)). Skills verlinken nur innerhalb des Plugins; Hintergrund aus diesem Repo nennen sie als „im Repo my-plugins: `pfad`“, die Verträge ordnet `leno-cli/references/contracts.md` zu.
- Vorgemerkt (Vorschlag, offen): ein portables `plugin.json` im Wurzelordner des Plugins (Agent Plugins 1.0, OpenAI-Felder unter `extensions["com.openai"]`) für neuere Codex-Versionen, zusätzlich zu `.codex-plugin/plugin.json`.
- Folgt: Python-Prüfung (`leno-setup/scripts/leno_check.py`, `leno_common.py`) samt Tests entfernen, sobald kein Repo sie mehr nutzt ([ADR-0004](../adr/ADR-0004-intent-logic-in-cli.md)); prüfen, ob Codex Hooks aus Plugins lädt.
