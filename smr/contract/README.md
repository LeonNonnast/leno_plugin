# Vertrag leno.objects/2

Mod und VS-Code-Ansicht zeigen dieselben Objekte. Sie lesen keine Markdown-Dateien selbst, sondern nur die Ausgabe von `leno objects --json` oder, für die Startseite, von `leno overview --json` ([unten](#vertrag-lenooverview1)). Was erkannt, ausgelesen und geprüft wird, beschreibt das Feature [Objektmodell und Befehle der CLI](../../docs/features/F-0007-object-model.md); hier steht nur die Form der Ausgabe. Golden-Tests halten sie für feste Beispiel-Repos fest: [testdata](../../cli/internal/objects/testdata/) in der CLI. Die geänderten Dateien für den Reiter „Dateien“ liefert `leno files --json` nach dem eigenen Vertrag [leno.files/1](files.md), den Reiter „Changelog“ `leno changelog --json` nach [leno.changelog/1](#vertrag-lenochangelog1); die Abläufe des Reiters „Abläufe“ `leno workflows --json`, `leno workflow render --json` und `leno skills --json` nach [leno.workflows/1, leno.workflow-render/1 und leno.skills/1](workflows.md). Die Details einer Entscheidung, eines Intents oder eines Features liefert `leno show <kennung> --json` ([unten](#vertrag-lenoshow1)). Die Phase eines Vorhabens nach Design Thinking liefert `leno phase [kennung] --json` ([unten](#vertrag-lenophase1)).

Gleiche Dateien ergeben Zeichen für Zeichen dieselbe Ausgabe, auf jedem Rechner: Pfade relativ zum Repo mit `/`, keine Zeitstempel, feste Reihenfolge (Objekte nach Typ und Pfad, Beziehungen nach `from`, `kind`, `to`, Meldungen nach Datei, Zeile und Text).

## Aufbau

| Feld | Inhalt |
| --- | --- |
| `format` | `leno.objects/2`. Eine neue Fassung bekommt eine neue Nummer; ein Client, der sie nicht kennt, zeigt einen Hinweis statt Daten. Zusätzliche Felder ergeben keine neue Fassung, Clients übergehen Felder, die sie nicht kennen (Vorschlag, offen). |
| `types` | Typen, die `leno` ausliest, z. B. `["adr", "architecture", "changelog", "component", "concept", "discovery", "feature", "intent", "note"]`. Nur für sie gibt es Kennzahlen; ein Typ ohne Adapter fehlt hier und in `objects`. |
| `counts` | Anzahl je Typ aus `types` und `findings` |
| `objects[]` | die Objekte, siehe unten |
| `relations[]` | Beziehungen: `kind`, `from`, `to` |
| `findings[]` | Prüfmeldungen: `path`, `line` (oder `null`), `kind` (`error` oder `hint`), `message` |

Gegenüber `leno.objects/1` hat sich nur bei Features etwas geändert: `id` ist die Kennung statt des Dateinamens, der Name steht in `slug`, und Beziehungen nennen die Kennung (`feature:F-0001`). Ein Client, der nur `/1` kennt, zeigt deshalb den Hinweis auf eine neuere Fassung (Vorschlag, offen). Mod und VS-Code-Ansicht teilen ihr Modell und lesen beide Fassungen.

Jedes Objekt hat `type`, `id`, `title`, `path` (relativ zum Repo), `line` und, wo die Datei einen nennt, `status`. Dazu je Typ:

| Typ | `id` | Weitere Felder |
| --- | --- | --- |
| `feature` | Kennung aus dem Kopf (`F-0003`, [feature-ids](../../docs/features/F-0012-feature-ids.md)); in einem Repo, das noch nicht umgestellt ist, der Dateiname ohne `.md` | `slug` (Name ohne Kennung, z. B. `feature-ids`), `story` (erster Absatz von „Verhalten und Nutzen“), `concept` (Pfad des verlinkten Konzepts oder `null`), `sections[]` mit `name`, `line`; `criteria[]` mit `id`, `line`, `text`, `isProposal`; `cases[]` mit `situation`, `expected`, `line`; `progress` (siehe unten); `open[]` (siehe unten) |
| `adr` | `ADR-0001` | `status`: Wortlaut ohne Zusatz in Klammern, z. B. `angenommen`; `open[]` (siehe unten) |
| `concept` | Ordner relativ zum Repo, `.` im Stamm | `title` nach der Titelregel aus [overview-start](../../docs/features/F-0008-overview-start.md); `folder`, `depth` (0 im Stamm), `kind` (aus dem Kopf oder `null`), `uses[]` (aus dem Kopf); `idea` mit `text`, `problem`, `goal` (leer, wenn der Teil fehlt) und `line` (Zeile von „Ziel“, sonst von „Problem“; 0, wenn beides fehlt); `sections[]` mit `name`, `line`, `text` (ohne Kommentare, Platzhalterzeilen der Vorlage wie `[Wohin soll es gehen?]` und Hervorhebungen, Zeilen bleiben erhalten; leer heißt: Abschnitt ist leer); `message`: warum die Datei nicht ausgelesen werden konnte (z. B. `Datei nicht lesbar.`, dann Titel aus dem Ordner, `line` 1, keine Abschnitte), sonst leer |
| `intent` | `I-0001` | `status`, `kind` (feature, bugfix, refactoring, docs, patch), `feature` (Wortlaut aus `feature:`, also die Kennung des Features, oder `null`), `tasks[]` mit `id`, `title`, `status`, `line` |
| `changelog` | Version aus der Überschrift, sonst Datum (`JJJJ-MM-TT`), sonst die Überschrift; gibt es sie zweimal, ab der zweiten mit Zähler, z. B. `2026-12-10 (2)` (Vorschlag, offen) | ein Eintrag ist ein `##`-Abschnitt des Changelogs ([changelog-view](../../docs/features/F-0011-changelog-view.md)); `title` ist die Überschrift, `path` die Changelog-Datei, `line` die Zeile der Überschrift; `version` und `date` (aus der Überschrift oder `null`); `items[]` mit `text` (Folgezeilen angehängt), `line`, `section` (Unterabschnitt wie `### Added`, sonst leer) und `intents[]` (genannte Kennungen `I-…`); `intents[]` des ganzen Eintrags, jede einmal |
| `note` | Kennung aus dem Dateinamen `N-0001-<slug>.md` ([inbox](../../docs/features/F-0013-inbox.md)) | ein Eintrag im Eingang: `status` (`neu`, `übernommen`, `erledigt`, `verworfen`, Wortlaut aus dem Kopf), `title` (erste Zeile des Texts, höchstens 80 Zeichen), `line` (Zeile, an der der Text beginnt); `kind` (`idea`, `feedback`, `bug`; frühere Werte im Kopf `idee`, `fehler` erscheinen als `idea`, `bug`), `from` (`human`, `agent`; früher `mensch` erscheint als `human`), `about` (Bezug, Wortlaut aus dem Kopf), `date` (`JJJJ-MM-TT` oder leer), `text` (ganzer Text, Zeilen bleiben erhalten), `result` (Ergebnis bzw. Grund fürs Verwerfen, sonst leer). Unbekannte Werte stehen unverändert da; dafür gibt es eine Meldung |
| `discovery` | Kennung aus dem Kopf (`D-0001`), sonst aus dem Dateinamen `D-0001-<slug>.md` ([design-phases](../../docs/features/F-0017-design-phases.md), [ADR-0008](../../docs/adr/ADR-0008-design-phase-objects.md)) | eine Erkundung: `slug` (Name ohne Kennung), `question` (erster Absatz von „Frage und Wozu“), `sections[]` mit `name`, `line`; `open[]` (siehe unten). Konzept und Feature, die darauf beruhen, stehen in `relations` (`references` auf die Erkundung) |
| `architecture` | Ordner relativ zum Repo, `.` im Stamm | `ARCHITECTURE.md` mit dem, was sich nicht ableiten lässt ([design-phases](../../docs/features/F-0017-design-phases.md), [ADR-0008](../../docs/adr/ADR-0008-design-phase-objects.md)): `title` ist die Überschrift ohne „– Architektur“, sonst der Ordnername, im Stamm der Name des Repos; `folder`; `sections[]` mit `name`, `line`, `text` (wie beim Konzept); `decisions[]` (Kennungen der ADRs aus „Entscheidungen“, jede einmal). Komponenten stehen nicht hier, sondern als Typ `component` |
| `component` | Ordner relativ zum Repo, z. B. `smr/claude-mod` | `kind` (`client`, `cli`, `plugin`, `other`), `kindFrom` (`manifest`, `concept`, `none`), `dir`, `concept` und `manifest` (Pfad oder `null`), `parent` (ID der umgebenden Komponente oder `null`), `children[]` mit `name`, `part` (`component`, `command`, `program`, `package`), `path` (Datei oder leer), `component` (ID, wenn das Kind selbst Komponente ist, sonst `null`) |

Eine Komponente hat keine eigene Markdown-Datei: `path` ist ihr `CONCEPT.md`, sonst ihr erstes Manifest; `title` ist der Konzepttitel ohne „– Konzept“, sonst der Name aus dem Manifest, sonst der Ordnername. Erkennen und Regeln: [architecture-view](../../docs/features/F-0001-architecture-view.md).

### Fortschritt und offene Fragen

- `progress` eines Features: `covered` (Kennungen der Kriterien, die ein erledigter Task über `covers:` abdeckt, jede einmal, in der Reihenfolge des Features) und `total` (Anzahl aller Kriterien). `null`, solange kein Task ein Kriterium des Features nennt: Der Fortschritt ist dann unbekannt, nicht 0. Nennt ein Task ein Kriterium, das es nicht gibt, zählt es nicht; dafür gibt es eine Meldung. Gezählt werden die Intents im ausgecheckten Stand: Die Tasks des aktuellen Branches zählen mit, auch wenn er noch nicht gemergt ist; Tasks, die nur auf anderen Branches stehen, sieht `leno` nicht (Vorschlag, offen; weicht vom Vorschlag in intent-workflow ab, dass ungemergte Tasks nicht zählen). Regel: [work-progress](../../docs/features/F-0009-work-progress.md), maßgeblich [intent-workflow](../../docs/features/F-0005-intent-workflow.md) AC-05.
- `open[]` mit `line` und `text`: ungeklärte Vorschläge, je Zeile einmal. Erkennungsregel (Vorschlag, offen): jede Zeile mit dem Kennzeichen „(Vorschlag, offen“, das nicht als Zitat („…“, `"…"` oder in Backticks) dasteht, und jeder Listenpunkt „Offen: …“ im Abschnitt „Verweise und offene Fachfragen“. Kopf, Code-Blöcke und HTML-Kommentare zählen nicht.

## Beziehungen

Ein Objekt heißt in `from` und `to` `<typ>:<id>`, ein Teil davon `<typ>:<id>#<teil>`.

| `kind` | Bedeutung | Beispiel |
| --- | --- | --- |
| `implements` | Intent setzt ein Feature um (`feature:` im Intent) | `intent:I-0004` → `feature:F-0001` |
| `covers` | Task deckt ein Akzeptanzkriterium ab (`covers:` im Task); mit Kennung davor (`F-0005/AC-01`) eines anderen Features | `intent:I-0004#T1` → `feature:F-0001#AC-01` |
| `uses` | Komponente nutzt eine andere: aus einem Manifest abgeleitet oder aus `uses:` im Konzeptkopf | `component:smr/claude-mod` → `component:cli` |
| `references` | Link in der Datei auf die Datei eines anderen Objekts, sofern nicht schon eine der Beziehungen oben | `feature:F-0001` → `adr:ADR-0005` |
| `references` | auch: Eintrag im Changelog nennt einen Intent | `changelog:0.2.0` → `intent:I-0001` |
| `references` | auch: Eintrag im Eingang nennt im Bezug eine Kennung oder die Datei eines Objekts | `note:N-0001` → `feature:F-0003` |
| `references` | auch: Konzept oder Feature nennt die Kennung einer Erkundung im Text (nicht in Backticks, Code-Blöcken oder Kommentaren) oder verlinkt sie; heißt „beruht auf“ | `feature:F-0001` → `discovery:D-0001` |

Nennt ein Intent ein Feature oder Kriterium, das es nicht gibt, oder in einem umgestellten Repo das Feature noch mit dem Namen statt der Kennung, oder `uses:` eine Komponente, die es nicht gibt, fehlt die Beziehung; dafür gibt es eine Meldung mit Datei und Zeile.

## Erkennen

Rangfolge nach [ADR-0003](../../docs/adr/ADR-0003-concept-detection.md): Typangabe im YAML-Kopf (`object: <typ>`, `object: none` schließt aus; Name des Feldes: Vorschlag, offen), dann der Ordner aus `leno.yaml`, dann die Ablage-Konvention (`docs/features/*.md`, `docs/adr/ADR-*.md`, `docs/intents/I-*.md`, `docs/inbox/N-*.md` bzw. `inbox_dir`, `docs/discovery/*.md` bzw. `discovery_dir`, exakt `CONCEPT.md` in jedem Ordner, exakt `ARCHITECTURE.md` in jedem Ordner bzw. die Datei aus `architecture:`). Versteckte Ordner, `node_modules`, `vendor` und `testdata` werden nicht gelesen; Komponenten suchen zusätzlich nicht in Build-Ordnern (`dist`, `build`, `out`, `target`; Vorschlag, offen). Komponenten werden nicht über diese Rangfolge erkannt, sondern am Ordner (Konzept oder Manifest). Changelog-Einträge ebenfalls nicht: Quelle ist die eine Datei aus `changelog:` in `leno.yaml`, Standard `CHANGELOG.md`; jeder `##`-Abschnitt darin ist ein Eintrag.

## Was die Oberflächen absichern

- Pfade werden nur als Klickziel genutzt, wenn sie relativ sind: ohne `..`, ohne führendes `/`, `\` oder `~`, ohne Laufwerk oder Doppelpunkt, ohne Leerraum und Steuerzeichen. Sonst erscheint der Eintrag ohne Klickziel. VS Code prüft zusätzlich, dass der aufgelöste Pfad unter der Repo-Wurzel liegt.
- Texte werden ohne Steuerzeichen und auf eine Zeile zusammengezogen angezeigt; Zeilennummern gelten nur als ganze Zahl ab 1.
- Fehlt `leno` oder kennt es `objects` noch nicht (Exit-Code 2), sagt der Mod, wie man `leno` einrichtet. Endet `leno` mit einem anderen Fehler, braucht es zu lange, ist die Ausgabe zu groß oder nicht lesbar, steht „leno hat keine lesbare Übersicht geliefert“ mit dem Grund da.

# Vertrag leno.overview/1

`leno overview --json` liefert die Startseite der Projektübersicht ([overview-start](../../docs/features/F-0008-overview-start.md)) in einem Aufruf. Golden-Test: [testdata](../../cli/internal/overview/testdata/) in der CLI.

| Feld | Inhalt |
| --- | --- |
| `format` | `leno.overview/1`; Regeln wie bei `leno.objects/2` |
| `kpis[]` | Kennzahlen in Anzeigereihenfolge, je `key`, `label` (Mehrzahl), `labelOne` (Einzahl, gilt beim Wert 1) und `value`. Eine Kennzahl, deren Quelle es noch nicht gibt, fehlt, statt 0 zu zeigen. |
| `concepts[]` | alle Konzepte wie in `objects` (Typ `concept`), sortiert nach `depth`, bei gleicher Tiefe nach `folder` |
| `objects` | die vollständige Ausgabe von `leno objects --json` (`leno.objects/2`), damit eine Oberfläche nur einen Befehl braucht |

| `key` | `label` / `labelOne` | Wert |
| --- | --- | --- |
| `concepts` | Vorhaben / Vorhaben | Anzahl der Konzepte |
| `features` | Features / Feature | Anzahl der Features |
| `criteria_done` | erledigte Akzeptanzkriterien / erledigtes Akzeptanzkriterium | Summe von `progress.covered` aller Features: Kriterien, die ein erledigter Task abdeckt ([work-progress](../../docs/features/F-0009-work-progress.md)) |
| `criteria` | Akzeptanzkriterien / Akzeptanzkriterium | Akzeptanzkriterien aller Features |
| `decisions` | offene Entscheidungen / offene Entscheidung | ADRs mit Status `vorgeschlagen` |
| `intents` | Intents in Arbeit / Intent in Arbeit | Intents mit Status `in_progress` oder `review` |
| `tasks` | offene Tasks / offener Task | Tasks `open` oder `in_progress` in Intents, die nicht `done` oder `cancelled` sind |
| `findings` | Prüfmeldungen / Prüfmeldung | alle Meldungen aus `objects` |
| `inbox` | neue Einträge im Eingang / neuer Eintrag im Eingang | Einträge im Eingang mit Status `neu` ([inbox](../../docs/features/F-0013-inbox.md)); der Mod zeigt sie als „Eingang: n neu“ |

Zwei Kennzahlen hängen vom Arbeitsstand ab statt von den Dateien und stehen deshalb nicht in `kpis`: „geänderte Dateien“ ergänzt der Mod aus `count` von `leno files --json` ([leno.files/1](files.md), [files-view](../../docs/features/F-0003-files-view.md)), „aktive Worktrees“ aus `leno worktrees --json` ([unten](#vertrag-lenoworktrees1), [worktrees-view](../../docs/features/F-0010-worktrees-view.md)). Fehlt die Quelle, fehlt die Kennzahl, statt 0 zu zeigen.

Fehlt `leno` oder kennt es `overview` noch nicht (Exit-Code 2), sagt der Mod, wie man `leno` einrichtet; sonst gelten die Regeln aus „Was die Oberflächen absichern“.

## Vertrag leno.workspace/1

`leno overview --workspace --json` liefert in einem Arbeitsordner mit mehreren Repos die Startseite je Repo und die Summe der Kennzahlen in einem Aufruf ([multi-repo](../../docs/features/F-0006-multi-repo.md)). Golden-Test: [testdata](../../cli/internal/workspace/testdata/) in der CLI. Repos sind die direkten Unterordner mit `.git` (Ordner oder Datei), nach Namen sortiert; versteckte Ordner und Verweise zählen nicht (Vorschlag, offen). Pfade sind relativ zum Arbeitsordner mit `/`, keine Zeitstempel.

| Feld | Inhalt |
| --- | --- |
| `format` | `leno.workspace/1`; Regeln wie bei `leno.objects/2` |
| `name` | letzter Teil des Arbeitsordners |
| `isWorkspace` | `false`, wenn der Ordner selbst in einem Repo liegt; dann steht genau dieses Repo mit `path` `.` in `repos`, und die Oberfläche verhält sich wie bisher |
| `message` | Hinweis zum ganzen Ordner, z. B. wenn er keine Repos enthält; sonst leer |
| `kpis[]` | Summe der Kennzahlen aller Repos mit Übersicht, Felder wie in `leno.overview/1`, in der Reihenfolge ihres ersten Auftretens |
| `missing[]` | Namen der Repos ohne lesbare Übersicht; sie fehlen in der Summe |
| `repos[]` | je Repo `name`, `path`, `message` (warum es keine Übersicht gibt, sonst leer), `worktreeOf` und `kpis[]` wie in `leno.overview/1` (leer, wenn `message` gesetzt ist) |

`worktreeOf` nennt das Repo im selben Arbeitsordner, zu dem dieser Ordner als weiterer Worktree gehört, sonst ist es leer. Erkannt wird das ohne git: `.git` ist eine Datei mit `gitdir:`, und dieser Ordner enthält `commondir`. Solche Repos stehen in `repos`, zählen aber nicht in `kpis` und nicht in `missing`, damit dasselbe Projekt nicht mehrfach in der Summe steht (Vorschlag, offen).

Je Repo fehlen `concepts` und `objects`, damit die Ausgabe auch bei vielen Repos klein bleibt: Sie wächst nur mit der Zahl der Repos und ihrer Kennzahlen, nicht mit deren Texten. Konzepte und Objekte eines Repos liefert `leno overview --json` in dessen Ordner. Eine feste Grenze für sehr viele Repos gibt es nicht; wird die Ausgabe der Oberfläche zu groß, zeigt sie die zuletzt gelesene Liste weiter (Vorschlag, offen). Die Kennzahl „aktive Worktrees“ ist nicht Teil der Summe.

Bricht das Auslesen eines Repos ab, steht in `message` eine feste Meldung in Alltagssprache; die technische Ursache schreibt `leno` nur auf stderr.

## Vertrag leno.worktrees/1

Der Reiter „Worktrees“ liest nur die Ausgabe von `leno worktrees --json`. Was die Zustände bedeuten, beschreibt das Feature [Worktrees im Blick](../../docs/features/F-0010-worktrees-view.md); hier steht nur die Form. Anders als `leno.objects/2` hängt die Ausgabe von der Uhr und von den Ordnern auf dem Rechner ab: Pfade sind absolut, Zeiten in UTC (RFC 3339). Reihenfolge: Haupt-Worktree zuerst, dann nach Pfad.

| Feld | Inhalt |
| --- | --- |
| `format` | `leno.worktrees/1`; wie oben: eine unbekannte Fassung ergibt einen Hinweis statt Daten. |
| `base` | Basis-Branch: `base_branch` aus `leno.yaml`, sonst `main` |
| `baseFound` | `false`, wenn es die Basis weder lokal noch als `origin/<base>` gibt; dann sind `ahead` und `behind` überall `null` und `findings` nennt `base_branch`. |
| `activeHours` | Grenze für „aktiv“ in Stunden (24; Vorschlag, offen) |
| `counts` | Anzahl je Zustand: `active`, `dormant`, `done` |
| `worktrees[]` | die Worktrees, siehe unten; ein Repo ohne weitere Worktrees hat genau einen Eintrag |
| `findings[]` | Meldungen zur ganzen Liste: `kind` (`hint`), `message` |

Jeder Worktree hat:

| Feld | Inhalt |
| --- | --- |
| `path`, `name` | absoluter Ordner mit `/` und dessen letzter Teil |
| `isMain` | Haupt-Worktree des Repos |
| `isMissing` | Ordner fehlt, ist aber noch eingetragen; dann ist `changedFiles` `null` |
| `branch` | Branch ohne `refs/heads/`, `null` bei losgelöstem HEAD |
| `head` | Commit, auf dem der Worktree steht |
| `ahead`, `behind` | Commits vor und hinter der Basis (bei losgelöstem HEAD zum Commit der Basis); `null`, wenn unbekannt |
| `changedFiles` | Anzahl nicht committeter Dateien samt neuer, nicht erfasster Dateien |
| `lastCommit` | `hash`, `subject`, `time` oder `null` |
| `intent`, `intentStatus` | Intent-ID aus dem Branchnamen (wie die Commit-Prüfung) und sein Status, gelesen aus dem Worktree selbst, sonst aus dem Haupt-Worktree (erster Eintrag von `git worktree list`, gleich in welchem Worktree `leno` läuft); sonst `null`. Auch `base` kommt aus `leno.yaml` des Haupt-Worktrees. |
| `isMerged` | Branch ist in die Basis gemergt: Seine Spitze ist in der Basis enthalten, liegt aber nicht auf deren Hauptlinie (erster Elternteil). Ein nur abgezweigter Branch ohne eigene Commits gilt so nicht als gemergt; ein Fast-Forward-Merge oder Squash-Merge wird nur über den Intent-Status erkannt (Vorschlag, offen). |
| `state` | genau einer: `done` (Intent `done` oder gemergt) vor `active` (offene Dateien oder Commit jünger als `activeHours`) vor `dormant` |
| `reason` | Begründung des Zustands in Alltagssprache, z. B. „Intent I-0009 ist erledigt, aber 2 offene Dateien“ |

Der Mod nutzt `path` nur als Klickziel, wenn er absolut ist (`/…` oder Laufwerk wie `C:/…`), kein `..` enthält und keinen Leerraum und keine Steuerzeichen. Sonst steht die Zeile ohne Klickziel da, mit dem Hinweis, dass sie nicht klickbar ist. Ob Leerzeichen im Pfad erlaubt sein sollen, hängt an der Form des Verweises `@worktree:<ordner>` (Vorschlag, offen; siehe [Feature](../../docs/features/F-0010-worktrees-view.md)).

## Vertrag leno.changelog/1

Der Reiter „Changelog“ liest nur die Ausgabe von `leno changelog --json`: die Einträge des Changelogs und was seit dem letzten Eintrag passiert ist, in einem Aufruf. Was ein Eintrag ist und wie Commits zugeordnet werden, beschreibt das Feature [Changelog im Mod](../../docs/features/F-0011-changelog-view.md); hier steht nur die Form. Wie bei `leno.worktrees/1` hängt die Ausgabe vom Stand des Repos ab (Commits), nicht nur von den Dateien.

| Feld | Inhalt |
| --- | --- |
| `format` | `leno.changelog/1`; eine unbekannte Fassung ergibt einen Hinweis statt Daten |
| `path` | die Changelog-Datei relativ zum Repo: `changelog:` aus `leno.yaml`, Standard `CHANGELOG.md` |
| `exists` | `false`, wenn es die Datei nicht gibt; dann ist `entries` leer |
| `entries[]` | die Einträge, neueste oben wie in der Datei, je wie ein Objekt vom Typ `changelog` in `leno.objects/2` (oben) |
| `pending` | „Noch nicht im Changelog“, siehe unten |
| `findings[]` | Prüfmeldungen zum Changelog wie in `leno.objects/2`: Eintrag ohne Punkte, genannter Intent, den es nicht gibt, Datei ohne `##`-Abschnitte |

`pending` hat:

| Feld | Inhalt |
| --- | --- |
| `since` | jüngster Commit, der die Datei geändert hat (`git log -1 -- <path>`, der Pfad gilt wörtlich, ohne Muster), mit `hash` und `subject`; `null`, wenn es keinen gibt |
| `count` | Anzahl der Commits in `since..HEAD` ohne Merge-Commits, ohne `since` seit Beginn |
| `limit`, `isLimited` | höchstens `limit` Commits (200; Vorschlag, offen), die jüngsten; `isLimited` ist `true`, wenn es mehr gibt |
| `isShallow` | flacher Klon: ältere Commits fehlen |
| `groups[]` | je Intent eine Gruppe, in der Reihenfolge ihres jüngsten Commits, zuletzt die Gruppe „ohne Intent“ |
| `notes[]` | Hinweise in Alltagssprache, z. B. kein Git-Repo, noch keine Commits, flacher Klon, Obergrenze erreicht, Datei noch in keinem Commit; ist `path` ein Ordner, bleibt `pending` leer bis auf einen Hinweis |

Jede Gruppe hat `intent` (Kennung aus der Task-Zeile, groß geschrieben, `null` bei „ohne Intent“), `title`, `path` und `line` (Intent-Datei, `null` und 0, wenn es den Intent nicht gibt), `status` (oder `null`), `isKnown` (`false`: Intent nicht gefunden), `count` und `commits[]` mit `hash` und `subject`, jüngster zuerst. Ein Commit mit Task-Zeilen zu mehreren Intents steht in jeder dieser Gruppen. Erkannt wird eine Task-Zeile nach der Regel der Commit-Prüfung (`tasksIn` in [check.go](../../cli/internal/check/check.go)).

Den Prompt für das Eingabefeld baut der Mod aus `path`, `intent`, `title` und dem Verweis auf die Intent-Datei; Titel und Kennungen bereinigt er wie alle Texte (Steuerzeichen werden zu Leerzeichen). Fehlt `leno` oder kennt es `changelog` noch nicht (Exit-Code 2), sagt der Reiter, wie man `leno` einrichtet oder aktualisiert.

## Vertrag leno.show/1

`leno show <kennung> --json` liefert die Details einer Entscheidung (`ADR-0003`), eines Intents (`I-0001`) oder eines Features (`F-0001`, in einem Repo ohne Kennungen der Name) für den Reiter „Arbeit“ ([feature-tree](../../docs/features/F-0016-feature-tree.md)). Der Mod zeigt Details nur aus dieser Ausgabe und parst kein Markdown. Gleiche Dateien und gleiche Branchnamen ergeben Zeichen für Zeichen dieselbe Ausgabe; Pfade relativ zum Repo mit `/`. Gibt es die Kennung nicht, ist `found` `false` und der Exit-Code 1; ein falscher Aufruf endet mit 2.

| Feld | Inhalt |
| --- | --- |
| `format` | `leno.show/1`; Regeln wie bei `leno.objects/2` |
| `found` | `false`, wenn es kein Objekt mit dieser Kennung gibt; dann sind die übrigen Felder leer und `message` sagt warum, z. B. `ADR-0099 gibt es nicht.` |
| `message` | Grund, wenn `found` `false` ist; sonst leer |
| `type`, `id`, `title`, `path`, `line`, `status` | wie in `leno.objects/2`; `id` großgeschrieben, auch wenn die Eingabe klein war |
| `sections[]` | `name`, `line`, `text`: zuerst die `##`-Abschnitte der Vorlage des Typs in ihrer Reihenfolge (Projektvorlage aus `leno.yaml` vor der eingebauten), dann weitere `##`-Abschnitte der Datei in ihrer Reihenfolge. `text` ohne Kommentare, Platzhalterzeilen der Vorlage und Hervorhebungen, Links als ihr Text, mehrere Leerzeilen als eine; leer heißt: Abschnitt ist leer oder fehlt. Fehlt er in der Datei, ist `line` 0. |
| `intent` | nur beim Intent, sonst `null`: `kind`, `feature` (Wortlaut oder `null`), `branches[]`, `done` (erledigte Tasks), `total` (alle Tasks außer abgebrochenen, wie der Baum im Mod zählt), `tasks[]` mit `id`, `title`, `status`, `line`, `covers[]`, `duties[]` |

`branches[]` sind die lokalen Branches, deren Name die Kennung des Intents nennt, nach derselben Regel wie die Commit-Prüfung und `leno intent current` (`feature/I-0001-x` ja, `I-00011` nein), sortiert; leer heißt „kein Branch“, ebenso ohne Git. Die Oberflächen zeigen einen fehlenden oder leeren Abschnitt als „nicht beschrieben“ und sichern Texte wie oben ab.

## Vertrag leno.adr-accept/1

„annehmen“ im Reiter „Arbeit“ ruft `leno adr accept <id> --json` ([work-progress](../../docs/features/F-0009-work-progress.md) AC-04, [feature-tree](../../docs/features/F-0016-feature-tree.md) AC-12, AC-13). `leno` ändert nur die Statuszeile und committet nie selbst; die Ausgabe sagt, was geändert wurde, was die Prüfung meldet und wie die Änderung zu einem Commit kommt. Exit-Code 1 bei einem Abbruch (Datei unverändert) oder bei Fehlern der Prüfung; ein `leno`, das `--json` hier noch nicht kennt, endet mit 2, dann nutzt der Mod die Textausgabe.

| Feld | Inhalt |
| --- | --- |
| `format` | `leno.adr-accept/1`; Regeln wie bei `leno.objects/2` |
| `id`, `path`, `line`, `from` | Kennung, Datei, Zeile der Statuszeile und Status vorher; bei einem Abbruch ist `path` leer |
| `changed` | `false`, wenn die Entscheidung schon angenommen war oder abgebrochen wurde |
| `message` | was geschah, in Alltagssprache, bei einem Abbruch der Grund |
| `findings[]` | Prüfmeldungen zur Datei danach, Felder wie in `leno.objects/2` |
| `next` | nächster Schritt oder `null`, wenn nichts geändert wurde: `kind` (`commit`: auf diesem Branch committen, mit aktivem Intent samt Task oder auf einem ausgenommenen Branch; `branch`: kurzer Branch mit begründeter Ausnahme; `none`: kein Git-Repository; `unknown`: Stand des Branches nicht ermittelt, etwa bei unlesbarer `leno.yaml`, der Text nennt den Grund), `text` (eine Zeile), `branch` (bei `branch` der Name `docs/<kennung>-accepted`, sonst leer), `instruction` (bei `branch` die Anweisung für den Chat, sonst leer) |

Den Branch ordnet `leno` wie `leno intent current` zu. Auf der Basis oder ohne aktiven Intent nennt `instruction` nur die ADR-Datei und die Zeile `Leno-Exempt: all – Entscheidung <kennung> angenommen, nur die Statuszeile, gehört zu keinem Intent`; andere offene Änderungen bleiben, wo sie sind. Der Mod legt die Anweisung über den Knopf „Commit-Anweisung in den Chat“ ins Eingabefeld, abgeschickt wird erst vom Menschen.

## Vertrag leno.note-next/1

Der Reiter „Eingang“ ruft `leno note next --json`, solange er offen ist ([inbox](../../docs/features/F-0013-inbox.md) AC-12, AC-13). `leno` committet nie selbst; die Ausgabe nennt die neuen Einträge im Eingang des Repos, die noch nicht committet sind (von Git nicht verfolgt oder nur im Index angelegt), und den nächsten Schritt für sie. Geänderte Einträge zählen nicht, sie werden beim Abarbeiten mit der Korrektur committet. Exit-Code 1, wenn sich der Eingang nicht lesen lässt (z. B. `inbox_dir` außerhalb des Repos), dann steht der Grund in `message`; ein `leno`, das `note next` noch nicht kennt, endet mit 2, dann zeigt der Mod keinen Schritt.

| Feld | Inhalt |
| --- | --- |
| `format` | `leno.note-next/1`; Regeln wie bei `leno.objects/2` |
| `notes[]` | die Einträge mit `id` und `path` (relativ zum Repo), nach Kennung; leer ohne Git-Repository |
| `message` | was ansteht, in Alltagssprache, bei einem Abbruch der Grund |
| `next` | nächster Schritt oder `null`, wenn nichts ansteht; Felder wie `next` in [leno.adr-accept/1](#vertrag-lenoadr-accept1), bei `branch` heißt der Branch `docs/<kennung>-inbox`, bei mehreren Einträgen `docs/<erste>-<letzte>-inbox` |

Dieselbe Regel und derselbe Code wie nach dem Annehmen: Auf der Basis oder ohne aktiven Intent nennt `instruction` nur die Eingangsdateien und die Zeile `Leno-Exempt: all – Eingangseintrag <kennung> erfasst, nur die Eingangsdatei, gehört zu keinem Intent` (bei mehreren: `Eingangseinträge <kennungen> erfasst, nur die Eingangsdateien, gehören zu keinem Intent`). `leno note add` nennt denselben Schritt als `→ Weiter:` nach dem Pfad, wenn der Eintrag im aktuellen Repo liegt.

## Vertrag leno.phase/1

`leno phase [kennung] --json` leitet ab, in welcher Phase ein Vorhaben steht ([design-phases](../../docs/features/F-0017-design-phases.md) AC-07), ohne sie zu speichern; die Regeln stehen in [ADR-0008](../../docs/adr/ADR-0008-design-phase-objects.md). Golden-Test: [testdata](../../cli/internal/phase/testdata/) in der CLI, gerechnet auf dem Beispiel-Repo `design` der Objekte. Gleiche Dateien ergeben Zeichen für Zeichen dieselbe Ausgabe; Pfade relativ zum Repo mit `/`. Gibt es die Kennung nicht, ist `found` `false` und der Exit-Code 1; ein falscher Aufruf endet mit 2.

| Feld | Inhalt |
| --- | --- |
| `format` | `leno.phase/1`; Regeln wie bei `leno.objects/2` |
| `query` | die erfragte Kennung, großgeschrieben (`F-0017`, `D-0001`, `I-0019`, `ADR-0008`; in einem Repo ohne Feature-Kennungen der Name des Features); `null` ohne Kennung |
| `found` | `false`, wenn es die Kennung nicht gibt oder sie weder ein Feature, eine Erkundung, ein Intent noch ein ADR ist; dann ist `items` leer und `message` sagt warum |
| `message` | Grund bei `found` `false`; ohne Kennung und ohne offene Vorhaben der Hinweis darauf; bei einer Intent- oder ADR-Kennung, welche Features sie nennt, bzw. dass ein ADR kein Feature nennt; sonst leer |
| `items[]` | mit Feature- oder Erkundungs-Kennung genau das Vorhaben; mit Intent-Kennung das Feature aus `feature:`, ohne Feature der Intent selbst; mit ADR-Kennung die Features, die das ADR nennt (keins: `items` leer, `found` `true`, Exit 0); ohne Kennung je Erkundung und je Feature, deren Phase nicht `done` ist, eine Zeile, Erkundungen vor Features, je nach Pfad |

Jedes Element von `items` hat `type` (`discovery`, `feature` oder `intent` für einen Intent ohne Feature), `id`, `title`, `path`, `line` wie in `leno.objects/2`, dazu `phase` (`discover`, `define`, `ideate`, `prototype`, `test` oder `done`) und `reason` (Grund in Alltagssprache, nie leer).

Regeln je Feature, die erste passende gilt: keine Akzeptanzkriterien (ein Kriterium, dessen Text nur ein Platzhalter der Vorlage in eckigen Klammern ist, zählt nicht) → `define`; weder ein ADR (Link auf das Feature oder Kennung im Text; abgelehnte und ersetzte ADRs zählen nicht) noch ein Intent (`feature:`) nennt es → `ideate`; ein Intent ist offen (`planned`, `in_progress`) oder ein ADR nennt es, aber noch kein Intent → `prototype`; ein Intent ist in `review` oder ein Kriterium deckt kein Task ab → `test`; sonst `done`. Abgebrochene Intents und Tasks zählen nicht. Je Erkundung: Nennt sie kein Konzept und kein Feature (`references` in `leno.objects/2`) → `discover`; nennt sie nur ein Konzept → `define`; sonst die früheste Phase der Features, die auf ihr beruhen. Je Intent ohne Feature nach seinem Status: offen → `prototype`, `review` → `test`, `done` oder `cancelled` → `done`.

## Vertrag leno.ask/1

Ein Fragebogen für `leno ask <datei>` ([interactive-questions](../../docs/features/F-0018-interactive-questions.md) AC-02, AC-07; Entscheidung [ADR-0009](../../docs/adr/ADR-0009-ask-schema.md)). Anders als die übrigen Verträge ist er eine Eingabe: Ein Agent schreibt ihn als JSON-Datei (oder auf stdin mit `-`), `leno ask --check` prüft ihn, die eingebettete Seite ([page.html](../../cli/internal/ask/page.html)) stellt ihn als Wizard dar. Beispiel: [example.json](../../cli/internal/ask/testdata/example.json). Unbekannte Felder werden übergangen.

| Feld | Inhalt |
| --- | --- |
| `schema` | `leno.ask/1`, Pflicht |
| `title` | Titel des Fragebogens, Pflicht, nicht leer |
| `intro` | optional: `summary` (worum es geht) und `origin` (woher wir kommen), je Text |
| `glossary[]` | optional: `term` und `definition`, beide Pflicht; ein Begriff nur einmal (ohne Unterschied von Groß- und Kleinschreibung) |
| `steps[]` | mindestens ein Schritt mit `id` (eindeutig unter den Schritten), optional `title`, und `questions[]` mit mindestens einer Frage |

Eine Frage hat:

| Feld | Inhalt |
| --- | --- |
| `id` | Pflicht, eindeutig unter allen Fragen; Schlüssel in den Antworten |
| `kind` | `single`, `multi`, `line`, `text`, `confirm` oder `scale` |
| `label` | die Frage, Pflicht |
| `help` | optional, ein kurzer Satz unter der Frage |
| `required` | optional, `true`: ohne Antwort geht es nicht weiter |
| `context` | Pflicht: `why` (Warum fragen wir? Pflicht, nicht leer), optional `origin`, `summaries[]` mit `text` (Pflicht) und `ref` oder `path`, `terms[]` mit Begriffen aus `glossary` |
| `options[]` | nur und Pflicht bei `single` und `multi`: mindestens zwei, je `value` (Text, eindeutig, nicht `__other__`; bei `allow_other` nicht `other`), `label` (Pflicht), optional `description`, `consequence`, `recommended` |
| `allow_other` | nur bei `single` und `multi`: Antwort „Andere Antwort“ mit freiem Text |
| `allow_note` | eine Notiz zur Frage |
| `min`, `max`, `labels` | nur und (`min`, `max`) Pflicht bei `scale`: ganze Zahlen mit `min` < `max`; `labels` optional, als Objekt mit Zahlen von `min` bis `max` als Schlüssel (`{"1": "gar nicht"}`) oder als Liste ab `min` mit höchstens `max` − `min` + 1 Einträgen |
| `show_if` | optional: `question` (Kennung einer früheren Frage) und `equals` (ein Wert oder eine nicht leere Liste); die Werte passen zur Art der Frage: ein `value` aus ihren `options` oder `"other"` bei `allow_other`, `true`/`false` bei `confirm`, eine ganze Zahl der Skala bei `scale`, Text bei `line` und `text`. Die Frage erscheint, wenn eine der Antworten passt |

`leno ask --check` meldet jeden Verstoß mit Fundstelle, z. B. `steps[0].questions[1].context.why fehlt` oder `steps[1].questions[0].show_if.question verweist auf die unbekannte Frage "x"`.

## Vertrag leno.ask.answers/1

Die Ausgabe von `leno ask <datei>` auf stdout, nachdem der Mensch abgesendet oder abgebrochen hat oder die Zeitgrenze erreicht ist. Die Seite schickt die Antworten in derselben Form an `leno`. `leno` prüft sie vollständig gegen den Fragebogen und gibt sie neu aus, eingerückt und in der Reihenfolge des Fragebogens; Titel und `label` nimmt es aus dem Fragebogen. Abgelehnt werden fremde Felder (oben nur `schema`, `title`, `status`, `answers`; je Antwort nur `value`, `label`, `other`, `note`), unbekannte Fragen, Werte, die nicht zur Art passen, doppelte Werte bei `multi`, `note` ohne `allow_note`, `other` ohne `allow_other`, eine gezeigte Frage ohne Eintrag, eine gezeigte Pflichtfrage ohne Antwort und ein Eintrag für eine bedingte Frage, die nach den übrigen Antworten nicht gezeigt wird (`show_if` wertet `leno` selbst aus).

| Feld | Inhalt |
| --- | --- |
| `schema` | `leno.ask.answers/1` |
| `title` | Titel des Fragebogens |
| `status` | `submitted` (Exit 0), `cancelled` (Abbruch im Browser oder Strg+C, Exit 3), `timeout` (Zeitgrenze, Standard 30 Minuten, Exit 4) oder `interrupted` (von außen beendet mit SIGTERM oder SIGHUP, etwa durch die Zeitgrenze des Werkzeugs, das den Befehl für einen Agenten ausführt; Exit 5) |
| `answers` | nur bei `submitted`: je gezeigter Frage ihre `id` mit einem Objekt; nicht gezeigte bedingte Fragen fehlen |

Je Art: `single` → `value` und `label` der Antwort, bei „Andere Antwort“ `value` `null`, `label` `Andere Antwort` und der Text in `other`; `multi` → `value` und `label` als Listen, freier Text in `other` (nur „Andere Antwort“: `value` und `label` leere Listen); übersprungen `value` `null`, nie eine leere Liste ohne `other`; `line`, `text` → `value` als Text; `confirm` → `value` `true` oder `false`, `label` `Ja`/`Nein`; `scale` → `value` als Zahl, `label` aus `labels` oder die Zahl. Eine optionale Frage ohne Antwort steht mit `value` `null` da; `note` gibt es nur bei `allow_note`.

Der Server dazu hört nur auf `127.0.0.1` mit zufälligem Port; die Seite liegt unter `/<schlüssel>/`, Antworten gehen per POST an `./answer`, ein Abbruch an `./cancel`, beide mit Header `X-Leno-Key`. Falscher Schlüssel im Header oder fremder `Host`: 403, unbekannter Pfad: 404, ungültige Antworten: 400 (es läuft weiter), schon abgesendet oder abgebrochen: 409; das erste Absenden gilt. Danach endet der Server.
