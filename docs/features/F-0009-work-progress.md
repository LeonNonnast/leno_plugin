---
id: F-0009
---
# Feature: Arbeit und Fortschritt

## Verhalten und Nutzen
Als jemand, der Agenten arbeiten lässt, sehe ich im Reiter „Arbeit“, wie weit jedes Feature ist und was als Nächstes zu tun ist, und kann es mit einem Klick an den Agenten geben oder eine Entscheidung annehmen. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktionen „Zeigen“ und „Leiten“.

Der Reiter erklärt dazu in einer Zeile, wie die Objekte zusammenhängen: Konzept → Feature → Akzeptanzkriterium ← Task ← Intent → Commits; Entscheidungen (ADRs) wirken quer auf alle. Die Beziehungen kommen aus dem Index von [object-model](F-0007-object-model.md).

## Umfang und Grenzen

### Fortschritt je Feature
Je Feature ein Balken aus abgedeckten und gesamten Akzeptanzkriterien. Abgedeckt ist ein Kriterium, wenn ein erledigter Task es über `covers:` nennt; maßgeblich ist [intent-workflow](F-0005-intent-workflow.md), AC-05.

### Zu erledigen
Eine Liste mit:

- Entscheidungen mit Status „vorgeschlagen“,
- offenen Tasks laufender Intents,
- ungeklärten Vorschlägen („Vorschlag, offen“ in Features und ADRs),
- Prüfmeldungen.

Ein Klick auf einen Eintrag legt immer einen Verweis (`@…`) ins Eingabefeld. Rechts sitzt ein kleiner Knopf:

- **annehmen** bei einer Entscheidung: führt `leno adr accept <id>` aus. Das ändert nur die Statuszeile des ADRs auf „angenommen“ und prüft das ADR danach.
- **bearbeiten** bei allen anderen Einträgen: legt die fertige Anweisung „Bearbeite @…“ ins Eingabefeld, abgeschickt wird erst durch mich.

Nicht dazu gehören: Ablehnen oder Umschreiben von ADRs aus der Übersicht, automatisches Abschicken an den Agenten.

## Akzeptanzkriterien
- AC-01: Der Reiter „Arbeit“ zeigt je Feature einen Balken „abgedeckt von gesamt“ nach intent-workflow AC-05.
- AC-02: Die Liste „Zu erledigen“ enthält vorgeschlagene Entscheidungen, offene Tasks, ungeklärte Vorschläge und Prüfmeldungen, je mit Ort.
- AC-03: Ein Klick auf einen Eintrag legt einen Verweis darauf ins Eingabefeld, ohne etwas abzuschicken.
- AC-04: „annehmen“ bei einer Entscheidung setzt deren Status auf „angenommen“, ändert sonst nichts an der Datei und zeigt danach das Ergebnis der Prüfung.
- AC-05: „bearbeiten“ legt „Bearbeite @…“ mit dem Verweis des Eintrags ins Eingabefeld.
- AC-06: `leno adr accept <id>` ist auch ohne Mod aufrufbar und meldet, was es geändert hat.

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| Feature ohne Akzeptanzkriterien | kein Balken, Hinweis „keine Kriterien“ |
| Intents nennen noch keine `covers:` | Balken als „unbekannt“ statt 0 von n |
| Kriterium durch mehrere Tasks abgedeckt | zählt einmal |
| Task nennt ein Kriterium, das es nicht gibt | zählt nicht; Prüfmeldung erscheint in der Liste |
| ADR ist schon angenommen | erscheint nicht in der Liste |
| ADR ist abgelehnt oder ersetzt | erscheint nicht in der Liste, kein Knopf |
| ADR hat keine lesbare Statuszeile | „annehmen“ bricht ab, Datei bleibt unverändert, Meldung nennt die Zeile |
| Eingabefeld enthält schon Text | Verweis wird angehängt, nichts wird überschrieben |
| Liste ist leer | Hinweis „nichts zu erledigen“ |
| Eintrag ohne Datei, z. B. Prüfmeldung zum ganzen Repo | Klick legt den Text des Eintrags in „…“ ins Eingabefeld, „bearbeiten“ „Bearbeite „…““ (Vorschlag, offen) |

## Verweise und offene Fachfragen
- Arbeitsstand: [I-0006](../intents/I-0006-work-progress.md); hängt an [I-0001](../intents/I-0001-intent-workflow.md) T2 (`feature:` und `covers:`) und an [object-model](F-0007-object-model.md).
- Weiterentwickelt in [feature-tree](F-0016-feature-tree.md): Die Liste „Zu erledigen“ (AC-02) geht im Baum auf, ein Klick (AC-03) klappt Details auf, den Verweis legt der Knopf [@ in den Chat]; nach dem Annehmen nennt `leno adr accept` den nächsten Schritt.
- Offen: Woran ist ein ungeklärter Vorschlag erkennbar? Vorschlag: das Kennzeichen „(Vorschlag, offen)“ und der Abschnitt „Verweise und offene Fachfragen“ mit „Offen:“.
- Offen: Zählen Tasks auf ungemergten Branches zum Fortschritt (in intent-workflow als Vorschlag offen)?
- Offen: Braucht `leno adr accept` die Zustimmung im Chat, oder reicht der Klick?
