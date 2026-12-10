---
id: F-0008
---
# Feature: Startseite der Projektübersicht

## Verhalten und Nutzen
Als jemand, der in Claude Code an einem Repo arbeitet, sehe ich beim Öffnen der Projektübersicht auf einen Blick, wie es um das Projekt steht und worum es in jedem seiner Vorhaben geht. So steige ich ohne Suchen wieder ein. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktion „Zeigen“.

## Umfang und Grenzen

### Kennzahlen
Oben eine Reihe Kennzahlen: Vorhaben, Features mit erledigten und gesamten Akzeptanzkriterien, offene Entscheidungen (ADRs mit Status „vorgeschlagen“), laufende Intents, offene Tasks, Prüfmeldungen, geänderte Dateien und aktive Worktrees. Die Werte für Fortschritt, Dateien und Worktrees liefern [work-progress](F-0009-work-progress.md), [files-view](F-0003-files-view.md) und [worktrees-view](F-0010-worktrees-view.md); bis diese umgesetzt sind, fehlt die Kennzahl, statt 0 zu zeigen.

### Konzepte
Darunter alle Konzepte mit ihrem Titel (Regel unter „Objekttyp Konzept“), z. B. „Gesamtvorhaben“, „CLI“, „Client VS Code“, „Client Mod“. Sortiert nach Ordnertiefe, bei gleicher Tiefe alphabetisch nach Ordner. Je Konzept:

- **Idee:** Problem und Ziel in einem Satz,
- **Vision**, **Mission**, **Strategie** aus den gleichnamigen Abschnitten.

Jedes Konzept ist auf- und zuklappbar; das oberste ist beim Öffnen aufgeklappt.

### Objekttyp Konzept (`concept`)
Das Konzept wird hier als vollständiger Objekttyp nach [object-model](F-0007-object-model.md) beschrieben und umgesetzt; andere Features verweisen hierher.

- **Erkennen:** nach [ADR-0003](../adr/ADR-0003-concept-detection.md): Typangabe im Kopf, dann `leno.yaml`, dann exakt `CONCEPT.md`. Ein Repo darf mehrere Konzepte haben.
- **Auslesen:** Schema ist die Vorlage [concept/template.md](../../cli/internal/objects/concept/template.md). Dazu Ort, Ordnertiefe, jeder Abschnitt mit Text und Fundstelle und der Titel: die erste `#`-Überschrift ohne den Zusatz „– Konzept“; lautet sie nur „Konzept“, gilt der Ordnername, im Repo-Stamm der Name des Repos. Felder im Kopf wie `kind:` und `uses:` ([architecture-view](F-0001-architecture-view.md)) werden mit ausgelesen.
- **Prüfen:** Abschnitt gehört nicht zum Schema, ist leer oder doppelt; fehlender Abschnitt als Hinweis; Widerspruch bei der Erkennung nach ADR-0003.
- **Erzeugen:** `leno new concept`.
- **Darstellen:** wie oben unter „Konzepte“. In der Anzeige (Kennzahl, Gruppe, lesbare Liste von `leno objects`) heißt der Typ einheitlich „Vorhaben“; „Konzept“ bleibt der Name der Datei und des Typs `concept`.

### Konzepte der Clients
Damit die Startseite und die Architektur ([architecture-view](F-0001-architecture-view.md)) die Teile des Repos zeigen können, bekommen `smr/`, der Mod (`smr/claude-mod/`) und die VS-Code-Ansicht (`smr/vscode/`) je ein knappes Konzept.

### Ein Aufruf
`leno overview --json` liefert Kennzahlen und Konzepte in einem Aufruf, damit der Mod nicht mehrere Befehle zusammensetzen muss.

Nicht dazu gehören: Bearbeiten von Konzepten aus der Übersicht, die Reiter „Arbeit“, „Dateien“, „Worktrees“ und „Architektur“ (eigene Features).

## Akzeptanzkriterien
- AC-01: Beim Öffnen der Projektübersicht steht oben eine Reihe Kennzahlen mit den oben genannten Werten; eine noch nicht verfügbare Kennzahl fehlt, statt 0 zu zeigen.
- AC-02: Darunter erscheinen alle Konzepte des Repos mit Titel, sortiert nach Ordnertiefe und bei gleicher Tiefe alphabetisch.
- AC-03: Jedes Konzept zeigt Idee (Problem und Ziel in einem Satz), Vision, Mission und Strategie.
- AC-04: Jedes Konzept lässt sich auf- und zuklappen; beim Öffnen ist nur das oberste aufgeklappt.
- AC-05: `leno overview --json` liefert Kennzahlen und Konzepte in einem Aufruf.
- AC-06: Fehlt einem Konzept ein Abschnitt, steht dort ein kurzer Hinweis statt leerer Fläche, und die Prüfmeldung zählt in der Kennzahl.
- AC-07: Ein Klick auf einen Abschnitt legt einen Verweis darauf ins Eingabefeld des Chats.
- AC-08: Der Titel eines Konzepts ist seine erste `#`-Überschrift ohne „– Konzept“; lautet sie nur „Konzept“, erscheint der Ordner- bzw. Repo-Name.
- AC-09: In diesem Repo erscheinen auf der Startseite auch die Konzepte von smr, Mod und VS-Code-Ansicht.

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| Repo ohne Konzept | Kennzahl Vorhaben 0, Hinweis, wie man eines anlegt |
| Konzept ohne Problem oder Ziel | Idee nennt, was vorhanden ist; fehlender Teil als Hinweis |
| Problem oder Ziel sehr lang | Idee wird auf einen Satz gekürzt; voller Text auf Klick |
| Vorlage heißt wie ein Konzept (z. B. `templates/concept.md`) | Kein Objekt; nur exakt `CONCEPT.md` gilt als Konzept |
| Mehrere Konzepte, auch verschachtelt | Alle werden einzeln gefunden, jeweils mit Ort |
| Zwei Konzepte in derselben Tiefe | alphabetisch nach Ordner |
| Titel lautet nur „Konzept“ (z. B. `# Konzept` im Stamm) | Ordnername, im Stamm der Name des Repos; wer „Gesamtvorhaben“ sehen will, schreibt `# Gesamtvorhaben – Konzept` |
| Konzept nicht lesbar | Eintrag mit Meldung, übrige Konzepte erscheinen |
| `leno` fehlt oder liefert keine lesbare Ausgabe | verständliche Meldung statt leerer Seite |

## Verweise und offene Fachfragen
- Arbeitsstand: [I-0005](../intents/I-0005-overview-start.md); baut auf [object-model](F-0007-object-model.md) auf.
- Offen: Pflicht- und Kann-Abschnitte im Konzept. Vorschlag: Pflicht sind Problem, Ziel und Lösungsansatz.
- Offen: Wie entsteht der eine Satz „Idee“ deterministisch aus Problem und Ziel? Vorschlag: erster Satz von „Ziel“, ergänzt um den ersten Punkt von „Problem“; ein eigener Satz im Konzept nur, wenn das nicht trägt.
