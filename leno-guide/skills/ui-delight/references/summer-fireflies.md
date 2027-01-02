# Sommer: Glühwürmchen

Effekt zum Skill [ui-delight](../SKILL.md); die gemeinsamen Regeln gelten.

## Zeitfenster

21. Juni bis 31. August.

```js
export const inFireflySeason = (date) => {
  const monthDay = (date.getMonth() + 1) * 100 + date.getDate();
  return monthDay >= 621 && monthDay <= 831;
};
```

Grenztests: 20.6. nein, 21.6. ja, 31.8. 23:59 ja, 1.9. nein.

## Aussehen und Verhalten

- Nur auf dunklem Hintergrund im dunklen Theme.
- 15 bis 30 warm leuchtende Punkte (gelbgrün bis bernstein) mit weichem Schein, hinter dem Inhalt.
- Träges, leicht zufälliges Schweben; jedes Glühwürmchen blendet für sich langsam auf und ab (Periode 3 bis 7 Sekunden).
- Sie weichen dem Mauszeiger aus: In einem Umkreis von etwa 90 px werden sie sanft weggeschoben und kehren danach zum ruhigen Schweben zurück.

## Umsetzung

- Gerüst wie beim [Winterschnee](winter-snow.md): ein Canvas, eine Funktion `sync()`, `stop()`.
- Den Schein einmal als radialen Verlauf auf ein kleines Offscreen-Canvas zeichnen und je Glühwürmchen mit `drawImage` und eigener `globalAlpha` verwenden.
- Zeigerposition über einen passiven `pointermove`-Listener am `window`, denn das Canvas selbst empfängt keine Ereignisse (`pointer-events: none`). Position bei `pointerleave` an `document.documentElement` vergessen; ohne Zeiger (Touch) entfällt das Ausweichen.
- Abstoßung als Zusatzgeschwindigkeit, die mit der Nähe wächst und je Frame abklingt; Geschwindigkeit deckeln und am Rand umkehren.
- Bewegung und Verblassen mit der vergangenen Zeit rechnen, nicht je Frame.

## Prüfen

- Zeiger durch den Schwarm führen: Punkte weichen weich aus, Klicks und Markieren darunter funktionieren.
- Helles Theme, reduzierte Bewegung, Schalter aus, 1.9.: kein Canvas, kein `pointermove`-Listener.
