---
name: mobile-pwa-gestures
description: Technischer Skill – Gesten in einer mobilen Web-App (PWA) so bauen, dass sie zeigen, was sie tun, und weder Scrollen noch Textauswahl stören. Wischen auf Listenzeilen (Swipe mit Schwelle, Rückmeldung und Abbruch), langes Drücken („Deep Press“, Long Press) mit Kontextmenü, ungewollte Textauswahl und iOS-Aufrufmenü verhindern, ohne das Kopieren zu verbieten; mit geprüftem Code. Verwenden bei „Swipe“, „Wischen“, „Deep Press“, „Long Press“, „langes Drücken“, „Kontextmenü am Handy“, „Text wird markiert“, „Lupe erscheint“, „Geste löst falsch aus“, „Liste scrollt nicht mehr“, oder wenn eine Geste mit Scrollen, Ziehen oder der Zurück-Geste kollidiert. Teil des Skill-Sets mobile-pwa.
---

# Gesten: Wischen, langes Drücken, Textauswahl

Teil des Skill-Sets [mobile-pwa](../mobile-pwa/SKILL.md). Vorher das [Learnings-Log](../mobile-pwa/references/learnings.md) und, falls vorhanden, `docs/mobile-pwa.md` im Projekt lesen; danach Erkenntnisse zurückschreiben ([Lernschleife](../mobile-pwa/SKILL.md#lernschleife)).

## Wann

- Eine Liste soll Wischaktionen oder ein Menü bei langem Drücken bekommen.
- Langes Drücken markiert Text oder die ganze Oberfläche.
- Eine Geste löst ungewollt aus oder blockiert das Scrollen.

## Grundsatz: Eine Geste ist eine Abkürzung

Alles, was eine Geste tut, geht auch sichtbar, ohne Geste und mit Tastatur, etwa über „···“ an der Zeile. WCAG 2.5.1 verlangt für Wischen einen Weg ohne Bahn, 2.1.1 die Bedienung mit der Tastatur. Langes Drücken gilt dort selbst als einfache Bedienung, ist aber unsichtbar und braucht deshalb nach eigener Regel ebenfalls einen sichtbaren Weg.

## Ablauf

1. **Gesten verteilen:** je Fläche eine Tabelle mit Tippen, Wischen links und rechts, langem Drücken und Ziehen. Jede Geste hat dort genau eine Bedeutung.
2. **Sichtbaren Weg bauen**, erst dann die Geste.
3. **Geste umsetzen** mit [row-gestures.js](references/row-gestures.js) als Ausgangspunkt (ohne Framework; in React dieselbe Logik in einem Hook).
4. **Textauswahl regeln** mit [selection.css](references/selection.css).
5. **Prüfen:** die Liste unten, zuletzt am echten iPhone und Android.
6. **Zurückschreiben**, was sich gezeigt hat ([Lernschleife](../mobile-pwa/SKILL.md#lernschleife)).

## Wischen

- **Der Browser behält das senkrechte Scrollen:** `touch-action: pan-y pinch-zoom` an der Zeile. Ohne das übernimmt er die Geste, und die Zeile bekommt `pointercancel`. Nicht `none`: das nimmt Scrollen und Zoom.
- **Richtung erst festlegen, dann bewegen:** nach 12 px Weg, waagerecht nur, wenn der Weg 1,5-mal so weit seitlich wie senkrecht geht. Danach bleibt die Richtung.
- **Finger einmal binden:** `setPointerCapture` beim Festlegen der Richtung, nicht beim Aufsetzen und nicht bei jeder Bewegung. `lostpointercapture` steigt von Kindern auf; nur das eigene Ereignis beachten.
- **Schwelle sichtbar machen:** Ab 72 px ist die Geste scharf. Die Fläche wird voll eingefärbt und sagt, was Loslassen tut („Loslassen: Erledigt“). Vorher ist sie blass.
- **Ausgelöst wird beim Loslassen**, nie unterwegs. Zurück unter die Schwelle heißt: nichts passiert. Ebenso bei Abbruch durch Scrollen oder Anruf.
- **Die Fläche liegt in der Lücke neben der Zeile,** nicht darunter; unter halbdurchsichtigen Zeilen scheint sie sonst durch.
- **Was nicht geht, bewegt sich nicht.** Eine erledigte Zeile lässt sich nicht zum Erledigen wischen.
- **Rückgängig anbieten,** besonders bei Löschen und Erledigen.
- **Den Klick danach schlucken,** sonst öffnet sich die Zeile; ausgelöst von Tastatur oder Bildschirmleser (`event.detail === 0`) gilt er immer. Die Sperre bei der nächsten Berührung und bei jeder Taste aufheben, denn nicht immer folgt ein Klick.
- **Abstand zum Rand:** Am Bildschirmrand gehört das Wischen dem System (Zurück). Nichts Wichtiges nur dort auslösen.
- **`prefers-reduced-motion`:** kein Federn, kein Aufspringen.

## Langes Drücken („Deep Press“)

- **Nach Zeit, nicht nach Druck.** Druckstärke gibt es auf den meisten Geräten nicht. 500 ms halten, bis 8 px Bewegung erlaubt, sonst abbrechen.
- **Zwei Auslöser, ein Menü:** Android schickt beim langen Drücken `contextmenu`, iOS Safari nicht (WebKit-Fehler 213953, offen). Also Zeitgeber **und** `contextmenu` behandeln und doppeltes Öffnen verhindern. Auf Links und in Eingabefeldern das Menü des Browsers lassen; deshalb darf die Zeile selbst kein Link sein.
- **Der Finger liegt noch, wenn das Menü erscheint.** Der Klick beim Loslassen darf nichts wählen und das Menü nicht schließen: Klicks erst nach einer neuen Berührung annehmen; Tastatur und Bildschirmleser (`event.detail === 0`) immer (`ignoreReleaseClick`).
- **Ziehen oder Menü, nicht beides.** Zieht langes Drücken auf einer Fläche Karten (etwa nach 200 ms), bekommt das Menü dort einen anderen Weg.
- **Dasselbe Menü überall:** langes Drücken, „···“, Rechtsklick, Menütaste und Umschalt + F10.
- **Scrollen, Drehen und Größenwechsel** schließen ein am Finger verankertes Menü.

## Textauswahl

- **Von außen nach innen sperren:** auf Touch-Geräten die ganze Oberfläche nicht markierbar, mit Ausnahmen für Inhalte. Eine Sperre nur am gedrückten Element reicht nicht: Öffnet sich unter dem Finger eine Fläche ohne Text, markiert das Gerät, was daneben liegt.
- **Was jemand kopieren will, bleibt markierbar:** Eingaben, lange Texte, Code, Fehlermeldungen, Detailseiten. Bedienelemente darin nicht.
- **Eingabefelder ausdrücklich ausnehmen.** Safari vererbt die Sperre, anders als die Norm; Felder lassen sich sonst unter Umständen nicht bedienen.
- **Solange ein Finger hält oder sein Menü offen ist,** auch benachbarte markierbare Inhalte sperren (Tablet mit zwei Spalten). Der Code setzt dafür `data-holding` an der Zeile; das Menü trägt `data-gesture-menu`.
- **Den Preis nennen:** Titel in Listen lassen sich dann nicht mehr kopieren, nur nach dem Öffnen. Das entscheidet der Mensch.
- **Grenze von `pointer: coarse`:** zählt nur das primäre Zeigegerät. Ein Tablet mit Maus bleibt ein Touch-Gerät, ein Laptop mit Touchbildschirm nicht.
- **iOS 26.1:** Laut einem Bericht im Apple-Forum unterdrückt `-webkit-touch-callout: none` das Menü dort nicht mehr. Unbestätigt, am Gerät prüfen.

## Prüfen

- [ ] Senkrecht über die Liste scrollen, auch leicht schräg: keine Zeile bewegt sich.
- [ ] Über die Schwelle und zurück, dann loslassen: nichts ausgelöst.
- [ ] Nach Wischen und langem Drücken öffnet sich die Zeile nicht.
- [ ] Langes Drücken auf Text, Symbol, Knopf und leere Fläche: nichts markiert, Menü genau einmal offen. Auf einem Link: das Menü des Browsers.
- [ ] Mit zwei Fingern zoomen öffnet kein Menü.
- [ ] Loslassen wählt keinen Eintrag, das nächste Tippen schon.
- [ ] Jede Aktion ohne Geste und nur mit Tastatur erreichbar.
- [ ] Text auf der Detailseite und in Feldern lässt sich weiter markieren.

Den Code hat Chromium mit Touch-Emulation durchlaufen (Wischen, Abbruch, Scrollen, Halten, Loslassen). Lupe und Textauswahl von iOS zeigt nur ein echtes Gerät.

## Verwandte Skills

- [mobile-pwa](../mobile-pwa/SKILL.md): Einstieg ins Set, Prüfung am Gerät und Lernschleife
- [mobile-pwa-layers](../mobile-pwa-layers/SKILL.md): das Menü nach langem Drücken richtig öffnen und schließen

## Quellen

Geprüft am 2027-01-01. Schwellen und Zeiten sind erprobte Startwerte, keine Norm. Was sich am Gerät zeigt, geht über die [Lernschleife](../mobile-pwa/SKILL.md#lernschleife) zurück.

- `touch-action`, `pointercancel`, Schnittmenge mit Vorfahren: <https://developer.mozilla.org/Web/CSS/touch-action>
- iOS Safari ohne `contextmenu` beim langen Drücken: <https://bugs.webkit.org/show_bug.cgi?id=213953>
- `user-select`, Vererbung in WebKit, Präfix für Safari: <https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/user-select>
- Bericht zu `-webkit-touch-callout` in iOS 26.1: <https://developer.apple.com/forums/thread/808606>
- Wischen braucht eine Alternative, langes Drücken zählt als einfache Bedienung: <https://www.w3.org/WAI/WCAG22/Understanding/pointer-gestures.html>
