---
id: I-0013
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Workflow-Builder'
status: done              # planned | in_progress | review | done | cancelled
feature: F-0015
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Entscheidung zu Format und Ort der Ablauf-Vorlagen festgehalten
    duties: [adr:ADR-0007]
    status: done
  - id: T2
    title: Abläufe aus dem Leno Guide und docs/workflows laden, repo-eigene ersetzen den Standard; leno workflows --json
    duties: [test]
    covers: [AC-01, AC-02]
    status: done
  - id: T3
    title: leno workflow render mit Feldern, Abschluss-Standard, Regel für den Entwicklungs-Branch und Leitplanken
    duties: [test]
    covers: [AC-03, AC-07, AC-08, AC-09, AC-10]
    status: done
  - id: T4
    title: leno skills --json listet die Skills aus Plugins und .agents/skills
    duties: [test]
    covers: [AC-04]
    status: done
  - id: T5
    title: Start-Abläufe als Standard im Leno Guide geschrieben
    duties: ["file:leno-guide/workflows/*"]
    covers: [AC-11]
    status: done
  - id: T6
    title: Reiter „Abläufe“ im Mod mit Schritten, Kontext mit Vorauswahl, Vorschau und „ins Eingabefeld“
    duties: [test]
    covers: [AC-05, AC-06, AC-12, AC-13]
    status: done
  - id: T7
    title: Befehle im Skill leno-cli und der Reiter in der Beschreibung von smr erklärt
    duties: ["docs:leno-guide/skills/leno-cli/SKILL.md", "docs:smr/README.md"]
    status: done
---

## Bezug und Änderung
Setzt das Feature [Workflow-Builder](../features/F-0015-workflow-builder.md) um. Branch: `feature/I-0013-workflow-builder`.

Abhängigkeit: beginnt nach [I-0011](I-0011-feature-ids.md), weil die Auswahl aus `leno` Features mit Kennung anbietet. [I-0014](I-0014-inbox.md) baut auf diesem Intent auf (Ablauf „Eingang abarbeiten“).

## Stand
Alle Tasks erledigt, geprüft und erledigt. Umgesetzt wie in [ADR-0007](../adr/ADR-0007-workflow-templates.md) vorgeschlagen: Standard-Abläufe und Leitplanken unter `leno-guide/workflows/`, in `leno` als erzeugte Kopie eingebettet (`go generate`, Vergleichstest). Befehle `leno workflows`, `leno workflow render`, `leno skills`; Reiter „Abläufe“ im Mod mit Testdaten aus der echten Ausgabe.

## Offene Arbeitsfragen
- ADR-0007 ist vorgeschlagen, nicht angenommen; Leon entscheidet Format und Ort (Vorschlag, offen).
- Privat oder geschäftlich liest `leno` aus `~/.leno/config.yaml` (`private_paths`, `business_paths`, anderer Ort über `LENO_CONFIG`); ohne diese Datei sagt die Leitplanke „Privat oder geschäftlich unklar: vor dem ersten Commit fragen“ (Vorschlag, offen, siehe Feature).
- Skills installierter Plugins kommen aus `installed_plugins.json` von Claude Code; Skills von Codex und persönliche Skills (`~/.claude/skills`) zählen noch nicht (Vorschlag, offen).
- Die Auswahl „Eingang“ für den Ablauf „Feedback sammeln und abarbeiten“ folgt mit [I-0014](I-0014-inbox.md); bis dahin ist das Feedback ein Textfeld.
- Ein erstes Review durch einen nicht beteiligten Subagenten ist eingearbeitet: mehrere Intents bei „Offenes bearbeiten“ und „Ausliefern“, gemeinsamer Branch geprüft (nicht Basis- oder Entwicklungs-Branch, gültiger Name), Task passend zum Intent, Vorgabe-Felder ohne „keine Angabe“, Vorschau ohne veraltete Läufe, Text eigener Abläufe ohne Steuerzeichen. Ein zweites Review ist ebenfalls eingearbeitet: Hinweis, wenn die gewählten Intents keine offenen Tasks haben; bei „Offenes bearbeiten“ sagt der Text je Art, was zu tun ist, und Abschluss sowie „Fertig“-Leitplanke kommen nur bei „umsetzen“ dazu (Angabe `implements` am Feld, Vorschlag, offen). Die Befunde beider Reviews sind eingearbeitet.
