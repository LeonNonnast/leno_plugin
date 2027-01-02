---
name: leno-discover
description: Leno Guide – Phase Discover. Öffnet den Problemraum eines Vorhabens, bevor eine Lösung feststeht – Wozu, Beobachtungen, Referenzen mit Quelle, Annahmen, offene Fragen – und hält das Ergebnis als Erkundung unter docs/discovery/ fest, Rohideen im Eingang. Aufruf auch mit Kennung, z. B. „leno-discover D-0001“, um eine Erkundung fortzusetzen. Verwenden bei „Discover“, „erkunden“, „Problemraum“, „recherchieren, bevor wir planen“, „Brainstorming“, „Start with Why“, „How might we“, „5 Whys“, „Stakeholder“, „Prior Art“, „was gibt es schon“, oder wenn eine Idee noch zu unscharf für ein Konzept ist.
---

# Phase Discover

Erster Diamant, öffnende Hälfte: verstehen, wozu und für wen etwas entstehen soll, und den Problemraum weit machen, bevor Define ihn schließt. Rahmen und Prinzipien: [leno-guide](../leno-guide/SKILL.md), Abschnitte „Haltung“ und „Vorgehen“.

## Einordnen und Wiedereinstieg

1. **Phase bestimmen:** zuerst `leno phase` fragen ([leno-cli](../leno-cli/SKILL.md)). Steht das Vorhaben schon in einer anderen Phase, das sagen und den passenden Skill nennen (`leno-define`, `leno-ideate`, `leno-prototype`, `leno-test`); weiter nur, wenn der Mensch es will.
2. **Mit Kennung** (z. B. `D-0001`): diese Erkundung lesen und ergänzen, keine zweite anlegen.
3. **Ohne Kennung:** mit `leno` die vorhandenen Erkundungen, Konzepte und Einträge im Eingang zeigen, die zum Thema passen, und fragen: fortsetzen oder neu anlegen?

Rückfragen stellt der Agent nach „Fragen stellen“ in [leno-guide](../leno-guide/SKILL.md#fragen-stellen).

## Rahmen nach den sieben Prinzipien

| Prinzip | In Discover |
| --- | --- |
| Purpose before Intelligence | Die Frage „Wozu?“ steht als erstes in der Erkundung, vor Recherche und Ideen. |
| Outcome before Action | Vorher sagen, was am Ende vorliegt: eine Erkundung mit Frage, Beobachtungen, Referenzen, Annahmen, offenen Fragen. |
| Boundaries before Autonomy | Keine Lösung festlegen, nur Planungsdateien ändern; Lösungsideen gehen als Rohidee in den Eingang. |
| Understanding before Execution | Betroffene, Lage und Ursachen verstehen, bevor ein Konzept entsteht. |
| Evidence before Trust | Jede Referenz mit Quelle; jede Aussage ohne Quelle als Annahme kennzeichnen. |
| Responsibility before Scale | Der Mensch wählt Fragen und Schwerpunkt; der Agent schlägt vor und sammelt. |
| Human Value before Automation | Beobachtungen über Menschen und ihren Nutzen zählen mehr als technische Möglichkeiten. |

## Methoden

Ein bis zwei passende wählen, nicht alle: Brainstorming, Start with Why, How might we, 5 Whys, Stakeholder-Map, Referenzen und Prior Art – je Methode wozu, wann, wie und Quelle in [references/methods.md](references/methods.md).

## Determinismen

Befehle und Aufrufe nur in [leno-cli](../leno-cli/SKILL.md):

- `leno phase`: in welcher Phase das Vorhaben steht.
- Objekte lesen: vorhandene Erkundungen, Konzepte und Features finden, statt doppelt anzulegen.
- Erkundung anlegen: aus der Vorlage, `leno` vergibt die Kennung und legt den Ordner an, falls er fehlt.
- Angaben prüfen: Schema der Erkundung, Referenzen ohne Quelle. Beobachtungen prüft `leno` nicht: Der Agent nennt selbst zu jeder die Quelle oder kennzeichnet sie als Annahme.
- Eingang: Rohideen und Lösungseinfälle festhalten, ohne sie jetzt auszuarbeiten.

## Ergebnis

- Erkundung unter `docs/discovery/` (Ort laut `leno.yaml`) mit Frage, Beobachtungen, Referenzen mit Quelle, Annahmen und offenen Fragen.
- Rohideen als Einträge im Eingang.

## Grenzen

Discover ändert nur Planungsdateien (Erkundung, Einträge im Eingang); kein Konzept, kein Feature, kein Code. Konzept und Feature entstehen erst in Define.

## Verwandte Skills

- [leno-problem-value](../leno-problem-value/SKILL.md): Problem, Betroffene und Nutzen schärfen
- [leno-define](../leno-define/SKILL.md): Phase danach

## Übergabe

Endet immer mit einem Vorschlag, den der Mensch entscheidet, samt Begründung. Den Vorschlag stellt der Agent nach „Fragen stellen“ in [leno-guide](../leno-guide/SKILL.md#fragen-stellen). Zur Wahl stehen:

- **weiter zu Define** (`leno-define`), wenn Wozu, Betroffene und Problem klar genug sind, um Konzept und Feature zu schreiben;
- **zurück zu Discover** (erneut aufrufen), wenn wichtige Fragen offen oder Annahmen ungeprüft sind;
- **stop**, wenn sich das Vorhaben nicht lohnt; die Erkundung bleibt als Beleg.
