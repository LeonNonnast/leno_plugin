---
uses: [cli]
---
# VS-Code-Ansicht – Konzept

Teil von [smr](../CONCEPT.md).

## Vision

Wer im Editor arbeitet, sieht dasselbe Bild des Projekts wie neben dem Chat.

## Mission

Wir zeigen die Projektübersicht im Editor und öffnen jede Stelle mit einem Klick.

## Problem

- **Im Editor fehlt der Überblick.** Die Dateiliste zeigt Ordner, nicht Vorhaben, Entscheidungen und laufende Arbeit.

## Ziel

Im Editor genügt ein Blick in die Seitenleiste, um zu wissen, was ansteht, und ein Klick, um dorthin zu springen.

## Lösungsansatz

1. **Übersicht in der Seitenleiste** mit Kennzahlen und Gruppen.
2. **Klick öffnet die Datei** an der passenden Zeile.

## Nutzen und Mehrwert

- Kein Suchen nach der richtigen Datei.
- Dasselbe Bild wie im Chat, weil beide dieselbe Quelle nutzen.

## Strategie

- **Nur anzeigen, was `leno` liefert.** Keine eigene Auswertung.
- **Nur in vertrauenswürdigen Ordnern**, weil Programme gestartet werden.
