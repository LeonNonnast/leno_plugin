# smr – Konzept

Teil des übergeordneten Vorhabens: [CONCEPT.md](../CONCEPT.md), Funktion „Zeigen“.

## Vision

Wer an einem Projekt arbeitet, sieht dort, wo er arbeitet, jederzeit, was das Projekt ist und was darin gerade geschieht.

## Mission

Wir machen das Bild eines Projekts sichtbar, das `leno` nach festen Regeln ausliest, für Menschen in den Oberflächen, in denen sie arbeiten.

## Problem

- **Das Bild des Projekts liegt verstreut.** Vorhaben, Features, Entscheidungen und laufende Arbeit stehen in vielen Dateien; wer einsteigt, muss sie einzeln öffnen.
- **Jede Oberfläche deutet selbst.** Liest jede Ansicht die Dateien auf eigene Weise, zeigen zwei Ansichten zwei verschiedene Bilder.

## Ziel

Ein Blick in die Übersicht genügt, um zu wissen, worum es im Projekt geht und was ansteht, in jeder Oberfläche gleich.

## Lösungsansatz

1. **Zusammenfassen.** Das Bild des Projekts auf einer Startseite bündeln: Kennzahlen und die Vorhaben mit ihrer Idee.
2. **Vertiefen.** Arbeit, Dateien, Worktrees und Architektur je in einer eigenen Ansicht.
3. **Weiterfragen.** Ein Klick bringt die Stelle in den Chat oder öffnet die Datei.

## Nutzen und Mehrwert

- Schneller Wiedereinstieg ohne Suchen.
- Dasselbe Bild für Mensch und Agent, weil beide dieselbe Quelle nutzen.

## Strategie

- **Zeigen statt deuten.** Die Oberflächen lesen keine Dateien selbst, sondern nur, was `leno` liefert.
- **Dort, wo gearbeitet wird.** Zuerst neben dem Chat, dann im Editor.
- **Wenig auf einmal.** Eine Startseite mit dem Wichtigsten; Einzelheiten auf Klick.
