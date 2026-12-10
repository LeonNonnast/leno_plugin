---
id: F-0005
---
# Feature: Arbeiten mit Intents über leno

## Verhalten und Nutzen
Damit jede Änderung verlässlich einen Intent hat, legt `leno` Intents an, zeigt ihren Stand und verhindert Änderungen ohne Intent – für Menschen und Agenten gleich. Heute hängt das davon ab, dass ein Agent den Skill [leno-intent](../../leno-guide/skills/leno-intent/SKILL.md) rechtzeitig befolgt; das geschieht nicht zuverlässig. Richtung und Grenzen der CLI: [cli/CONCEPT.md](../../cli/CONCEPT.md).

## Umfang und Grenzen
Befehls- und Feldnamen in diesem Feature sind Beispiele, keine Festlegung.

### Begriffe
- **Aktiver Intent** (Vorschlag, offen): Der aktuelle Branch nennt die ID eines Intents, dessen Status `in_progress` oder `review` ist. Ein Intent mit `planned` erlaubt nur Planungsdateien, wie die bisherige Regel L1.
- **Planungsdatei:** Intent, Feature, ADR, TRD und das Konzept aus `leno.yaml` (`concept`, z. B. `CONCEPT.md` im Wurzelordner) – genau die Menge, die L1 für `planned` erlaubt. Ein `CONCEPT.md` in einem Unterordner zählt nicht dazu.

### Intent anlegen
Ein Schritt (z. B. `leno intent new "Titel"`) vergibt die nächste freie ID, legt den Branch und die Intent-Datei aus der Leno-Vorlage an und verknüpft auf Wunsch das zugehörige Feature.

### Verknüpfung mit Features
Ein Intent kann sein Feature nennen, ein Task die Akzeptanzkriterien, die er erfüllt. Beide Angaben sind freiwillig; Änderungen ohne Feature (Bugfix, Refactoring) lassen sie weg.

### Stand anzeigen
Für den aktuellen Branch: aktiver Intent und offene Tasks. Je Feature: Fortschritt aus den Akzeptanzkriterien, die erledigte Tasks abdecken (AC-05 ist die maßgebliche Definition). Die Darstellung von Intents folgt als Objekttyp im Feature [object-model](F-0007-object-model.md); den Fortschritt zeigt [work-progress](F-0009-work-progress.md).

### Sperre vor Änderungen
Ein Agenten-Hook fragt `leno` vor jeder Dateiänderung, ob ein Intent aktiv ist. Planungsdateien bleiben frei.

### Prüfung bei Commit und in der CI
Die bestehenden Regeln aus [leno-intent](../../leno-guide/skills/leno-intent/SKILL.md) laufen über dieselbe CLI: beim Commit über den Git-Hook, in der CI über alle Commits eines PRs. Die Logik lebt in `leno` ([ADR-0004](../adr/ADR-0004-intent-logic-in-cli.md)).

### Nacharbeit an erledigten Intents
Ein erledigter oder abgebrochener Intent bleibt, wie er ist; neue Arbeit dazu, etwa ein Befund aus dem Review nach dem Merge, bekommt einen Folge-Intent, der den erledigten verlinkt (Vorschlag, offen). `leno intent new --followup I-xxxx "Titel"` legt ihn an und übernimmt das Feature des erledigten Intents. Die Commit-Prüfung lehnt einen Commit, der auf dem Branch eines erledigten Intents arbeitet oder eine Task-Zeile zu ihm trägt, weiter ab, nennt aber genau diesen Weg; eine begründete Ausnahme (`Leno-Exempt`) bleibt der Notausgang, etwa für eine reine Statuskorrektur nach dem Merge.

### Hinweis beim Sitzungsstart
Zu Beginn einer Sitzung zeigt `leno` den Stand des Branches, z. B. „kein Intent aktiv“ oder „I-0002, T1 offen“.

Nicht dazu: Planung und Inhalt der Intents (bleibt beim Skill), Darstellung in Mod und VS Code (Features [object-model](F-0007-object-model.md) und [work-progress](F-0009-work-progress.md)), Einrichtung im Zielprojekt (siehe offene Fragen).

