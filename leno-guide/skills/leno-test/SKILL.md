---
name: leno-test
description: Leno Guide – Phase Test. Prüft den gebauten Stand gegen die Akzeptanzkriterien des Features und mit Menschen, hält das Ergebnis je Kriterium im Intent fest und Erkenntnisse im Eingang – ohne nachzubessern. Aufruf auch mit Kennung, z. B. „leno-test I-0019“ oder „leno-test F-0017“, um einen Intent bzw. ein Feature zu prüfen. Verwenden bei „Test“, „prüfen“, „abnehmen“, „Abnahme“, „Akzeptanzkriterien prüfen“, „ist das fertig“, „Nutzertest“, „Feedback einholen“, „Feedback Capture Grid“, oder wenn ein Intent in Review geht.
---

# Phase Test

Zweiter Diamant, schließende Hälfte (zweiter Teil): belegen, ob der gebaute Stand die Akzeptanzkriterien erfüllt und Menschen nützt, und daraus die nächste Phase ableiten. Rahmen und Prinzipien: [leno-guide](../leno-guide/SKILL.md), Abschnitte „Haltung“ und „Vorgehen“.

## Einordnen und Wiedereinstieg

1. **Phase bestimmen:** zuerst `leno phase` fragen ([leno-cli](../leno-cli/SKILL.md)). Steht das Vorhaben in einer anderen Phase, das sagen und den passenden Skill nennen (`leno-discover`, `leno-define`, `leno-ideate`, `leno-prototype`); ein offener Intent mit offenen Tasks gehört noch zu Prototype.
2. **Mit Kennung eines Intents oder Features:** ein vorhandenes Ergebnis je Kriterium im Intent ergänzen bzw. nur die noch nicht geprüften Kriterien prüfen, kein zweites Ergebnis anlegen.
3. **Ohne Kennung:** mit `leno` Intents in Review und Features mit nicht abgedeckten Kriterien zeigen und fragen, was geprüft werden soll.

Rückfragen stellt der Agent nach „Fragen stellen“ in [leno-guide](../leno-guide/SKILL.md#fragen-stellen).

## Rahmen nach den sieben Prinzipien

| Prinzip | In Test |
| --- | --- |
| Purpose before Intelligence | Geprüft wird gegen den Nutzen des Features, nicht nur gegen grüne Tests. |
| Outcome before Action | Vorher festlegen, welche Kriterien wie geprüft werden; Ergebnis je Kriterium. |
| Boundaries before Autonomy | Nichts nachbessern: Funde festhalten und übergeben, nicht selbst beheben. |
| Understanding before Execution | Feature, Intent und Tasks lesen, bevor geprüft wird; `covers:` zeigt, welcher Task welches Kriterium trägt. |
| Evidence before Trust | Je Kriterium ein Beleg: Test, Prüfung von `leno`, Beobachtung im Nutzertest; ohne Beleg gilt es als nicht erfüllt. |
| Responsibility before Scale | Der Mensch nimmt an; geprüft wird von jemandem, der nicht umgesetzt hat. |
| Human Value before Automation | Wo möglich ein Mensch, der es benutzt; automatische Tests ersetzen das Urteil nicht. |

## Methoden

Ein bis zwei passende wählen, nicht alle: Abgleich gegen Akzeptanzkriterien, Nutzertest, Fremdentest, Feedback Capture Grid – in [references/methods.md](references/methods.md).

## Determinismen

Befehle und Aufrufe nur in [leno-cli](../leno-cli/SKILL.md); Prüfbefehle des Repos in seinen Projektanweisungen (z. B. `AGENTS.md`):

- `leno phase`: in welcher Phase das Vorhaben steht.
- Tests des Repos.
- Angaben prüfen: Schema und Verweise aller Leno-Dateien.
- Prüfung der Commits des Branches gegen Intent und Tasks (wie in der CI bei Pull Requests).
- Ergebnis je Kriterium: Abdeckung durch Tasks lesen (Objekte bzw. Details des Features).
- Eingang: Erkenntnisse und Funde festhalten, die nicht in dieses Feature gehören.

## Ergebnis

- Im Intent ein Abschnitt „Ergebnis je Kriterium“ (Vorschlag, offen): je `AC-xx` erfüllt oder nicht erfüllt, mit Beleg.
- Erkenntnisse aus Nutzertest und Feedback als Einträge im Eingang.

## Grenzen

Test ändert keinen Code, keine Tests und keine Spezifikation; es hält nur Ergebnis und Erkenntnisse fest. Ein nicht erfülltes Kriterium wird nicht nachgebessert, sondern übergeben.

## Verwandte Skills

- [leno-core-function](../leno-core-function/SKILL.md): wie prüfbare Akzeptanzkriterien aussehen
- [llm-evals](../llm-evals/SKILL.md): das Ergebnis stammt von einem LLM und schwankt
- [leno-prototype](../leno-prototype/SKILL.md): Phase davor

## Übergabe

Endet immer mit einem Vorschlag, den der Mensch entscheidet, samt Begründung je nicht erfülltem Kriterium. Den Vorschlag stellt der Agent nach „Fragen stellen“ in [leno-guide](../leno-guide/SKILL.md#fragen-stellen). Zur Wahl stehen:

- **weiter / abschließen**, wenn alle Kriterien belegt erfüllt sind: der Mensch nimmt an, der Intent geht auf `done` ([leno-intent](../leno-intent/SKILL.md));
- **zurück zu Prototype** (`leno-prototype`), wenn die Umsetzung ein richtiges Kriterium verfehlt;
- **zurück zu Ideate** (`leno-ideate`), wenn die gewählte Lösung das Kriterium grundsätzlich nicht erfüllen kann;
- **zurück zu Define** (`leno-define`), wenn das Kriterium selbst falsch oder unvollständig ist; **zurück zu Discover** (`leno-discover`), wenn das Problem anders ist als gedacht;
- **stop**, wenn der Nutzen ausbleibt und das Vorhaben endet.
