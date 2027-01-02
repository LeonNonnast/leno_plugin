---
name: leno-ideate
description: "Leno Guide – Phase Ideate. Öffnet den Lösungsraum zu einem Feature mit Akzeptanzkriterien: mehrere Optionen entwerfen, gegen die Kriterien und gutes Design bewerten und die Entscheidung als ADR vorlegen; Leitideen und Qualitätsziele in ARCHITECTURE.md. Aufruf auch mit Kennung, z. B. „leno-ideate F-0017“ oder „leno-ideate ADR-0008“, um Optionen zu einem Feature zu entwerfen bzw. eine Entscheidung fortzusetzen. Verwenden bei „Ideate“, „Lösungsideen“, „Optionen“, „Varianten“, „Alternativen abwägen“, „Architektur“, „ADR“, „Entscheidung vorbereiten“, „Crazy 8s“, „morphologischer Kasten“, „Entscheidungsmatrix“, „Dieter Rams“, „gutes Design“."
---

# Phase Ideate

Zweiter Diamant, öffnende Hälfte: zu einem klar definierten Feature mehrere Lösungen entwerfen, sie vergleichen und eine Entscheidung vorbereiten, die der Mensch trifft. Rahmen und Prinzipien: [leno-guide](../leno-guide/SKILL.md), Abschnitte „Haltung“ und „Vorgehen“.

## Einordnen und Wiedereinstieg

1. **Phase bestimmen:** zuerst `leno phase` fragen ([leno-cli](../leno-cli/SKILL.md)). Steht das Vorhaben in einer anderen Phase, das sagen und den passenden Skill nennen (`leno-discover`, `leno-define`, `leno-prototype`, `leno-test`); ein Feature ohne Akzeptanzkriterien gehört zu Define.
2. **Mit Kennung eines Features:** die ADRs lesen, die es nennen, und eines davon ergänzen, statt ein neues zur selben Frage anzulegen. **Mit Kennung eines ADR:** dieses ergänzen.
3. **Ohne Kennung:** mit `leno` Features ohne ADR und ohne Intent sowie vorgeschlagene ADRs zeigen und fragen: fortsetzen oder neu?

Rückfragen stellt der Agent nach „Fragen stellen“ in [leno-guide](../leno-guide/SKILL.md#fragen-stellen).

## Rahmen nach den sieben Prinzipien

| Prinzip | In Ideate |
| --- | --- |
| Purpose before Intelligence | Jede Option wird am Nutzen und an den Akzeptanzkriterien des Features gemessen, nicht an technischem Reiz. |
| Outcome before Action | Das Ergebnis ist eine vorgeschlagene Entscheidung (ADR) mit Alternativen und Folgen. |
| Boundaries before Autonomy | Nur Planungsdateien; keine Umsetzung, auch keine „schnelle Probe“ im Code. |
| Understanding before Execution | Erst die vorhandene Architektur lesen (von `leno` abgeleitet), dann Neues entwerfen. |
| Evidence before Trust | Bewertung mit Kriterien und Gründen, offen gelegt in der Entscheidungsmatrix bzw. im ADR. |
| Responsibility before Scale | Der Agent schlägt vor, der Mensch entscheidet; ein ADR nimmt nur der Mensch an. |
| Human Value before Automation | Gutes Design nach Rams als Prüfliste: brauchbar, verständlich, so wenig Design wie möglich. |

## Methoden

Ein bis zwei passende wählen, nicht alle: Crazy 8s, morphologischer Kasten, Entscheidungsmatrix – in [references/methods.md](references/methods.md); Dieter Rams' zehn Prinzipien guten Designs als Prüfliste für jede Option in [references/good-design.md](references/good-design.md).

## Determinismen

Befehle und Aufrufe nur in [leno-cli](../leno-cli/SKILL.md):

- `leno phase`: in welcher Phase das Vorhaben steht.
- Objekte lesen, auch die abgeleiteten Komponenten: die Architektur steht nicht in einer Datei, `leno` leitet sie ab.
- ADR anlegen aus der Vorlage; ADR annehmen nur auf Anweisung des Menschen.
- Architektur anlegen: `ARCHITECTURE.md` mit Leitideen und Qualitätszielen.
- Angaben prüfen: Schema von ADR und `ARCHITECTURE.md`; ein Abschnitt, der Komponenten aufzählt, ergibt eine Meldung.

## Ergebnis

- ADR unter `docs/adr/` mit Frage, Alternativen, vorgeschlagener Entscheidung und Folgen, das das Feature nennt.
- `ARCHITECTURE.md`, nur wenn sich Leitideen oder Qualitätsziele ändern; Entscheidungen darin nur als Verweis auf ADRs. Meldet `leno` eine vorhandene Komponentenliste, vorschlagen, sie durch die abgeleitete Architektur zu ersetzen.

## Grenzen

Ideate ändert nur Planungsdateien (ADR, `ARCHITECTURE.md`, Feature bei offenen Fragen); kein Code. Komponenten und ihre Beziehungen stehen nicht in `ARCHITECTURE.md`. Ohne aktiven Intent ist nur die `ARCHITECTURE.md` im Stamm (bzw. am Ort aus `architecture:` in `leno.yaml`) frei; die einer Komponente braucht einen Intent, wie das Konzept einer Komponente.

## Verwandte Skills

- [clean-code](../clean-code/SKILL.md): Struktur und Grenzen im Code beurteilen
- [docs-as-skills](../docs-as-skills/SKILL.md): die Entscheidung für spätere Erweiterungen dokumentieren
- [leno-define](../leno-define/SKILL.md): Phase davor
- [leno-prototype](../leno-prototype/SKILL.md): Phase danach

## Übergabe

Endet immer mit einem Vorschlag, den der Mensch entscheidet, samt Begründung. Den Vorschlag stellt der Agent nach „Fragen stellen“ in [leno-guide](../leno-guide/SKILL.md#fragen-stellen). Zur Wahl stehen:

- **weiter zu Prototype** (`leno-prototype`), wenn der Mensch die Entscheidung angenommen hat;
- **zurück zu Define** (`leno-define`), wenn keine Option die Kriterien erfüllt oder die Kriterien sich als falsch erweisen – mit Begründung, welche Kriterien woran scheitern;
- **zurück zu Ideate** (erneut aufrufen), wenn die Optionen zu ähnlich sind;
- **stop**, wenn der Aufwand jeder Option den Nutzen übersteigt.
