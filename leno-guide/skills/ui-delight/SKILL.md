---
name: ui-delight
description: Technischer Skill – UI-Delight, also kleine dekorative Extras in einer Weboberfläche bauen (Easter Eggs, Jahreszeiten-Effekte, Gimmicks), unabhängig von Framework und Design-System. Vorhanden sind Winterschnee, Weihnachten (Lichterkette, Rentierschlitten), Ostern (Eiersuche) und Sommer (Glühwürmchen), jeweils mit Zeitfenster als reiner Funktion; dazu gemeinsame Regeln (nie bei der Arbeit stören, prefers-reduced-motion, Pause im verdeckten Tab, Aufräumen, abschaltbar) und wie ein neuer Effekt dazukommt. Verwenden bei „UI-Delight“, „Easter Egg“, „Gimmick“, „Schnee auf der Seite“, „lass es schneien“, „Weihnachtsdeko“, „Lichterkette“, „Oster-Spiel“, „Glühwürmchen“, „saisonaler Effekt“, „Jahreszeiten-Theme“, „etwas Verspieltes für die Oberfläche“.
---

# UI-Delight: Easter Eggs, Jahreszeiten-Effekte, Gimmicks

## Wann

- Eine Oberfläche soll zu einer Jahreszeit oder einem Anlass etwas Verspieltes bekommen.
- Ein Easter Egg oder kleines Spiel soll entdeckt werden können, ohne die eigentliche Arbeit zu berühren.
- Ein vorhandener Effekt soll geprüft, angepasst oder abgeschaltet werden.
- Nicht für Animationen, die etwas mitteilen (Ladezustand, Rückmeldung, Übergang): Die gehören zum Design der Anwendung und dürfen nicht an Jahreszeit oder Abschalter hängen.

**UI-Delight** ist der Oberbegriff für alles, was nur Freude macht: Fällt es weg, fehlt der Anwendung keine Information und keine Funktion.

## Katalog

| Effekt | Zeitfenster (lokales Datum, einschließlich) | Theme | Klicks | Referenz |
| --- | --- | --- | --- | --- |
| Winterschnee | 1. Dezember bis letzter Februartag | nur dunkel | keine | [winter-snow.md](references/winter-snow.md) |
| Weihnachten: Lichterkette und Rentierschlitten | 1. bis 26. Dezember | hell und dunkel | keine | [christmas.md](references/christmas.md) |
| Ostern: Eiersuche | Palmsonntag bis Ostermontag (berechnet) | hell und dunkel | nur die Eier | [easter.md](references/easter.md) |
| Sommer: Glühwürmchen | 21. Juni bis 31. August | nur dunkel | keine | [summer-fireflies.md](references/summer-fireflies.md) |

Effekte sind unabhängig und dürfen sich überlagern: Vom 1. bis 26. Dezember laufen Schnee und Weihnachten zusammen, ab dem 27. Dezember bleibt nur der Schnee.

## Regeln für jeden Effekt

1. **Nur Dekoration.** Keine Information, keine Funktion, kein Zustand der Anwendung hängt daran.
2. **Nie bei der Arbeit stören.** Der Effekt liegt hinter dem Inhalt, verschiebt kein Layout, nimmt keinen Fokus, macht keinen Ton und öffnet nichts von selbst. Was über dem Inhalt liegen muss, ist klein, kurz und verdeckt weder Text noch Bedienelemente.
3. **Keine Eingaben abfangen:** `pointer-events: none`. Ausnahme sind Spiele: Dann sind nur die Spielobjekte selbst klickbar, nie eine Fläche über der Seite.
4. **Für Screenreader unsichtbar:** `aria-hidden="true"` auf Canvas und Dekoration. Bedienbare Spielobjekte sind dagegen echte Schaltflächen mit Beschriftung; ein fokussierbares Element bekommt nie `aria-hidden`.
5. **`prefers-reduced-motion: reduce` heißt aus,** auch bei einem Wechsel zur Laufzeit.
6. **Pause im verdeckten Tab** (`visibilitychange`): Schleifen und Zeitgeber anhalten, beim Zurückkommen nichts nachholen.
7. **Vollständig aufräumen.** Jeder Effekt gibt eine Funktion `stop()` zurück, die Elemente, Frames, Zeitgeber, Listener und Abos entfernt. Außerhalb von Zeitfenster und Theme laufen keine Frames und stehen keine Elemente im DOM; nur das Prüfen selbst (Listener, stündlicher Zeitgeber) bleibt bis `stop()`.
8. **Scharf auf jedem Bildschirm:** Canvas mit `devicePixelRatio` skalieren und bei Größen- oder Zoomänderung neu aufbauen.
9. **Keine Abhängigkeiten.** Browser-APIs reichen; keine Animationsbibliothek, keine nachgeladenen Skripte oder Bilder von Dritten.
10. **Zeitfenster als reine Funktion** `(date) → boolean` ohne eigenen Zugriff auf die Uhr, mit Tests an den Grenzen: erster und letzter Tag, je ein Tag davor und danach, bei Fenstern über den Jahreswechsel auch Silvester, Neujahr und der 29. Februar. Lang offene Tabs prüfen das Fenster erneut (stündlich und beim Sichtbarwerden).
11. **Abschaltbar.** Was sich länger als fünf Sekunden neben Inhalten bewegt, braucht einen Schalter zum Anhalten (WCAG 2.2, Erfolgskriterium 2.2.2). Ein gemeinsamer Schalter „Effekte“ in den Einstellungen genügt; die Wahl bleibt gespeichert.
12. **Sparsam und ruhig:** wenige Objekte, nichts, was blinkt oder öfter als dreimal je Sekunde aufleuchtet (WCAG 2.3.1).

