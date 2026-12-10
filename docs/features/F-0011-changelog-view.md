---
id: F-0011
---
# Feature: Changelog im Mod

## Verhalten und Nutzen
Als jemand, der wissen will, was sich im Projekt zuletzt getan hat, sehe ich im Mod einen Reiter „Changelog“: die Einträge aus `CHANGELOG.md` und darüber, was seit dem letzten Eintrag passiert ist, aber noch nicht im Changelog steht – je Intent zusammengefasst. Mit einem Klick bitte ich den Agenten, den fehlenden Eintrag zu ergänzen. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktion „Zeigen“ („Was wurde dort getan?“).

## Umfang und Grenzen

### Einträge
- Quelle ist `CHANGELOG.md` im Stamm des Repos (anderer Ort: `changelog:` in `leno.yaml`).
- Ein Eintrag ist ein `##`-Abschnitt, z. B. `## 0.3.0 – 2026-12-10` oder `## 2026-12-10`, mit seinen Punkten. Neueste oben, wie in der Datei. Form nach „Keep a Changelog“ wird gelesen, ist aber nicht Pflicht (Vorschlag, offen).
- Nennt ein Punkt einen Intent (`I-0011`), wird er als Verweis erkannt.

### Noch nicht im Changelog
- Die Commits, die von `HEAD` erreichbar sind, aber nicht von dem jüngsten Commit `c`, der das Changelog geändert hat (`git log -1 --format=%H -- <Changelog-Datei>`), also `c..HEAD` ohne Merge-Commits (Vorschlag, offen). Merge-Commits zählen nicht selbst, nur die Commits, die sie zusammenführen.
- Je Intent eine Gruppe aus den Zeilen `Task: I-xxxx/Tn`, mit Titel des Intents und Anzahl der Commits. Erkannt wird eine Task-Zeile nach derselben Regel wie in der Commit-Prüfung von `leno check` (`tasksIn` in [check.go](../../cli/internal/check/check.go)): eine eigene Zeile an beliebiger Stelle der Nachricht, nicht nur im Trailer-Block. Was die Prüfung als Task-Commit annimmt, zeigt der Reiter also auch bei dessen Intent (Vorschlag, offen). Jeder andere Commit steht unter „ohne Intent“.
- Ein Klick auf eine Gruppe legt einen Prompt ins Eingabefeld, z. B. „Ergänze CHANGELOG.md um I-0011 (Feature-IDs und verschachtelte Übersicht) @docs/intents/I-0011-feature-ids.md“. Titel und Kennungen im Prompt werden wie in den übrigen Reitern bereinigt: Steuer-, Zeilentrenn- und Richtungszeichen werden zu Leerzeichen ([textsafe](../../cli/internal/textsafe/textsafe.go), im Mod dieselbe Zeichenklasse). Abgeschickt wird erst mit Enter; was im Titel eines Intents steht, sieht man also vorher im Eingabefeld.

### Objekttyp Changelog-Eintrag (`changelog`)
Nach [object-model](F-0007-object-model.md) und [add-object-type](../../.agents/skills/add-object-type/SKILL.md):

- **Erkennen:** `CHANGELOG.md` im Stamm bzw. der Ort aus `leno.yaml`; jeder `##`-Abschnitt ist ein Eintrag.
- **Auslesen:** Überschrift, Version und Datum (falls vorhanden), Punkte, genannte Intents, Zeile.
- **Prüfen:** Eintrag ohne Punkte; genannter Intent, den es nicht gibt (Hinweis).
- **Erzeugen:** entfällt; Einträge schreibt der Agent im Rahmen eines Tasks mit der Pflicht `changelog` ([leno-intent](../../leno-guide/skills/leno-intent/SKILL.md)). Die Pflicht folgt schon heute dem Ort aus `changelog:` in `leno.yaml`, Standard `CHANGELOG.md`.
- **Darstellen:** im Reiter „Changelog“, wie oben.

### Ein Aufruf
`leno changelog --json` liefert Einträge und die Gruppen „noch nicht im Changelog“ in einem Aufruf (neuer Vertrag `leno.changelog/1` in [smr/contract](../../smr/contract/README.md)); ohne `--json` dasselbe lesbar.

Nicht dazu gehören: den Changelog automatisch schreiben, Versionsnummern vergeben, ein Release ausliefern (Ablauf „Release“ im [workflow-builder](F-0015-workflow-builder.md)).

