---
name: mobile-pwa
description: Technischer Skill – Einstieg in das Skill-Set für eigene Web-Apps, die sich am Handy wie eine App bedienen (Progressive Web App, PWA). Regelt Grundgerüst und Navigation (untere Leiste, eigene Seiten, Zurück), Installation (Manifest, Icons, sichere Ränder), Prüfung am echten Gerät und die Lernschleife, mit der Erkenntnisse aus jedem Projekt festgehalten und beim nächsten wieder gelesen werden. Verweist auf mobile-pwa-gestures (Wischen, langes Drücken, Textauswahl), mobile-pwa-layers (Ebenen), mobile-pwa-keyboard (Bildschirmtastatur) und mobile-pwa-push (Benachrichtigungen, Zahl am Symbol). Verwenden bei „PWA“, „mobile Web-App“, „App installieren“, „Zum Home-Bildschirm“, „Footer-Navigation“, „untere Leiste“, „am Handy fühlt es sich nicht wie eine App an“, „PWA-Learnings“, oder wenn jemand ein Problem einer Web-App am Handy meldet.
---

# Mobile PWA: Web-App, die sich am Handy wie eine App bedient

## Wann

- Eine eigene Web-App soll am Handy gut bedienbar oder installierbar werden.
- Jemand meldet vom Handy, dass etwas überlappt, springt, Text markiert oder hinter der Tastatur liegt.
- Nicht für native Apple-Apps ([apple-design](../apple-design/SKILL.md)) und nicht für reine Landingpages ([unslop-design](../unslop-design/SKILL.md)).

## Das Skill-Set

| Anlass | Skill |
| --- | --- |
| Wischen, langes Drücken („Deep Press“), ungewollte Textauswahl | [mobile-pwa-gestures](../mobile-pwa-gestures/SKILL.md) |
| Fenster, Menüs, Meldungen und Leisten liegen falsch übereinander | [mobile-pwa-layers](../mobile-pwa-layers/SKILL.md) |
| Die Bildschirmtastatur verdeckt oder verschiebt etwas | [mobile-pwa-keyboard](../mobile-pwa-keyboard/SKILL.md) |
| Push-Benachrichtigungen, Service Worker, Zahl am App-Symbol | [mobile-pwa-push](../mobile-pwa-push/SKILL.md) |
| Gestaltung nach Apples Prinzipien, native App für iPhone | [apple-design](../apple-design/SKILL.md) |
| Grundgerüst, Navigation, Installation, Prüfung, Lernen | dieser Skill |

## Ablauf

1. **Erst lesen, was schon gelernt wurde:** das [Learnings-Log](references/learnings.md) und, falls vorhanden, `docs/mobile-pwa.md` im Projekt. Einträge „zu prüfen“ bei Gelegenheit am Gerät klären.
2. **Grundgerüst und Navigation** nach den Regeln unten festlegen, bevor einzelne Ansichten entstehen.
3. **Umsetzen** mit dem passenden Skill aus der Tabelle.
4. **Prüfen** in der Emulation und am echten Gerät (unten).
5. **Zurückschreiben**, was sich gezeigt hat (Lernschleife). Ohne diesen Schritt ist die Arbeit nicht fertig.

## Grundgerüst und Navigation

