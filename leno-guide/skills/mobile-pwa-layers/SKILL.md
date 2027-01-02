---
name: mobile-pwa-layers
description: Technischer Skill – Ebenen (Layering) in einer mobilen Web-App (PWA) ordnen, damit Leisten, Menüs, Dialoge, Seiten und Meldungen richtig übereinander liegen und sich richtig schließen. Feste Stufen statt geratener z-index-Werte, Stapelkontexte durch transform, native Ebenen (dialog, popover), Tippen neben ein Menü, Fokus, Zurück-Geste je Ebene, klebende Überschriften. Verwenden bei „Layering“, „z-index“, „liegt dahinter“, „überlappt“, „verdeckt“, „Overlay“, „Bottom Sheet“, „Popover abgeschnitten“, „Klick geht durch“, „Hintergrund scrollt mit“, „Toast über dem Footer“, oder wenn am Handy etwas mitten im Inhalt schwebt. Teil des Skill-Sets mobile-pwa.
---

# Ebenen: was liegt worüber, und wie schließt es sich

Teil des Skill-Sets [mobile-pwa](../mobile-pwa/SKILL.md). Vorher das [Learnings-Log](../mobile-pwa/references/learnings.md) und, falls vorhanden, `docs/mobile-pwa.md` im Projekt lesen; danach Erkenntnisse zurückschreiben ([Lernschleife](../mobile-pwa/SKILL.md#lernschleife)).

## Wann

- Eine App bekommt untere Leiste, Menü, Dialog, Seite oder Meldung dazu.
- Etwas liegt dahinter, wird abgeschnitten, lässt Tippen durch oder scheint durch.

## Grundsatz: Die beste Ebene ist keine

Was im normalen Fluss stehen kann, schwebt nicht. Eine Leiste als letzte Zeile der Spalte, eine Auswahl, die in ihrer Zeile aufklappt, eine Vorschlagsliste unter ihrem Feld: nichts davon braucht einen `z-index`, einen Platzhalter oder eine Sonderregel für die Tastatur.

## Ablauf

1. **Bestand aufnehmen:** alle `z-index`, `position: fixed` und `sticky` suchen und je Fund fragen, ob er in den Fluss kann.
2. **Stufen festlegen** (unten) und als benannte Werte an einem Ort halten.
3. **Je Ebene die vier Fragen beantworten:** Worüber liegt sie? Was passiert beim Tippen daneben? Wohin geht der Fokus? Was macht Zurück?
4. **Prüfen** mit offener Tastatur, offener Meldung und zwei Ebenen nacheinander.
5. **Zurückschreiben**, was sich gezeigt hat ([Lernschleife](../mobile-pwa/SKILL.md#lernschleife)).

## Stufen

| Stufe | Inhalt |
| --- | --- |
| 0 | Inhalt und untere Leiste, beide im Fluss |
| 1 | klebende Überschriften im Scrollbereich |
| 2 | Menüs und Auswahllisten, mit unsichtbarem Hintergrund darunter |
| 3 | Seite oder Dialog, mit Hintergrund |
| 4 | Meldungen, auch „Rückgängig“ |
| 5 | Sperre der ganzen App, z. B. eine Bestätigung der Identität |

- **Nur diese Stufen,** als Tokens, keine Zahl im Bauteil. Wer eine Zwischenstufe braucht, hat meist ein Problem mit dem Stapelkontext.
- **Nie zwei bearbeitbare Ebenen übereinander.** Öffnet sich ein Ort, schließt das Menü. Auswahl innerhalb eines Menüs klappt in der Zeile auf, statt eine dritte Ebene zu öffnen.
- **Meldungen verdecken nichts Bedienbares:** über der unteren Leiste, mit sicherem Rand. Ein offenes Menü der Leiste liegt über der Meldung, nicht darunter; das ist die eine Ausnahme von der Reihenfolge.

## Stapelkontexte

- `transform`, `opacity` unter 1, `filter`, `sticky` und `fixed` bilden einen eigenen Stapelkontext, `will-change` und `contain` je nach Wert. Ein Kind kommt mit keinem `z-index` darüber hinaus.
- **`transform`, `filter`, `backdrop-filter` und `contain: paint` fangen auch `position: fixed`:** Das Element richtet sich dann nach dem Vorfahren statt nach dem Bildschirm. Typisch bei einer Zeile, die sich wischen lässt, oder einer Seite mit Einblendbewegung: Ein Menü darin landet an der falschen Stelle oder wird abgeschnitten.
- **Lösung:** Menüs und Dialoge außerhalb der bewegten Zeile rendern oder die native oberste Ebene nehmen: `<dialog>` mit `showModal()` oder das Attribut `popover`. Sie liegt über allem, unabhängig vom `z-index`.
- **Native Ebene heißt: alle höheren Stufen auch.** Dort zählt die Reihenfolge des Öffnens, nicht der `z-index`. Eine Meldung als normales Element läge hinter dem offenen Dialog und ließe sich nicht antippen, weil außerhalb alles gesperrt ist. Meldungen mit Aktion deshalb im Dialog zeigen; die Sperre der App ist selbst ein modaler Dialog, zuletzt geöffnet.
- **`popover` allein fängt das Tippen daneben nicht ab:** Es schließt sich, und der Tipp trifft trotzdem den Inhalt darunter. Für Menüs `popover="manual"` über den ganzen Bildschirm mit eigenem Hintergrund darin, oder `<dialog>`.
- **Vorsicht beim Herauslösen (Portal):** Farbvariablen und Sprache hängen an einer Wurzel. Das Ziel muss darin liegen. In React steigen Ereignisse trotzdem zur Zeile auf; Klicks, Zeiger und Tasten der Ebene dort anhalten.

## Tippen, Fokus, Zurück

- **Tippen daneben schließt nur.** Es löst nichts darunter aus. Dafür einen Hintergrund einsetzen und beim Klick schließen, nicht schon beim Aufsetzen: Sonst ist er weg, wenn der Klick kommt, und trifft den Inhalt.
- **Nach langem Drücken** gilt der erste Klick nicht ([mobile-pwa-gestures](../mobile-pwa-gestures/SKILL.md)).
- **Fokus** geht beim Öffnen hinein, bleibt in Dialogen darin und kehrt beim Schließen zum Auslöser zurück, mit `preventScroll`. Verschwindet das fokussierte Element durch eine Auswahl, den Fokus ausdrücklich auf die Zeile setzen.
- **Escape** schließt nur die oberste Ebene.
- **Zurück-Taste und -Geste** schließen die oberste Ebene. Jede Seite und jedes Menü am Handy hat deshalb einen Verlaufseintrag; schließt man anders, wird er wieder entfernt.
- **Der Hintergrund scrollt nicht mit:** `overscroll-behavior: contain` an scrollbaren Ebenen, `touch-action: none` am Hintergrund, der selbst nicht scrollt.

## Klebende Überschriften

- `top: 0` zählt ab dem Innenabstand des Scrollbereichs. Hat er einen, bleibt ein Spalt, in dem Karten durchscheinen. Den Abstand ausgleichen und die volle Breite füllen, mit deckendem Hintergrund.
- Der Fokusring liegt dort innen, sonst schneidet ihn der Rand ab.

## Sichere Ränder

Seite, Schublade und Leiste, die den Bildschirmrand berühren, tragen `env(safe-area-inset-*)` selbst. Ihre Inhalte nicht noch einmal.

## Warnsignale

- `z-index: 9999`, oder ein Wert wurde erhöht, damit es „wieder geht“.
- Ein Bauteil kennt die Höhe der unteren Leiste als feste Zahl.
- Ein Menü funktioniert überall, nur nicht in der Liste.

## Verwandte Skills

- [mobile-pwa](../mobile-pwa/SKILL.md): Einstieg ins Set, Prüfung am Gerät und Lernschleife
- [mobile-pwa-gestures](../mobile-pwa-gestures/SKILL.md): eine Geste öffnet die Ebene
- [mobile-pwa-keyboard](../mobile-pwa-keyboard/SKILL.md): die Tastatur überlagert die Ebene

## Quellen

Geprüft am 2027-01-01. Stufen und Regeln zum Schließen sind Erfahrungswissen; neue Befunde gehen über die [Lernschleife](../mobile-pwa/SKILL.md#lernschleife) zurück.

- Stapelkontexte: <https://developer.mozilla.org/en-US/docs/Web/CSS/Guides/Positioned_layout/Stacking_context>
- `position: fixed` in einem Vorfahren mit `transform`: <https://developer.mozilla.org/en-US/docs/Web/CSS/Guides/Display/Containing_block>
- Oberste Ebene: <https://developer.mozilla.org/docs/Glossary/Top_layer>; `dialog` und `popover`: <https://web.dev/articles/baseline-in-action-dialog-popover>
- `overscroll-behavior`: <https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/overscroll-behavior>
