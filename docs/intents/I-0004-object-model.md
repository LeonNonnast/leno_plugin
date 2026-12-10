---
id: I-0004
type: feature           # feature | bugfix | refactoring | docs | patch
title: "Objektmodell und Befehle der CLI"
status: done            # planned | in_progress | review | done | cancelled
feature: F-0007
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Registry der Adapter, ein Scan baut den Index mit Beziehungen
    duties: [test]
    covers: [AC-01, AC-04]
    status: done
  - id: T2
    title: Objekttyp Feature vollständig (Erkennen, Auslesen, Prüfen, Erzeugen)
    duties: [test]
    covers: [AC-07, AC-09]
    status: done
  - id: T3
    title: ADR und Intent erscheinen mit Ort, Titel, Status und Beziehungen
    duties: [test]
    covers: [AC-08]
    status: done
  - id: T4
    title: leno objects und leno validate mit lesbarer und maschinenlesbarer Ausgabe
    duties: [test]
    covers: [AC-02, AC-03, AC-05]
    status: done
  - id: T5
    title: Vorlagen in der CLI eingebettet, leno new für Feature, Intent und Konzept
    duties: [test]
    covers: [AC-06]
    status: done
  - id: T6
    title: Vorlage für ADRs angelegt, leno new adr
    duties: [test]
    covers: [AC-06]
    status: done
  - id: T7
    title: create.py entfernt, Skills verweisen auf leno new – erst wenn alle Typen über leno new angelegt werden (T5, T6)
    duties: [test, "file:leno-guide/skills/leno-guide/references/file-tools.md"]
    status: done
  - id: T8
    title: Vertrag leno.objects/1 beschrieben und mit Golden-Tests gesichert
    duties: ["file:smr/contract/README.md", test]
    covers: [AC-02, AC-04]
    status: done
  - id: T9
    title: Mod liest leno objects statt der Vorschau; Vorschau und gen_preview.py entfernt
    duties: [test]
    covers: [AC-10]
    status: done
  - id: T10
    title: Skill leno-cli als einziger Ort der Befehlsreferenz für leno; die Skills, die leno aufrufen, verweisen darauf
    duties: ["file:leno-guide/skills/leno-cli/SKILL.md"]
    status: done
  - id: T11
    title: leno-setup nennt keine eigenen Aufrufe mehr (leno_check.py) und verweist auf leno-cli – zusammen mit I-0001 T7
    duties: ["docs:leno-guide/skills/leno-setup/SKILL.md"]
    covers: [AC-11]
    status: done
---

## Bezug und Änderung
Setzt das Feature [Objektmodell und Befehle der CLI](../features/F-0007-object-model.md) um; die Entscheidung zum Erzeugen steht in [ADR-0005](../adr/ADR-0005-templates-in-cli.md). Branch: `feature/I-0004-object-model`.

Übernimmt [I-0002](I-0002-project-overview.md) T4 (Objekte aus `leno` statt aus der Vorschau). AC-12 ist mit I-0002 T3 erfüllt und braucht hier keinen Task.

Abhängigkeit: beginnt nach [I-0003](I-0003-docs-layout.md). Für die Beziehungen Feature ↔ Intent und Task → Akzeptanzkriterium braucht T1 die Felder aus [I-0001](I-0001-intent-workflow.md) T2.

## Offene Arbeitsfragen
- Form der Adapter: Code je Typ unter `cli/internal/objects/<typ>/`, eingebunden über `objects/all` (umgesetzt).
- Konzept und Komponente bekommen ihren Adapter erst mit [I-0005](I-0005-overview-start.md) und [I-0007](I-0007-architecture-view.md); bis dahin fehlen sie in der Ausgabe und im Mod.
- Der Vergleichstest der Vorlagen ([ADR-0005](../adr/ADR-0005-templates-in-cli.md)) lief bis T7 und ist mit `create.py` entfallen.
- T11 ist mit [I-0001](I-0001-intent-workflow.md) T7 erledigt: `leno-setup` beschreibt die Einrichtung nur noch über `leno` und verweist für Aufrufe auf [leno-cli](../../leno-guide/skills/leno-cli/SKILL.md); die Python-Prüfung ist eingefroren, ihr Entfernen offen (Vorschlag, offen).
- Die Mod-Tests prüfen die Darstellung an einer Kopie der Golden-Ausgabe (`smr/claude-mod/tests/golden.ts`), weil der Mod nur Code aus seinem Ordner laden darf; ein Go-Test hält die Kopie gleich.
- Kopf-Feld für die Typangabe: `object: <typ>` (Vorschlag, offen).
