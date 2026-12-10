---
id: I-0011
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Feature-IDs und verschachtelte Übersicht'
status: done            # planned | in_progress | review | done | cancelled
feature: F-0012
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Planung angelegt – Features und Intents I-0011 bis I-0014 aus den gesammelten Ideen, Lücken der Abschlussprüfung als Tasks, Status der Intents I-0002 bis I-0010 aufgeräumt
    duties:
      - "file:docs/features/F-0012-feature-ids.md"
      - "file:docs/features/F-0014-nested-overview.md"
      - "file:docs/features/F-0011-changelog-view.md"
      - "file:docs/features/F-0015-workflow-builder.md"
      - "file:docs/features/F-0013-inbox.md"
      - "file:docs/intents/I-0012-changelog-view.md"
      - "file:docs/intents/I-0013-workflow-builder.md"
      - "file:docs/intents/I-0014-inbox.md"
    status: done
  - id: T2
    title: Objekttyp Feature liest und prüft die Kennung (fehlend, doppelt, falsche Form, Datei und Kopf ungleich); Intents nennen ihr Feature mit Kennung; Vertrag leno.objects/2 mit id = Kennung und neuem Feld slug in smr/contract/README.md
    duties: [test, "file:smr/contract/README.md"]
    covers: [AC-02, AC-03, AC-04]
    status: done
  - id: T3
    title: leno new feature vergibt die nächste freie Kennung über alle Branches, gelöschte Kennungen nicht neu; Vorlage mit Kopf per go:embed
    duties: [test, "file:cli/internal/objects/feature/template.md"]
    covers: [AC-01, AC-11]
    status: done
  - id: T4
    title: leno migrate feature-ids zeigt zuerst, was es ändert, und stellt nach Bestätigung um
    duties: [test]
    covers: [AC-05, AC-06]
    status: done
  - id: T5
    title: covers nennt Kriterien anderer Features mit Kennung (F-xxxx/AC-yy)
    duties: [test]
    covers: [AC-10]
    status: done
  - id: T6
    title: Dieses Repo mit leno migrate feature-ids umgestellt; Golden-Ausgaben und Kopien im Mod neu, Mod liest leno.objects/2 und zeigt die Kennung vor dem Titel
    duties: [test]
    covers: [AC-07, AC-09]
    status: done
  - id: T7
    title: Skills leno-core-function, leno-intent, leno-cli und add-object-type beschreiben die Kennung, je nur ihren Teil
    duties:
      - "docs:leno-guide/skills/leno-core-function/SKILL.md"
      - "docs:leno-guide/skills/leno-intent/SKILL.md"
      - "docs:leno-guide/skills/leno-cli/SKILL.md"
      - "file:.agents/skills/add-object-type/SKILL.md"
    covers: [AC-08]
    status: done
  - id: T8
    title: Reiter „Arbeit“ als Baum Feature → Intent → Task mit Entscheidungen, „ohne Feature“, Zeichen links und sauberem Umbruch (nested-overview AC-01 bis AC-05, AC-08)
    duties: [test]
    covers: [F-0014/AC-01, F-0014/AC-02, F-0014/AC-03, F-0014/AC-04, F-0014/AC-05, F-0014/AC-08]
    status: done
  - id: T9
    title: Mod findet leno auch in ~/go/bin und trennt die Hinweise „nicht im PATH“, „nicht installiert“ und „zu alt“ (nested-overview AC-06, AC-07)
    duties: [test]
    covers: [F-0014/AC-06, F-0014/AC-07]
    status: done
  - id: T10
    title: Startseite zeigt die Kennzahlen erledigte Akzeptanzkriterien und geänderte Dateien (Lücke zu overview-start AC-01; nach T5 mit covers F-xxxx/AC-01 von overview-start)
    duties: [test, "file:smr/contract/README.md"]
    covers: [F-0008/AC-01]
    status: done
  - id: T11
    title: AGENTS.md nennt in der Zeile zu smr alle Verträge, auch leno.workspace/1 und leno.worktrees/1
    duties: ["docs:AGENTS.md"]
    status: done
  - id: T12
    title: Kennung, Baum und Suche nach leno in der Beschreibung von smr und der CLI erklärt
    duties: ["docs:smr/README.md", "docs:cli/README.md"]
    status: done
