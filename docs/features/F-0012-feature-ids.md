---
id: F-0012
---
# Feature: Feature-IDs

## Verhalten und Nutzen
Als jemand, der mit Agenten an einem Repo arbeitet, erkenne ich jedes Feature an einer festen, kurzen Kennung wie `F-0003`, so wie Intents (`I-0011`) und Entscheidungen (`ADR-0006`). Intents, Tasks, Commits und Gespräche nennen ein Feature damit eindeutig, auch wenn sich sein Name ändert. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktionen „Verstehen“ und „Prüfen“.

## Umfang und Grenzen

### Kennung
- Form: `F-` und vier Ziffern, fortlaufend je Repo. Eine Kennung wird nie neu vergeben, auch nicht nach dem Löschen eines Features (AC-11; wie `leno` gelöschte Kennungen findet, steht unter „Grenzfälle“).
- Sie steht im Dateinamen (`F-0003-<slug>.md`) und als `id: F-0003` im Kopf der Datei; beides muss übereinstimmen. Features bekommen dafür einen YAML-Kopf, der vorerst nur `id:` enthält (Vorschlag, offen).
- Der englische Slug bleibt als lesbarer Teil des Dateinamens.
- Intents nennen ihr Feature mit der Kennung: `feature: F-0003`.

### Jeder Typ mit Kennung
Dasselbe Muster gilt für jeden Objekttyp mit eigener Kennung: ein Präfix je Typ (`F-` Feature, `I-` Intent, `ADR-` Entscheidung, `N-` Eintrag im [Eingang](F-0013-inbox.md)), fortlaufende Nummer, Kennung im Dateinamen. Konzepte und Komponenten bekommen keine Kennung; sie heißen nach ihrem Ordner. Wer einen neuen Typ anlegt, legt sein Präfix fest ([add-object-type](../../.agents/skills/add-object-type/SKILL.md)).

### Objekttyp Feature (`feature`) – Änderung
Ergänzt den Objekttyp aus [object-model](F-0007-object-model.md):

- **Erkennen:** unverändert über die Ablage.
- **Auslesen:** `id` ist die Kennung aus dem Kopf; der Name ohne Kennung kommt als eigenes Feld `slug` dazu.
- **Vertrag:** Weil sich die Bedeutung von `id` und damit die Beziehungen (`feature:<id>`) ändern, wird daraus die neue Fassung `leno.objects/2`, nicht nur ein zusätzliches Feld; ein Client, der nur `/1` kennt, zeigt dann wie vorgesehen einen Hinweis statt falsch verstandener Daten ([smr/contract](../../smr/contract/README.md)) (Vorschlag, offen). Der Mod wird mit umgestellt; die VS-Code-Ansicht zeigt den Hinweis, bis sie nachzieht.
- **Prüfen:** fehlende Kennung, doppelt vergebene Kennung, Kennung in falscher Form, Dateiname und Kopf passen nicht zusammen – jeweils mit Datei und Zeile. Nennt ein Intent ein Feature noch mit dem alten Namen, nennt die Meldung die passende Kennung. In einem Repo, das noch nicht umgestellt ist, gilt der „Übergang“ unten.
- **Erzeugen:** `leno new feature` vergibt die nächste freie Kennung (über alle Branches, wie bei Intents) und legt `F-xxxx-<slug>.md` aus der in der CLI eingebetteten Vorlage an ([ADR-0005](../adr/ADR-0005-templates-in-cli.md)).
- **Darstellen:** Kennung vor dem Titel, z. B. „F-0003 Feature-IDs“ ([nested-overview](F-0014-nested-overview.md)).

### Bestehende Repos umstellen
`leno migrate feature-ids` stellt ein Repo um: Es vergibt Kennungen, benennt die Dateien um, setzt den Kopf und passt `feature:` in Intents und alle Links auf die Dateien an. Ohne Bestätigung zeigt es nur, was es ändern würde. Reihenfolge der Kennungen: nach dem ersten Commit der Datei, bei gleichem Zeitpunkt alphabetisch (Vorschlag, offen).

Übergang: Solange kein Feature eines Repos eine Kennung hat, meldet `leno validate` fehlende Kennungen nur als Hinweis, und ein Intent darf sein Feature noch mit dem Namen nennen (`feature: <slug>`). Sobald ein Feature eine Kennung hat, ist beides ein Fehler; beim alten Namen nennt die Meldung die passende Kennung (Vorschlag, offen). So bricht ein neues `leno` keine Repos, die noch nicht umgestellt sind.

### Kriterien anderer Features nennen
Mit Kennungen kann ein Task ein Kriterium eines anderen Features eindeutig nennen: `covers: [F-0005/AC-01]`. Ohne Präfix gilt weiterhin das Feature des Intents (Vorschlag, offen).