- **Häufige Wege unten.** Drei bis fünf Einträge in einer unteren Leiste, die wichtigste Aktion in der Mitte (außer neben einer nativen App, [siehe unten](#nach-apples-prinzipien)). Oben liegt nur, was man selten braucht.
- **Die Leiste ist Teil der Spalte**, keine schwebende Schicht: Sie braucht dann in keiner Ansicht Platzhalter und verdeckt nichts.
- **Ein Eintrag zeigt immer den Anfang seines Bereichs**, nie die zuletzt offene Unterseite (außer neben einer nativen App, [siehe unten](#nach-apples-prinzipien)).
- **Seiten statt Fenster von unten**, sobald man darin liest, tippt oder ändert. Ein Fenster von unten (Bottom Sheet) und die Tastatur streiten um denselben Platz. Kurze Rückfragen bleiben Dialoge.
- **Zurück ist immer da und geht einen Schritt.** In der installierten App fehlt die Leiste des Browsers, deshalb trägt jede Seite einen eigenen Knopf. Seiten und Menüs bekommen einen Verlaufseintrag, damit Zurück-Taste und Zurück-Geste sie schließen statt die App zu verlassen. Bei einem Direkteinstieg führt Zurück zur logischen Elternseite, nicht aus der App. Ein zweites Auslösen, bevor das erste angekommen ist, ändert nichts.
- **Zustand überlebt:** Filter und Scrollposition der Liste bleiben nach Zurück, Eingaben nach Drehen und Größenwechsel. Ungespeichertes geht nie ohne Rückfrage verloren.
- **Darstellung nach Breite, Bedienung nach Zeigegerät.** Die Layoutklasse folgt der Breite der App, mit etwas Spiel an der Grenze (Hysterese). Ob es Touch-Regeln braucht, sagt `pointer: coarse`.
- **Ziele mindestens 44 × 44 px** (eigener Standard). WCAG 2.2 verlangt in der Stufe AA 24 × 24 px mit Ausnahmen.

## Nach Apples Prinzipien

Eine PWA darf denselben Maßstab haben wie eine native App. Zuerst die Prinzipien und die Gegenprobe aus [apple-design](../apple-design/SKILL.md#maßstab-apples-acht-prinzipien) anwenden, dann die Bauweise aus diesem Set.

**Gilt auch hier:** Schriftgrößen, Kontrast, Zustände, Wortlaut und reduzierte Bewegung aus [apple-design-craft](../apple-design-craft/SKILL.md) (Punkte als CSS-Pixel lesen; Eingabefelder bleiben bei mindestens 16 px, siehe [mobile-pwa-keyboard](../mobile-pwa-keyboard/SKILL.md)) und die Regeln für eingehende Links aus [apple-design-navigation](../apple-design-navigation/SKILL.md#deep-links).

**Jede Ansicht hat eine Adresse.** So öffnen geteilte Links, Meldungen und Neuladen dieselbe Stelle, und dieselben Adressen dienen später als Universal Links einer nativen App.

**Bewusst anders:**

| Thema | PWA | Native Apple-App |
| --- | --- | --- |
| Hauptaktion in der unteren Leiste | erlaubt, weil sie mit dem Daumen erreichbar ist | nein, Leiste nur zum Navigieren |
| Eintrag öffnet | den Anfang seines Bereichs | den letzten Stand des Bereichs |
| Fenster von unten zum Tippen | meiden, streitet mit der Tastatur | für kurze Aufgaben üblich |

Apples Fassung gilt auch in der PWA, wenn es daneben eine native App gibt oder geben soll: Dann bedienen sich beide gleich.

**Kann nur die native App** (eigene Einschätzung, vor einer Entscheidung nachprüfen): Live-Aktivität, Widget, Siri und Kurzbefehle, Systemhaptik. Ist eine davon Kern der Idee, nativ bauen. Glas-Effekte nicht in CSS nachahmen; Apple nimmt zudem keine App an, die nur eine verpackte Website ist.

## Installation

- **Manifest** mit `name`, `short_name`, `id`, `start_url`, `display: standalone`, Farben und Icons 192 und 512 px, dazu ein eigenes Icon mit `purpose: maskable`. Mit kurzer Cache-Dauer ausliefern.
- **Für iOS zusätzlich** `apple-touch-icon` (180 px) und `apple-mobile-web-app-title`.
- **Farbe der Statusleiste** je Farbschema über zwei `theme-color`-Metaangaben mit `media`; das Manifest kennt nur einen Wert.
- **Ränder:** `viewport-fit=cover` und `env(safe-area-inset-*)` an den Kanten, die den Bildschirmrand berühren. Jede Kante gleicht genau ein Element aus, sonst entsteht doppelter Abstand.
- **HTTPS** ist Voraussetzung. Ein Service Worker ist für das Installieren über das Browsermenü in Chrome nicht nötig, nur für die automatische Aufforderung. Ohne Offline-Bedarf keinen Cache bauen: Er ist die häufigste Ursache veralteter Stände (eigene Einschätzung).
- **Ohne Netz ehrlich sein.** Gibt es keinen Offline-Betrieb, sagt das die Hilfe.
- **Speicher auf iOS:** Die installierte App teilt ihren Speicher nicht mit Safari. Anmelde-Cookies werden laut firt.dev seit iOS 17.2 beim Installieren mitgenommen; nicht darauf bauen, die Anmeldung muss in der App funktionieren.

## Prüfen

| Stufe | Findet | Findet nicht |
| --- | --- | --- |
| Komponententest | Schwellen, Abbruch, Fokus, berechnete Auswahlregel | Aussehen, Verhalten des Browsers |
| Emulation mit Touch (390 × 844 und 320 px breit, hell und dunkel) | Überlappung, Umbruch, Gestenablauf | echte Tastatur, iOS-Textauswahl, Zurück-Geste, Push, sichere Ränder |
| Echtes iPhone und Android, **installiert** | alles Übrige | – |

- Chromium mit Handy-Profil ist kein iPhone. Was nur emuliert geprüft ist, heißt im Bericht auch so.
- Am Gerät mindestens: Tastatur auf und zu, drehen, langes Drücken auf Zeile, Link und leere Fläche, Zurück-Geste vom Rand, App schließen und aus einer Benachrichtigung öffnen.

## Lernschleife

Rückmeldungen vom echten Gerät sind die beste Quelle dieses Skill-Sets. Jede wird zu einer Regel oder zu einer offenen Frage:

1. **Festhalten**, mit den Worten der Person, Gerät, Betriebssystem und Version, installiert oder im Browser.
2. **Ursache suchen**, nicht das Symptom verschieben. Ein höherer `z-index` oder ein fester Abstand ist selten die Ursache.
3. **Im Projekt** in `docs/mobile-pwa.md` eintragen ([Vorlage](references/project-log.md)). Diese Datei gehört dem Projekt und wird beim nächsten Mal zuerst gelesen.
4. **Verallgemeinern**, ohne Namen, Adressen, Kunden oder Code aus dem Projekt: Was hat sich gezeigt, welche Regel folgt, wie ist sie belegt?
5. **Ins Skill-Set zurückgeben:**
   - Im Repo des Plugins: die Regel im passenden Skill ändern und einen Eintrag ins [Learnings-Log](references/learnings.md) schreiben, im selben Intent.
   - In jedem anderen Projekt: nichts in den Ordner des installierten Skills schreiben, Updates überschreiben ihn. Die Erkenntnis in der Abschlussmeldung als „Vorschlag für den Skill <name>“ nennen und im Eingang festhalten, mit Bezug `leno-guide` und dem Skillnamen am Textanfang (Befehl in [leno-cli](../leno-cli/SKILL.md)). Keine Dateinamen oder Namen aus dem Projekt in den Text. Fehlt `leno`, genügen die Abschlussmeldung und die Zeile „Ins Skill-Set“ im Projekt-Log. Der Mensch entscheidet, was ins Plugin kommt.
6. **Widerspricht eine neue Beobachtung einer Regel,** gilt die Beobachtung am Gerät vor der Emulation und die neuere Version vor der älteren. Den alten Eintrag nicht löschen, sondern auf „überholt“ setzen und den neuen nennen.

Rückmeldungen aus Prüfungen durch Dritte (Stores, Verzeichnisse) folgen [review-feedback.md](../leno-guide/references/review-feedback.md).

## Warnsignale

- „Im Simulator geht es“ als einziger Nachweis für Tastatur, Textauswahl oder Push.
- Derselbe Fehler kommt ein zweites Mal, und im Log steht nichts.
- Jede Ansicht hat ihren eigenen unteren Abstand.
- Die Zurück-Geste verlässt die App, obwohl ein Menü offen ist.

## Verwandte Skills

- [mobile-pwa-gestures](../mobile-pwa-gestures/SKILL.md): Wischen, langes Drücken, Textauswahl
- [mobile-pwa-layers](../mobile-pwa-layers/SKILL.md): Leisten, Menüs und Dialoge übereinander
- [mobile-pwa-keyboard](../mobile-pwa-keyboard/SKILL.md): die Tastatur verdeckt oder verschiebt etwas
- [mobile-pwa-push](../mobile-pwa-push/SKILL.md): Benachrichtigungen und Zahl am Symbol
- [unslop-design](../unslop-design/SKILL.md): eine Landing- oder Produktseite statt einer App

## Quellen

Geprüft am 2027-01-02. Navigation und Lernschleife sind Erfahrungswissen aus einer eigenen App; belegt werden:

- Installierbarkeit in Chrome, Service Worker nur für die automatische Aufforderung: <https://developer.chrome.com/blog/update-install-criteria>
- `viewport-fit`, `interactive-widget`, Zoom: <https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/meta/name/viewport>
- Verhalten installierter Apps auf iOS (Speicher, Cookies, iOS 26), laufend gepflegte Übersicht eines Dritten: <https://firt.dev/notes/pwa-ios/>
- Manifest `id` und `display` auf iOS: <https://webkit.org/blog/13878/web-push-for-web-apps-on-ios-and-ipados/>
- Nur verpackte Website genügt nicht (4.2): <https://developer.apple.com/app-store/review/guidelines/>
- Zielgröße: <https://www.w3.org/WAI/WCAG22/Understanding/target-size-minimum.html>
