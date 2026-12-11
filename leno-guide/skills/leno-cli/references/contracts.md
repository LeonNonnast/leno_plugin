# Verträge der JSON-Ausgaben

Mit `--json` antwortet `leno` in einem festen Format; das Feld `format` der Ausgabe nennt den Vertrag. Gleiche Dateien ergeben Zeichen für Zeichen dieselbe Ausgabe. Die Felder liest der Agent aus der Ausgabe selbst, statt Markdown-Dateien auszuwerten. Diese Seite ordnet nur Vertrag und Befehl zu; die Beschreibung der Felder steht im Repo my-plugins unter `smr/contract/` und wird nur dort gepflegt.

| Vertrag | Befehl | Beschreibung im Repo my-plugins |
| --- | --- | --- |
| `leno.objects/2` | `leno objects --json` | `smr/contract/README.md` |
| `leno.overview/1` | `leno overview --json` | `smr/contract/README.md`, „Vertrag leno.overview/1“ |
| `leno.workspace/1` | `leno overview --workspace --json` | `smr/contract/README.md`, „Vertrag leno.workspace/1“ |
| `leno.files/1` | `leno files --json` | `smr/contract/files.md` |
| `leno.worktrees/1` | `leno worktrees --json` | `smr/contract/README.md`, „Vertrag leno.worktrees/1“ |
| `leno.changelog/1` | `leno changelog --json` | `smr/contract/README.md`, „Vertrag leno.changelog/1“ |
| `leno.workflows/1` | `leno workflows --json` | `smr/contract/workflows.md` |
| `leno.workflow-render/1` | `leno workflow render <name> --json` | `smr/contract/workflows.md` |
| `leno.skills/1` | `leno skills --json` | `smr/contract/workflows.md` |
| `leno.show/1` | `leno show <kennung> --json` | `smr/contract/README.md`, „Vertrag leno.show/1“ |
| `leno.phase/1` | `leno phase [kennung] --json` | `smr/contract/README.md`, „Vertrag leno.phase/1“ |
| `leno.adr-accept/1` | `leno adr accept <id> --json` | `smr/contract/README.md`, „Vertrag leno.adr-accept/1“ |
| `leno.note-next/1` | `leno note next --json` | `smr/contract/README.md`, „Vertrag leno.note-next/1“ |
| `leno.ask/1` | Eingabe von `leno ask <datei>` (Fragebogen) | `smr/contract/README.md`, „Vertrag leno.ask/1“ |
| `leno.ask.answers/1` | `leno ask <datei>` (Antworten auf stdout) | `smr/contract/README.md`, „Vertrag leno.ask.answers/1“ |

Die Formate von `leno validate`, `leno check`, `leno intent …` und `leno install`, `leno doctor`, `leno uninstall` (`leno.install/1`) beschreibt der Skill [leno-cli](../SKILL.md) direkt beim Befehl.
