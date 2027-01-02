---
name: leno-prototype
description: Leno Guide – Phase Prototype. Setzt den kleinsten Stand eines Features um, an dem man den Nutzen sieht und lernt – in einem Intent mit Tasks auf einem Branch, jeder Commit mit Task-Trailer. Aufruf auch mit Kennung, z. B. „leno-prototype F-0017“ oder „leno-prototype I-0019“, um einen Intent zum Feature anzulegen bzw. einen offenen fortzusetzen. Verwenden bei „Prototype“, „Prototyp“, „umsetzen“, „kleinster Stand“, „MVP“, „Walking Skeleton“, „Durchstich“, „Wizard of Oz“, „Fake Door“, „Attrappe“, oder wenn eine Entscheidung angenommen ist und gebaut werden soll.
---

# Phase Prototype

Zweiter Diamant, schließende Hälfte (erster Teil): die angenommene Lösung als kleinsten durchgängigen Stand bauen, an dem sich Nutzen und Kriterien prüfen lassen. Rahmen und Prinzipien: [leno-guide](../leno-guide/SKILL.md), Abschnitte „Haltung“ und „Vorgehen“.

## Einordnen und Wiedereinstieg

1. **Phase bestimmen:** zuerst `leno phase` fragen ([leno-cli](../leno-cli/SKILL.md)). Steht das Vorhaben in einer anderen Phase, das sagen und den passenden Skill nennen (`leno-discover`, `leno-define`, `leno-ideate`, `leno-test`); fehlen Kriterien oder eine nötige Entscheidung, gehört es nach Define bzw. Ideate.
2. **Mit Kennung eines Intents:** diesen fortsetzen – Branch prüfen, nächsten offenen Task nehmen. **Mit Kennung eines Features:** gibt es schon einen offenen Intent dazu, diesen fortsetzen; sonst einen neuen mit dem Feature anlegen.
3. **Ohne Kennung:** mit `leno` offene Intents und Features ohne Intent zeigen und fragen: fortsetzen oder neu? Eine kleine Änderung ohne Feature geht wie bisher als Intent ohne Feature ([leno-intent](../leno-intent/SKILL.md)); die Phasen sind ein Angebot, kein Zwang.

Rückfragen stellt der Agent nach „Fragen stellen“ in [leno-guide](../leno-guide/SKILL.md#fragen-stellen).

## Rahmen nach den sieben Prinzipien

| Prinzip | In Prototype |
| --- | --- |
| Purpose before Intelligence | Der Intent verweist auf das Feature; gebaut wird, was dessen Nutzen zeigt. |
| Outcome before Action | Vor dem ersten Commit stehen Tasks mit Pflichten und den Kriterien, die sie abdecken. |
| Boundaries before Autonomy | Ohne aktiven Intent kein Code; nur was die Tasks nennen, nichts darüber hinaus. |
| Understanding before Execution | Feature, angenommene ADRs und abgeleitete Architektur lesen, bevor gebaut wird. |
| Evidence before Trust | Tests je Task; die Commit-Prüfung von `leno` belegt den Weg Intent → Task → Commit. |
| Responsibility before Scale | Der Mensch gibt Tasks und Abschluss frei; Review durch jemanden, der nicht umgesetzt hat. |
| Human Value before Automation | Erst der kleinste Stand, den ein Mensch ausprobieren kann, dann Ausbau und Automatisierung. |

## Methoden

Ein bis zwei passende wählen, nicht alle:

- Intent, Tasks, Pflichten und Commits: Arbeitsweise [leno-intent](../leno-intent/SKILL.md).
- Walking Skeleton, Wizard of Oz, Fake Door: [references/methods.md](references/methods.md).

## Determinismen

Befehle und Aufrufe nur in [leno-cli](../leno-cli/SKILL.md):

- `leno phase`: in welcher Phase das Vorhaben steht.
- Intent mit Feature und Branch in einem Schritt anlegen; aktuellen Intent und nächsten Task abfragen.
- Sperre ohne Intent: Die Hooks des Plugins sperren Änderungen außerhalb der Planungsdateien, solange kein Intent aktiv ist (wo der Client Hooks kennt; sonst gilt die Regel trotzdem).
- Commit-Prüfung: Jeder Commit nennt seinen Task; beim Abschluss eines Tasks prüft `leno` seine Pflichten.
- Tests des Repos laufen vor jedem Commit, der Code ändert.

## Ergebnis

- Intent unter `docs/intents/` mit Tasks, `covers:` je Kriterium und Pflichten; Branch dazu.
- Der Prototyp selbst: Code, Tests und Doku, so weit die Tasks sie nennen.

## Grenzen

Prototype setzt einen aktiven Intent voraus (Branch nennt ihn, Status `in_progress` oder `review`). Ändert sich unterwegs Verhalten oder Entscheidung, nicht still anpassen, sondern zurück zu Define bzw. Ideate.

## Verwandte Skills

- [leno-intent](../leno-intent/SKILL.md): Regeln für Intent, Tasks und Commits
- [clean-code](../clean-code/SKILL.md): beim Umsetzen und Refactoring
- [leno-ideate](../leno-ideate/SKILL.md): Phase davor
- [leno-test](../leno-test/SKILL.md): Phase danach

## Übergabe

Endet immer mit einem Vorschlag, den der Mensch entscheidet, samt Begründung. Den Vorschlag stellt der Agent nach „Fragen stellen“ in [leno-guide](../leno-guide/SKILL.md#fragen-stellen). Zur Wahl stehen:

- **weiter zu Test** (`leno-test`), wenn die Tasks erledigt sind und der Stand sich gegen die Kriterien prüfen lässt;
- **zurück zu Ideate** (`leno-ideate`), wenn die gewählte Lösung beim Bauen nicht trägt; **zurück zu Define** (`leno-define`), wenn ein Kriterium sich als falsch erweist;
- **stop**, wenn der Intent abgebrochen wird (`cancelled`) – mit Grund im Intent.
