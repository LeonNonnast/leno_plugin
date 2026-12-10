# Vertrag leno.objects/1

Mod und VS-Code-Ansicht zeigen dieselben Objekte. Sie lesen keine Markdown-Dateien selbst, sondern nur die Ausgabe von `leno objects --json`. Was erkannt, ausgelesen und geprüft wird, beschreibt das Feature [Objektmodell und Befehle der CLI](../../docs/features/object-model.md); hier steht nur die Form der Ausgabe. Golden-Tests halten sie für feste Beispiel-Repos fest: [testdata](../../cli/internal/objects/testdata/) in der CLI.

Gleiche Dateien ergeben Zeichen für Zeichen dieselbe Ausgabe, auf jedem Rechner: Pfade relativ zum Repo mit `/`, keine Zeitstempel, feste Reihenfolge (Objekte nach Typ und Pfad, Beziehungen nach `from`, `kind`, `to`, Meldungen nach Datei, Zeile und Text).

## Aufbau

| Feld | Inhalt |
| --- | --- |
| `format` | `leno.objects/1`. Eine neue Fassung bekommt eine neue Nummer; ein Client, der sie nicht kennt, zeigt einen Hinweis statt Daten. |
| `types` | Typen, die `leno` ausliest, z. B. `["adr", "component", "feature", "intent"]`. Nur für sie gibt es Kennzahlen; ein Typ ohne Adapter (bis [I-0005](../../docs/intents/I-0005-overview-start.md) das Konzept) fehlt hier und in `objects`. |
| `counts` | Anzahl je Typ aus `types` und `findings` |
| `objects[]` | die Objekte, siehe unten |
| `relations[]` | Beziehungen: `kind`, `from`, `to` |
| `findings[]` | Prüfmeldungen: `path`, `line` (oder `null`), `kind` (`error` oder `hint`), `message` |

Jedes Objekt hat `type`, `id`, `title`, `path` (relativ zum Repo), `line` und, wo die Datei einen nennt, `status`. Dazu je Typ:

| Typ | `id` | Weitere Felder |
| --- | --- | --- |
| `feature` | Dateiname ohne `.md` | `story` (erster Absatz von „Verhalten und Nutzen“), `concept` (Pfad des verlinkten Konzepts oder `null`), `sections[]` mit `name`, `line`; `criteria[]` mit `id`, `line`, `text`, `isProposal`; `cases[]` mit `situation`, `expected`, `line` |
| `adr` | `ADR-0001` | `status`: Wortlaut ohne Zusatz in Klammern, z. B. `angenommen` |
| `intent` | `I-0001` | `status`, `kind` (feature, bugfix, refactoring, docs, patch), `feature` (Wortlaut aus `feature:` oder `null`), `tasks[]` mit `id`, `title`, `status`, `line` |
| `component` | Ordner relativ zum Repo, z. B. `smr/claude-mod` | `kind` (`client`, `cli`, `plugin`, `other`), `kindFrom` (`manifest`, `concept`, `none`), `dir`, `concept` und `manifest` (Pfad oder `null`), `parent` (ID der umgebenden Komponente oder `null`), `children[]` mit `name`, `part` (`component`, `command`, `program`, `package`), `path` (Datei oder leer), `component` (ID, wenn das Kind selbst Komponente ist, sonst `null`) |

Eine Komponente hat keine eigene Markdown-Datei: `path` ist ihr `CONCEPT.md`, sonst ihr erstes Manifest; `title` ist der Konzepttitel ohne „– Konzept“, sonst der Name aus dem Manifest, sonst der Ordnername. Erkennen und Regeln: [architecture-view](../../docs/features/architecture-view.md).

## Beziehungen

Ein Objekt heißt in `from` und `to` `<typ>:<id>`, ein Teil davon `<typ>:<id>#<teil>`.

| `kind` | Bedeutung | Beispiel |
| --- | --- | --- |
| `implements` | Intent setzt ein Feature um (`feature:` im Intent) | `intent:I-0004` → `feature:object-model` |
| `covers` | Task deckt ein Akzeptanzkriterium ab (`covers:` im Task) | `intent:I-0004#T1` → `feature:object-model#AC-01` |
| `uses` | Komponente nutzt eine andere: aus einem Manifest abgeleitet oder aus `uses:` im Konzeptkopf | `component:smr/claude-mod` → `component:cli` |
| `references` | Link in der Datei auf die Datei eines anderen Objekts, sofern nicht schon eine der Beziehungen oben | `feature:object-model` → `adr:ADR-0005` |

Nennt ein Intent ein Feature oder Kriterium, das es nicht gibt, oder `uses:` eine Komponente, die es nicht gibt, fehlt die Beziehung; dafür gibt es eine Meldung mit Datei und Zeile.

## Erkennen

Rangfolge nach [ADR-0003](../../docs/adr/ADR-0003-concept-detection.md): Typangabe im YAML-Kopf (`object: <typ>`, `object: none` schließt aus; Name des Feldes: Vorschlag, offen), dann der Ordner aus `leno.yaml`, dann die Ablage-Konvention (`docs/features/*.md`, `docs/adr/ADR-*.md`, `docs/intents/I-*.md`). Versteckte Ordner, `node_modules`, `vendor` und `testdata` werden nicht gelesen; Komponenten suchen zusätzlich nicht in Build-Ordnern (`dist`, `build`, `out`, `target`; Vorschlag, offen). Komponenten werden nicht über diese Rangfolge erkannt, sondern am Ordner (Konzept oder Manifest).

## Was die Oberflächen absichern

- Pfade werden nur als Klickziel genutzt, wenn sie relativ sind: ohne `..`, ohne führendes `/`, `\` oder `~`, ohne Laufwerk oder Doppelpunkt, ohne Leerraum und Steuerzeichen. Sonst erscheint der Eintrag ohne Klickziel. VS Code prüft zusätzlich, dass der aufgelöste Pfad unter der Repo-Wurzel liegt.
- Texte werden ohne Steuerzeichen und auf eine Zeile zusammengezogen angezeigt; Zeilennummern gelten nur als ganze Zahl ab 1.
- Fehlt `leno` oder kennt es `objects` noch nicht (Exit-Code 2), sagt der Mod, wie man `leno` einrichtet. Endet `leno` mit einem anderen Fehler, braucht es zu lange, ist die Ausgabe zu groß oder nicht lesbar, steht „leno hat keine lesbare Übersicht geliefert“ mit dem Grund da.
