# Feature: Export

## Verhalten und Nutzen
Als Nutzerin will ich Daten exportieren,
damit ich sie weitergeben kann. Problem: [Konzept](../../CONCEPT.md).

Zweiter Absatz zählt nicht zur Story.

## Umfang und Grenzen
- Export als CSV; Entscheidung in [ADR-0001](../adr/ADR-0001-format.md).

```md
## Kein Abschnitt, weil im Code-Block
```

## Akzeptanzkriterien
- AC-01: Ein Klick erzeugt eine CSV-Datei.
- AC-02 (Vorschlag, offen – Format nicht entschieden): Auch JSON ist möglich,
  wenn gewünscht.
- AC-03 (Bestand aus [I-0001](../intents/I-0001-export.md)): Alte Exporte bleiben.

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| Keine Daten | Leere Datei mit Kopfzeile |
| Wert mit `a|b` | Wert bleibt \| erhalten |

## Notizen
Gehört nicht zum Schema.

## Verweise und offene Fachfragen
