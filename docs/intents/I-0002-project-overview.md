---
id: I-0002
type: feature           # feature | bugfix | refactoring | docs | patch
title: "Projektübersicht sichtbar machen"
status: done            # planned | in_progress | review | done | cancelled
feature: F-0007
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Datenvertrag der Objektausgabe als Entwurf mit Vorschau-Daten aus diesem Repo – abgelöst durch I-0004 T8 (Vertrag leno.objects/1, Vorschau entfallen)
    duties: ["file:smr/contract/README.md"]
    status: cancelled
  - id: T2
    title: Claude-Code-Mod zeigt die Projektübersicht mit Kennzahlen und Klick in den Chat
    duties: [test]
    status: done
  - id: T3
    title: VS-Code-Ansicht unter dem Explorer zeigt die Projektübersicht, Klick öffnet die Datei
    duties: [test]
    covers: [AC-12]
    status: done
  - id: T4
    title: leno liefert die Objekte als strukturierte Ausgabe statt der Vorschau – übernommen von I-0004
    duties: [test]
    status: cancelled
  - id: T5
    title: Nutzung von Mod und VS-Code-Ansicht beschrieben
    duties: ["docs:smr/README.md"]
    status: done
---

## Bezug und Änderung
Setzt die Darstellung aus dem Feature [Objektmodell und Befehle der CLI](../features/F-0007-object-model.md) um: die Übersicht mit Kennzahlen im Mod, Klick führt in den Chat (Grundlage für AC-10), und AC-12 (Klick in VS Code öffnet die Datei). Den Fortschritt je Feature liefert [Arbeiten mit Intents über leno](../features/F-0005-intent-workflow.md), AC-05.

Die Objekte liefert seit [I-0004](I-0004-object-model.md) `leno objects --json` (Vertrag [leno.objects/1](../../smr/contract/README.md)); die von Hand erzeugte Vorschau und T1 sind damit entfallen. Die Oberflächen lesen keine Markdown-Dateien selbst.

Abgeschlossen am 2026-12-10 (Planung in [I-0011](I-0011-feature-ids.md) T1): T2 und T3 sind mit Commit `8f99c59` (Mod und VS-Code-Ansicht samt Tests) umgesetzt; seitdem liest der Mod `leno` ([I-0004](I-0004-object-model.md), AC-10) und zeigt die Startseite ([I-0005](I-0005-overview-start.md)), AC-12 gilt laut I-0004 als erfüllt. T5: Die Nutzung beider Oberflächen steht in [smr/README.md](../../smr/README.md), zuerst geschrieben in `8f99c59`, fortgeführt in I-0005 bis I-0010; einen eigenen Commit mit Trailer T5 gibt es nicht.

## Offene Arbeitsfragen
- Die Objektausgabe aus `leno` (früher T4) übernimmt [I-0004](I-0004-object-model.md).
- Format der Referenz beim Klick in den Chat: vorerst `@file:<pfad>:<zeile>`; endgültig offen (siehe Feature).
