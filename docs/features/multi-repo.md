# Feature: Mehrere Repos in einem Arbeitsordner

## Verhalten und Nutzen
Als jemand, der in einem Arbeitsordner mit mehreren Repos arbeitet, sehe ich die Projektübersicht für jedes Repo und für alle zusammen und schalte zwischen ihnen um. So muss ich die Sitzung nicht wechseln, um ein anderes Repo zu verstehen. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktion „Zeigen“.

## Umfang und Grenzen
- Ist der Arbeitsordner selbst kein Repo, enthält aber Repos (direkte Unterordner), ist er ein Workspace.
- `leno overview --workspace` liefert die Übersicht nach [overview-start](overview-start.md) je Repo und die Summe der Kennzahlen.
- Der Mod zeigt oben rechts eine Auswahl der Repos und „alle“; die Auswahl gilt für alle Reiter.
- Kennzahlen erscheinen je Repo und als Summe.

Nicht dazu gehören: Repos tiefer als eine Ebene unter dem Arbeitsordner, gemeinsame Objekte über Repo-Grenzen (z. B. ein Feature, das in zwei Repos umgesetzt wird).

## Akzeptanzkriterien
- AC-01: In einem Workspace liefert `leno overview --workspace` die Übersicht je Repo und die Summe der Kennzahlen in einem Aufruf.
- AC-02: Der Mod zeigt oben rechts eine Auswahl aller Repos und „alle“; nach dem Umschalten zeigen alle Reiter das gewählte Repo.
- AC-03: Bei „alle“ sind die Kennzahlen die Summe der Repos.
- AC-04: Ist der Arbeitsordner selbst ein Repo, erscheint keine Auswahl, und die Übersicht verhält sich wie bisher.

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| Workspace ohne Repo | Hinweis, keine Auswahl |
| Ein Repo liefert keine lesbare Übersicht | Repo erscheint mit Meldung; Summe nennt, dass es fehlt |
| Repo ohne `leno.yaml` | Standardablage gilt, wie in einem einzelnen Repo |
| Sehr viele Repos | Auswahl bleibt bedienbar (z. B. Liste mit Suche) |
| Verschachtelte Repos (Submodule) | nur die oberste Ebene zählt |

## Verweise und offene Fachfragen
- Arbeitsstand: [I-0010](../intents/I-0010-multi-repo.md); folgt nach [overview-start](overview-start.md), [work-progress](work-progress.md), [architecture-view](architecture-view.md), [files-view](files-view.md) und [worktrees-view](worktrees-view.md).
- Offen: Soll die Auswahl je Sitzung gemerkt werden?
- Offen: Gibt es Kennzahlen, deren Summe nichts aussagt (z. B. Fortschritt)? Vorschlag: Fortschritt bei „alle“ als Summe der Kriterien, nicht als Mittelwert.
