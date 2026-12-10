---
id: F-0001
---
# Feature: Architektur in zwei Ebenen

## Verhalten und Nutzen
Als jemand, der ein Repo verstehen will, sehe ich seine Architektur immer in genau zwei Ebenen, z. B. „Clients (Mod, VS-Code-Ansicht) → CLI (Befehle)“, und kann eine Ebene tiefer oder zurück gehen. So bleibt das Bild überschaubar, egal wie groß das Repo ist. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktionen „Verstehen“ und „Zeigen“; abgeleitet wird nach „Ableiten vor Erfassen“.

## Umfang und Grenzen

### Darstellung
Der Reiter „Architektur“ zeigt zwei Ebenen. Oben stehen die Komponenten des Repos, gruppiert nach ihrer Art (z. B. Clients, CLI, Plugins), mit Pfeilen für die Beziehungen zwischen den Gruppen; darunter je Gruppe ihre Komponenten. Besteht eine Gruppe aus nur einer Komponente, stehen darunter deren Kinder (z. B. CLI → Befehle).

Ein Ordner ohne eigene Art und ohne Manifest, der nur andere Komponenten umfasst (z. B. `smr/` um Mod und VS-Code-Ansicht), ist Rahmen und bildet oben keine eigene Gruppe; seine Komponenten stehen oben, und eine Beziehung auf ihn gilt für sie. Eine Komponente, die in einer anderen sichtbaren Komponente liegt, erscheint erst, wenn diese geöffnet wird (Vorschlag, offen).

Eine Komponente lässt sich auswählen und öffnen; sie steht dann oben, ihre Kinder darunter. Zurück geht es zur vorigen Ansicht. Tasten (Vorschlag, offen): Enter öffnet, Backspace geht zurück.

### Objekttyp Komponente (`component`)
Neuer Objekttyp nach [object-model](F-0007-object-model.md):

- **Erkennen:** ein Ordner mit `CONCEPT.md` oder einem Manifest (`go.mod`, `package.json`, `plugin.json`). Der Repo-Stamm ist der Rahmen, keine eigene Komponente.
- **Art:** abgeleitet, wo möglich:
  - `plugin.json` mit Hooks für eine Oberfläche (Mod) → `client`,
  - `package.json` mit `engines.vscode` → `client`,
  - `go.mod` mit einem Ordner `cmd/` → `cli`,
  - `plugin.json` ohne solche Hooks → `plugin`.

  Lässt sich die Art nicht ableiten, nennt sie `kind:` im Kopf des Konzepts; ohne beides gilt `other`.
- **Auslesen:** Name (Konzepttitel, sonst Manifest, sonst Ordner), Ort, Art, Kinder (z. B. Unterbefehle einer CLI, Pakete eines Go-Moduls, Unterordner, die selbst Komponenten sind) und Beziehungen.
- **Beziehungen:** nur, was sich deterministisch ableiten lässt (z. B. Abhängigkeiten im Manifest auf eine andere Komponente des Repos). Dass Mod und VS-Code-Ansicht `leno` aufrufen, steht in keinem Manifest; solche Beziehungen nennt `uses:` im Kopf des Konzepts der Komponente. Deshalb brauchen die Clients eigene Konzepte ([overview-start](F-0008-overview-start.md), [I-0005](../intents/I-0005-overview-start.md)).
- **Prüfen:** `uses:` nennt eine Komponente, die es nicht gibt; Beziehung steht doppelt (abgeleitet und in `uses:`); `kind:` widerspricht der abgeleiteten Art.
- **Erzeugen:** entfällt, Komponenten entstehen mit Ordner und Manifest.
- **Darstellen:** wie oben.

Nicht dazu gehören: Abhängigkeiten zu Fremdpaketen, Diagramme als Bild, mehr als zwei Ebenen gleichzeitig.

## Akzeptanzkriterien
- AC-01: Der Reiter „Architektur“ zeigt immer genau zwei Ebenen.
- AC-02: Wird eine Komponente geöffnet, steht sie oben und ihre Kinder darunter; zurück führt zur vorigen Ansicht.
- AC-03: Jeder Ordner mit `CONCEPT.md` oder einem der Manifeste erscheint als Komponente, ohne dass etwas zusätzlich gepflegt wird.
- AC-04: Jede Komponente trägt eine Art; abgeleitet nach den Regeln oben, sonst aus `kind:` im Konzeptkopf. Die oberste Ebene ist nach Art gruppiert.
- AC-05: Beziehungen aus Manifesten erscheinen ohne zusätzliche Angabe; `uses:` im Konzeptkopf ergänzt nur, was sich nicht ableiten lässt.
- AC-06: Eine `uses:`-Angabe auf eine unbekannte Komponente erscheint als Prüfmeldung mit Datei und Zeile.
- AC-07: `leno objects --type component --json` liefert Komponenten mit Art, Kindern und Beziehungen.
- AC-08: In diesem Repo zeigt die oberste Ebene „Clients (Mod, VS-Code-Ansicht) → CLI (Befehle)“.

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| Repo ohne Konzept und ohne Manifest | Hinweis „keine Komponenten erkannt“ |
| Komponente ohne Kinder | Öffnen bleibt wirkungslos, Hinweis „keine Teile“ |
| Oberste Ebene, zurück | bleibt, nichts passiert |
| Ordner mit mehreren Manifesten | eine Komponente, Art aus dem ersten Manifest in fester Reihenfolge (`plugin.json`, `package.json`, `go.mod`) |
| Art nicht ableitbar, kein `kind:` | Gruppe „Sonstiges“ |
| Client ohne Konzept | erscheint ohne `uses:`-Beziehung; Hinweis, dass ein Konzept fehlt |
| Kreis in den Beziehungen | wird gezeigt, nicht aufgelöst; kein Absturz |
| Manifest nicht lesbar | Komponente erscheint ohne Beziehungen, Prüfmeldung |
| `node_modules`, `.git` und Build-Ordner | werden nicht durchsucht |

## Verweise und offene Fachfragen
- Arbeitsstand: [I-0007](../intents/I-0007-architecture-view.md); baut auf [object-model](F-0007-object-model.md) und den Client-Konzepten aus [I-0005](../intents/I-0005-overview-start.md) auf.
- Offen: Woran ist „Hooks für eine Oberfläche“ in `plugin.json` verlässlich erkennbar? Vorschlag in [ADR-0006](../adr/ADR-0006-cli-children-and-mod-detection.md): Die Hooks-Datei des Plugins nennt `modules` (Vorschlag, offen).
- Offen: Kinder einer CLI – aus dem Code der Befehle oder aus `leno help`? Vorschlag in [ADR-0006](../adr/ADR-0006-cli-children-and-mod-detection.md): je Befehl eine Datei `cmd/<programm>/cmd_<name>.go` (Vorschlag, offen).
- Offen: genaue Form von `uses:` und `kind:` im Konzeptkopf. Vorschlag, offen: `kind:` ist eine von `client`, `cli`, `plugin`, `other`; `uses:` ist eine Liste von Ordnern relativ zum Repo (z. B. `uses: [cli]`), ersatzweise relativ zum Ordner des Konzepts oder der eindeutige Name einer Komponente.