**Ebene hinter dem Inhalt:** Canvas mit `position: fixed; inset: 0; z-index: -1`, der dunkle Hintergrund an `html`, `body` und die Container darüber durchsichtig (haben `html` und `body` beide einen Hintergrund, malt der von `body` über das Canvas). Deckt ein Container den Hintergrund selbst, ihm `isolation: isolate` geben und das Canvas als sein erstes Kind einhängen (`host`), statt den Effekt nach vorn zu legen.

**Theme erkennen** bleibt Sache der Anwendung (Klasse, Attribut, `prefers-color-scheme`, Theme-Store). Der Effekt bekommt zwei Funktionen: `isDarkTheme()` und `onThemeChange(callback)`, die das Abbestellen zurückgibt.

## Neuen Effekt hinzufügen

1. Prüfen, ob es wirklich UI-Delight ist (siehe „Wann“) und ob ein vorhandener Effekt reicht.
2. Unter `references/` eine Datei `<name>.md` anlegen (englischer Name) mit den Abschnitten **Zeitfenster** (Funktion und Grenztests), **Aussehen und Verhalten**, **Umsetzung** und **Prüfen**. Gemeinsame Regeln nicht wiederholen, nur Abweichungen mit Grund nennen.
3. Zeile im Katalog oben ergänzen und die Auslöser in der `description`.
4. Gegen die zwölf Regeln prüfen; ein Effekt ohne Zeitfenster (etwa ein verstecktes Easter Egg) nennt stattdessen seinen Auslöser.

## Prüfen

- Zeitfenster-Tests sind grün, auch in einer Zeitzone östlich und westlich von UTC (lokales Datum, nicht `toISOString`).
- Außerhalb des Fensters, bei reduzierter Bewegung und bei abgeschaltetem Schalter: kein Element im DOM, keine Frames.
- Mit eingeschaltetem Effekt lassen sich Klicken, Markieren, Scrollen und Tippen wie vorher.
- Zum Ansehen außerhalb der Saison das Datum hineinreichen (`now`), nicht das Zeitfenster ändern.

## Grenzen

- Ob ein Effekt zur Anwendung und ihren Menschen passt, entscheidet der Mensch; der Agent schaltet keinen ohne Auftrag ein.
- Anlässe wie Weihnachten oder Ostern sind nicht überall und für alle relevant; der Schalter ist auch dafür da.
- Eigene Zeichnungen verwenden; keine fremden Figuren, Logos oder Grafiken ohne Lizenz.

## Verwandte Skills

- [brand-identity](../brand-identity/SKILL.md): Bewegung und Bildwelt sollen zur Marke gehören, nicht zur Jahreszeit
- [unslop-design](../unslop-design/SKILL.md): die Seite selbst soll überzeugen, bevor Dekoration dazukommt
- [mobile-pwa-layers](../mobile-pwa-layers/SKILL.md): ein Effekt gerät am Handy zwischen Leisten und Dialoge

## Quellen

Geprüft am 2026-12-23 (Seiten erreichbar; 2.2.2 und der Osteralgorithmus gegen die Quelle abgeglichen, Letzterer zusätzlich mit Tests an bekannten Ostersonntagen).

- WCAG 2.2, Understanding 2.2.2 Pause, Stop, Hide: <https://www.w3.org/WAI/WCAG22/Understanding/pause-stop-hide.html>
- WCAG 2.2, Understanding 2.3.1 Three Flashes or Below Threshold: <https://www.w3.org/WAI/WCAG22/Understanding/three-flashes-or-below-threshold.html>
- MDN, `prefers-reduced-motion`: <https://developer.mozilla.org/en-US/docs/Web/CSS/@media/prefers-reduced-motion>
- MDN, Page Visibility API: <https://developer.mozilla.org/en-US/docs/Web/API/Page_Visibility_API>
- MDN, `devicePixelRatio`: <https://developer.mozilla.org/en-US/docs/Web/API/Window/devicePixelRatio>
- MDN, `requestAnimationFrame`: <https://developer.mozilla.org/en-US/docs/Web/API/Window/requestAnimationFrame>
- Wikipedia, Date of Easter, „Anonymous Gregorian algorithm“: <https://en.wikipedia.org/wiki/Date_of_Easter>
