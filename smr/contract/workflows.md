# Verträge leno.workflows/1, leno.workflow-render/1, leno.skills/1

Der Reiter „Abläufe“ im Mod zeigt die Ausgaben von `leno workflows --json` und `leno skills --json` und lässt den Prompt von `leno workflow render … --json` zusammensetzen. Was gezeigt wird und warum, beschreibt das Feature [Workflow-Builder](../../docs/features/F-0015-workflow-builder.md); Aufbau einer Vorlage: [Leno Guide](../../leno-guide/workflows/README.md). Hier steht nur die Form der Ausgaben. Eine unbekannte Fassung (`format`) ergibt im Mod einen Hinweis statt Daten.

## leno.workflows/1

| Feld | Inhalt |
| --- | --- |
| `format` | `leno.workflows/1` |
| `workflows[]` | alle Abläufe, siehe unten; nach `order` aus der Vorlage, dann nach Name |
| `findings[]` | Meldungen zu fehlerhaften repo-eigenen Abläufen und zu `workflows_dir`: `path`, `line`, `kind` (`error`, `hint`), `message` |
| `dir` | Ordner der repo-eigenen Abläufe (`workflows_dir` aus `leno.yaml`, sonst `docs/workflows`) |

Jeder Ablauf hat:

| Feld | Inhalt |
| --- | --- |
| `name`, `title`, `description` | Name (Dateiname ohne `.md`), Titel und kurze Beschreibung |
| `origin`, `path`, `replaces` | `leno-guide` oder `repo`; Pfad der Vorlage (beim Standard unter `leno-guide/workflows/`); `replaces`: ein repo-eigener ersetzt den Standard gleichen Namens |
| `implements`, `release` | setzt etwas um (Abschluss-Standard, „fertig“-Leitplanke); `release` nur beim Ablauf `release`, dem einzigen, der auf den Basis-Branch führt |
| `fields[]` | `name`, `label`, `kind`, `step`, `required`, `multiple`, `default`, `options[]` (`value`, `label`), `hint` |
| `skills[]`, `objects[]` | Vorauswahl: Namen von Skills und Dateien relativ zum Repo |

Bei `feature`, `intent`, `task` und `note` füllt `leno` `options` aus den Objekten des Repos: alle Features, offene Intents (nicht `done`, nicht `cancelled`), offene Tasks offener Intents (`I-0013/T2`), neue Einträge im Eingang (Status `neu`, [inbox](../../docs/features/F-0013-inbox.md)). Ohne Möglichkeiten sagt `hint` warum. Bei `execution` sind es `self` und `subagents`.

## leno.workflow-render/1

| Feld | Inhalt |
| --- | --- |
| `format` | `leno.workflow-render/1` |
| `name` | Name des Ablaufs |
| `prompt` | der fertige Prompt mit Zeilenumbrüchen, endet mit einem Zeilenumbruch; gleiche Eingaben und gleicher Stand des Repos ergeben Zeichen für Zeichen denselben Text |
| `notes[]` | Hinweise für die Vorschau, nicht Teil des Prompts: nicht installierter Skill, fehlende Datei, `develop:` nennt einen Branch, den es nicht gibt |

Ein unbekannter oder doppelter Schlüssel, ein fehlendes Pflichtfeld, ein unbekannter Ablauf oder ein Wert außerhalb der Möglichkeiten ergibt Exit 1 und eine Meldung auf stderr (`leno workflow render: …`), keinen Prompt.

## leno.skills/1

| Feld | Inhalt |
| --- | --- |
| `format` | `leno.skills/1` |
| `skills[]` | `name`, `description`, `origin` (`repo` für `.agents/skills`, `plugin` für einen Ordner `skills/` im Repo bis drei Ebenen tief, `installed` für ein installiertes Plugin von Claude Code), `plugin` (Name, leer bei `repo`), `path` (relativ zum Repo, bei `installed` absolut) |

Installierte Plugins liest `leno` aus `installed_plugins.json` unter `CLAUDE_CONFIG_DIR` bzw. `~/.claude/plugins/` (Vorschlag, offen). Die Ausgabe hängt deshalb vom Rechner ab.
