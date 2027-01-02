---
name: mobile-pwa-keyboard
description: Technischer Skill – Bildschirmtastatur in einer mobilen Web-App (PWA) beherrschen, damit sie Felder, Vorschläge, Knöpfe und die untere Leiste nicht verdeckt oder verschiebt. Sichtbarer Bereich (visualViewport), Tastatur erkennen statt Fokus raten, untere Leiste ausblenden, Vorschlagslisten wie „@“ über der Tastatur, hängende Werte nach dem Schließen auf iOS, kein Zoom beim Antippen; mit geprüftem Code. Verwenden bei „Tastatur verdeckt“, „Keyboard“, „Footer springt nach oben“, „Leiste über der Tastatur“, „visualViewport“, „100vh“, „dvh“, „iPhone zoomt beim Tippen“, „Vorschläge nicht antippbar“, „Tastatur schließt sich“. Teil des Skill-Sets mobile-pwa.
---

# Bildschirmtastatur: was sichtbar bleibt, wenn sie aufgeht

Teil des Skill-Sets [mobile-pwa](../mobile-pwa/SKILL.md). Vorher das [Learnings-Log](../mobile-pwa/references/learnings.md) und, falls vorhanden, `docs/mobile-pwa.md` im Projekt lesen; danach Erkenntnisse zurückschreiben ([Lernschleife](../mobile-pwa/SKILL.md#lernschleife)).

## Wann

- Eine Ansicht hat Eingabefelder und am Handy eine untere Leiste, einen Dialog oder eine Vorschlagsliste.
- Nach dem Tippen steht etwas an der falschen Stelle.

## Was der Browser tut

- **Nur der sichtbare Bereich schrumpft,** nicht das Layout: so iOS Safari und Chrome auf Android ab 108. `position: fixed; bottom: 0` liegt dann hinter der Tastatur, und Einheiten wie `dvh` ändern sich durch sie nicht.
- **`interactive-widget=resizes-content`** im Viewport-Tag lässt das Layout mitschrumpfen: Chrome und Firefox auf Android, laut caniuse Safari erst ab iOS 27.3. Als Verbesserung brauchbar, nicht als einzige Lösung.
- **Die VirtualKeyboard-API** gibt es in Safari und Firefox nicht.
- **Auf iOS bleiben Werte hängen:** Nach dem Schließen meldete `visualViewport` in iOS 26.0 weiter eine zu kleine Höhe oder einen Versatz. Wer damit dauerhaft rechnet, hat danach eine Leiste mitten im Inhalt.

## Grundsatz: Ausweichen statt nachrechnen

In dieser Reihenfolge:

1. **Feld nach oben.** Ein Suchfeld am oberen Rand braucht keine Rechnung.
2. **Ausblenden.** Die untere Leiste verschwindet, solange getippt wird; sie wandert nicht über die Tastatur.
3. **Erst dann rechnen,** und nur, solange die Tastatur offen ist. Ist sie zu, gilt wieder reines CSS.

## Regeln

- **Fokus ist keine Tastatur.** Ein Feld kann den Fokus haben, ohne dass sie offen ist: per Skript gesetzt, mit Hardware-Tastatur oder nach der Zurück-Geste auf Android. Die Leiste erst ausblenden, wenn ein Textfeld den Fokus hat **und** der sichtbare Bereich um mehr als 150 px kleiner ist. [visible-viewport.js](references/visible-viewport.js) tut das und rechnet Zoom, Drehen und mitschrumpfende Fenster heraus.
- **Seite mit Formular:** bei offener Tastatur Höhe und oberer Rand aus dem sichtbaren Bereich, sonst `100dvh`. Der Inhalt scrollt, Aktionen bleiben erreichbar.
- **Das Feld bleibt zu sehen:** nach jeder Änderung des Bereichs `scrollIntoView({ block: 'nearest' })` für das fokussierte Feld.
- **Dialog mit Feld** wird im sichtbaren Bereich zentriert, nicht im Fenster.
- **Vorschlagslisten nicht unter das Feld schweben lassen,** dort liegt die Tastatur. Steht das Feld unten (Kommentar), die Liste darüber; sonst das Feld nach oben rücken und die Liste im Fluss darunter, scrollbar. Alle Treffer zeigen, nicht still nach wenigen abschneiden.
- **Knöpfe, nach denen man weitertippt,** nehmen dem Feld den Fokus nicht: `preventDefault()` bei `mousedown`. Sonst klappt die Tastatur zu, alles verschiebt sich, und der Klick trifft daneben.
- **Eine Liste im Fluss erst beim Klick schließen,** nicht beim Aufsetzen: Sonst rutscht das Ziel weg, bevor der Finger loslässt.
- **Tastatur nur auf Wunsch öffnen.** Nicht beim Laden einer Seite fokussieren. Ausnahme: Die Person hat gerade „Suche“ oder „Kommentar schreiben“ angetippt. Das Feld dann in derselben Berührung fokussieren; ob iOS die Tastatur nach einer Wartezeit noch öffnet, am Gerät prüfen.
- **Felder mit mindestens 16 px Schrift,** sonst zoomt iOS beim Antippen. Nicht `maximum-scale=1` oder `user-scalable=no`: Das nimmt auf Android das Zoomen.
- **Passende Tastatur:** `type`, `inputmode` und `enterkeyhint` setzen.

## Ablauf

1. Je Ansicht mit Feld notieren: Was liegt unten? Was muss beim Tippen erreichbar sein?
2. Nach der Reihenfolge im Grundsatz lösen.
3. Test mit nachgestelltem `visualViewport`: offen, geschlossen mit **hängender** Höhe, Fokus verloren ganz ohne Ereignis des Bereichs, gedreht, gezoomt.
4. Am Gerät: öffnen, schließen über „Fertig“, über Scrollen und über die Zurück-Geste; danach steht alles wie vorher.
5. **Zurückschreiben**, was sich gezeigt hat ([Lernschleife](../mobile-pwa/SKILL.md#lernschleife)).

## Warnsignale

- `window.innerHeight - visualViewport.height` als Abstand, ohne Bedingung.
- Die Leiste verschwindet, sobald ein Feld fokussiert ist, auch am Tablet mit Tastatur.
- „In der Emulation geht es“: Dort gibt es keine Bildschirmtastatur.

## Verwandte Skills

- [mobile-pwa](../mobile-pwa/SKILL.md): Einstieg ins Set, Prüfung am Gerät und Lernschleife
- [mobile-pwa-layers](../mobile-pwa-layers/SKILL.md): Leisten und Dialoge, die die Tastatur verschiebt
- [chat-voice-patterns](../chat-voice-patterns/SKILL.md): das Eingabefeld gehört zu einem Chat

## Quellen

Geprüft am 2027-01-01. Reihenfolge und Grenzwert sind Erfahrungswissen; neue Befunde gehen über die [Lernschleife](../mobile-pwa/SKILL.md#lernschleife) zurück. Der Code lief in Chromium mit nachgestelltem `visualViewport`, nicht mit echter Tastatur.

- Layout und sichtbarer Bereich, `interactive-widget`: <https://developer.chrome.com/blog/viewport-resize-behavior>
- Unterstützung von `resizes-content`: <https://caniuse.com/mdn-html_elements_meta_name_viewport_interactive-widget_resizes-content>, VirtualKeyboard: <https://caniuse.com/mdn-api_virtualkeyboard>
- Hängender `visualViewport` in iOS 26.0, ohne bestätigte Behebung: <https://developer.apple.com/forums/thread/800125>
- Zoom beim Antippen unter 16 px und Nachteile von `maximum-scale`: <https://weblog.west-wind.com/posts/2023/Apr/17/Preventing-iOS-Textbox-Auto-Zooming-and-ViewPort-Sizing>
