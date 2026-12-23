# Weihnachten: Lichterkette und Rentierschlitten

Effekt zum Skill [ui-delight](../SKILL.md); die gemeinsamen Regeln gelten. Er läuft neben dem [Winterschnee](winter-snow.md) und hängt wie dieser am Schalter „Effekte“.

## Zeitfenster

1. bis 26. Dezember. Ab dem 27. Dezember verschwinden Kette und Schlitten, der Schnee bleibt.

```js
export const inChristmasSeason = (date) =>
  date.getMonth() === 11 && date.getDate() <= 26;
```

Grenztests: 30.11. nein, 1.12. ja, 26.12. 23:59 ja, 27.12. nein, 1.1. nein.

## Aussehen und Verhalten

**Lichterkette** am oberen Rand:

- Eine durchhängende Schnur mit kleinen Lämpchen in wenigen warmen Farben, etwa 24 px hoch, über die ganze Breite.
- Sanftes Funkeln: Deckkraft zwischen etwa 0,5 und 1, Dauer 2 bis 4 Sekunden je Lämpchen, versetzt gestartet; kein hartes An und Aus, kein gemeinsames Blinken.
- Sie liegt in einem freien Streifen. Gibt es oben eine Kopfzeile mit Inhalt, hängt die Kette hinter deren Inhalt oder an ihrer Unterkante, nicht davor.

**Rentierschlitten:**

- Kleine eigene Silhouette (Inline-SVG, etwa 120 px breit) fliegt in 8 bis 12 Sekunden in leichtem Bogen durch das obere Drittel, hinter dem Inhalt.
- Zufällig alle 3 bis 6 Minuten, der erste Flug frühestens nach 30 Sekunden; nie zwei gleichzeitig.
- Glitzerspur: kleine Punkte hinter dem Schlitten, die in etwa einer Sekunde verblassen; höchstens 40 zugleich, ohne Aufblitzen.

## Umsetzung

- Kette als ein SVG oder eine Reihe absolut gesetzter Elemente in einem Container mit `aria-hidden="true"` und `pointer-events: none`; das Funkeln als CSS-Animation auf `opacity` mit negativem `animation-delay` je Lämpchen. Die Zahl der Lämpchen aus der Breite ableiten.
- Schlitten mit `element.animate()` (Web Animations API) auf `transform`; die Spur entweder als kurzlebige Elemente, die sich bei `onfinish` entfernen, oder auf einem Canvas.
- Nächsten Flug mit `setTimeout` erst nach Ende des vorigen planen. Im verdeckten Tab den Zeitgeber löschen und beim Zurückkommen neu würfeln, damit nichts nachgeholt wird.
- `stop()` entfernt Container, Zeitgeber, laufende Animationen (`cancel()`) und Listener.

## Prüfen

- Am 26.12. da, am 27.12. weg, während es im dunklen Theme weiter schneit.
- Kopfzeile bleibt lesbar und klickbar, auch bei schmalem Fenster.
- Kette und Schlitten sind in hellem und dunklem Theme erkennbar, aber zurückhaltend.
- Zum Testen den Abstand zwischen den Flügen als Parameter hineinreichen, statt Minuten zu warten.
