# Datenvertrag der Projektübersicht (Entwurf)

Mod und VS-Code-Ansicht zeigen dieselben Objekte. Sie lesen keine Markdown-Dateien selbst, sondern nur diese Ausgabe. Liefern soll sie künftig `leno objects --json` ([I-0004](../../docs/intents/I-0004-object-model.md)); dort wird dieser Entwurf durch den Vertrag `leno.objects/1` ersetzt. Bis dahin liegt eine Vorschau aus den Dateien dieses Repos in [objects.preview.json](objects.preview.json). Beide Oberflächen weisen sichtbar darauf hin, sobald `isPreview` gesetzt ist; aus der Vorschau-Datei gelesene Daten gelten immer als Vorschau.

Was erkannt und ausgelesen wird, beschreibt das Feature [Objektmodell und Befehle der CLI](../../docs/features/object-model.md). Hier steht nur die Form der Ausgabe. Sie ist ein Entwurf, die Felder sind noch offen.

## Aufbau

| Feld | Inhalt |
| --- | --- |
| `format` | Kennung des Formats, derzeit `leno-objects/0` |
| `isPreview` | `true`, solange die Daten aus der Vorschau stammen |
| `counts` | Anzahl je Typ (`concept`, `feature`, `adr`, `intent`) und `findings` |
| `objects[]` | die Objekte, siehe unten |
| `findings[]` | Prüfmeldungen: `path`, `line` (oder `null`), `kind` (`hint` oder `error`), `message` |

Jedes Objekt hat `type`, `id`, `title`, `path` (relativ zum Repo) und `line`. Dazu je Typ:

| Typ | Weitere Felder |
| --- | --- |
| `concept` | `summary` (Ziel in einem Satz), `sections[]` mit `name` und `line` |
| `feature` | `summary` (erster Satz von „Verhalten und Nutzen“), `criteria[]` mit `id`, `line`, `text`, `isProposal`; `progress` mit `covered`, `total`, `isKnown`; `intents[]` (offene Intents: geplant, in Arbeit oder in Prüfung) |
| `adr` | `status` (Wortlaut aus der Datei, z. B. `angenommen`) |
| `intent` | `status`, `tasks[]` mit `id`, `title`, `status`, `line`; `feature` (Pfad oder `null`) |

Offene Arbeit heißt in beiden Oberflächen: Intents mit Status `planned`, `in_progress` oder `review`. Die Statuszeile nennt nur, was in Arbeit oder Prüfung ist.

## Was die Oberflächen absichern

- Pfade werden nur als Klickziel genutzt, wenn sie relativ sind: ohne `..`, ohne führendes `/`, `\` oder `~`, ohne Laufwerk oder Doppelpunkt, ohne Leerraum und Steuerzeichen. Sonst erscheint der Eintrag ohne Klickziel. VS Code prüft zusätzlich, dass der aufgelöste Pfad unter der Repo-Wurzel liegt.
- Texte werden ohne Steuerzeichen und auf eine Zeile zusammengezogen angezeigt; Zeilennummern gelten nur als ganze Zahl ab 1.
- Fehlt `leno` oder kennt es `objects` noch nicht (Exit-Code 2), gilt die Vorschau. Endet `leno` mit einem anderen Fehler, braucht es zu lange, ist die Ausgabe zu groß oder nicht lesbar, steht „leno hat keine lesbare Übersicht geliefert“ da – nicht still die Vorschau.

`progress.isKnown` ist `false`, solange Tasks noch nicht angeben, welche Akzeptanzkriterien sie abdecken ([intent-workflow](../../docs/features/intent-workflow.md), AC-05).

## Vorschau neu erzeugen

Übergangswerkzeug bis `leno objects --json`, danach wird es gelöscht:

```sh
python3 smr/contract/gen_preview.py           # neu schreiben
python3 smr/contract/gen_preview.py --check   # Exit 1, wenn die Vorschau veraltet ist
```

Intents liest das Skript über `leno_common.parse_intent`. Der Test `smr/contract/tests/test_preview.py` schlägt fehl, sobald die Vorschau nicht mehr zu den Dateien passt.
