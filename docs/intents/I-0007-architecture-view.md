---
id: I-0007
type: feature           # feature | bugfix | refactoring | docs | patch
title: "Architektur in zwei Ebenen"
status: review          # planned | in_progress | review | done | cancelled
feature: F-0001
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Objekttyp Komponente mit Art, Kindern und Beziehungen aus Manifesten und uses
    duties: [test]
    covers: [AC-03, AC-04, AC-05, AC-06, AC-07]
    status: done
  - id: T2
    title: Reiter „Architektur“ im Mod mit zwei Ebenen, nach Art gruppiert, öffnen und zurück
    duties: [test]
    covers: [AC-01, AC-02]
    status: done
  - id: T3
    title: kind und uses im Konzeptkopf und der Reiter beschrieben
    duties: ["docs:leno-guide/skills/leno-problem-value/SKILL.md", "docs:smr/README.md"]
    status: done
  - id: T4
    title: In diesem Repo „Clients (Mod, VS-Code-Ansicht) → CLI (Befehle)“; braucht die Client-Konzepte mit uses aus I-0005 T1
    duties: [test]
    covers: [AC-08]
    status: done
---

## Bezug und Änderung
Setzt das Feature [Architektur in zwei Ebenen](../features/F-0001-architecture-view.md) um. Branch: `feature/I-0007-architecture-view`.

Abhängigkeit: beginnt nach [I-0004](I-0004-object-model.md) und nach [I-0005](I-0005-overview-start.md) T1, weil die Beziehung der Clients zur CLI als `uses:` in deren Konzepten steht.

## Offene Arbeitsfragen
- Woher kommen die Kinder einer CLI, und welche Beziehungen lassen sich aus Manifesten verlässlich ableiten? Kinder und Mod-Erkennung: [ADR-0006](../adr/ADR-0006-cli-children-and-mod-detection.md) (angenommen). Beziehungen aus Manifesten: `require` und lokale `replace` in `go.mod` auf das Modul einer anderen Komponente, in `package.json` Abhängigkeiten mit `file:`/`link:` auf deren Ordner oder mit deren Paketnamen; `plugin.json` liefert keine (Vorschlag, offen).
- Der Adapter liest `kind:` und `uses:` selbst aus `CONCEPT.md`, solange der Konzept-Adapter aus [I-0005](I-0005-overview-start.md) fehlt; die Client-Konzepte mit `uses:` kommen mit I-0005 T1. Bis dahin zeigt die Architektur dieses Repos zwei getrennte Zeilen ohne Pfeil, „Clients (project-overview, Projektübersicht)“ und „CLI (Befehle)“: Die Namen kommen aus den Manifesten, und ohne Konzept fehlt `uses:` (Hinweis „kein Konzept“). AC-08 ist deshalb noch offen (T4). Geprüft ist es bisher nur an einem Beispiel-Repo wie diesem (`cli/internal/objects/testdata/arch`, im Mod über die Kopie `smr/claude-mod/tests/golden-arch.ts`). Die Namen stehen nach Ordner sortiert: „Clients (Mod, VS-Code-Ansicht) → CLI (Befehle)“.
- Stand 2026-12-10: Die Client-Konzepte mit `uses: [cli]` gibt es seit I-0005 T1, `leno objects` liefert die Beziehungen Mod → CLI und VS-Code-Ansicht → CLI. Die Namen lauten aber „Client Mod“ und „Client VS Code“ (Titel der Konzepte) statt „Mod“ und „VS-Code-Ansicht“, und die Kinder der CLI hängen an [ADR-0006](../adr/ADR-0006-cli-children-and-mod-detection.md), das noch vorgeschlagen ist. T4 bleibt deshalb offen und der Intent in Arbeit, statt nach [I-0011](I-0011-feature-ids.md) zu wandern: Offen sind die Entscheidung über ADR-0006 und, ob die Konzepte umbenannt werden oder AC-08 die Titel der Konzepte nennt (Vorschlag, offen: Konzepte in „Mod“ und „VS-Code-Ansicht“ umbenennen; das ändert auch die Startseite, [overview-start](../features/F-0008-overview-start.md) AC-09).
- Erledigt mit T4 (2026-12-10): [ADR-0006](../adr/ADR-0006-cli-children-and-mod-detection.md) ist angenommen und umgesetzt (Befehle der CLI aus `cmd_<name>.go`, Mod an `modules` in der Hooks-Datei). Die Client-Konzepte heißen jetzt „Mod“ und „VS-Code-Ansicht“, statt AC-08 an die alten Titel anzupassen; damit zeigt die Architektur dieses Repos oben „Clients (Mod, VS-Code-Ansicht) → CLI (Befehle)“, geprüft an der echten Ausgabe für dieses Repo (`smr/claude-mod/tests/self.golden.ts`). Dieselben Titel stehen auf der Startseite ([overview-start](../features/F-0008-overview-start.md)). `kind: client` im Konzept des Mods ist entfallen, weil sich die Art jetzt aus dem Manifest ableiten lässt. Der Mod zeigt geöffnet noch „keine Teile“; Teile eines Mods (z. B. seine Reiter) verlangt AC-08 nicht, sie sind nicht abgeleitet.
- Backspace ist ein Tasten-Hook auf dem Bereich; das Testkit von Claude Code kann ihn nicht auslösen. Geprüft ist die Funktion dahinter (`archBack`) und der Knopf „zurück“ (Taste z), der dasselbe tut.
