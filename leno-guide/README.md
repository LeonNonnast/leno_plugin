# Leno Guide

Plugin für Haltung und Vorgehen: Agenten fragen erst nach Nutzen, Kern und kleinstem ersten Stand und arbeiten dann auf dem Weg Konzept → Feature → Intent → Task, mit jeder Information an genau einem Ort. Einstieg ist der Skill [leno-guide](skills/leno-guide/SKILL.md); Befehle stehen nur in [leno-cli](skills/leno-cli/SKILL.md).

## Inhalt

- `skills/`: Hauptskill `leno-guide` und die Blickwinkel-Skills, für Claude Code und Codex.
- `hooks/hooks.json`: Agenten-Hooks. Beim Sitzungsstart zeigt `leno` den Stand des Branches, vor jeder Dateiänderung prüft es, ob ein Intent aktiv ist ([intent-workflow](../docs/features/F-0005-intent-workflow.md)). `leno` kommt aus dem `PATH`, sonst aus `$GOBIN`, `$GOPATH/bin` oder `~/go/bin`. Fehlt es, meldet das nur der Sitzungsstart in einem Repo mit `leno.yaml`, Änderungen gehen still durch; bricht es ab, melden die Hooks das und lassen die Änderung durch.
- `workflows/`: Standard-Abläufe für Aufträge an Agenten ([Aufbau](workflows/README.md)).

## Voraussetzung

Die CLI `leno` im `PATH` ([cli/README.md](../cli/README.md)). Ohne `leno` wirken die Skills, Sitzungshinweis und Sperre fallen weg.

## Installation

Marketplace ist dieses Repo; `<repo>` ist der Pfad zum lokalen Klon (oder eine Git-URL).

Für beide Clients auf einmal: `leno install --from <repo>` zeigt, was es einrichten würde, `--yes` führt es aus; `leno doctor` zeigt den Stand ([leno-cli](skills/leno-cli/SKILL.md)). Von Hand:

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

Codex lädt laut seiner Doku dieselbe `hooks/hooks.json`, nachdem sie unter `/hooks` bestätigt wurde. Dann läuft der Sitzungshinweis; die Sperre vor dem Schreiben bleibt vermutlich stumm, weil Codex über `apply_patch` schreibt und dabei keinen `file_path` liefert (ungeprüft, [Prüfaufgabe](../docs/inbox/N-0004-pruefen-ob-codex-die-hooks-des-plugins.md)). Commit- und CI-Prüfung über `leno` greifen in beiden Fällen.

## Version

Die Version steht in `.claude-plugin/plugin.json` und `.codex-plugin/plugin.json` und ist in beiden gleich. Claude Code und Codex erkennen eine Aktualisierung an ihr: Vor jedem Merge, der Skills, Hooks oder Abläufe ändert, in beiden Manifesten erhöhen, die mittlere Stelle für Neues, die letzte für Korrekturen.
