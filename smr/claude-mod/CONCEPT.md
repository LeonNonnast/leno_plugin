---
kind: client
uses: [cli]
---
# Client Mod – Konzept

Teil von [smr](../CONCEPT.md).

## Vision

Neben dem Chat steht immer das aktuelle Bild des Projekts, und jede Stelle daraus ist einen Klick vom Gespräch entfernt.

## Mission

Wir zeigen die Projektübersicht dort, wo mit dem Agenten in der Kommandozeile gearbeitet wird, und bringen ihre Stellen direkt in den Chat.

## Problem

- **Kontext wechseln kostet.** Wer im Chat arbeitet, muss für den Überblick in Dateien oder einen Editor wechseln.
- **Verweise tippen ist mühsam.** Will man den Agenten nach einer Stelle fragen, sucht man Datei und Zeile selbst heraus.

## Ziel

Überblick und Rückfrage ohne Wechsel: Die Übersicht steht neben dem Chat und bleibt nach jeder Antwort aktuell.

## Lösungsansatz

1. **Übersicht neben dem Chat** mit Startseite und weiteren Reitern.
2. **Klick in den Chat:** ein Verweis auf die Stelle landet im Eingabefeld.
3. **Statuszeile:** was gerade in Arbeit ist.

## Nutzen und Mehrwert

- Wiedereinstieg in einer neuen Sitzung ohne Suchen.
- Präzise Fragen an den Agenten mit einem Klick.

## Strategie

- **Nur anzeigen, was `leno` liefert.** Keine eigene Auswertung.
- **Nach jeder Antwort neu lesen**, damit das Bild Schritt hält.
- **Verständliche Hinweise statt leerer Flächen**, wenn etwas fehlt.
