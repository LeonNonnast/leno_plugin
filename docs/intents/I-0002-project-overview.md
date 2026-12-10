---
id: I-0002
type: feature           # feature | bugfix | refactoring | docs | patch
title: "Projektübersicht sichtbar machen"
status: in_progress     # planned | in_progress | review | done | cancelled
feature: object-model
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Datenvertrag der Objektausgabe als Entwurf mit Vorschau-Daten aus diesem Repo
    duties: ["file:smr/contract/README.md"]
    status: in_progress
  - id: T2
    title: Claude-Code-Mod zeigt die Projektübersicht mit Kennzahlen und Klick in den Chat
    duties: [test]
    status: in_progress
  - id: T3
    title: VS-Code-Ansicht unter dem Explorer zeigt die Projektübersicht, Klick öffnet die Datei
    duties: [test]
    covers: [AC-12]
    status: in_progress
  - id: T4
    title: leno liefert die Objekte als strukturierte Ausgabe statt der Vorschau – übernommen von I-0004
    duties: [test]
    status: cancelled
  - id: T5
    title: Nutzung von Mod und VS-Code-Ansicht beschrieben
    duties: ["docs:smr/README.md"]
    status: in_progress
---

## Bezug und Änderung
Setzt die Darstellung aus dem Feature [Objektmodell und Befehle der CLI](../features/object-model.md) vorab mit Vorschau-Daten um: die Übersicht mit Kennzahlen im Mod, Klick führt in den Chat (Grundlage für AC-10, dessen Datenquelle `leno` mit [I-0004](I-0004-object-model.md) folgt), und AC-12 (Klick in VS Code öffnet die Datei). Den Fortschritt je Feature liefert [Arbeiten mit Intents über leno](../features/intent-workflow.md), AC-05.

Bis [I-0004](I-0004-object-model.md) die echte Ausgabe von `leno` liefert (früher T4 hier), lesen beide Oberflächen eine von Hand erzeugte Vorschau (`smr/contract/objects.preview.json`) und zeigen das sichtbar an. Die Oberflächen lesen keine Markdown-Dateien selbst.

## Offene Arbeitsfragen
- Die Objektausgabe aus `leno` (früher T4) übernimmt [I-0004](I-0004-object-model.md).
- Format der Referenz beim Klick in den Chat: vorerst `@file:<pfad>:<zeile>`; endgültig offen (siehe Feature).