## Akzeptanzkriterien
- AC-01: Der Reiter „Changelog“ zeigt die Einträge aus `CHANGELOG.md`, neueste zuerst, je mit Überschrift und Punkten.
- AC-02: Über den Einträgen steht „Noch nicht im Changelog“: die Commits in `c..HEAD` ohne Merge-Commits, wobei `c` der jüngste Commit ist, der das Changelog geändert hat, je Intent mit Titel und Anzahl zusammengefasst; Commits ohne Task-Zeile `Task: I-xxxx/Tn` nach der Regel der Commit-Prüfung unter „ohne Intent“.
- AC-03: Ein Klick auf eine Gruppe legt einen Prompt zum Ergänzen des Changelogs mit Verweis auf den Intent ins Eingabefeld, ohne abzuschicken.
- AC-04: `leno changelog --json` liefert Einträge und Gruppen in einem Aufruf nach dem Vertrag `leno.changelog/1`; ohne `--json` dasselbe lesbar.
- AC-05: Gibt es kein `CHANGELOG.md`, sagt der Reiter das; unter „Noch nicht im Changelog“ stehen die Commits seit Beginn (höchstens die letzten 200, Vorschlag, offen), und der Klick schlägt vor, `CHANGELOG.md` anzulegen.
- AC-06: Ein Klick auf einen Eintrag legt einen Verweis auf seine Zeile ins Eingabefeld.
- AC-07: Die Tests des Mods zeigen den Reiter aus der echten Ausgabe von `leno` für dieses Repo.
- AC-08: Die Pflicht `changelog` ist erfüllt, wenn die Datei am Ort aus `changelog:` in `leno.yaml` geändert wurde, Standard `CHANGELOG.md` (bestehendes Verhalten, belegt durch einen Test; der Skill leno-intent beschreibt es).

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| Commit mit Trailern zu mehreren Intents | erscheint in jeder dieser Gruppen |
| Trailer nennt einen Intent, den es nicht mehr gibt | Gruppe mit der Kennung und dem Hinweis „Intent nicht gefunden“ |
| `CHANGELOG.md` ohne `##`-Abschnitte | der ganze Text ist ein Eintrag, dazu ein Hinweis |
| `CHANGELOG.md` nur in der Arbeitskopie geändert, nicht committet | maßgeblich ist der letzte Commit, der sie geändert hat (Vorschlag, offen) |
| Changelog auf einem Seiten-Branch geändert, auf der Hauptlinie parallel weitere Commits, dann gemergt | `c` ist der Commit auf dem Seiten-Branch; die parallelen Commits der Hauptlinie sind von `c` nicht erreichbar und stehen unter „Noch nicht im Changelog“ (Vorschlag, offen) |
| Intent-Titel oder Trailer enthält Steuerzeichen oder einen Zeilenumbruch | Titel im Prompt bereinigt (Leerzeichen statt Steuerzeichen); eine Zeile, die die Regel der Commit-Prüfung nicht erfüllt, zählt nicht |
| Task-Zeile mitten im Text, durch eine Leerzeile von weiteren Trailern getrennt oder klein geschrieben (`task: I-0011/T1`) | zählt wie in der Commit-Prüfung zum Intent |
| Task-Zeile mit Text davor oder danach in derselben Zeile | Commit steht unter „ohne Intent“, wie ihn auch die Prüfung nicht als Task-Commit nimmt |
| Task-Zeile mit Kennung in anderer Form (`Task: I-11/T1`) | Gruppe „I-11“ mit dem Hinweis „Intent nicht gefunden“ |
| Flacher Klon ohne vollständige Historie | Hinweis, dass ältere Commits fehlen; Gruppen aus dem, was da ist |
| Repo ohne Commits | leere Liste mit Hinweis |
| Arbeitsordner mit mehreren Repos, Auswahl „alle“ | Hinweis, dass ein Repo gewählt werden muss ([multi-repo](F-0006-multi-repo.md)) |
| `leno` kennt `changelog` noch nicht | Hinweis „leno ist zu alt“ wie bei den anderen Reitern |

## Verweise und offene Fachfragen
- Arbeitsstand: [I-0012](../intents/I-0012-changelog-view.md).
- Offen: Format des Changelogs festlegen („Keep a Changelog“ oder freie `##`-Abschnitte)? Vorschlag: frei lesen, im Leno Guide „Keep a Changelog“ empfehlen.
- Offen: Platz des Reiters. Vorschlag: nach „Arbeit“.
