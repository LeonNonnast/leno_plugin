---
name: apple-design-system
description: Technischer Skill – native Funktionen von iPhone und Apple Watch passend zum Moment auswählen und gestalten. Widgets, Steuerelemente für Kontrollzentrum und Aktionstaste, Live-Aktivitäten auf Sperrbildschirm und in der Dynamic Island, KI auf dem Gerät, App Intents mit Kurzbefehlen, Siri und Spotlight, Haptik, Mitteilungen, Einführung und Berechtigungen, mit Apples Grenzwerten und einer Tabelle, wann welche Funktion nicht passt. Verwenden bei „Widget“, „Live Activity“, „Live-Aktivität“, „Dynamic Island“, „Sperrbildschirm“, „Standby“, „Siri“, „App Intents“, „Kurzbefehle“, „Haptik“, „Onboarding“, „Berechtigung fragen“, „native Funktionen“. Teil des Skill-Sets apple-design.
---

# Native Funktionen: im richtigen Moment statt vollzählig

Teil des Skill-Sets [apple-design](../apple-design/SKILL.md). Vorher das [Learnings-Log](../apple-design/references/learnings.md) und, falls vorhanden, `docs/apple-design.md` im Projekt lesen; danach Erkenntnisse zurückschreiben ([Lernschleife](../apple-design/SKILL.md#lernschleife)).

## Wann

- Es geht um die Frage, welche Systemfunktionen eine App nutzen soll.
- Ein Widget, eine Live-Aktivität, ein Sprachbefehl oder eine Rückmeldung wird gestaltet.

## Ablauf

1. **Momente sammeln:** Wann braucht jemand die App, ohne sie öffnen zu wollen oder zu können?
2. **Je Moment höchstens eine Funktion** aus der Tabelle. Ohne Moment keine Funktion.
3. **Ziel festlegen:** Jeder Tipp öffnet die passende Route ([apple-design-navigation](../apple-design-navigation/SKILL.md#deep-links)).
4. **Bauen**, am echten Gerät prüfen, [zurückschreiben](../apple-design/SKILL.md#lernschleife).

| Anlass | Funktion | Nicht, wenn |
| --- | --- | --- |
| läuft jetzt, hat Anfang und Ende, man schaut immer wieder nach | Live-Aktivität | es dauert länger als 8 Stunden oder hat kein Ende |
| ein Wert interessiert mehrmals am Tag | Widget | es ändert sich nie oder muss sekundengenau sein |
| häufige, kurze Aufgabe, Hände belegt | App Intent mit Kurzbefehl | die Aufgabe braucht viele Angaben |
| ein Handgriff, ohne die App zu öffnen | Steuerelement für Kontrollzentrum, Sperrbildschirm, Aktionstaste | das Symbol allein nicht sagt, was passiert |
| Text verstehen, zusammenfassen, umformen | Modell auf dem Gerät (Foundation Models) | ein erfundenes Detail schaden könnte oder es keinen klaren Nutzen hat |
| eigene Inhalte über die Systemsuche finden | Objekte für Spotlight | nur Belangloses zu finden wäre |
| etwas Wichtiges ist passiert, die App ist zu | Mitteilung | eine Live-Aktivität es schon zeigt |
| eine Handlung soll spürbar bestätigt werden | Haptik | sie ständig käme |

## Live-Aktivität

Zahlen und Empfehlungen von Apple:

- **Dauer:** höchstens 8 Stunden aktiv, danach bis zu 4 Stunden auf dem Sperrbildschirm. Am Ende sofort beenden, mit letztem Stand; 15 bis 30 Minuten Nachlauf genügen meist.
- **Größe:** auf dem Sperrbildschirm 84 bis 160 Punkte hoch, darüber kann das System abschneiden. Rand 14 Punkte. Bei wenig Inhalt niedriger.
- **Daten:** statisch und dynamisch zusammen höchstens 4 KB. Kein eigener Netzzugriff; aktualisiert wird aus der App oder per Push. `staleDate` setzen und Veraltetes kennzeichnen.
- **Alle Darstellungen liefern:** kompakt, minimal, erweitert, Sperrbildschirm. Minimal zeigt möglichst den aktuellen Wert, nicht nur ein Logo.
- **Auf einen Blick:** das Wichtigste groß, Schrift mindestens mittlere Stärke.
- **Ein Bedienelement**, wenn überhaupt, und nur für das Wesentliche. Ob es bei gesperrtem Gerät wie gedacht wirkt, am Gerät prüfen.
- **Mehrere Vorgänge in einer Aktivität** statt mehrerer nebeneinander; vorn steht, was als Nächstes ansteht (die Reihenfolge ist unsere Regel). Gibt es doch mehrere, ordnet `relevanceScore` sie.
- **Auch von außen startbar:** einen App Shortcut anbieten, der die Live-Aktivität startet, etwa für die Aktionstaste.
- **Öffentlich sichtbar:** Vertrauliches durch eine harmlose Zusammenfassung ersetzen. Keine Werbung.
- **Melden nur bei Wichtigem,** nicht zusätzlich als Mitteilung. In der App abschaltbar.
- **Auch dort prüfen:** Standby (zuerst minimal, nach dem Antippen die Sperrbildschirm-Ansicht doppelt so groß, nachts rot), Always-On, hell und dunkel, schmale Dynamic Island, Apple Watch.

## Widget

- **Eine Idee aus dem Kern der App,** kein Startknopf mit Logo.
- **Größen nur, wo sie mehr zeigen.** Den Inhalt der kleinen nicht einfach aufblasen.
- **Nicht in Echtzeit:** Uhrzeiten das System hochzählen lassen, Veraltetes nicht hinter Platzhaltern verstecken. Für Laufendes eine Live-Aktivität.
- **Maße:** Rand 16 Punkte (enge Gruppen 11), Schrift ab 11 Punkten, Text nie als Bild.
- **Farbe ist nicht sicher:** Widgets erscheinen auch getönt oder einfarbig. Bedeutung zusätzlich über Text oder Form.
- **Tippen öffnet genau das Gezeigte.**

## Steuerelement

- **Symbol spricht für sich:** Auf dem Sperrbildschirm fehlen Titel und Wert. Schalter haben ein Symbol je Zustand.
- **Stand stimmt immer,** auch während eine Aktion läuft.
- **Gesperrt:** Persönliches schwärzen; für sicherheitsrelevante Aktionen Entsperren verlangen.

## App Intents, Kurzbefehle, Siri

- **Zuerst die Aktionen als App Intents beschreiben.** Darauf bauen Kurzbefehle, Siri, Spotlight und Knöpfe in Widgets auf.
- **Passt ein App-Schema** (Apples Vorlagen für verbreitete Bereiche), dieses bevorzugen; App Shortcuts sind für das, was die App eigen macht.
- **Höchstens 10 App Shortcuts,** die häufigsten zuerst. Je Kurzbefehl höchstens ein optionaler Wert; fehlt er, nachfragen.
- **Sätze kurz und sprechbar,** mit dem Namen der App, dazu natürliche Varianten. Laut vorlesen: Holpert es, ist es zu lang.
- **Antwort auch ohne Bildschirm verständlich,** für Kopfhörer und Lautsprecher. Kurz, kein Humor, keine Werbung. Fehler nennen den Grund.
- **In der App darauf hinweisen,** wenn jemand die Aufgabe gerade von Hand erledigt.
- **Verfügbarkeit prüfen:** Siri AI gibt es nur auf unterstützten Geräten, der Stand je Region und Sprache ändert sich. Die App muss ohne sie vollständig sein. Vor einem Versprechen am Zielgerät und bei Apple nachsehen.

## Generative KI

- **Kenntlich und umkehrbar:** sagen, wo KI arbeitet; Ergebnisse lassen sich ändern, wiederholen und zurücknehmen. Vor schwer Umkehrbarem fragen.
- **Gerät vor Server,** wenn das Modell genügt: Daten bleiben dort, es geht offline. Sonst sagen, was übertragen wird, und Zustimmung einholen ([Store-Pflichten](../apple-design/SKILL.md#store-pflichten-die-die-gestaltung-betreffen)).
- **Geht, wo möglich, auch ohne:** Foundation Models braucht ein passendes Gerät mit eingeschalteter Apple Intelligence. Wartezeit mit konkretem Text füllen („Fasse Notizen zusammen“).

## Haptik

- **Systemkomponenten zuerst:** Schalter, Regler und Auswahlräder bringen sie mit.
- **Muster nach ihrer Bedeutung:** Erfolg, Warnung, Fehler für Ergebnisse; Stoß für Einrasten; Auswahl für wechselnde Werte. Nie dasselbe Muster für Gutes und Schlechtes.
- **Zusammen mit Bild und Ton,** in gleicher Stärke, kurz und selten. Gut ist sie, wenn man sie erst vermisst, wenn sie fehlt.
- **Abschaltbar,** und nie der einzige Hinweis. Kamera und Mikrofon nicht stören.

## Einführung, Berechtigungen, Mitteilungen

- **Am besten keine Einführung:** gute Voreinstellungen, sofort etwas tun können. Sonst kurz, zum Ausprobieren und überspringbar. Hinweise dort zeigen, wo sie gebraucht werden (TipKit).
- **Erlaubnis im Moment des Bedarfs** fragen, mit dem Nutzen in einem Satz. In der Einführung nur, wenn die App sonst nicht funktioniert.
- **Ein Nein ist ein Ergebnis:** Die App bietet, wo möglich, einen anderen Weg. Geht es ohne den Zugriff nicht, erklärt sie das, ohne zu drängen.
- **Bewertung und Kauf** erst, nachdem jemand den Nutzen erlebt hat.
- **Mitteilungen** sind freiwillig; Inhalt und Auswahl wie in [mobile-pwa-push](../mobile-pwa-push/SKILL.md#inhalt-und-versand): wenig, wählbar, nichts Vertrauliches. Werbung nur nach ausdrücklicher Zustimmung und abschaltbar.

## Prüfen

- [ ] Zu jeder Funktion steht der Moment in einem Satz; sonst streichen.
- [ ] Live-Aktivität: starten, aktualisieren, veralten, beenden, App vom System beendet, zwei Vorgänge, in den Einstellungen abgeschaltet.
- [ ] Widget in jeder Größe, hell, dunkel, getönt, mit langen Texten.
- [ ] Jeder Kurzbefehl laut gesprochen, auch bei gesperrtem iPhone und nur mit Kopfhörern.
- [ ] Jede Berechtigung abgelehnt.
- [ ] Alles am echten Gerät; der Simulator zeigt weder Haptik noch Always-On verlässlich (eigene Einschätzung).

## Warnsignale

- Die Liste der Funktionen ist länger als die der Momente.
- Die Karte auf dem Sperrbildschirm sieht aus wie eine Mitteilung.
- Drei Knöpfe auf einer Live-Aktivität.
- Beim ersten Start erscheinen Abfragen hintereinander.

## Verwandte Skills

- [apple-design-navigation](../apple-design-navigation/SKILL.md): das Ziel, das ein Tipp auf die Funktion öffnet
- [apple-design-craft](../apple-design-craft/SKILL.md): Schrift, Kontrast und Bewegung der Darstellung
- [mobile-pwa-push](../mobile-pwa-push/SKILL.md): Mitteilungen aus einer Web-App
- [llm-evals](../llm-evals/SKILL.md): prüfen, ob die KI-Funktion gut antwortet

## Quellen

Geprüft am 2027-01-02, teils als gespeicherte Kopie; neue Befunde gehen über die [Lernschleife](../apple-design/SKILL.md#lernschleife) zurück.

- Live-Aktivitäten, Gestaltung und Maße: <https://developer.apple.com/design/human-interface-guidelines/live-activities.md>, Technik und Grenzen: <https://developer.apple.com/documentation/activitykit/displaying-live-data-with-live-activities.md>
- Widgets: <https://developer.apple.com/design/human-interface-guidelines/widgets.md>
- Steuerelemente: <https://developer.apple.com/design/human-interface-guidelines/controls.md>
- Generative KI: <https://developer.apple.com/design/human-interface-guidelines/generative-ai.md>
- App Shortcuts: <https://developer.apple.com/design/human-interface-guidelines/app-shortcuts.md>
- Siri: <https://developer.apple.com/design/human-interface-guidelines/siri.md>
- Haptik: <https://developer.apple.com/design/human-interface-guidelines/playing-haptics.md>
- Einführung: <https://developer.apple.com/design/human-interface-guidelines/onboarding.md>
