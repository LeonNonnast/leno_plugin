---
name: mobile-pwa-push
description: Technischer Skill – Push-Benachrichtigungen und die Zahl am App-Symbol für eine eigene Web-App (PWA) bauen. Einschalten nur auf Wunsch und aus einer Berührung, iPhone nur als installierte App, Service Worker ohne Cache, Tipp auf die Meldung öffnet die richtige Seite, Gerät gehört zur Person und endet beim Abmelden, sparsamer Inhalt, Versand mit VAPID nur an bekannte Push-Dienste, Badge. Verwenden bei „Push“, „Web Push“, „Benachrichtigungen“, „Notification“, „Service Worker“, „VAPID“, „Badge“, „Zahl am App-Symbol“, „Meldung öffnet die falsche Seite“, „Push kommt auf dem iPhone nicht an“. Teil des Skill-Sets mobile-pwa.
---

# Push-Benachrichtigungen und Zahl am App-Symbol

Teil des Skill-Sets [mobile-pwa](../mobile-pwa/SKILL.md). Vorher das [Learnings-Log](../mobile-pwa/references/learnings.md) und, falls vorhanden, `docs/mobile-pwa.md` im Projekt lesen; danach Erkenntnisse zurückschreiben ([Lernschleife](../mobile-pwa/SKILL.md#lernschleife)).

## Wann

- Eine eigene Web-App soll auch geschlossen Bescheid geben oder Offenes am Symbol zeigen.
- Meldungen kommen nicht an, doppelt oder öffnen das Falsche.

## Ablauf

1. **Entscheiden, was eine Meldung wert ist:** wenige Ereignisarten, von denen die Person wählt. Eigene Handlungen in der App melden nicht.
2. **Einschalten bauen** (Regeln unten), mit Testmeldung.
3. **Service Worker, Versand, Aufräumen.**
4. **Datenschutz:** Die Push-Dienste der Browserhersteller sind Empfänger und gehören in die Datenschutzerklärung ([mcp-public-docs](../mcp-public-docs/SKILL.md) für den Aufbau). Ob sie genügt, prüft ein Mensch; erst danach die Schlüssel in der Produktion setzen.
5. **Am Gerät prüfen.** Zustellung bei geschlossener App zeigt keine Emulation.
6. **Zurückschreiben**, was sich gezeigt hat ([Lernschleife](../mobile-pwa/SKILL.md#lernschleife)).

## Einschalten

- **Nur auf Wunsch und aus einer Berührung.** `Notification.requestPermission()` ist das Erste nach dem Tippen, vor jedem anderen `await`; Safari fragt sonst nicht. Nie beim Laden fragen.
- **Zustand erklären statt Knopf ausgrauen:** bereit, blockiert (mit dem Weg in die Einstellungen je Plattform), nicht unterstützt, **iPhone im Browser: zuerst zum Home-Bildschirm hinzufügen**. Web-Push gibt es auf iOS ab 16.4 und nur in der installierten App.
- **Rückkehr beachten:** Ändert jemand die Erlaubnis in den Einstellungen, beim Fokus der App neu prüfen.
- **Halb eingeschaltet gibt es nicht.** Scheitert die Anmeldung am Server, das Abo im Browser wieder beenden.

## Gerät und Person

- Der Browser merkt sich, **wer** eingeschaltet hat. Meldet sich jemand anderes an, endet das Abo; es geht nie still über.
- **Abmelden** beendet zuerst das Abo, mit kurzer Zeitgrenze, und löscht die Zahl am Symbol.
- **Beim Start** meldet die App ein eingeschaltetes Gerät erneut an: neues Abo des Browsers, neuer Schlüssel, neue Sitzung.
- `pushsubscriptionchange` im Service Worker erneuert nur das Abo; am Server meldet die App es an, weil nur sie die Person kennt.

## Service Worker

- **Ohne Offline-Bedarf kein `fetch`-Handler und kein Cache.** Dann ist jeder neue Stand sofort da, und `skipWaiting()` ist gefahrlos.
- **Jeder Push zeigt eine Meldung,** auch bei unlesbarem Inhalt. Safari entzieht sonst die Erlaubnis. Nur die Zahl zu ändern genügt nicht.
- **Ziel prüfen:** nur erlaubte Pfade der eigenen App, sonst die Startseite.
- **Antippen:** Fenster der App suchen und fragen, ob dort eine angemeldete App zuhört (Nachricht mit Antwort, höchstens 500 ms). Antwortet eines, es in den Vordergrund holen und die App selbst wechseln lassen, damit ihre Rückfrage zu Ungespeichertem gilt. Sonst `openWindow`. Länger warten geht nicht: Der Browser erlaubt das Öffnen nur kurz nach dem Tippen.
- **Gleiches ersetzen:** `tag` je Ereignis und Objekt, mit `renotify`, wenn es erneut melden soll.

## Inhalt und Versand

- **Der Sperrbildschirm ist öffentlich:** Ereignis, kurzer Titel, Bereich. Keine Beschreibungen, Kommentare oder Namen Dritter.
- **Rechte direkt vor dem Senden prüfen,** und ob der Anlass noch besteht.
- **Nicht fluten:** Obergrenze je Gerät und Zeit, Altes verfallen lassen (`TTL`), Wichtiges zuerst.
- **Abo-Adressen sind Eingaben von außen:** nur `https` zu bekannten Push-Diensten, keine Weiterleitungen. Sonst ruft der Server beliebige Adressen auf.
- **404 und 410 löschen das Abo,** 429 und 5xx begrenzt wiederholen. Nach einer Zeitüberschreitung lieber eine Meldung verlieren als doppelt senden.
- **Schlüssel (VAPID)** als Geheimnis; fehlen sie, ist Push aus und die App läuft. Verschlüsselung einer erprobten Bibliothek überlassen.

## Zahl am App-Symbol

- **Der Server zählt,** App und Service Worker zeigen nur an (`setAppBadge`, bei 0 `clearAppBadge`).
- Auf iOS erscheint sie nur mit erlaubten Benachrichtigungen; manche Browser kennen sie nicht. Sie bleibt Zugabe, kein einziger Hinweis.
- Die Person wählt, was gezählt wird, auch „aus“.

## Prüfen

- [ ] Je iPhone (installiert), Android und Desktop: Testmeldung, echte Meldung bei geschlossener App, Tipp öffnet das Richtige, auch abgemeldet und mit offenem Fenster.
- [ ] Erlaubnis entzogen, abgemeldet, andere Person angemeldet: nichts kommt mehr an.
- [ ] Sperrbildschirm zeigt nur, was dort stehen darf.

## Verwandte Skills

- [mobile-pwa](../mobile-pwa/SKILL.md): Einstieg ins Set, Installation und Lernschleife
- [mcp-public-docs](../mcp-public-docs/SKILL.md): die Datenschutzerklärung um Benachrichtigungen ergänzen

## Quellen

Geprüft am 2027-01-01. Umgang mit Gerät und Person, Obergrenzen und die 500 ms sind Erfahrungswissen; neue Befunde gehen über die [Lernschleife](../mobile-pwa/SKILL.md#lernschleife) zurück.

- iOS: ab 16.4, Home-Bildschirm, Berührung: <https://webkit.org/blog/13878/web-push-for-web-apps-on-ios-and-ipados/>
- Apple: Meldung sofort zeigen, sonst Entzug; Statuscodes, `TTL`, 4 KB: <https://developer.apple.com/documentation/usernotifications/sending-web-push-notifications-in-web-apps-and-browsers.md>
- Zahl am Symbol, Erlaubnis nötig: <https://webkit.org/blog/14112/badging-for-home-screen-web-apps/>
- `openWindow` braucht eine frische Berührung: <https://developer.mozilla.org/en-US/docs/Web/API/Clients/openWindow>
