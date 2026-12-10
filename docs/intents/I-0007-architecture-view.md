---
id: I-0007
type: feature           # feature | bugfix | refactoring | docs | patch
title: "Architektur in zwei Ebenen"
status: done            # planned | in_progress | review | done | cancelled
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
Setzt das Feature [Architektur in zwei Ebenen](../features/F-0001-architecture-view.md) um. Branch: `feature/I-0007-architecture-view`; T4: `feature/I-0007-names`.

Abhängigkeit: beginnt nach [I-0004](I-0004-object-model.md) und nach [I-0005](I-0005-overview-start.md) T1, weil die Beziehung der Clients zur CLI als `uses:` in deren Konzepten steht.

## Offene Arbeitsfragen
- Woher kommen die Kinder einer CLI, und welche Beziehungen lassen sich aus Manifesten verlässlich ableiten? Kinder und Mod-Erkennung: [ADR-0006](../adr/ADR-0006-cli-children-and-mod-detection.md) (angenommen). Beziehungen aus Manifesten: `require` und lokale `replace` in `go.mod` auf das Modul einer anderen Komponente, in `package.json` Abhängigkeiten mit `file:`/`link:` auf deren Ordner oder mit deren Paketnamen; `plugin.json` liefert keine (Vorschlag, offen).
- Ergebnis T4 (2026-12-10): [ADR-0006](../adr/ADR-0006-cli-children-and-mod-detection.md) ist angenommen und umgesetzt (Befehle der CLI aus `cmd_<name>.go`, Mod an `modules` in der Hooks-Datei). Die Client-Konzepte heißen jetzt „Mod“ und „VS-Code-Ansicht“, statt AC-08 an die alten Titel anzupassen; damit zeigt die Architektur dieses Repos oben „Clients (Mod, VS-Code-Ansicht) → CLI (Befehle)“, geprüft an der echten Ausgabe für dieses Repo (`smr/claude-mod/tests/self.golden.ts`, `TestComponentsOfThisRepo`) und an einem Beispiel-Repo wie diesem (`cli/internal/objects/testdata/arch`). Dieselben Titel stehen auf der Startseite ([overview-start](../features/F-0008-overview-start.md)). `kind: client` im Konzept des Mods ist entfallen, weil sich die Art jetzt aus dem Manifest ableiten lässt. Der Mod zeigt geöffnet noch „keine Teile“; Teile eines Mods (z. B. seine Reiter) verlangt AC-08 nicht, sie sind nicht abgeleitet.
- Backspace ist ein Tasten-Hook auf dem Bereich; das Testkit von Claude Code kann ihn nicht auslösen. Geprüft ist die Funktion dahinter (`archBack`) und der Knopf „zurück“ (Taste z), der dasselbe tut.
