---
name: add-object-type
description: Einen neuen Objekttyp für smr anlegen oder einen bestehenden ändern, also festlegen, wie eine Art von Objekt im Repo erkannt, ausgelesen, geprüft, erzeugt und dargestellt wird. Verwenden, wenn etwas Neues sichtbar werden soll, z. B. „Todos sichtbar machen“, „ADRs in der Übersicht zeigen“, „neuer Objekttyp“, „Objekttyp ändern“.
---

# Neuen Objekttyp anlegen

Grundlage ist das Feature [Objekte erkennen, auslesen und darstellen](../../../docs/features/object-adapters.md). Dort stehen die fünf Funktionen je Typ (Erkennen, Auslesen, Prüfen, Erzeugen, Darstellen) und je Objekttyp ein `###`-Abschnitt. Ein neuer Typ folgt demselben Muster.

## Leitfragen

Vor dem Schreiben mit der Person klären:

1. Was ist das Objekt, und wozu soll es sichtbar werden?
2. Woran ist es erkennbar, und was davon lässt sich ableiten (Dateiname, Ablage, Syntax, Kopf)?
3. Welche Angaben gehören dazu, und woher kommt jede einzelne?
4. Mit welchen anderen Objekten hängt es zusammen, und wo steht dieser Bezug schon?
5. Was soll die Darstellung zeigen: welche Kennzahlen, welche Interaktion, welches Klickziel?

## Regeln

- Grundsätze „Ableiten vor Erfassen“ und „Eine Information, ein Ort“: [CONCEPT.md](../../../CONCEPT.md), Strategie; Konventionen: [AGENTS.md](../../../AGENTS.md).
- Erkennen: wo sinnvoll, nach dem Muster von [ADR-0003](../../../cli/docs/adr/ADR-0003-concept-detection.md) (Kopf, dann Konfiguration, dann Konvention). Was sich aus Syntax ergibt, braucht keinen Kopf.
- Die Typ-ID ist englisch und klein geschrieben.
- Arbeitsstand steht nur im Intent; ein Objekttyp liest keinen Status aus anderen Quellen.

## Ablauf

1. Feature bzw. Story ergänzen: Akzeptanzkriterien und Grenzfälle für den Typ ergänzen.
2. Den Objekttyp als `###`-Abschnitt „Objekttyp … (`<typ-id>`)“ unter „Umfang und Grenzen“ beschreiben – im bestehenden Feature oder in einem neuen Feature nach [leno-core-function](../../../leno-guide/skills/leno-core-function/SKILL.md). Keine eigene Beschreibungsdatei daneben.
3. Einen ADR nur bei einer wesentlichen Entscheidung schreiben, etwa bei einer neuen Erkennungsregel mit Alternativen.
4. Beispieldateien und Tests ergänzen, sobald es Code gibt.

## Beispiel: Todos (Skizze)

- **Typ-ID:** `todo`
- **Erkennen:** Kommentare `TODO` und `FIXME` im Code, abgeleitet aus der Syntax, ohne Kopf.
- **Auslesen:** Text, Datei und Zeile, Markierung (`TODO`/`FIXME`), Ordner.
- **Prüfen:** Ein Todo ohne Text wird gemeldet.
- **Erzeugen:** entfällt, Todos entstehen im Code.
- **Darstellen:** Anzahl je Ordner und Markierung. Ein Klick führt im Mod direkt im Chat weiter (Schreibweise der Referenz: offene Fachfrage im Feature) und öffnet in VS Code die Datei an der Zeile.
