# Typische Fragen vor dem Bau

Gehört zum Skill [interactive-calculator](../SKILL.md). Der Katalog ist für den Agenten, nicht zum Vorlesen.

**Regel:** Erst nachschlagen, dann fragen. Höchstens drei Fragen auf einmal, und nur solche, deren Antwort das Ergebnis deutlich ändert. Alles andere wird mit dem Standard gebaut und steht als Annahme auf der Seite; dort kann die Person es verschieben. Wie man fragt, regelt [leno-guide](../../leno-guide/SKILL.md#fragen-stellen).

**Wer antwortet:** *Mensch* = nur die Person weiß oder entscheidet es. *Agent* = selbst nachschlagen (Code, Preisliste, Abrechnung, Messung). *Annahme* = weiß noch niemand; Standard nehmen und kennzeichnen.

## Ziel

| Frage | Warum | Wer | Standard |
| --- | --- | --- | --- |
| Welche eine Frage soll der Rechner beantworten? | bestimmt die große Zahl und die Überschrift | Mensch | „Was bleibt im Monat übrig?“ |
| Welche Entscheidung hängt daran? | bestimmt, welche Regler oben stehen | Mensch | Preise und Limits festlegen |
| Wer schaut es an, und wo? | Wortwahl und Größe | Mensch | die Person selbst, am Handy, ohne Vorwissen |
| Welcher Zeitraum und welche Währung? | mischt sonst Tag, Monat und Jahr | Annahme | pro Monat, Euro |

## Menge und Verhalten

| Frage | Warum | Wer | Standard |
| --- | --- | --- | --- |
| Was wächst, und von wo bis wo? | bestimmt Stufen und Diagramm | Mensch | heutiger Stand bis zum Hundertfachen |
| Sind „Nutzer“ tägliche, monatliche oder zahlende? | verschiebt das Ergebnis leicht um ein Vielfaches | Mensch, wenn unklar | monatliche; die Lesart nennen |
| Wie viele zahlen? | oft der stärkste Hebel | Agent (eigene Zahlen), sonst Annahme | vorsichtig ansetzen, Vergleichswert mit Quelle daneben |
| Wie verteilen sie sich auf die Pläne? | ändert Einnahme und Kosten je Kunde | Agent, sonst Annahme | die meisten im kleinsten Plan |
| Wie viel vom Limit nutzen sie? | treibt die Kosten je Kunde | Agent (Messwerte), sonst Annahme | die Hälfte, dazu der Fall 100 % |

## Einnahmen

| Frage | Warum | Wer | Standard |
| --- | --- | --- | --- |
| Welche Preise gelten, was ist je Plan enthalten? | Grundlage der Rechnung | Agent (Code, Preisseite) | keiner: nachschlagen oder fragen |
| Sind die Preise brutto, und fällt Umsatzsteuer an? | 19 % Umsatzsteuer sind rund 16 % des Bruttopreises | Agent für den Satz, Mensch für den eigenen Status | brutto, Steuer abziehen, einstellbar |
| Was behält der Zahlungsanbieter? | feste Gebühren treffen kleine Preise stark | Agent (Preisliste) | Anteil und Festbetrag getrennt |

## Kosten

| Frage | Warum | Wer | Standard |
| --- | --- | --- | --- |
| Was kostet jede Nutzung (KI, Nachrichten, Speicher)? | wächst mit den Kunden | Agent (Preisliste, gemessener Verbrauch) | keiner: nachschlagen oder messen |
| Was kostet es auch ohne Kunden? | entscheidet, ab wann es sich lohnt | Agent (Abrechnung) | letzte Monatsrechnung |
| Wie wachsen die Serverkosten? | selten gerade proportional | Agent (Lasttest), sonst Annahme | Grundkosten plus Betrag je 1.000 Nutzer |
| Kosten auch Gratisnutzer etwas? | sind meist die Mehrheit | Agent (Code), sonst Annahme | kleiner Wert je Gratisnutzer als eigener Regler |
| Rechnet ein Anbieter in anderer Währung ab? | 1 : 1 verfälscht alle Kosten | Agent (Kurs mit Datum) | Kurs als belegter Wert |
| Welche Kosten teilen sich mehrere Projekte? | sonst doppelt oder gar nicht gezählt | Mensch | nicht einrechnen, unter „nicht enthalten“ nennen |

## Grenzen und Ehrlichkeit

| Frage | Warum | Wer | Standard |
| --- | --- | --- | --- |
| Was passiert, wenn alle ihr Limit ausreizen? | zeigt, ob ein Plan Verlust machen kann | Agent rechnet | immer zeigen |
| Was ist nicht enthalten? | sonst hält man Überschuss für Einkommen | Agent schlägt vor | Einkommensteuer, eigene Arbeitszeit, Ausfälle |
| Was davon ist gemessen, was geschätzt? | bestimmt, wie weit man der Zahl traut | Agent | ohne Quelle und Datum = geschätzt |
| Darf jemand anderes die Zahlen sehen? | der Quelltext enthält alle Werte | Mensch | nein, bleibt privat |

## Nach der ersten Fassung

- Welche Stelle musstest du zweimal lesen?
- Bei welchem Prozentwert möchtest du wissen, wie viele das sind?
- Welcher Startwert kommt dir falsch vor?
