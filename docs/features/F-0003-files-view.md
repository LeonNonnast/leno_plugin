---
id: F-0003
---
# Feature: Geänderte Dateien live

## Verhalten und Nutzen
Als jemand, der einem Agenten bei der Arbeit zusieht, sehe ich im Reiter „Dateien“ sofort, welche Dateien er gerade anlegt, ändert, löscht oder umbenennt. So bleibt nachvollziehbar, was der Agent tut, ohne den Editor zu öffnen. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktion „Zeigen“, Frage „Was läuft gerade?“.

## Umfang und Grenzen
- Quelle ist `git status` des Repos; `leno files --json` liefert die Liste.
- Jede Zeile zeigt ein Zeichen und den Pfad: `+` neu, `M` geändert, `−` gelöscht, `R` umbenannt (mit altem und neuem Pfad). Die Zeichen sind ein Vorschlag, offen.
- Eine Zeile, die sich gerade geändert hat, leuchtet kurz auf (etwa zwei Sekunden; Vorschlag, offen).
- Die Liste lädt neu, nachdem der Agent eine Datei geschrieben hat (Hook nach Edit und Write) und nach jeder Antwort.
- Ein Klick legt einen Verweis auf die Datei ins Eingabefeld.

Nicht dazu gehören: Inhalt der Änderungen (Diff), Dateien außerhalb des Repos, Änderungen über die Shell zwischen zwei Antworten in Echtzeit.

## Akzeptanzkriterien
- AC-01: Der Reiter „Dateien“ zeigt alle geänderten Dateien des Repos mit einem Zeichen für neu, geändert, gelöscht oder umbenannt.
- AC-02: Nachdem der Agent eine Datei geschrieben hat, erscheint sie in der Liste, ohne dass ich etwas tue.
- AC-03: Nach jeder Antwort des Agenten ist die Liste auf dem Stand von `git status`.
- AC-04: Eine neu hinzugekommene oder geänderte Zeile leuchtet kurz auf.
- AC-05: `leno files --json` liefert dieselbe Liste maschinenlesbar.
- AC-06: Ein Klick auf eine Zeile legt einen Verweis auf die Datei ins Eingabefeld.

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| Keine Änderungen | Hinweis „keine Änderungen“ |
| Sehr viele Dateien | Liste gekürzt mit Anzahl der übrigen; Kennzahl zeigt die Gesamtzahl |
| Datei durch `.gitignore` ausgeschlossen | erscheint nicht |
| Kein Git-Repo | Hinweis statt Fehler |
| Datei gestaged und danach weiter geändert | erscheint einmal als geändert |
| Mehrere Schreibvorgänge kurz hintereinander | eine Aktualisierung, jede betroffene Zeile leuchtet |
| `git` fehlt oder hängt | Meldung, letzte Liste bleibt sichtbar und als veraltet markiert |

## Verweise und offene Fachfragen
- Arbeitsstand: [I-0008](../intents/I-0008-files-view.md); baut auf [object-model](F-0007-object-model.md) auf (Vertrag und Aufruf).
- Offen: Gehören untracked Ordner als ein Eintrag oder als einzelne Dateien in die Liste? Umgesetzt sind einzelne Dateien (Vorschlag, offen).
