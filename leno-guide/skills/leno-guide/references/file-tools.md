# LeNo-Dateiwerkzeuge

Vor einer Neuanlage die Inhaltszuordnung in `session-start.md`, Abschnitt „Eine Information, ein Ort“, anwenden. Eigene Projektvorlagen ebenfalls darauf prüfen; sie dürfen keine zweite Spezifikation, Statuspflege oder Befehlsanleitung verlangen. Die semantische Prüfung erfolgt im Review.

Neue LeNo-Dateien mit dem gemeinsamen Werkzeug `leno-guide/scripts/create.py <typ>` erstellen und dann fachlich ausfüllen. Die Anlage ist deterministisch: Projektkonfiguration lesen, Vorlage auswählen, Werte einsetzen und neue Datei exklusiv schreiben. Ein erfolgreicher Aufruf gibt JSON mit `path`, `kind` und `template` aus; Fehler liefern Exitcode 1. Das Werkzeug benötigt Python ab 3.9 und keine zusätzlichen Pakete.

## Aufrufe und Standardpfade

Die Skriptpfade beziehen sich auf das Plugin. Aus der Projektwurzel mit absolutem Skriptpfad aufrufen; `--root <Projektpfad>` wählt explizit ein Projekt. Ohne `--root` gilt die Git-Wurzel, außerhalb von Git das aktuelle Arbeitsverzeichnis.

| Datei | Typ | Optionen | Standardziel | Pfadschlüssel in leno.yaml |
|---|---|---|---|---|
| Konzept | concept | `--title "Projekt"` | CONCEPT.md | concept |
| Feature | feature | `--title "Export"` | docs/features/export.md | features_dir |
| TRD | trd | `--id TRD-0001 --title "Export"` | docs/trd/TRD-0001-export.md | trd_dir |
| ADR | adr | `--id ADR-0001 --title "Datenbank"` | docs/adr/ADR-0001-datenbank.md | adr_dir |
| Intent | intent | `--id I-0001 --title "Export" --type feature` | docs/intents/I-0001-export.md | intents_dir |
| README | readme | – | README.md | readme |
| Agentenorientierung | agents | – | AGENTS.md | agents |
| Changelog | changelog | – | CHANGELOG.md | changelog |

Bei Titel-basierten Dateinamen überschreibt `--slug export` den abgeleiteten Namen. IDs sind explizit, mindestens vierstellig und dürfen in der jeweiligen Ablage noch nicht existieren. Für Intents vorher die nächste freie ID mit `leno-setup/scripts/leno_check.py next-id` bestimmen (im eingerichteten Projekt: `.leno/leno_check.py next-id`). Die Dateierstellung legt keinen Branch an und verändert keine Git-Einstellungen.

Alle Typen werden über dasselbe Skript aufgerufen. Die fachlichen Vorlagen bleiben beim jeweiligen Skill.

**Stand in diesem Plugin:** Derzeit bringen `concept` (Skill `leno-problem-value`), `feature` (Skill `leno-core-function`) und `intent` (Skill `leno-intent`) eine Vorlage mit. Die übrigen Vorlagen folgen mit ihren Skills. Bis dahin bricht `create.py` für diese Typen mit einer Meldung ab, ohne eine Datei anzulegen; eine eigene Projektvorlage über `files.<typ>.template` in `leno.yaml` funktioniert bereits.

## Projektüberschreibung

Optionale Ergänzungen in der vorhandenen `leno.yaml`; ohne diese Einträge gelten die Standards:

```yaml
concept: CONCEPT.md
features_dir: docs/features
adr_dir: docs/decisions
trd_dir: docs/design
intents_dir: docs/intents
readme: README.md
agents: CLAUDE.md
changelog: CHANGELOG.md
files:
  values:
    project: Mein Projekt
    team: Plattform
  concept:
    template: .leno/templates/concept.md
    values:
      audience: Betriebsteam
  trd:
    template: .leno/templates/trd.md
```

Die Konfiguration nutzt die YAML-Teilmenge aus leno_common.py: eingerückte Schlüssel/Wert-Maps, Skalare und Listen; keine YAML-Anker, Tags, Blocktexte oder Flow-Maps. Vorlageninhalt steht in Dateien, nicht inline in YAML. Konfigurations- und Vorlagenpfade sind relativ zur Projektwurzel und müssen im Projekt bleiben. Es wird keine Konfiguration automatisch angelegt oder verändert.

Jeder Dateityp unter `files` unterstützt `template` und `values`. Eine eigene Vorlage ersetzt die mitgelieferte vollständig; ohne `template` bleibt die Standardvorlage aktiv. Die Ablage wird über die obersten Pfadschlüssel konfiguriert, damit Generator und Commit-Prüfung dieselben Orte verwenden.

## Vorlagenwerte

Eigene Vorlagen verwenden `{{name}}`, beispielsweise:

```markdown
# {{title}}

Projekt: {{project}} · Team: {{team}} · Stand: {{date}}
```

Standardwerte: `project` (Projektordnername), `date` (aktuelles Datum). Reihenfolge der Überschreibungen: Standardwerte → `files.values` → `files.<typ>.values` → `--set name=wert`.

Die Identität der Datei kommt aus den CLI-Argumenten: `title`, `id`, `slug`, `type`; für YAML-Titel gibt es `title_yaml` (inklusive Anführungszeichen). Diese Werte lassen sich nicht per `--set` oder YAML verändern. Für Konzept und andere einzelne Dateien ist `--title` optional und verwendet sonst `project` aus YAML bzw. den Projektordnernamen. Titel für Feature, ADR, TRD und Intent müssen explizit übergeben werden. `--type` betrifft den Intent und unterstützt feature, bugfix, refactoring, docs und patch.

Fehlende `{{werte}}`, ungültige Konfiguration und fehlende Vorlagen brechen vor der Dateierstellung ab. Fachliche Platzhalter wie `[Problem beschreiben]` bleiben absichtlich zum Ausfüllen stehen. Eigene Intent-Vorlagen müssen gültiges Intent-Frontmatter liefern, die übergebene ID und den Typ übernehmen und mit `status: planned` beginnen.

Vorhandene Dateien und doppelte IDs werden abgewiesen; es gibt keinen Überschreibmodus. Die Werkzeuge garantieren keine inhaltliche Qualität und erzwingen nicht, dass ein Agent sie verwendet. Der Startkontext schreibt ihre Nutzung für neue LeNo-Dateien vor; eine technische Sperre anderer Schreibwerkzeuge ist nicht eingerichtet.
