# Leno Guide

Plugin für Haltung und Vorgehen: Agenten fragen erst nach Nutzen, Kern und kleinstem ersten Stand und arbeiten dann auf dem Weg Konzept → Feature → Intent → Task, mit jeder Information an genau einem Ort. Einstieg ist der Skill [leno-guide](skills/leno-guide/SKILL.md); Befehle stehen nur in [leno-cli](skills/leno-cli/SKILL.md).

## Inhalt

- `skills/`: Hauptskill `leno-guide` und die Blickwinkel-Skills, für Claude Code und Codex.
- `hooks/hooks.json`: Agenten-Hooks für Claude Code. Beim Sitzungsstart zeigt `leno` den Stand des Branches, vor jeder Dateiänderung prüft es, ob ein Intent aktiv ist ([intent-workflow](../docs/features/F-0005-intent-workflow.md)). Fehlt `leno` oder bricht es ab, melden die Hooks das und lassen die Änderung durch.
- `workflows/`: Standard-Abläufe für Aufträge an Agenten ([Aufbau](workflows/README.md)).

## Voraussetzung

Die CLI `leno` im `PATH` ([cli/README.md](../cli/README.md)). Ohne `leno` wirken die Skills, Sitzungshinweis und Sperre fallen weg.

## Installation

Marketplace ist dieses Repo; `<repo>` ist der Pfad zum lokalen Klon (oder eine Git-URL).

Claude Code:

```bash
claude plugin marketplace add <repo>
claude plugin install leno-guide@my-plugins
```

Codex (Marketplace aus `.agents/plugins/marketplace.json`):

```bash
codex plugin marketplace add <repo>
codex plugin add leno-guide@my-plugins
```

Codex lädt nur die Skills; ob es Hooks aus Plugins lädt, ist ungeprüft. Commit- und CI-Prüfung über `leno` greifen in beiden Fällen.
