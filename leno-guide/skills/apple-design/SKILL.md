---
name: apple-design
description: Technischer Skill – Einstieg in das Skill-Set für native Apple-Apps (vor allem iPhone), die in Gestaltung und Handwerk ganz oben mitspielen sollen. Regelt Maßstab und Vorgehen – Apples acht Designprinzipien als Prüffragen, Dieter Rams als Gegenprobe, eine Hauptaufgabe, einfach statt leer, was die Apple Design Awards würdigen und was nur erwartet wird, Store-Pflichten mit Folgen für die Gestaltung, Prüfung am echten Gerät und die Lernschleife. Verweist auf apple-design-navigation (Tableiste, Stapel, Deep Links), apple-design-system (Widgets, Live-Aktivitäten, Siri, Haptik, Berechtigungen) und apple-design-craft (Schrift, Farbe, Liquid Glass, Bewegung, Barrierefreiheit). Verwenden bei „iOS-App“, „iPhone-App gestalten“, „Apple-Richtlinien“, „Human Interface Guidelines“, „HIG“, „Apple Design Award“, „Dieter Rams“, „keep it simple“, „fühlt sich nicht nativ an“, oder wenn eine Web-App nach Apples Prinzipien gestaltet werden soll.
---

# Apple-Design: native Apps, die ganz oben mitspielen

## Wann

