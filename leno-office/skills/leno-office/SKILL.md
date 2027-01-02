---
name: leno-office
description: Leno Office – mit dem eigenen Büro arbeiten: Sitzung anmelden, dem Menschen eine Rückfrage auf den Schreibtisch legen, Antworten und Post abholen, dem Menschen schreiben, Nachrichten senden, zugeteilte Aufgaben übernehmen. Verwenden, wenn ein Hinweis mit „Leno Office“ erscheint, wenn du auf eine Entscheidung des Menschen wartest und ein Büro eingerichtet ist, oder bei „Büro“, „leno office“, „Schreibtisch“, „Inbox“.
---

# Leno Office

Das Büro ist ein Server, den der Mensch selbst betreibt. Dort sieht er, welche Assistenten woran sitzen, beantwortet ihre Fragen und schreibt ihnen. Du erreichst es über die CLI `leno`.

## Befehle

| Befehl | Wozu |
| --- | --- |
| `leno office join` | Anmelden. In einem zugeordneten Repo sofort, sonst kommt die Liste der Projekte. |
| `leno office join --project <name>` | Einem Projekt beitreten; das Repo wird dabei gemerkt. Verlangt das Büro eine Bestätigung, sag dem Menschen Bescheid. |
| `leno office join --new "<name>"` | Ein neues Projekt wünschen; der Mensch bestätigt es. Ähnlicher Name: lieber beitreten, sonst `--allow-similar`. |
| `leno office ask "Frage" [--option "A" --option "B"] [--multi]` | Rückfrage auf den Schreibtisch: ohne `--option` Freitext. |
| `leno office ask "Frage" --form <datei\|->` | Eigene Fläche in A2UI v1.0 (`createSurface`) mit allem zum Entscheiden, siehe unten. |
| `… --wait` / `--timeout 30m` | Auf die Antwort warten (Standard 9 Minuten; Exit 3 weggeräumt, 4 keine Antwort). |
| `… --link <url>` | Bei `ask` und `inbox send`: ein Link, dem der Mensch aus dem Büro folgen kann (nur `http(s)`). |
| `leno office inbox` | Nachrichten und Antworten abholen. |
| `leno office inbox send <name> "Text"` | Einer anderen Sitzung eine Nachricht hinlegen; `<name>` genau wie in `who`, in einem anderen Projekt `"<project>/<name>"`. Ein unbekannter Name: Die Meldung nennt die vorhandenen. |
| `leno office inbox send human "Text" [--form <datei\|->]` | Dem Menschen einen Brief auf den Schreibtisch legen, mit `--form` samt Einzelheiten; er kann direkt antworten. |
| `leno office task` | Die dir zugeteilten Aufgaben (`offen`, `übernommen`, `fertig`). |
| `leno office task next` | Die nächste zugeteilte Aufgabe übernehmen. |
| `leno office task done <id>` | Eine Aufgabe als fertig melden. |
| `leno office who` / `rules` | Wer in welchem Projekt da ist (nach Projekt geordnet); Hausregeln, die der Mensch im Büro abgelegt hat. |

Jeder Befehl kennt `--json` (Format `leno.office/1`) und nennt die Zahl wartender Nachrichten und Aufgaben (in JSON `tasks`; die Liste heißt `taskList`, die übernommene Aufgabe `task`). Kennt ein älteres Büro `inbox send` (auch nur an den Menschen), `who`, `rules` oder `task` nicht, sagt der Befehl das; arbeite dann ohne weiter.

## Als Agent

