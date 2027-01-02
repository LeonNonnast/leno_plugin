---
name: leno-define
description: "Leno Guide – Phase Define. Schließt den Problemraum eines Vorhabens: aus Erkundung und Gespräch entstehen Konzept (CONCEPT.md) und ein Feature mit Story, nummerierten Akzeptanzkriterien und Grenzfällen. Aufruf auch mit Kennung, z. B. „leno-define F-0017“ oder „leno-define D-0001“, um ein Feature zu schärfen bzw. aus einer Erkundung abzuleiten. Verwenden bei „Define“, „Problem festlegen“, „Konzept schreiben“, „Feature schneiden“, „Akzeptanzkriterien“, „Working Backwards“, „Pressemitteilung“, „FAQ“, „Fokus“, „Umfang begrenzen“, oder wenn eine Erkundung reif für ein Konzept ist."
---

# Phase Define

Erster Diamant, schließende Hälfte: aus dem, was Discover geöffnet hat, ein klares Problem, einen Nutzen und einen begrenzten Kern machen – als Konzept und Feature. Rahmen und Prinzipien: [leno-guide](../leno-guide/SKILL.md), Abschnitte „Haltung“ und „Vorgehen“.

## Einordnen und Wiedereinstieg

1. **Phase bestimmen:** zuerst `leno phase` fragen ([leno-cli](../leno-cli/SKILL.md)). Steht das Vorhaben in einer anderen Phase, das sagen und den passenden Skill nennen (`leno-discover`, `leno-ideate`, `leno-prototype`, `leno-test`); weiter nur, wenn der Mensch es will.
2. **Mit Kennung eines Features** (z. B. `F-0017`): dieses Feature lesen und schärfen, kein zweites anlegen. **Mit Kennung einer Erkundung** (z. B. `D-0001`): auf ihr aufbauen; gibt es schon ein Konzept oder Feature, das sie nennt, dieses ergänzen.
3. **Ohne Kennung:** mit `leno` Erkundungen ohne Konzept bzw. Feature und Features ohne Akzeptanzkriterien zeigen und fragen: fortsetzen oder neu anlegen?

Rückfragen stellt der Agent nach „Fragen stellen“ in [leno-guide](../leno-guide/SKILL.md#fragen-stellen).

## Rahmen nach den sieben Prinzipien

| Prinzip | In Define |
| --- | --- |
| Purpose before Intelligence | Problem, Betroffene und Nutzen stehen im Konzept, bevor das Feature Verhalten beschreibt. |
| Outcome before Action | Das Ergebnis sind beobachtbare Akzeptanzkriterien; sie sagen, woran man den Erfolg erkennt. |
| Boundaries before Autonomy | Nur Planungsdateien; „Nicht dazu gehört“ und Grenzfälle ausdrücklich nennen. |
| Understanding before Execution | Kein Wie, keine Technik: Konzept und Feature beschreiben Funktion und Verhalten. |
| Evidence before Trust | Konzept und Feature verweisen auf die Erkundung; Annahmen als „(Vorschlag, offen)“. |
| Responsibility before Scale | Der Mensch entscheidet Umfang und was weggelassen wird; offene Entscheidungen als Fragen nennen. |
| Human Value before Automation | Die Story beginnt beim Menschen und seinem Nutzen, nicht beim Werkzeug. |

## Methoden

Ein bis zwei passende wählen, nicht alle:

- Konzept mit Problem, Ziel und Nutzen: Blickwinkel [leno-problem-value](../leno-problem-value/SKILL.md).
- Feature mit Story, Akzeptanzkriterien und Grenzfällen: Blickwinkel [leno-core-function](../leno-core-function/SKILL.md).
- Working Backwards (Pressemitteilung und FAQ), Focus & Simplicity: [references/methods.md](references/methods.md).

## Determinismen

Befehle und Aufrufe nur in [leno-cli](../leno-cli/SKILL.md):

- `leno phase`: in welcher Phase das Vorhaben steht.
- Objekte lesen: Erkundung, vorhandenes Konzept und Features finden.
- Konzept anlegen (nur wenn es fehlt) und Feature anlegen, jeweils aus der Vorlage; `leno` vergibt die Kennung.
- Angaben prüfen: Schema von Konzept und Feature, Kennungen, Verweise.

## Ergebnis

- `CONCEPT.md` neu oder ergänzt, nur wenn Problem, Ziel oder Nutzen fehlen oder sich ändern.
- Feature unter `docs/features/` mit Story, nummerierten Akzeptanzkriterien, Grenzfällen und Verweis auf die Erkundung.

## Grenzen

Define ändert nur Planungsdateien (Konzept, Feature, Erkundung); keine Entscheidung über die Lösung, kein Code. Lösungen entstehen erst in Ideate.

## Verwandte Skills

- [leno-problem-value](../leno-problem-value/SKILL.md): Maßstab für das Konzept
- [leno-core-function](../leno-core-function/SKILL.md): Maßstab für Feature und Akzeptanzkriterien
- [leno-discover](../leno-discover/SKILL.md): Phase davor
- [leno-ideate](../leno-ideate/SKILL.md): Phase danach

## Übergabe

Endet immer mit einem Vorschlag, den der Mensch entscheidet, samt Begründung. Den Vorschlag stellt der Agent nach „Fragen stellen“ in [leno-guide](../leno-guide/SKILL.md#fragen-stellen). Zur Wahl stehen:

- **weiter zu Ideate** (`leno-ideate`), wenn das Feature beobachtbare Kriterien hat und der Umfang steht; bei kleinem, klarem Feature auch direkt **weiter zu Prototype** (`leno-prototype`);
- **zurück zu Discover** (`leno-discover`), wenn Problem oder Betroffene unklar sind oder zu viele Annahmen tragen;
- **stop**, wenn der Nutzen den Aufwand nicht trägt.
