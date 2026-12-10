---
id: F-0006
---
# Feature: Mehrere Repos in einem Arbeitsordner

## Verhalten und Nutzen
Als jemand, der in einem Arbeitsordner mit mehreren Repos arbeitet, sehe ich die Projektübersicht für jedes Repo und für alle zusammen und schalte zwischen ihnen um. So muss ich die Sitzung nicht wechseln, um ein anderes Repo zu verstehen. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktion „Zeigen“.

## Umfang und Grenzen
- Ist der Arbeitsordner selbst kein Repo, enthält aber Repos (direkte Unterordner), ist er ein Workspace.
- `leno overview --workspace` liefert die Übersicht nach [overview-start](F-0008-overview-start.md) je Repo und die Summe der Kennzahlen.
- Der Mod zeigt oben rechts eine Auswahl der Repos und „alle“; die Auswahl gilt für alle Reiter.
- Kennzahlen erscheinen je Repo und als Summe.

Nicht dazu gehören: Repos tiefer als eine Ebene unter dem Arbeitsordner, gemeinsame Objekte über Repo-Grenzen (z. B. ein Feature, das in zwei Repos umgesetzt wird).

## Akzeptanzkriterien
- AC-01: In einem Workspace liefert `leno overview --workspace` die Übersicht je Repo und die Summe der Kennzahlen in einem Aufruf.
- AC-02: Der Mod zeigt oben rechts eine Auswahl aller Repos und „alle“; nach dem Umschalten zeigen alle Reiter das gewählte Repo.
- AC-03: Bei „alle“ sind die Kennzahlen die Summe der Repos; ausgenommen ist „aktive Worktrees“, weil `leno worktrees` je Repo läuft (Ausnahme: Vorschlag, offen).
- AC-04: Ist der Arbeitsordner selbst ein Repo, erscheint keine Auswahl, und die Übersicht verhält sich wie bisher.

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| Workspace ohne Repo | Hinweis, keine Auswahl |
| Ein Repo liefert keine lesbare Übersicht | Repo erscheint mit Meldung; Summe nennt, dass es fehlt |
| Repo ohne `leno.yaml` | Standardablage gilt, wie in einem einzelnen Repo |
| Sehr viele Repos | Auswahl bleibt bedienbar (z. B. Liste mit Suche) |
| Verschachtelte Repos (Submodule) | nur die oberste Ebene zählt |
| Weitere Worktrees eines Repos im selben Arbeitsordner | erscheinen in der Liste mit „Worktree von …“, zählen aber nicht in der Summe, damit kein Projekt doppelt zählt (Vorschlag, offen) |
| Ein späteres Lesen der Repos schlägt fehl (z. B. Zeitüberschreitung) | die zuletzt gelesene Liste und die Auswahl bleiben, der Fehler erscheint als Hinweis |

## Verweise und offene Fachfragen
- Arbeitsstand: [I-0010](../intents/I-0010-multi-repo.md); folgt nach [overview-start](F-0008-overview-start.md), [work-progress](F-0009-work-progress.md), [architecture-view](F-0001-architecture-view.md), [files-view](F-0003-files-view.md) und [worktrees-view](F-0010-worktrees-view.md).
- Offen: Soll die Auswahl je Sitzung gemerkt werden? Umgesetzt: Sie gilt für die ganze Sitzung, eine neue Sitzung beginnt bei „alle“ (Vorschlag, offen).
- Offen: Gibt es Kennzahlen, deren Summe nichts aussagt (z. B. Fortschritt)? Vorschlag: Fortschritt bei „alle“ als Summe der Kriterien, nicht als Mittelwert. Umgesetzt: Summiert werden die Kennzahlen der Startseite; „aktive Worktrees“ fehlt bei „alle“, weil `leno worktrees` je Repo läuft (Vorschlag, offen).
- Offen: Was zeigen Architektur, Arbeit, Dateien und Worktrees bei „alle“? Umgesetzt: einen Hinweis, ein Repo zu wählen; nur Start zeigt die Summe und jedes Repo (Vorschlag, offen).
- Offen: Je Repo liefert `leno overview --workspace` nur die Kennzahlen, weder Konzepte noch Objekte; die holt der Mod nach der Wahl mit `leno overview --json` im Ordner des Repos ([Vertrag](../../smr/contract/README.md#vertrag-lenoworkspace1); Vorschlag, offen).
- Offen: Versteckte Ordner, Verweise (Symlinks) und Ordnernamen mit Leerzeichen zählen nicht bzw. sind nicht wählbar (Vorschlag, offen).
