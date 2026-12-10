---
id: I-0018
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Einstieg für Fremde und Zeitgrenze für hängende Clients'
status: in_progress     # planned | in_progress | review | done | cancelled
feature: F-0004
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Planung – Intent I-0018, Kriterien AC-08 (Einstieg für Fremde) und AC-09 (hängender Client) mit Grenzfall in F-0004
    duties: ["file:docs/features/F-0004-installation.md"]
    status: done
  - id: T2
    title: Jeder Aufruf eines Clients hat eine Zeitgrenze (20 s, LENO_CLIENT_TIMEOUT) und leere Eingabe; antwortet der Client nicht, meldet leno den Aufruf und die Befehle von Hand (manual in leno.install/1), die übrigen Clients laufen weiter
    duties: [test, "docs:leno-guide/skills/leno-cli/SKILL.md"]
    covers: [AC-09]
    status: done
  - id: T3
    title: README im Stamm für jemanden, der das Repo zum ersten Mal sieht; AGENTS.md nennt es, leno-guide/README und cli/README verweisen dorthin statt die Installation zu wiederholen
    duties: ["file:README.md", "docs:AGENTS.md"]
    covers: [AC-08]
    status: open
---

## Bezug und Änderung
Nacharbeit zu [I-0016](I-0016-installation.md) (done). Kriterien: [Installation](../features/F-0004-installation.md), AC-08 und AC-09.

Anlass: Auf Leons Rechner hängt `codex plugin list` (codex-cli 0.168.0) ohne Ende, auch ohne `leno` und mit leerer Eingabe; `codex plugin marketplace list/add` und `codex plugin add` laufen. `leno doctor` und `leno install` warteten dadurch je Aufruf zwei Minuten und meldeten nur „signal: killed“. Außerdem fehlte eine Anleitung, mit der jemand ohne Vorwissen `leno` und die Plugins einrichtet.

Den Stand von Codex liest `leno` weiter nur über `codex plugin …`. Die Dateien von Codex (`config.toml`, `plugins/cache/<marketplace>/<plugin>/<version>`) selbst zu lesen, wäre ohne TOML-Leser aus der Standardbibliothek nicht robust und ist nicht als Schnittstelle beschrieben; daher die Meldung mit den Befehlen von Hand.

Reihenfolge: T1, dann T2 und T3.