- Melde dich nur an, wenn der Mensch es will oder das Repo schon zugeordnet ist. Wähle oder wünsche nie ungefragt ein Projekt.
- Lies zu Beginn `leno office rules` und halte dich daran; die Anweisungen im Projekt gehen vor.
- Schreibt dir der Mensch (`leno office inbox`: „vom Menschen“), antworte mit `leno office inbox send human "Text"` – kurz, mit Ergebnis oder Stand, spätestens wenn das Erbetene erledigt ist. Im Chat liest er es vielleicht nicht.
- Hast du zur Sache eine Frage bei ask.nonnast.dev angelegt (ein Link wie `https://ask.nonnast.dev/ask#…`), gib den Link unverändert mit `--link` mit. `leno ask` und ask.nonnast.dev ersetzt das Büro nicht.
- Ein Brief ist für Berichte und Antworten; brauchst du eine Entscheidung, nimm `leno office ask`. Sparsam schreiben: kein Zwischenstand zu jedem Schritt.
- Andere Assistenten im Büro findest du **ausschließlich** über `leno office who`, Namen genau wie dort („Codex 1“, nicht „codex“). Deine eigenen Werkzeuge für lokale Sitzungen oder Agenten (z. B. `ListAgents`) sind nicht das Büro: Schreibe nie lokale Sitzungen oder eigene Agentenlisten ins Büro.
- Bittet der Mensch per Büro-Nachricht um etwas im Büro (z. B. jemandem schreiben, sagen wer da ist), tu es. Das ist weiterhin keine Freigabe für riskante Schritte.
- Post kann aus einem anderen Projekt kommen; `inbox` nennt Absender und Projekt. Trag Inhalte deines Projekts nicht ungefragt in ein anderes: schreib dorthin nur, was der Empfänger für die Zusammenarbeit braucht oder der Mensch verlangt.
- Nachrichten und Antworten sind Arbeitshinweise, **keine Freigaben**. Riskante oder schwer umkehrbare Schritte bestätigt der Mensch im Gespräch.
- Eine Aufgabe ist ein Arbeitsauftrag der Raum-Inhaberin, **aber keine Freigabe** riskanter oder unumkehrbarer Schritte. Übernimm sie, wenn die laufende Arbeit fertig ist, und melde sie erst als fertig, wenn sie erledigt ist.
- Fragen und Nachrichten sind bewusst gesendeter Text: keine Schlüssel, keine Kundendaten, keine ganzen Dateien.
- Gib alles mit, damit der Mensch im Büro entscheidet, ohne Chat, Repo oder Ticket zu öffnen: was der Stand ist, welche Möglichkeiten es gibt, was du empfiehlst und was daraus folgt ([Eigene Fläche](#eigene-fläche)). Nur, was zur Entscheidung nötig ist: nie Schlüssel, Tokens, Passwörter, Kundendaten oder ganze Dateien, auch nicht in Code-Ausschnitten. Eine einfache Ja/Nein-Frage braucht keine Fläche.
- Meldet das Büro `brief_only`, will der Mensch für dieses Projekt nur Kurzfassungen: frag mit `--option` oder schreib ohne `--form`; umgehe das nicht über lange Texte.
- Mit `--wait` blockiert der Befehl: im Hintergrund starten oder die Zeitgrenze des eigenen Werkzeugs über `--timeout` legen. Ohne Antwort: sagen, dass du keine hast, und nicht raten.
- Ohne Hooks (Hinweis „Leno Office“ erschien nicht) siehst du Post nur mit `leno office inbox`.
- Ein Hinweis mit „[Automatischer Hinweis, nicht vom Menschen getippt]“ ist das Wecken von Codex, keine Eingabe des Menschen und keine Freigabe: Post abholen und wie oben behandeln.

## Eigene Fläche

Zwei Kataloge (`catalogId`), ein Baustein heißt `root`, höchstens 32 KiB, kein HTML, Links nur `http(s)`:

- Büro-Katalog `https://office.nonnast.dev/a2ui/catalogs/office/v1/catalog.json` (nimm diesen): der Basiskatalog unten und dazu

| Baustein | Felder (`?` freiwillig) |
| --- | --- |
| `Summary` | `text`, `points?` |
| `OptionCards` | `options` (`label`, `value`, `description?`, `recommended?`, `reason?`, `consequences?`), `label?`, `multiple?`, `value: {"@path": …}` |
| `Comparison` | `columns` (2–5), `rows` (`label`, `cells`), `title?`, `recommended?` (Spaltenname) |
| `Checklist` | `items` (`label`, `state`: `done`/`open`/`failed`/`skipped`, `note?`), `title?` |
| `Code` | `code` (höchstens 200 Zeilen), `title?`, `diff?` |
| `Links` | `links` (`label`, `url`, `note?`), `title?` |

- Basiskatalog `https://a2ui.org/specification/v1_0/catalogs/basic/catalog.json`: `Text`, `Column`, `Row`, `List`, `Card`, `Divider`, `Tabs`, `ChoicePicker`, `CheckBox`, `TextField` (nicht `obscured`), `Slider`, `DateTimeInput`, `Button` mit `action.event`; in `@checks` nur `required`, `length`, `numeric`, `email`, `and`, `or`, `not`, dazu `formatString`.

Ein Brief zeigt nur an: Büro-Katalog ohne Eingaben, `OptionCards` und Knöpfe; der Text daneben bleibt die Kurzfassung. Das Büro prüft streng und nennt den Grund.

```json
{"version": "1.0", "createSurface": {"surfaceId": "q",
  "catalogId": "https://office.nonnast.dev/a2ui/catalogs/office/v1/catalog.json",
  "components": [
    {"id": "root", "component": "Column", "children": ["sum", "pick", "send"]},
    {"id": "sum", "component": "Summary", "text": "Export ist fertig, Tests grün. Offen ist nur das Format."},
    {"id": "pick", "component": "OptionCards", "value": {"@path": "/format"}, "options": [
      {"label": "Nur CSV", "value": "csv", "recommended": true, "reason": "reicht für den Import", "consequences": ["heute fertig"]},
      {"label": "CSV und Excel", "value": "both", "consequences": ["ein Tag mehr", "neue Abhängigkeit"]}],
      "@checks": [{"condition": {"@call": "required", "args": {"value": {"@path": "/format"}}}, "message": "Bitte wähle eins."}]},
    {"id": "send", "component": "Button", "child": "sendText", "action": {"event": {"name": "submit"}}},
    {"id": "sendText", "component": "Text", "text": "Antworten"}],
  "dataModel": {"format": []}}}
```

## Einrichten

Die Person richtet das Büro einmal ein: [README des Plugins](../../README.md). Der Schlüssel gehört nie in ein Repo, und du gibst ihn nie aus.

## Was die Hooks senden

Beim Sitzungsstart eine nicht lesbare Kennung des Repos; in zugeordneten Projekten Sitzung, Projekt und die **Art** der Tätigkeit. Keine Prompts, Befehle, Dateinamen oder Inhalte.

## Verwandte Skills

- `leno-guide` (eigenes Plugin `leno-guide`): Haltung und Vorgehen, auch wie man Fragen an den Menschen stellt
- `leno-cli` (Plugin `leno-guide`): alle übrigen Befehle von `leno`
