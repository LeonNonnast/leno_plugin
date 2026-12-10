---
id: I-0016
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Installation über leno'
status: in_progress       # planned | in_progress | review | done | cancelled
feature: F-0004
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Planung – Intent mit Tasks, offene Fachfragen im Feature F-0004 nach Erprobung von claude und codex beantwortet bzw. als Vorschlag festgehalten
    duties: ["file:docs/features/F-0004-installation.md"]
    status: done
  - id: T2
    title: leno doctor zeigt je Client, ob er da ist, woher der Marketplace kommt und welche Plugins in welcher Version installiert bzw. verfügbar sind; mit --json
    duties: [test]
    covers: [AC-04, AC-07]
    status: done
  - id: T3
    title: leno install zeigt ohne --yes nur, was es tun würde; mit --yes richtet es Marketplace und Plugins in Claude Code und Codex ein, bringt sie auf den aktuellen Stand, ändert bei aktuellem Stand nichts und überspringt fehlende Clients, Mods bei Codex und Clients ohne Schreibrechte mit Meldung
    duties: [test]
    covers: [AC-01, AC-02, AC-03, AC-05, AC-07]
    status: done
  - id: T4
    title: leno uninstall entfernt Plugins und Marketplace aus allen Clients, ebenfalls erst mit --yes
    duties: [test]
    covers: [AC-06, AC-07]
    status: done
  - id: T5
    title: Befehle im Skill leno-cli und in cli/README beschrieben
    duties:
      - "docs:leno-guide/skills/leno-cli/SKILL.md"
      - "docs:cli/README.md"
    status: open
---

## Bezug und Änderung
Setzt das Feature [Installation](../features/F-0004-installation.md) um, Richtung aus [ADR-0001](../adr/ADR-0001-marketplace-cli.md). Branch: `feature/I-0016-installation`.

`leno` schreibt nicht selbst in die Einstellungen der Clients, sondern ruft deren eigene Befehle auf (`claude plugin …`, `codex plugin …`) und liest den Stand aus deren `--json`-Ausgabe. Was dabei für Claude Code und Codex gilt, steht im Feature unter „Verweise und offene Fachfragen“.

Weil die Befehle in die echten Einstellungen des Nutzers schreiben (`~/.claude`, `~/.codex`), ändern `leno install` und `leno uninstall` erst mit `--yes`; ohne zeigen sie nur, was sie tun würden. Tests laufen nur mit gespielten Clients und einem temporären `HOME`.

Reihenfolge: T1 vor T2; T2 vor T3 und T4; T5 zum Schluss.

## Offene Arbeitsfragen
- Den Ort des Marketplace für Feedback zum Plugin ([N-0001](../inbox/N-0001-den-ort-des-marketplace-repos-fuer.md)) könnte `leno` künftig aus der Installation lesen; nicht Teil dieses Intents.