---

## Bezug und Änderung
Setzt die Features [Feature-IDs](../features/F-0012-feature-ids.md) und [Verschachtelte Übersicht](../features/F-0014-nested-overview.md) um. Branch: `feature/I-0011-feature-ids-impl`. Die Ideen dazu stammen aus Leons Sammlung vom 2026-12-10; T1 hat sie in Features und Intents überführt.

`feature:` nennt nur feature-ids, weil ein Intent bisher genau ein Feature nennt und `covers:` nur dessen Kriterien kennt. Die Tasks zu nested-overview (T8, T9) und T10 (overview-start AC-01) nennen ihre Kriterien deshalb mit Kennung: `covers: [F-0014/AC-01, …]` (T5).

Status: Alle Tasks sind erledigt, der Intent steht zur Prüfung (`review`). T1 war der Feinentwurf und lief noch in `planned`; mit T2 wechselte der Intent auf `in_progress`. Dieses Repo ist mit `leno migrate feature-ids` umgestellt (T6), die Kennungen folgen dem ersten Commit der Datei. Die Befunde des ersten Reviews sind behoben; ob Intents, die über `covers:` Kriterien eines anderen Features abdecken, auch dort im Baum stehen, ist als offene Fachfrage in [nested-overview](../features/F-0014-nested-overview.md) festgehalten.

Zusätzlich schließt dieser Intent zwei Lücken aus der Abschlussprüfung von I-0005 bis I-0010:

- T10: Die Startseite zeigt die Kennzahlen „Features mit erledigten Akzeptanzkriterien“ und „geänderte Dateien“ aus [overview-start](../features/F-0008-overview-start.md) AC-01 noch nicht (`leno overview --json` liefert keine solchen `kpis`), obwohl [I-0006](I-0006-work-progress.md) und [I-0008](I-0008-files-view.md) die Werte inzwischen liefern.
- T11: Die Zeile zu `smr/` in [AGENTS.md](../../AGENTS.md) nennt unter `contract/` nur `leno objects`, `leno overview` und `leno files`, nicht `leno overview --workspace` ([multi-repo](../features/F-0006-multi-repo.md)) und `leno worktrees`.

Nicht hierher gehört das Architektur-Beispiel „Clients (Mod, VS-Code-Ansicht) → CLI (Befehle)“: Es ist als [I-0007](I-0007-architecture-view.md) T4 geplant und hängt an den Namen der Client-Konzepte und an [ADR-0006](../adr/ADR-0006-cli-children-and-mod-detection.md) (Begründung dort).

Reihenfolge: T2 und T3 vor T4; T4 vor T6; T5 vor dem Nachtragen der `covers:` in T8 und T9. [I-0012](I-0012-changelog-view.md) und [I-0013](I-0013-workflow-builder.md) beginnen nach diesem Intent, weil sie Features mit Kennung zeigen.

## Offene Arbeitsfragen
- Kennungen in diesem Repo: Reihenfolge nach dem ersten Commit der Datei (Vorschlag, offen; siehe Feature).
- Ob die Liste „Zu erledigen“ unter dem Baum bleibt oder in ihn wandert (Vorschlag, offen: bleibt darunter).
- Fortschritt über Features hinweg: T8, T9 und T10 zählen mit `covers: [F-xxxx/AC-yy]` im Fortschritt von nested-overview und overview-start (T5). Das hängt an feature-ids AC-10, das selbst noch offen ist. Ersatzweg, falls AC-10 abgelehnt wird: nested-overview bekommt einen eigenen Intent (neue Kennung; I-0015 ist inzwischen [Arbeit als Baum je Feature](I-0015-feature-tree.md)), T8 und T9 wandern dorthin; T10 wandert in einen eigenen Intent zu overview-start (Vorschlag, offen).
- Liegt ein älteres `leno` im `PATH` und ein passendes in `~/go/bin`, nimmt der Mod das im `PATH` und nennt das andere im Hinweis „zu alt“ (Vorschlag, offen; Alternative: das passende nehmen).
- Der Kennzahlschlüssel heißt `criteria_done` (klein mit Unterstrich), weil der Mod nur solche Schlüssel annimmt (Vorschlag, offen).
