---
name: leno-guide
description: Leno Guide – Einstieg in Haltung und Vorgehen: die Leno-Fragen (Nutzen, Kern, kleinster Stand), der Ablauf Konzept → Feature → Intent → Task, welcher Blickwinkel-Skill wann gilt, und dass der Agent selbst festhält, wenn ihn ein Leno-Skill, leno oder der Mod behindert (Eingang für Ideen und Feedback). Verwenden zu Beginn der Arbeit in einem Repo mit Leno, wenn ein Vorhaben oder Artefakt neu entsteht oder wesentlich erweitert wird, wenn unklar ist, welcher Leno-Skill passt, wenn eine Anweisung eines Leno-Skills unklar oder widersprüchlich ist, ein leno-Befehl fehlt, eine Meldung von leno falsch oder unverständlich ist, oder wenn eine Idee oder ein Feedback festgehalten werden soll.
---

# Leno Guide

## Haltung

**Erst verstehen, dann umsetzen.** Vor dem Wie stehen Nutzen, Kern und kleinster erster Stand. Die Blickwinkel unten stellen die Fragen dazu zur richtigen Zeit; Vision und Richtung des Leno Guide stehen im Konzept (im Repo my-plugins: `CONCEPT.md`).

**Eine Information, ein Ort.** Jede Angabe steht genau einmal, dort, wo sie gilt; alles andere verlinkt sie. Welche Frage in welches Dokument gehört, steht in [session-start.md](references/session-start.md); Befehle beschreibt nur [leno-cli](../leno-cli/SKILL.md).

**Aus der Nutzung lernen.** Was beim Arbeiten auffällt – eine Idee, ein Haken –, geht nicht verloren, sondern landet im Eingang und wird später abgearbeitet (Abschnitt „Wenn Leno selbst dich behindert“ unten, Befehl in [leno-cli](../leno-cli/SKILL.md)).

## Leno-Fragen

Bevor etwas entsteht, beantworten Mensch und Agent gemeinsam:

- **Nutzen:** Für wen lösen wir welches Problem, und was wird danach besser?
- **Kern:** Welcher durchgängige Ablauf stiftet diesen Nutzen, und was lassen wir weg?
- **Kleinster Stand:** Was ist der kleinste erste Stand, an dem wir den Nutzen sehen und lernen?

Nur so viel klären, wie die Aufgabe braucht: Bekanntes nutzen, Fragen dosieren, Annahmen kennzeichnen. Eine kleine konkrete Änderung braucht keine Produktplanung.

## Vorgehen

Konzept → Feature → Intent → Task. Jeder Schritt hat seinen Ort und seinen Blickwinkel; vorhandene Ablagen des Projekts gehen vor.

1. **Einordnen.** Projektanweisungen, vorhandene Dokumente und den Auftrag lesen; den Stand des Projekts liefert `leno` ([leno-cli](../leno-cli/SKILL.md)), nicht die eigene Auslegung.
2. **Konzept:** Problem, Ziel und Nutzen eines Vorhabens, nur wenn sie fehlen oder sich ändern (`leno-problem-value`).
3. **Feature:** beobachtbares Verhalten mit Akzeptanzkriterien und Grenzfällen (`leno-core-function`).
4. **Intent und Tasks:** Sobald umgesetzt wird, klammert ein Intent die Änderung auf einem Branch; reviewbare Tasks nennen Pflichten und die Kriterien, die sie abdecken; jeder Commit nennt seinen Task (`leno-intent`).
5. **Abschließen:** Tasks und Intent-Status pflegen, Prüfung von `leno` grün, Review durch jemanden, der nicht umgesetzt hat.

Je Schritt die ein bis zwei Blickwinkel aus der Tabelle heranziehen, die jetzt am meisten bringen, und ihre `SKILL.md` lesen. Installation des Plugins: [README](../../README.md).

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