## Akzeptanzkriterien
- AC-01: Ein Befehl legt einen Intent mit der nächsten freien ID, passendem Branch und Intent-Datei aus der Leno-Vorlage an; der neue Intent erscheint danach im Stand des Branches.
- AC-02: Wird ein Feature angegeben, nennt der neue Intent es; ein nicht existierendes oder mehrdeutiges Feature wird abgelehnt, ohne dass etwas angelegt wird.
- AC-03: Die Prüfung meldet jeden Verweis auf ein nicht existierendes Feature oder Akzeptanzkriterium mit Datei und Zeile.
- AC-04: Ein Befehl zeigt für den aktuellen Branch den aktiven Intent und seine offenen Tasks.
- AC-05: Für jedes Feature ist abrufbar, welche seiner Akzeptanzkriterien durch erledigte Tasks abgedeckt sind (z. B. „2 von 7“).
- AC-06 (Vorschlag, offen – Sperren statt Warnen, mit `mode: warn` nur melden): Ist kein Intent aktiv, wird eine Änderung an einer Datei, die keine Planungsdatei ist, vor dem Schreiben abgefangen; die Meldung nennt den Befehl zum Anlegen.
- AC-07: Änderungen an Planungsdateien sind ohne aktiven Intent möglich.
- AC-08: Die bestehenden Regeln L1–L4 und L6 gelten bei Commit und in der CI unverändert, ergänzt um AC-03.
- AC-09: Beim Sitzungsstart erscheint der Stand des Branches als Hinweis.
- AC-10: Jede genutzte Ausnahme (`Leno-Exempt`) ist im Stand sichtbar.
- AC-11: Jede Meldung nennt in Alltagssprache den nächsten Schritt; auf Wunsch liefert jeder Befehl dieselbe Auskunft maschinenlesbar.
- AC-12 (Vorschlag, offen): Arbeitet ein Commit auf dem Branch eines erledigten oder abgebrochenen Intents oder trägt er eine Task-Zeile zu einem solchen Intent, nennt die Ablehnung als nächsten Schritt einen Folge-Intent mit `leno intent new --followup <kennung>` und die begründete Ausnahme als Notausgang.
- AC-13: `leno intent new --followup <kennung>` legt einen Intent an, der im Abschnitt „Bezug und Änderung“ auf den erledigten Intent verweist und ohne `--feature` dessen Feature übernimmt; einen unbekannten oder noch nicht erledigten Intent lehnt es ab, ohne etwas anzulegen.
- AC-14: Wird ein Commit mit `git commit --amend` ergänzt, zählt die Commit-Prüfung für die Pflichten eines Tasks alle Dateien des ganzen Commits, nicht nur die neu hinzugefügten; kann `leno` ein Amend nicht erkennen, nennt die Meldung zu L3 diesen Fall und den Ausweg.

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| `main` ohne Intent | Stand meldet „kein Intent aktiv“; Änderungen außer Planungsdateien werden abgefangen (siehe AC-06) |
| `mode: warn` in `leno.yaml` | Sperre meldet nur und lässt die Änderung durch, wie die Commit-Prüfung (Vorschlag, offen) |
| Intent ist `planned` | gilt nicht als aktiv (Vorschlag, offen); nur Planungsdateien sind frei |
| Branch ohne Intent-ID, detached HEAD | gilt als „kein Intent aktiv“; Meldung nennt den Befehl zum Anlegen |
| Branch fällt unter `exempt_branches` | keine Sperre, keine Prüfung; im Stand als Ausnahme sichtbar |
| Branch nennt einen Intent, den es nicht gibt | Prüfung und Sperre melden den fehlenden Intent und den Befehl zum Anlegen |
| Intent ist `done` oder `cancelled` | gilt nicht als aktiv; neue Änderungen brauchen einen neuen Intent, Nacharbeit einen Folge-Intent (`--followup`, Vorschlag, offen) |
| Folge-Intent zu einem Intent, der noch `in_progress` oder `review` ist | wird abgelehnt; die Meldung nennt den Branch des Intents, auf dem weitergearbeitet wird |
| `git commit --amend` ergänzt die Task-Zeile oder eine Datei | geprüft wird der ganze Commit gegen seinen Vorgänger, wie später in der CI |
| Ausnahme per `Leno-Exempt` | wird angenommen, aber im Stand sichtbar gemacht |
| Änderung über die Shell statt über Datei-Werkzeuge | der Hook greift nicht; Commit- und CI-Prüfung bleiben das Sicherheitsnetz |
| `leno` fehlt oder bricht ab | Hook meldet das verständlich und lässt die Änderung durch (Vorschlag, offen); Commit- und CI-Prüfung bleiben das Sicherheitsnetz |
| Client ohne Hooks (z. B. Codex, ungeprüft) | keine Sperre, kein Sitzungshinweis; Commit- und CI-Prüfung greifen |
| Task nennt Akzeptanzkriterien, Intent nennt kein Feature | Prüfung meldet den fehlenden Feature-Bezug |
| Feature-Name passt zu mehreren Features (z. B. in mehreren Ablagen) | wird abgelehnt mit Liste der Treffer |
| Akzeptanzkriterium wird nach Abschluss entfernt oder umbenannt | Prüfung meldet den verwaisten Verweis; der Fortschritt zählt es nicht mehr |
| Tasks auf ungemergten Branches oder `cancelled` | zählen nicht zum Fortschritt (Vorschlag, offen) |
| Ein Akzeptanzkriterium durch mehrere Tasks abgedeckt | zählt einmal, sobald einer davon erledigt ist (Vorschlag, offen) |
| Anlegen, wenn der Branch schon existiert | wird abgelehnt, nichts wird angelegt |
| Anlegen mit ungesicherten Änderungen | wird abgelehnt oder fragt nach; nichts geht verloren |
| Anlegen ohne `leno.yaml` | Standardablage gilt; Meldung nennt, wo der Intent liegt |
| ID ist auf einem entfernten Branch schon vergeben | nächste freie ID berücksichtigt alle bekannten Branches; Konflikt wird gemeldet |
| Mehrere Ablagen im Repo (z. B. `docs/features/` im Stamm und in einem Unterordner) | Features und Intents werden in allen Ablagen gefunden; doppelte IDs werden gemeldet |