- Eine native App für iPhone oder andere Apple-Geräte wird entworfen, gebaut oder geprüft, in SwiftUI oder mit einem Framework darüber.
- Ein Entwurf soll gegen Apples Richtlinien geprüft werden.
- Eine Web-App soll nach denselben Prinzipien entstehen: Prinzipien von hier, Bauweise aus [mobile-pwa](../mobile-pwa/SKILL.md#nach-apples-prinzipien).

## Das Skill-Set

| Anlass | Skill |
| --- | --- |
| Bereiche, Tableiste, Stapel, Blätter, Deep Links, Zustand wiederherstellen | [apple-design-navigation](../apple-design-navigation/SKILL.md) |
| Widget, Live-Aktivität, Siri und Kurzbefehle, Haptik, Mitteilungen, Berechtigungen | [apple-design-system](../apple-design-system/SKILL.md) |
| Schrift, Farbe, Liquid Glass, Symbol, Bewegung, Barrierefreiheit, Zustände, Texte | [apple-design-craft](../apple-design-craft/SKILL.md) |
| Was Apple auszeichnet, mit Beispielen | [Design Awards](references/design-awards.md) |
| Maßstab, Vorgehen, Store-Pflichten, Prüfung, Lernen | dieser Skill |

## Ablauf

1. **Erst lesen, was schon gelernt wurde:** das [Learnings-Log](references/learnings.md) und, falls vorhanden, `docs/apple-design.md` im Projekt.
2. **Hauptaufgabe in einem Satz:** Wer will in welcher Lage was erledigen? Was nicht dazu beiträgt, kommt nicht auf den ersten Bildschirm.
3. **Gefühl und Eigenart festlegen:** Was soll man empfinden, und woher aus dem Thema kommt das Aussehen?
4. **Gerüst:** Bereiche, Routen und Zurück, bevor einzelne Ansichten entstehen ([apple-design-navigation](../apple-design-navigation/SKILL.md)).
5. **Kernablauf als Prototyp** aus Systemkomponenten, früh am echten Gerät. Verwerfen gehört dazu.
6. **Systemfunktionen** nur dort, wo sie die Hauptaufgabe verbessern ([apple-design-system](../apple-design-system/SKILL.md)).
7. **Handwerk:** jede Ansicht in allen Zuständen ([apple-design-craft](../apple-design-craft/SKILL.md)).
8. **Prüfen und zurückschreiben** (unten). Ohne das Zurückschreiben ist die Arbeit nicht fertig.

## Maßstab: Apples acht Prinzipien

Apple hat sie am 8. Juni 2026 wieder in die Human Interface Guidelines (HIG) aufgenommen. Die Fragen sind unsere Übersetzung; jede Ansicht muss sie bestehen:

| Prinzip | Prüffrage |
| --- | --- |
| Purpose | Welche Aufgabe dient das, und macht die App sie besser als das Vorhandene? |
| Agency | Kommt man direkt zur Sache, kann Abläufe überspringen und Fehler zurücknehmen? |
| Responsibility | Ist klar, was die App tut, welche Daten sie braucht und warum? |
| Familiarity | Funktioniert es wie in anderen Apps auf dem Gerät, und überall in der App gleich? |
| Flexibility | Geht es auch mit großer Schrift, VoiceOver, Tastatur, Stimme und anderem Bildschirm? |
| Simplicity | Hat jedes Element seinen Platz verdient, und ist die Rangfolge sofort klar? |
| Craft | Stimmen auch Bewegung, Wortlaut, Ton und Randfälle? |
| Delight | Passt das Gefühl zum Thema, ohne die Aufgabe aufzuhalten? |

- **Einfach heißt nicht leer.** Apple schreibt: „Simplicity isn’t minimalism.“ Wichtiges bleibt nah, der Rest fällt weg.
- **Freude ist keine Verzierung.** Sie entsteht aus dem Ganzen, nicht aus einer Animation am Ende.

## Gegenprobe: Dieter Rams

Namen der zehn Thesen nach [Vitsœ](https://www.vitsoe.com/gb/about/good-design); die Fragen sind unsere, keine Wiedergabe der dortigen Erläuterungen (Lizenz CC BY-NC-ND 4.0, deshalb nur verlinken).

| Good design is … | Frage an die App |
| --- | --- |
| innovative | Macht die neue Technik die Hauptaufgabe besser, oder ist sie nur neu? |
| useful (makes a product useful) | Erledigt der erste Bildschirm schon etwas? |
| aesthetic | Ist es ein System aus Schrift, Farbe und Bewegung? |
| understandable (makes a product understandable) | Geht es ohne Anleitung? |
| unobtrusive | Steht der Inhalt vorn und treten die Bedienelemente zurück? |
| honest | Keine Tricks: Sind Preis, Erlaubnis und Grenzen der KI klar benannt? |
| long-lasting | Trägt es ohne den Effekt des Jahres? |
| thorough down to the last detail | Sind leer, lädt, Fehler, offline und große Schrift gestaltet? |
| environmentally-friendly | Schont es Akku, Daten und Speicher, läuft es auf älteren Geräten? |
| as little design as possible | Was kann noch weg, bevor die Aufgabe leidet? |

**Grenze:** Rams hilft bei Struktur und Verzicht. Mehrere Preisträger sind bewusst laut und verspielt. Neutral allein hebt keine App heraus; die Eigenart kommt aus dem Thema (eigene Ableitung aus den [Design Awards](references/design-awards.md)).

## Was heraushebt und was erwartet wird

Eigene Auswertung der Begründungen von 2025 und 2026, kein Kriterienkatalog von Apple:

| Erwartet: fehlt es, fällt man durch | Hebt heraus |
| --- | --- |
| Navigation nach Plattformregel, Deep Links, Zurück | eine Aufgabe, tiefer gelöst als bei anderen |
| Datenschutz, ehrliche Berechtigungen | Schwieriges, das sich einfach anfühlt |
| Dynamic Type, VoiceOver, Kontrast, Dunkelmodus | Barrierefreiheit, die das Produkt prägt |
| schnell, stabil, alle Zustände | eigene, zum Thema passende Bildsprache |
| Systemkomponenten in aktueller Form | Systemtechnik genau im richtigen Moment |

Deep Links nennt Apple in keiner der ausgewerteten Begründungen. Sie sind trotzdem Pflicht: Widgets, Live-Aktivitäten und Mitteilungen taugen nur, wenn sie an der richtigen Stelle öffnen.

## Store-Pflichten, die die Gestaltung betreffen

Auszug aus den App Review Guidelines, vor der Einreichung dort vollständig lesen:

- **4.2:** mehr als eine verpackte Website. Eine PWA in einer Hülle genügt nicht.
- **5.1.1(v):** ohne nennenswerte Kontofunktionen keine Anmeldung verlangen. Wer Konten anlegen lässt, bietet das Löschen in der App an.
- **5.1.2(i):** Vor der Weitergabe persönlicher Daten an Dritte, ausdrücklich auch an KI-Anbieter, offenlegen und Zustimmung einholen.
- **5.1.1:** Datenschutzerklärung in der App leicht erreichbar, Zustimmung widerrufbar, nur nötige Zugriffe; zu keiner Erlaubnis drängen und ohne Zugriff, wo möglich, einen anderen Weg anbieten.
- **4.8:** Mit Anmeldung über Google, Facebook und Ähnliche für das Hauptkonto auch einen gleichwertigen, datensparsamen Dienst anbieten (Ausnahmen dort).
- **4.5.4:** Mitteilungen nie zur Voraussetzung machen und nichts Vertrauliches darin senden; Werbung nur nach ausdrücklicher Zustimmung und abschaltbar.

**Fristen:** Uploads brauchen seit 28. April 2026 Xcode 26 und ein iOS-26-SDK, ab April 2027 das iOS-27-SDK mit Mindestziel iOS 15 (Tag nicht genannt). Vor dem Planen nachsehen. Zwei Folgen des iOS-27-SDK, unabhängig vom Mindestziel:

- **Das neue Aussehen lässt sich nicht mehr abwählen:** Das System ignoriert `UIDesignRequiresCompatibility`.
- **UIKit-Apps ohne Scene-Lebenszyklus starten nicht.** Apple schreibt „next major release following iOS 26“. Auch Apps aus einem Framework wie React Native darauf prüfen: Steht `UIApplicationSceneManifest` in der `Info.plist`, oder liefert der App-Delegate die Konfiguration?

Nach einer Ablehnung gilt [review-feedback.md](../leno-guide/references/review-feedback.md).

## Mit React Native oder ähnlichem

Die Regeln bleiben gleich. Tableiste, Blätter, Menüs und Schalter als Komponenten des Systems einbinden, nicht nachzeichnen: Nur sie übernehmen Aussehen und Bedienungshilfen von selbst. Live-Aktivitäten brauchen eine Widget-Erweiterung mit SwiftUI.

## Prüfen

| Stufe | Findet | Findet nicht |
| --- | --- | --- |
| Entwurf gegen HIG | falsche Bausteine, fehlende Zustände | Bedienung, Tempo |
| Simulator, Accessibility Inspector | Layout, große Schrift, Kontrast, Beschriftung | Haptik, echte Lesbarkeit, Always-On |
| Echtes iPhone | alles Übrige | – |

- Am Gerät mindestens: größte Schrift, VoiceOver durch den Kernablauf, hell, dunkel, Einhandbedienung, schlechtes Netz, jeder Deep Link kalt und warm.
- **Fünf fremde Personen** erledigen die Hauptaufgabe ohne Hilfe (eigene Empfehlung). Zusehen, nicht erklären.
- **Selbsteinschätzung** je Kategorie der [Design Awards](references/design-awards.md#kategorien): ein Satz mit Beleg oder „nicht unser Feld“. Eine Kategorie, in der die App wirklich stark ist, zählt mehr als sechs halbe. Was nur im Entwurf oder Simulator geprüft ist, heißt im Bericht auch so.

## Lernschleife

1. **Festhalten**, mit den Worten der Person, Gerät und iOS-Version.
2. **Ursache suchen** und im Projekt in `docs/apple-design.md` eintragen ([Vorlage](references/project-log.md)).
3. **Verallgemeinern**, ohne Namen, Kunden oder Code aus dem Projekt.
4. **Ins Skill-Set zurückgeben**, auf demselben Weg wie bei [mobile-pwa](../mobile-pwa/SKILL.md#lernschleife), Schritte 5 und 6, mit dem [Learnings-Log](references/learnings.md) dieses Sets. Im Repo des Plugins Regel und Log im selben Intent ändern; aus anderen Projekten nur vorschlagen.
5. **Jährlich nach der WWDC** (Juni) HIG-Änderungen, neue Preisträger und SDK-Fristen nachlesen; Überholtes im Log kennzeichnen.

## Warnsignale

- Die Hauptaufgabe braucht ein „und“.
- Eine Funktion ist da, weil Apple sie gerade vorgestellt hat.
- „Minimalistisch“ heißt: Beschriftungen fehlen, Wichtiges steckt in einem Menü.
- Selbst gezeichnete Leisten und Schalter, die fast wie die des Systems aussehen.
- Barrierefreiheit steht als letzter Punkt auf der Liste.
- Jemand verspricht einen Award: Wie Apple auswählt, ist nicht veröffentlicht.

## Verwandte Skills

- [mobile-pwa](../mobile-pwa/SKILL.md): dieselben Prinzipien in einer Web-App, oder die Frage, ob eine genügt
- [brand-identity](../brand-identity/SKILL.md): die Eigenart der App aus einer Marke ableiten
- [leno-ideate](../leno-ideate/SKILL.md): Lösungen vergleichen, bevor eine Ansicht entsteht
- [guide-mobile-dev](../guide-mobile-dev/SKILL.md): zwischen Web-App und nativer App wählen und die Schritte ordnen
- [guide-design-awards](../guide-design-awards/SKILL.md): ein Produkt auf das Niveau eines Design-Awards bringen

## Quellen

Geprüft am 2027-01-02. Apples Seiten wurden über einen Abrufdienst gelesen, teils als gespeicherte Kopie von November 2026 bis Januar 2027; vor wörtlichem Zitieren am Original prüfen.

- Designprinzipien: <https://developer.apple.com/design/human-interface-guidelines/design-principles.md>
- App Review Guidelines: <https://developer.apple.com/app-store/review/guidelines/>
- SDK-Pflichten: <https://developer.apple.com/news/upcoming-requirements/?id=04282026a>, <https://developer.apple.com/app-store/submissions/>
- `UIDesignRequiresCompatibility`: <https://developer.apple.com/documentation/bundleresources/information-property-list/uidesignrequirescompatibility.md>; dass das verwendete SDK zählt, nicht das Mindestziel, stellt ein Apple-Ingenieur im Forum klar: <https://developer.apple.com/forums/thread/832543>
- Scene-Lebenszyklus: <https://developer.apple.com/documentation/technotes/tn3187-migrating-to-the-uikit-scene-based-life-cycle.md>
- Dieter Rams, zehn Thesen: <https://www.vitsoe.com/gb/about/good-design>
- Design Awards: Quellen in [design-awards.md](references/design-awards.md#quellen)
