# Vertrag leno.objects/1

Mod und VS-Code-Ansicht zeigen dieselben Objekte. Sie lesen keine Markdown-Dateien selbst, sondern nur die Ausgabe von `leno objects --json` oder, für die Startseite, von `leno overview --json` ([unten](#vertrag-lenooverview1)). Was erkannt, ausgelesen und geprüft wird, beschreibt das Feature [Objektmodell und Befehle der CLI](../../docs/features/object-model.md); hier steht nur die Form der Ausgabe. Golden-Tests halten sie für feste Beispiel-Repos fest: [testdata](../../cli/internal/objects/testdata/) in der CLI. Die geänderten Dateien für den Reiter „Dateien“ liefert `leno files --json` nach dem eigenen Vertrag [leno.files/1](files.md).

Gleiche Dateien ergeben Zeichen für Zeichen dieselbe Ausgabe, auf jedem Rechner: Pfade relativ zum Repo mit `/`, keine Zeitstempel, feste Reihenfolge (Objekte nach Typ und Pfad, Beziehungen nach `from`, `kind`, `to`, Meldungen nach Datei, Zeile und Text).

## Aufbau

| Feld | Inhalt |
| --- | --- |
| `format` | `leno.objects/1`. Eine neue Fassung bekommt eine neue Nummer; ein Client, der sie nicht kennt, zeigt einen Hinweis statt Daten. Zusätzliche Felder ergeben keine neue Fassung, Clients übergehen Felder, die sie nicht kennen (Vorschlag, offen). |
| `types` | Typen, die `leno` ausliest, z. B. `["adr", "component", "concept", "feature", "intent"]`. Nur für sie gibt es Kennzahlen; ein Typ ohne Adapter fehlt hier und in `objects`. |
| `counts` | Anzahl je Typ aus `types` und `findings` |
| `objects[]` | die Objekte, siehe unten |
| `relations[]` | Beziehungen: `kind`, `from`, `to` |
| `findings[]` | Prüfmeldungen: `path`, `line` (oder `null`), `kind` (`error` oder `hint`), `message` |

Jedes Objekt hat `type`, `id`, `title`, `path` (relativ zum Repo), `line` und, wo die Datei einen nennt, `status`. Dazu je Typ:

| Typ | `id` | Weitere Felder |
| --- | --- | --- |
| `feature` | Dateiname ohne `.md` | `story` (erster Absatz von „Verhalten und Nutzen“), `concept` (Pfad des verlinkten Konzepts oder `null`), `sections[]` mit `name`, `line`; `criteria[]` mit `id`, `line`, `text`, `isProposal`; `cases[]` mit `situation`, `expected`, `line`; `progress` (siehe unten); `open[]` (siehe unten) |
| `adr` | `ADR-0001` | `status`: Wortlaut ohne Zusatz in Klammern, z. B. `angenommen`; `open[]` (siehe unten) |
| `concept` | Ordner relativ zum Repo, `.` im Stamm | `title` nach der Titelregel aus [overview-start](../../docs/features/overview-start.md); `folder`, `depth` (0 im Stamm), `kind` (aus dem Kopf oder `null`), `uses[]` (aus dem Kopf); `idea` mit `text`, `problem`, `goal` (leer, wenn der Teil fehlt) und `line` (Zeile von „Ziel“, sonst von „Problem“; 0, wenn beides fehlt); `sections[]` mit `name`, `line`, `text` (ohne Kommentare, Platzhalterzeilen der Vorlage wie `[Wohin soll es gehen?]` und Hervorhebungen, Zeilen bleiben erhalten; leer heißt: Abschnitt ist leer); `message`: warum die Datei nicht ausgelesen werden konnte (z. B. `Datei nicht lesbar.`, dann Titel aus dem Ordner, `line` 1, keine Abschnitte), sonst leer |
| `intent` | `I-0001` | `status`, `kind` (feature, bugfix, refactoring, docs, patch), `feature` (Wortlaut aus `feature:` oder `null`), `tasks[]` mit `id`, `title`, `status`, `line` |
| `component` | Ordner relativ zum Repo, z. B. `smr/claude-mod` | `kind` (`client`, `cli`, `plugin`, `other`), `kindFrom` (`manifest`, `concept`, `none`), `dir`, `concept` und `manifest` (Pfad oder `null`), `parent` (ID der umgebenden Komponente oder `null`), `children[]` mit `name`, `part` (`component`, `command`, `program`, `package`), `path` (Datei oder leer), `component` (ID, wenn das Kind selbst Komponente ist, sonst `null`) |

Eine Komponente hat keine eigene Markdown-Datei: `path` ist ihr `CONCEPT.md`, sonst ihr erstes Manifest; `title` ist der Konzepttitel ohne „– Konzept“, sonst der Name aus dem Manifest, sonst der Ordnername. Erkennen und Regeln: [architecture-view](../../docs/features/architecture-view.md).

### Fortschritt und offene Fragen

- `progress` eines Features: `covered` (Kennungen der Kriterien, die ein erledigter Task über `covers:` abdeckt, jede einmal, in der Reihenfolge des Features) und `total` (Anzahl aller Kriterien). `null`, solange kein Task ein Kriterium des Features nennt: Der Fortschritt ist dann unbekannt, nicht 0. Nennt ein Task ein Kriterium, das es nicht gibt, zählt es nicht; dafür gibt es eine Meldung. Gezählt werden die Intents im ausgecheckten Stand: Die Tasks des aktuellen Branches zählen mit, auch wenn er noch nicht gemergt ist; Tasks, die nur auf anderen Branches stehen, sieht `leno` nicht (Vorschlag, offen; weicht vom Vorschlag in intent-workflow ab, dass ungemergte Tasks nicht zählen). Regel: [work-progress](../../docs/features/work-progress.md), maßgeblich [intent-workflow](../../docs/features/intent-workflow.md) AC-05.
- `open[]` mit `line` und `text`: ungeklärte Vorschläge, je Zeile einmal. Erkennungsregel (Vorschlag, offen): jede Zeile mit dem Kennzeichen „(Vorschlag, offen“, das nicht als Zitat („…“, `"…"` oder in Backticks) dasteht, und jeder Listenpunkt „Offen: …“ im Abschnitt „Verweise und offene Fachfragen“. Kopf, Code-Blöcke und HTML-Kommentare zählen nicht.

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

Rangfolge nach [ADR-0003](../../docs/adr/ADR-0003-concept-detection.md): Typangabe im YAML-Kopf (`object: <typ>`, `object: none` schließt aus; Name des Feldes: Vorschlag, offen), dann der Ordner aus `leno.yaml`, dann die Ablage-Konvention (`docs/features/*.md`, `docs/adr/ADR-*.md`, `docs/intents/I-*.md`, exakt `CONCEPT.md` in jedem Ordner). Versteckte Ordner, `node_modules`, `vendor` und `testdata` werden nicht gelesen; Komponenten suchen zusätzlich nicht in Build-Ordnern (`dist`, `build`, `out`, `target`; Vorschlag, offen). Komponenten werden nicht über diese Rangfolge erkannt, sondern am Ordner (Konzept oder Manifest).

## Was die Oberflächen absichern

- Pfade werden nur als Klickziel genutzt, wenn sie relativ sind: ohne `..`, ohne führendes `/`, `\` oder `~`, ohne Laufwerk oder Doppelpunkt, ohne Leerraum und Steuerzeichen. Sonst erscheint der Eintrag ohne Klickziel. VS Code prüft zusätzlich, dass der aufgelöste Pfad unter der Repo-Wurzel liegt.
- Texte werden ohne Steuerzeichen und auf eine Zeile zusammengezogen angezeigt; Zeilennummern gelten nur als ganze Zahl ab 1.
- Fehlt `leno` oder kennt es `objects` noch nicht (Exit-Code 2), sagt der Mod, wie man `leno` einrichtet. Endet `leno` mit einem anderen Fehler, braucht es zu lange, ist die Ausgabe zu groß oder nicht lesbar, steht „leno hat keine lesbare Übersicht geliefert“ mit dem Grund da.

# Vertrag leno.overview/1

`leno overview --json` liefert die Startseite der Projektübersicht ([overview-start](../../docs/features/overview-start.md)) in einem Aufruf. Golden-Test: [testdata](../../cli/internal/overview/testdata/) in der CLI.

| Feld | Inhalt |
| --- | --- |
| `format` | `leno.overview/1`; Regeln wie bei `leno.objects/1` |
| `kpis[]` | Kennzahlen in Anzeigereihenfolge, je `key`, `label` (Mehrzahl), `labelOne` (Einzahl, gilt beim Wert 1) und `value`. Eine Kennzahl, deren Quelle es noch nicht gibt, fehlt, statt 0 zu zeigen. |
| `concepts[]` | alle Konzepte wie in `objects` (Typ `concept`), sortiert nach `depth`, bei gleicher Tiefe nach `folder` |
| `objects` | die vollständige Ausgabe von `leno objects --json` (`leno.objects/1`), damit eine Oberfläche nur einen Befehl braucht |

| `key` | `label` / `labelOne` | Wert |
| --- | --- | --- |
| `concepts` | Vorhaben / Vorhaben | Anzahl der Konzepte |
| `features` | Features / Feature | Anzahl der Features |
| `criteria` | Akzeptanzkriterien / Akzeptanzkriterium | Akzeptanzkriterien aller Features; die erledigten folgen mit [work-progress](../../docs/features/work-progress.md) |
| `decisions` | offene Entscheidungen / offene Entscheidung | ADRs mit Status `vorgeschlagen` |
| `intents` | Intents in Arbeit / Intent in Arbeit | Intents mit Status `in_progress` oder `review` |
| `tasks` | offene Tasks / offener Task | Tasks `open` oder `in_progress` in Intents, die nicht `done` oder `cancelled` sind |
| `findings` | Prüfmeldungen / Prüfmeldung | alle Meldungen aus `objects` |

Geänderte Dateien und aktive Worktrees kommen mit [files-view](../../docs/features/files-view.md) und [worktrees-view](../../docs/features/worktrees-view.md) hinzu.

Fehlt `leno` oder kennt es `overview` noch nicht (Exit-Code 2), sagt der Mod, wie man `leno` einrichtet; sonst gelten die Regeln aus „Was die Oberflächen absichern“.
