---
id: I-0002
type: feature           # feature | bugfix | refactoring | docs | patch
title: "Projektübersicht sichtbar machen"
status: in_progress     # planned | in_progress | review | done | cancelled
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
    status: in_progress
  - id: T4
    title: leno liefert die Objekte als strukturierte Ausgabe statt der Vorschau
    duties: [test]
    status: open
  - id: T5
    title: Nutzung von Mod und VS-Code-Ansicht beschrieben
    duties: ["docs:smr/README.md"]
    status: in_progress
---

## Bezug und Änderung
Setzt die Darstellung aus dem Feature [Objekte erkennen, auslesen und darstellen](../../../docs/features/object-adapters.md) um, vor allem AC-06 (Übersicht mit Kennzahlen im Mod, Klick führt in den Chat) und AC-07 (Klick in VS Code öffnet die Datei). Den Fortschritt je Feature liefert [Arbeiten mit Intents über leno](../features/intent-workflow.md), AC-05.

Bis T4 die echte Ausgabe von `leno` liefert, lesen beide Oberflächen eine von Hand erzeugte Vorschau (`smr/contract/objects.preview.json`) und zeigen das sichtbar an. Die Oberflächen lesen keine Markdown-Dateien selbst.

## Offene Arbeitsfragen
- T4 folgt nach I-0001, weil die Objektausgabe auf dem Einlesen von Kopf und Abschnitten aufbaut, das I-0001 nach Go portiert.
- Format der Referenz beim Klick in den Chat: vorerst `@file:<pfad>:<zeile>`; endgültig offen (siehe Feature).
