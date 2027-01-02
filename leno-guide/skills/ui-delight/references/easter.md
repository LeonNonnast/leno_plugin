# Ostern: Eiersuche

Effekt zum Skill [ui-delight](../SKILL.md). Er ist ein Spiel, deshalb sind die Eier klickbar (Regel 3 und 4).

## Zeitfenster

Palmsonntag (7 Tage vor Ostersonntag) bis Ostermontag (1 Tag danach). Der Ostersonntag wird mit dem anonymen gregorianischen Algorithmus (Meeus/Jones/Butcher) berechnet:

```js
export function easterSunday(year) {
  const a = year % 19;
  const b = Math.floor(year / 100), c = year % 100;
  const d = Math.floor(b / 4), e = b % 4;
  const f = Math.floor((b + 8) / 25);
  const g = Math.floor((b - f + 1) / 3);
  const h = (19 * a + b - d - g + 15) % 30;
  const i = Math.floor(c / 4), k = c % 4;
  const l = (32 + 2 * e + 2 * i - h - k) % 7;
  const m = Math.floor((a + 11 * h + 22 * l) / 451);
  const n = h + l - 7 * m + 114;
  return new Date(year, Math.floor(n / 31) - 1, (n % 31) + 1);
}

export function inEasterSeason(date) {
  const sunday = easterSunday(date.getFullYear());
  const day = new Date(date.getFullYear(), date.getMonth(), date.getDate());
  // Runden, weil ein Tag mit Zeitumstellung 23 oder 25 Stunden hat.
  const offset = Math.round((day - sunday) / 86_400_000);
  return offset >= -7 && offset <= 1;
}
```

Tests:

- Ostersonntage: 2024-03-31, 2025-04-20, 2026-04-05, 2027-03-28, 2028-04-16, 2038-04-25.
- Grenzen 2027: 20.3. nein, 21.3. ja, 29.3. 23:59 ja, 30.3. nein.

## Aussehen und Verhalten

- Bunt bemalte Eier (eigene Inline-SVGs, ein paar Muster und Farben) lugen halb hinter den Seitenrändern hervor, höchstens drei gleichzeitig, nach und nach nachgelegt.
- Ein Klick sammelt das Ei ein: kurze Bewegung in den Korb, Zähler steigt. Der Korb erscheint erst mit dem ersten Fund, klein in einer freien Ecke.
- Beim zehnten Ei hoppelt einmal ein Hase quer über den unteren Rand. Danach darf weitergesammelt werden.
- Der Stand wird je Jahr lokal gespeichert (`localStorage`, Schlüssel mit Jahreszahl). Ist der Speicher gesperrt, läuft das Spiel ohne Speichern.

## Umsetzung

- Ein Container ohne eigene Fläche oder mit `pointer-events: none`; jedes Ei ein `<button>` mit `pointer-events: auto` und `aria-label="Osterei einsammeln"`, am Ende des DOM, damit die Tab-Reihenfolge der Anwendung vorn bleibt.
- Der Zähler steht in einem Element mit `aria-live="polite"`, das schon beim Start leer im DOM steht (ein erst mit seinem Inhalt eingefügter Live-Bereich wird oft nicht vorgelesen); Korbgrafik und Hase sind `aria-hidden="true"`.
- Vor dem Platzieren an Ecken und Mitte des Eies prüfen (`document.elementsFromPoint`, das Ei selbst ausgenommen), ob dort ein Bedienelement (`button, a, input, select, textarea, [role=button], [role=link], [role=tab], [role=menuitem]`; nicht jedes `[role]`, sonst sperrt ein umschließendes `role="main"` alles) oder Text liegt (`document.caretPositionFromPoint` bzw. `caretRangeFromPoint` mit anschließendem Vergleich gegen die Rechtecke des Textes); dann andere Stelle wählen. Nach `scroll` und `resize` (gedrosselt) erneut prüfen und ein verdeckendes Ei versetzen oder ausblenden. Scrollleisten frei lassen. Passt nirgends ein Ei (schmales Fenster), keines zeigen.
- Kein Ei bekommt von selbst den Fokus. Verschwindet ein fokussiertes Ei, den Fokus dorthin zurückgeben, wo er vorher war.
- Bei reduzierter Bewegung bleibt das Spiel wie jeder Effekt aus (Regel 5).

## Prüfen

- Zehn Klicks: Zähler 10, der Hase hoppelt genau einmal, auch nach Neuladen nicht erneut.
- Kein Ei verdeckt eine Schaltfläche, auch nach Scrollen und Größenänderung.
- Mit Tastatur erreichbar und auslösbar.
