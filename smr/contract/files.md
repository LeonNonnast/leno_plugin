# Vertrag leno.files/1

Der Reiter „Dateien“ im Mod zeigt die Ausgabe von `leno files --json`. Was gezeigt wird und warum, beschreibt das Feature [Geänderte Dateien live](../../docs/features/F-0003-files-view.md); hier steht nur die Form der Ausgabe. Quelle ist allein `git status` des Repos.

Gleicher Stand ergibt Zeichen für Zeichen dieselbe Ausgabe: Pfade relativ zum Repo mit `/`, nach Pfad sortiert, keine Zeitstempel.

## Aufbau

| Feld | Inhalt |
| --- | --- |
| `format` | `leno.files/1`. Eine neue Fassung bekommt eine neue Nummer; ein Client, der sie nicht kennt, zeigt einen Hinweis statt Daten. |
| `isRepo` | `false`, wenn der Ordner in keinem Git-Repo liegt; dann ist die Liste leer. |
| `count` | Gesamtzahl der geänderten Dateien, auch wenn `files` gekürzt ist |
| `files[]` | `path`, `change` und bei Umbenennungen `from` (alter Pfad); mit `--limit <n>` höchstens `n` Einträge |

`change` misst am letzten Commit, egal ob gestaged oder nicht; jede Datei erscheint einmal:

| `change` | Bedeutung | Zeichen im Mod (Vorschlag, offen) |
| --- | --- | --- |
| `added` | neu, auch noch nicht von Git verfolgt; Kopien | `+` |
| `modified` | geändert, auch gestaged und danach weiter geändert, Konflikte | `M` |
| `deleted` | gelöscht | `−` |
| `renamed` | umbenannt, mit `from` | `R` |

Was `.gitignore` ausschließt, fehlt. Neue Ordner erscheinen als einzelne Dateien (Vorschlag, offen; siehe Feature). Ein verschachteltes Git-Repo oder nicht eingechecktes Submodul erscheint als ein Eintrag `added`, dessen Pfad mit `/` endet; der Mod macht ihn nicht klickbar.

## Fehler

Fehlt `git` oder bricht `git status` ab, endet `leno files` mit Exit 1 und einer Meldung auf stderr. Der Mod zeigt dann die Meldung und behält die letzte Liste als veraltet markiert. Für Pfade und Texte gilt dasselbe wie bei [leno.objects/1](README.md#was-die-oberflächen-absichern).