### Beschreibung
Die Skills [leno-core-function](../../leno-guide/skills/leno-core-function/SKILL.md) (Ort und Name eines Features), [leno-intent](../../leno-guide/skills/leno-intent/SKILL.md) (`feature:` nennt die Kennung), [leno-cli](../../leno-guide/skills/leno-cli/SKILL.md) (Befehle) und [add-object-type](../../.agents/skills/add-object-type/SKILL.md) (Präfix je Typ) beschreiben die Kennung, jeder nur seinen Teil.

Nicht dazu gehören: Kennungen für Konzepte und Komponenten, Umbenennen von Intents oder ADRs, Kennungen über Repo-Grenzen hinweg.

## Akzeptanzkriterien
- AC-01: `leno new feature --title "…" --slug <slug>` legt `F-xxxx-<slug>.md` mit der nächsten freien Kennung und `id: F-xxxx` im Kopf an; die Kennung ist auch auf keinem anderen Branch vergeben.
- AC-02: `leno validate` meldet ein Feature ohne Kennung, eine doppelt vergebene Kennung, eine Kennung in falscher Form sowie Dateiname und Kopf, die nicht zusammenpassen, jeweils mit Datei und Zeile.
- AC-03: Ein Intent nennt sein Feature mit `feature: F-xxxx`. Nennt er eine Kennung, die es nicht gibt, oder noch den alten Namen, meldet `leno validate` das mit Datei und Zeile; beim alten Namen nennt die Meldung die passende Kennung. Solange noch kein Feature des Repos eine Kennung hat, ist der alte Name gültig (siehe „Übergang“).
- AC-04: `leno objects --json` liefert je Feature die Kennung als `id` und den Namen ohne Kennung als `slug`; Beziehungen nennen die Kennung; die Ausgabe hat das Format `leno.objects/2` (Vorschlag, offen).
- AC-05: `leno migrate feature-ids` zeigt in einem Repo ohne Kennungen zuerst, welche Dateien es umbenennt und welche Verweise es ändert, und ändert dabei nichts.
- AC-06: Bestätigt, vergibt `leno migrate feature-ids` die Kennungen, benennt die Dateien um, setzt den Kopf und passt `feature:` in Intents und alle Links an; danach meldet `leno validate` keinen Fehler, und ein zweiter Aufruf ändert nichts.
- AC-07: Dieses Repo ist mit `leno migrate feature-ids` umgestellt.
- AC-08: Die Skills leno-core-function, leno-intent, leno-cli und add-object-type beschreiben die Kennung, jeder nur seinen Teil.
- AC-09: Der Mod zeigt Features mit der Kennung vor dem Titel.
- AC-10 (Vorschlag, offen): Ein Task kann mit `covers: [F-xxxx/AC-yy]` ein Kriterium eines anderen Features nennen; es zählt im Fortschritt jenes Features.
- AC-11: `leno new feature` vergibt die Kennung eines gelöschten Features nicht neu, auch wenn sie die höchste war.

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| Datei heißt schon `F-0003-…`, hat aber keinen Kopf | Die Umstellung übernimmt die Nummer aus dem Dateinamen und ergänzt den Kopf |
| Zwei Branches legen gleichzeitig ein Feature an | Die nächste freie Kennung zählt über alle Branches; ist sie trotzdem doppelt (z. B. Branch nicht abgerufen), meldet `leno validate` es spätestens nach dem Zusammenführen |
| Ein Feature wird gelöscht | Seine Kennung wird nicht neu vergeben (AC-11); Lücken bleiben. Wie: nächste = höchste je vergebene + 1, gelöschte zählen über die Git-Historie (Vorschlag, offen) |
| Umstellung bei offenen Änderungen im Repo | bricht ab und bittet, erst zu committen (Vorschlag, offen) |
| Link mit Anker (`feature.md#abschnitt`) | Der Anker bleibt beim Umbenennen erhalten |
| Link in einer Datei außerhalb der Ablage (README, Skills) | wird ebenfalls angepasst; Links in Code-Blöcken bleiben unverändert |
| Eigene Feature-Vorlage in `leno.yaml` ohne Kopf | `leno new feature` setzt `id:` trotzdem (Vorschlag, offen) |
| Repo noch nicht umgestellt, neues `leno` | fehlende Kennungen sind Hinweise, keine Fehler (siehe „Übergang“) |
| Intent nennt sein Feature mit dem Namen, Repo noch nicht umgestellt | gültig, keine Meldung; nach der Umstellung ein Fehler mit der passenden Kennung (siehe „Übergang“) |

## Verweise und offene Fachfragen
- Arbeitsstand: [I-0011](../intents/I-0011-feature-ids.md). Baut auf [object-model](F-0007-object-model.md) und [intent-workflow](F-0005-intent-workflow.md) auf; die Darstellung beschreibt [nested-overview](F-0014-nested-overview.md).
- Offen: Braucht die Kennung ein ADR? Vorschlag: nein, sie folgt dem Muster der Intents und ADRs.
- Offen: Was steht außer `id:` im Kopf eines Features? Vorschlag: vorerst nichts.