## Verweise und offene Fachfragen
- Konzept: [cli/CONCEPT.md](../../cli/CONCEPT.md); Entscheidungen: [ADR-0001](../adr/ADR-0001-marketplace-cli.md), [ADR-0004](../adr/ADR-0004-intent-logic-in-cli.md). Arbeitsstand: [I-0001](../intents/I-0001-intent-workflow.md).
- Offen: Sperrt der Hook oder warnt er nur? Vorschlag, umgesetzt: Ohne aktiven Intent sperrt er (auf `main` wie auf jedem Branch), mit `mode: warn` meldet er nur; auf einem Branch mit aktivem Intent ist alles frei – Leon entscheidet.
- Offen: Definition „aktiver Intent“ (Vorschlag oben, so umgesetzt: `in_progress` oder `review`).
- Offen: Welche Befehle meint AC-11 mit „jeder Befehl“? Vorschlag, umgesetzt: alle Befehle, die Auskunft geben (`intent new`, `current`, `guard`, `status`, `next-id`, `validate`, `check`), haben `--json`; die Hooks antworten ohnehin als JSON.
- Offen: Verhalten, wenn `leno` fehlt oder abbricht – Vorschlag, umgesetzt: warnen und durchlassen, weil Commit- und CI-Prüfung ohnehin greifen und ein kaputtes Werkzeug die Arbeit nicht anhalten soll – Leon entscheidet.
- Offen: Die Commit-Prüfung (L7) sucht Features nur in `features_dir`, `leno validate` auch über Kopf und Ablage-Konvention. Damit `leno intent new` keinen Intent anlegt, den die Commit-Prüfung ablehnt, nimmt es mit `--feature` nur Features aus `features_dir` an (Vorschlag, offen; betrifft AC-03 bei mehreren Ablagen).
- Offen: Nacharbeit an erledigten Intents über einen Folge-Intent statt Wiederöffnen oder Ausnahme (Vorschlag, offen, siehe „Nacharbeit an erledigten Intents“ und [leno-intent](../../leno-guide/skills/leno-intent/SKILL.md)). Wiederöffnen hieße, dass ein schon gemergter Intent wieder Arbeit sammelt; die Ausnahme macht die Nacharbeit im Stand unsichtbar. Ob der Verweis ein eigenes Feld im Kopf bekommt (z. B. `followup:`), ist offen; vorerst steht er als Link im Text – Leon entscheidet.
- Offen: Mehrere Ablagen in einem Repo – wie werden sie benannt, und gilt eine ID-Folge für alle?
- Offen: Wem gehört die Einrichtung im Zielprojekt (Hooks, CI, `leno.yaml`)? Vorschlag: Feature [Installation](F-0004-installation.md) oder eigenes Feature „Projekt einrichten“.
- Offen: endgültige Befehlsnamen; lädt Codex Hooks aus Plugins (ungeprüft, betrifft AC-06 und AC-09)?
