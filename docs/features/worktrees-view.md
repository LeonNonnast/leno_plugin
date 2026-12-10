# Feature: Worktrees im Blick

## Verhalten und Nutzen
Als jemand, der mehrere Agenten parallel in eigenen Worktrees arbeiten lässt, sehe ich im Reiter „Worktrees“, was in jedem davon läuft, wie weit er von der Basis entfernt ist und ob er noch gebraucht wird. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktion „Zeigen“, Frage „Was läuft gerade?“.

## Umfang und Grenzen
Je Worktree: Branch, Vorsprung und Rückstand zur Basis, Anzahl offener (nicht committeter) Dateien und der letzte Commit mit Zeitpunkt. Die Basis ist `base_branch` aus `leno.yaml`, sonst `main`.

Zustand je Worktree:

- **aktiv:** offene Änderungen oder letzter Commit jünger als 24 Stunden (Grenze: Vorschlag, offen),
- **ruhend:** weder offene Änderungen noch ein Commit innerhalb dieser Grenze,
- **erledigt:** Branch ist in die Basis gemergt oder sein Intent steht auf `done`.

`leno worktrees --json` liefert die Liste. Ein Klick legt einen Verweis auf den Worktree ins Eingabefeld.

Nicht dazu gehören: Anlegen, Wechseln oder Löschen von Worktrees, entfernte Branches ohne Worktree.

## Akzeptanzkriterien
- AC-01: Der Reiter „Worktrees“ zeigt jeden Worktree des Repos mit Branch, Vorsprung und Rückstand zur Basis, offenen Dateien und letztem Commit.
- AC-02: Die Basis ist `base_branch` aus `leno.yaml`; ohne Angabe gilt `main`.
- AC-03: Jeder Worktree trägt genau einen Zustand: erledigt vor aktiv vor ruhend.
- AC-04: Ein Worktree, dessen Branch gemergt ist oder dessen Intent auf `done` steht, gilt als erledigt.
- AC-05: `leno worktrees --json` liefert dieselbe Liste maschinenlesbar.
- AC-06: Die Kennzahl „aktive Worktrees“ der Startseite ([overview-start](overview-start.md)) zählt die aktiven.

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| Nur der Haupt-Worktree | eine Zeile, kein Fehler |
| Detached HEAD | Zeile mit „kein Branch“, Vorsprung und Rückstand zum Commit der Basis |
| Basis-Branch existiert nicht | Vorsprung und Rückstand „unbekannt“, Meldung nennt `base_branch` |
| Worktree-Ordner gelöscht, aber noch eingetragen | Zeile als „fehlt“ markiert |
| Branch nennt keinen Intent | Zustand nur aus Commits und Änderungen |
| Intent `done`, aber offene Änderungen | erledigt, mit Hinweis auf offene Dateien |

## Verweise und offene Fachfragen
- Arbeitsstand: [I-0009](../intents/I-0009-worktrees-view.md); baut auf [object-model](object-model.md) auf.
- Offen: Zählt ein Squash-Merge als gemergt, obwohl die Commits nicht in der Basis liegen? Vorschlag: zusätzlich „Intent `done`“ als Kriterium, wie oben.
