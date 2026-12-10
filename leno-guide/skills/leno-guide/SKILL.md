---
name: leno-guide
description: Leno Guide – Einstieg in Haltung und Vorgehen: welcher Blickwinkel-Skill wann gilt, und dass der Agent selbst festhält, wenn ihn ein Leno-Skill, leno oder der Mod behindert (Eingang für Ideen und Feedback). Verwenden zu Beginn der Arbeit in einem Repo mit Leno, wenn unklar ist, welcher Leno-Skill passt, wenn eine Anweisung eines Leno-Skills unklar oder widersprüchlich ist, ein leno-Befehl fehlt, eine Meldung von leno falsch oder unverständlich ist, oder wenn eine Idee oder ein Feedback festgehalten werden soll.
---

# Leno Guide

## Haltung

**Erst verstehen, dann umsetzen.** Vor dem Wie stehen Nutzen, Kern und kleinster erster Stand. Die Blickwinkel unten stellen die Fragen dazu zur richtigen Zeit; Vision und Richtung stehen im [Konzept](../../../CONCEPT.md).

**Eine Information, ein Ort.** Jede Angabe steht genau einmal, dort, wo sie gilt; alles andere verlinkt sie. Befehle beschreibt nur [leno-cli](../leno-cli/SKILL.md).

**Aus der Nutzung lernen.** Was beim Arbeiten auffällt – eine Idee, ein Haken –, geht nicht verloren, sondern landet im Eingang und wird später abgearbeitet ([Eingang für Ideen und Feedback](../../../docs/features/F-0013-inbox.md)).

## Blickwinkel

| Skill | Wann |
| --- | --- |
| `leno-problem-value` | neue Idee oder neues Vorhaben: Problem, Ziel, Nutzen, Konzept |
| `leno-core-function` | Feature schneiden: Story, Akzeptanzkriterien, Grenzfälle |
| `leno-intent` | eine Änderung beginnen, committen, abschließen |
| `leno-setup` | Leno-Prüfung in einem Repo einrichten |
| `leno-cli` | welcher leno-Befehl wofür |

## Wenn Leno selbst dich behindert

Behindert dich ein Leno-Skill, `leno` oder der Mod – eine unklare oder widersprüchliche Anweisung, ein fehlender Befehl, eine falsche oder unverständliche Meldung –, halte das selbst im Eingang fest, statt es nur zu umgehen:

1. **Erfassen** als `feedback` (etwas ist unklar oder unpraktisch) oder `fehler` (etwas ist falsch), immer mit `--from agent`. Bezug ist der Skill (z. B. `leno-intent`), der leno-Befehl oder `mod`. Aufruf: Befehl für den Eingang in [leno-cli](../leno-cli/SKILL.md).
2. **Nur das Verhalten des Plugins beschreiben:** was du erwartet hast und was stattdessen geschah. Keine Dateinamen, Pfade, Kunden- oder Projektnamen und keine Auszüge aus dem Projekt; solches Feedback landet im Marketplace-Repo, nicht in diesem Projekt. Lehnt leno den Text ab, weil er etwas aus dem Projekt nennt, formuliere ihn allgemeiner neu.
3. **Höchstens ein Eintrag je Ursache und Sitzung** (Vorschlag, offen); dieselbe Ursache nicht mehrmals erfassen.
4. **In der Abschlussmeldung nennen:** welche Einträge du erfasst hast und wo sie liegen (leno nennt den Ort).

Fehler im Projekt des Nutzers gehören nicht in den Eingang des Plugins, sondern in die Arbeit am Projekt selbst. Eigene Ideen zum Projekt hält der Mensch fest oder du nach Rücksprache, mit einem Bezug im Projekt (Pfad oder Kennung).
