# Methoden: Prototype

Ein bis zwei Methoden wählen. Der Rahmen ist immer ein Intent mit Tasks ([leno-intent](../../leno-intent/SKILL.md)); die Methode bestimmt, wie klein der erste Stand ist.

## Walking Skeleton

- **Wozu:** einen dünnen Durchstich durch alle Teile bauen, der von Anfang an läuft.
- **Wann:** wenn mehrere Teile zusammenspielen (z. B. CLI, Vertrag, Oberfläche) und das Zusammenspiel das größte Risiko ist.
- **Wie:**
  1. Den einen Ablauf aus dem Feature wählen, der den Nutzen zeigt.
  2. Je beteiligtem Teil nur das Nötigste, durchgehend verbunden.
  3. Mit einem Test von außen absichern.
  4. Dann Task für Task verbreitern.
- **Quelle:** Alistair Cockburn, *Crystal Clear*, Addison-Wesley, 2004; Steve Freeman, Nat Pryce, *Growing Object-Oriented Software, Guided by Tests*, Addison-Wesley, 2009.

## Wizard of Oz

- **Wozu:** die Wirkung einer Funktion zeigen, bevor sie automatisiert ist.
- **Wann:** wenn die Automatisierung teuer ist und unklar, ob sie gebraucht wird.
- **Wie:**
  1. Die Oberfläche bzw. den Aufruf so bauen, wie er später aussieht.
  2. Dahinter erledigt ein Mensch oder ein einfacher Ersatz die Arbeit.
  3. Offen kennzeichnen, dass es ein Prototyp ist (Prinzip „ehrlich“).
  4. Beobachten, ob und wie es genutzt wird; Erkenntnisse in den Eingang.
- **Quelle:** J. F. Kelley, „An iterative design methodology for user-friendly natural language office information applications“, ACM Transactions on Information Systems 2(1), 1984.

## Fake Door

- **Wozu:** Nachfrage nach einer Funktion messen, bevor sie gebaut wird.
- **Wann:** wenn fraglich ist, ob jemand die Funktion überhaupt aufruft.
- **Wie:**
  1. Einen Einstieg anbieten (Menüpunkt, Befehl, Knopf), hinter dem noch nichts steckt.
  2. Beim Aufruf ehrlich sagen, dass es die Funktion noch nicht gibt, und um Rückmeldung bitten.
  3. Aufrufe und Rückmeldungen zählen.
  4. Ergebnis als Beleg in Test bzw. Eingang; danach bauen oder entfernen.
- **Quelle:** Alberto Savoia, *The Right It*, HarperOne, 2019 (Pretotyping).
