# LeNo-Dateien anlegen

Vor einer Neuanlage die Inhaltszuordnung in `session-start.md`, Abschnitt „Eine Information, ein Ort“, anwenden. Eigene Projektvorlagen ebenfalls darauf prüfen; sie dürfen keine zweite Spezifikation, Statuspflege oder Befehlsanleitung verlangen. Die semantische Prüfung erfolgt im Review.

Neue LeNo-Dateien entstehen über `leno` aus der Vorlage ihres Typs und werden dann fachlich ausgefüllt. Die Vorlagen für Konzept, Feature, Intent und ADR sind in `leno` eingebettet ([ADR-0005](../../../../docs/adr/ADR-0005-templates-in-cli.md)). Aufrufe, Optionen und Ablageorte stehen nur im Skill [leno-cli](../../leno-cli/SKILL.md).

## Projektüberschreibung

Optionale Ergänzungen in der vorhandenen `leno.yaml`; ohne diese Einträge gelten die Standards:

```yaml
concept: CONCEPT.md
features_dir: docs/features
adr_dir: docs/decisions
intents_dir: docs/intents
files:
  values:
    project: Mein Projekt
    team: Plattform
  concept:
    template: .leno/templates/concept.md
    values:
      audience: Betriebsteam
```

Die Konfiguration nutzt eine YAML-Teilmenge: eingerückte Schlüssel/Wert-Maps, Skalare und Listen; keine YAML-Anker, Tags, Blocktexte oder Flow-Maps. Vorlageninhalt steht in Dateien, nicht inline in YAML. Konfigurations- und Vorlagenpfade sind relativ zur Projektwurzel und müssen im Projekt bleiben. Es wird keine Konfiguration automatisch angelegt oder verändert.

Jeder Typ unter `files` (`concept`, `feature`, `intent`, `adr`) unterstützt `template` und `values`. Eine eigene Vorlage ersetzt die eingebettete vollständig, auch als Schema der Prüfung; ohne `template` gilt die eingebettete. Die Ablage wird über die obersten Pfadschlüssel konfiguriert, damit Anlegen, Auslesen und Commit-Prüfung dieselben Orte verwenden.

## Vorlagenwerte

Eigene Vorlagen verwenden `{{name}}`, beispielsweise:

```markdown
# {{title}}

Projekt: {{project}} · Team: {{team}} · Stand: {{date}}
```

Standardwerte: `project` (Projektordnername), `date` (aktuelles Datum). Reihenfolge der Überschreibungen: Standardwerte → `files.values` → `files.<typ>.values` → Werte beim Aufruf.

Die Identität der Datei kommt nur aus dem Aufruf: `title`, `id`, `slug`, `type`; für YAML-Titel gibt es `title_yaml` (inklusive Anführungszeichen). Diese Werte lassen sich nicht über YAML verändern. Fehlende `{{werte}}`, ungültige Konfiguration und fehlende Vorlagen brechen vor der Dateierstellung ab. Fachliche Platzhalter wie `[Problem beschreiben]` bleiben absichtlich zum Ausfüllen stehen. Eigene Intent-Vorlagen müssen gültiges Intent-Frontmatter liefern und mit `status: planned` beginnen.

Vorhandene Dateien und doppelte IDs werden abgewiesen; es gibt keinen Überschreibmodus. Das Anlegen garantiert keine inhaltliche Qualität.
