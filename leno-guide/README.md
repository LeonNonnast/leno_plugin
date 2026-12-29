# Leno Guide

Plugin für Haltung und Vorgehen: Agenten fragen erst nach Nutzen, Kern und kleinstem ersten Stand und arbeiten dann auf dem Weg Konzept → Feature → Intent → Task, mit jeder Information an genau einem Ort. Einstieg ist der Skill [leno-guide](skills/leno-guide/SKILL.md); Befehle stehen nur in [leno-cli](skills/leno-cli/SKILL.md).

## Inhalt

- `skills/`: Hauptskill `leno-guide` und die Blickwinkel-Skills, für Claude Code und Codex; dazu technische Skills mit allgemeinem Wissen: `agent-runtime-copilot-sdk` (Agent-Laufzeit einbetten), `agent-ui-protocols` (AG-UI, A2UI), `claude-connector-listing` (MCP-Server als Connector im Claude-Verzeichnis einreichen), `alexa-plus-mcp` (MCP-Server als Add-on an Alexa+ anbinden), `claude-widgets` (MCP-Server für Claude-Widgets auf dem Home-Bildschirm vorbereiten) `mcp-public-docs` (öffentliche Seiten eines MCP-Servers für Claude, ChatGPT und Alexa+: Doku, Datenschutzerklärung, Nutzungsbedingungen, Support), `admin-view` (Admin-Sicht nach den Fragen bauen, die sie beantworten soll, mit Feedback der Nutzer), `healthz-live-commit` (`/healthz` mit Version und Live-Commit, sichtbar auch in `serverInfo.version` und auf den Seiten des Dienstes), `clean-code` (wartbarer Code und sicheres Refactoring ohne Verhaltensänderung), `docs-as-skills` (Architektur und Erweiterungspunkte eines Repos als Skills dokumentieren), `llm-evals` (Evals für eine Anwendung mit LLM: Fehleranalyse, Prüfungen, Testfälle, CI und Betrieb), `llm-judge` (ein LLM als Prüfer bauen und gegen menschliche Urteile abgleichen) und `component-spec` (je UI-Komponente eine Spezifikation, aus der Mensch und Agent sie bauen können); dazu die [Checkliste MUST / SHOULD / COULD](skills/leno-guide/references/checklist.md), die zusammenfasst, was die Skills verlangen; dazu Verweis-Skills auf die Skills von Robin-Manuel Thiel: `ci-optimization`, `setup-agent-environment` und `youtube-transcript-downloader`, geladen von einem festgehaltenen Commit des Upstream-Repos ([Verweis-Skills](skills/leno-guide/references/external-skills.md)).
- `hooks/hooks.json`: Agenten-Hooks. Beim Sitzungsstart zeigt `leno` den Stand des Branches, vor jeder Dateiänderung prüft es, ob ein Intent aktiv ist ([intent-workflow](../docs/features/F-0005-intent-workflow.md)). `leno` kommt aus dem `PATH`, sonst aus `$GOBIN`, `$GOPATH/bin` oder `~/go/bin`. Fehlt es, meldet das nur der Sitzungsstart in einem Repo mit `leno.yaml`, Änderungen gehen still durch; bricht es ab, melden die Hooks das und lassen die Änderung durch.
- `workflows/`: Standard-Abläufe für Aufträge an Agenten ([Aufbau](workflows/README.md)).

## Voraussetzung und Installation

Die CLI `leno` im `PATH`; ohne `leno` wirken die Skills, Sitzungshinweis und Sperre fallen weg. Einrichten, aktualisieren und entfernen samt `leno` selbst, auch von Hand: [README im Stamm](../README.md).

Codex lädt laut seiner Doku dieselbe `hooks/hooks.json`, nachdem sie unter `/hooks` bestätigt wurde. Dann läuft der Sitzungshinweis; die Sperre vor dem Schreiben bleibt vermutlich stumm, weil Codex über `apply_patch` schreibt und dabei keinen `file_path` liefert (ungeprüft, [Prüfaufgabe](../docs/inbox/N-0004-pruefen-ob-codex-die-hooks-des-plugins.md)). Commit- und CI-Prüfung über `leno` greifen in beiden Fällen.

## Version

Die Version steht in `.claude-plugin/plugin.json` und `.codex-plugin/plugin.json` und ist in beiden gleich. Codex holt sich nur bei geänderter Version eine neue Kopie, `leno install` und `leno doctor` erkennen eine Aktualisierung an ihr (Claude Code liest das Plugin direkt aus dem Klon): Vor jedem Merge, der Skills, Hooks oder Abläufe ändert, in beiden Manifesten erhöhen, die mittlere Stelle für Neues, die letzte für Korrekturen.
