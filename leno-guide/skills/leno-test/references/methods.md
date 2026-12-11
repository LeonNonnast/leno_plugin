# Methoden: Test

Ein bis zwei Methoden wählen. Der Abgleich gegen die Akzeptanzkriterien gehört fast immer dazu. Nichts nachbessern: Funde gehen in das Ergebnis und die Übergabe.

## Abgleich gegen Akzeptanzkriterien

- **Wozu:** belegen, dass jedes Kriterium des Features erfüllt ist.
- **Wann:** immer, sobald die Tasks eines Intents erledigt sind oder der Intent in Review geht.
- **Wie:**
  1. Alle `AC-xx` des Features auflisten, dazu die Tasks, die sie in `covers:` nennen.
  2. Je Kriterium den Beleg suchen: Test, Prüfung von `leno`, nachvollziehbarer Aufruf.
  3. Erfüllt nur mit Beleg; ohne Beleg oder ohne abdeckenden Task: nicht erfüllt.
  4. Ergebnis je Kriterium im Intent festhalten; Grenzfälle aus dem Feature mitprüfen.
- **Quelle:** Gojko Adzic, *Specification by Example*, Manning, 2011; Agile Alliance, „Acceptance Testing“, https://www.agilealliance.org/glossary/acceptance/

## Nutzertest

- **Wozu:** sehen, ob Menschen den Stand verstehen und ihr Ziel erreichen.
- **Wann:** wenn das Feature eine Oberfläche, einen Ablauf oder Texte für Menschen hat.
- **Wie:**
  1. Eine Aufgabe aus der Story formulieren, ohne die Lösung zu verraten.
  2. Drei bis fünf Menschen lösen sie und denken laut; nicht helfen.
  3. Beobachten, wo sie stocken; Zitate wörtlich notieren.
  4. Funde mit Schwere ins Ergebnis bzw. in den Eingang.
- **Quelle:** Jakob Nielsen, „Why You Only Need to Test with 5 Users“, Nielsen Norman Group, 2000, https://www.nngroup.com/articles/why-you-only-need-to-test-with-5-users/; Steve Krug, *Rocket Surgery Made Easy*, New Riders, 2010.

## Feedback Capture Grid

- **Wozu:** Rückmeldungen geordnet festhalten, statt sie zu verlieren oder zu verteidigen.
- **Wann:** während oder direkt nach einem Nutzertest oder einer Vorführung.
- **Wie:**
  1. Vier Felder: Gefällt, Wünsche bzw. Kritik, Fragen, Ideen.
  2. Jede Rückmeldung in ein Feld, in den Worten der Person.
  3. Muster über mehrere Personen markieren.
  4. Kritik zu Kriterien ins Ergebnis, Ideen und Fragen in den Eingang.
- **Quelle:** Stanford d.school, *Bootcamp Bootleg*, 2010, https://dschool.stanford.edu/resources/the-bootcamp-bootleg
