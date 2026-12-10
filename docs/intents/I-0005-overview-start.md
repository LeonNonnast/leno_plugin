---
id: I-0005
type: feature           # feature | bugfix | refactoring | docs | patch
title: "Startseite der Projektübersicht"
status: done            # planned | in_progress | review | done | cancelled
feature: F-0008
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Konzepte für smr, Mod und VS-Code-Ansicht angelegt (Vision, Mission, Problem, Ziel, Strategie knapp)
    duties: ["file:smr/CONCEPT.md", "file:smr/claude-mod/CONCEPT.md", "file:smr/vscode/CONCEPT.md"]
    covers: [AC-09]
    status: done
  - id: T2
    title: Objekttyp Konzept vollständig, mit Titelregel, Ordnertiefe und Idee
    duties: [test]
    covers: [AC-03, AC-06, AC-08]
    status: done
  - id: T3
    title: leno overview --json liefert Kennzahlen und Konzepte in einem Aufruf
    duties: [test, "file:smr/contract/README.md"]
    covers: [AC-01, AC-05]
    status: done
  - id: T4
    title: Startseite im Mod mit Kennzahlen und auf- und zuklappbaren Konzepten
    duties: [test]
    covers: [AC-01, AC-02, AC-03, AC-04, AC-07]
    status: done
  - id: T5
    title: Startseite in der Beschreibung von smr erklärt
    duties: ["docs:smr/README.md"]
    status: done
---

## Bezug und Änderung
Setzt das Feature [Startseite der Projektübersicht](../features/F-0008-overview-start.md) um. Branch: `feature/I-0005-overview-start`.

Abhängigkeit: beginnt nach [I-0004](I-0004-object-model.md) (Adapter-Muster, Vertrag, Mod liest `leno`). Kennzahlen aus [I-0006](I-0006-work-progress.md), [I-0008](I-0008-files-view.md) und [I-0009](I-0009-worktrees-view.md) kommen hinzu, sobald diese umgesetzt sind. Die aktiven Worktrees kamen mit I-0009; die Kennzahlen „erledigte Akzeptanzkriterien“ und „geänderte Dateien“ aus AC-01 fehlen auf der Startseite noch und sind als [I-0011](I-0011-feature-ids.md) T10 geplant. Abgeschlossen nach dem Review (Commit `c4136c9`).

## Offene Arbeitsfragen
- T1 nutzt `leno new concept` (I-0004); die Client-Konzepte tragen `kind:`/`uses:` nur, wo [architecture-view](../features/F-0001-architecture-view.md) sie braucht: Mod und VS-Code-Ansicht `uses: [cli]` (Ordnerpfad; Form offen in architecture-view), der Mod zusätzlich `kind: client`, weil sich seine Art noch nicht ableiten ließ (entfallen mit I-0007 T4, ADR-0006).
- Regel für den Satz „Idee“: umgesetzt wie im Feature vorgeschlagen – erster Punkt von „Problem“ (sein fett gesetzter Anfang, sonst sein erster Satz), dann „→“, dann der erste Satz von „Ziel“; jeder Teil auf 160 Zeichen gekürzt. Kommentare (auch mehrzeilige), Code-Blöcke und Platzhalter der Vorlage zählen nicht. (Vorschlag, offen)
- Platzhalter der Vorlage: Eine Zeile, die nur aus `[…]` besteht (kein Link), zählt wie ein Kommentar. Ein frisch angelegtes Konzept zeigt deshalb „Abschnitt ist leer“ mit Prüfmeldung statt der Fragen der Vorlage. (Vorschlag, offen)
- „Voller Text auf Klick“ bei langer Idee: Ein Klick auf die Idee legt einen Verweis auf „Ziel“ ins Eingabefeld; ist „Problem“ gekürzt, führt eine eigene Zeile „Problem ganz lesen“ zu dessen Abschnitt. (Vorschlag, offen)
- Kennzahlen nennen bei 1 die Einzahl (`labelOne` im Vertrag), z. B. „1 offene Entscheidung“.
- Pflichtabschnitte: Jeder fehlende Abschnitt der Vorlage ist ein Hinweis, keiner ein Fehler; doppelte Abschnitte sind ein Fehler. (Vorschlag, offen)
- Kennzahl „Features mit erledigten und gesamten Akzeptanzkriterien“: vorerst nur die gesamten (`criteria`); die erledigten kommen mit I-0006. (Vorschlag, offen)
- Die übrigen Gruppen (Features, Entscheidungen, offene Arbeit, Prüfmeldungen) stehen vorerst unter den Vorhaben, bis ihre Reiter sie übernehmen. (Vorschlag, offen)
- Grenzfall „Konzept nicht lesbar“: `leno` meldet die Datei als Prüfmeldung und liefert sie als Konzept mit Titel aus dem Ordner und `message`; der Mod zeigt die Karte mit „Nicht lesbar“. Erkannt wird ein unlesbares Konzept nur über `leno.yaml` oder die Konvention, weil der Kopf nicht lesbar ist.
- Name des Repos im Stamm: Haupt-Checkout auch aus einem Worktree, bei Bare-Repos der Name ohne `.git`; bei Submodulen der eigene Ordner.
