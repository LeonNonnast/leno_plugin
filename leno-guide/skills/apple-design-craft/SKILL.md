---
name: apple-design-craft
description: Technischer Skill – das Handwerk einer nativen Apple-App. Schrift mit Textstilen und Dynamic Type, Farbe und Kontrast, Liquid Glass sparsam, App-Symbol in Ebenen, Bewegung und Ton, Zielgrößen, VoiceOver und weitere Bedienungshilfen mit Apples Zahlen, gestaltete Zustände (leer, lädt, Fehler, offline), Wortlaut und eine Abnahmeliste. Verwenden bei „Liquid Glass“, „Typografie iOS“, „Dynamic Type“, „Kontrast“, „VoiceOver“, „Barrierefreiheit iOS“, „App-Icon“, „Animation“, „Reduce Motion“, „sieht nicht hochwertig aus“, „Feinschliff“, „Design-Review iOS“. Teil des Skill-Sets apple-design.
---

# Handwerk: Schrift, Farbe, Material, Bewegung, Zugang

Teil des Skill-Sets [apple-design](../apple-design/SKILL.md). Vorher das [Learnings-Log](../apple-design/references/learnings.md) und, falls vorhanden, `docs/apple-design.md` im Projekt lesen; danach Erkenntnisse zurückschreiben ([Lernschleife](../apple-design/SKILL.md#lernschleife)).

## Wann

- Der Ablauf steht, jetzt entscheidet die Ausführung.
- Eine App wirkt unfertig, unruhig oder ist mit großer Schrift oder VoiceOver nicht bedienbar.

## Ablauf

1. **Systemkomponenten und semantische Stile** als Grundlage. Jede Abweichung hat einen Grund.
2. **Eigenart an wenigen Stellen:** Akzentfarbe, Bildsprache, ein prägender Moment. Nicht an Leisten und Schaltern.
3. **Alle Zustände** gestalten, mit der größten Schrift beginnen.
4. **Abnahmeliste** unten am Gerät durchgehen, dann [zurückschreiben](../apple-design/SKILL.md#lernschleife).

## Schrift

- **Textstile des Systems** verwenden. Sie tragen Rangfolge und Dynamic Type; eigene Schriften müssen beides und fetten Text selbst unterstützen.
- **Größen auf dem iPhone:** Standard 17 pt, Minimum 11 pt. Dünne Schnitte meiden oder größer setzen.
- **Wenige Schriftfamilien**, Rangfolge über Größe, Stärke und Farbe.
- **Große Schrift ist ein eigenes Layout:** nebeneinander wird untereinander, Zeilen brechen um statt abzuschneiden, Wichtiges bleibt oben, Symbole wachsen mit.

## Farbe und Kontrast

- **Semantische Systemfarben zuerst;** sie passen sich an Dunkelmodus und „Kontrast erhöhen“ an. Eigene Farben brauchen helle und dunkle Varianten, je auch mit erhöhtem Kontrast.
- **Mindestkontrast** (Accessibility Inspector, nach WCAG AA): 4,5:1 bis 17 pt, 3:1 ab 18 pt und für fette Schrift. In hell und dunkel messen.
- **Nie Farbe allein:** zusätzlich Form, Symbol oder Text.
- **Eine Akzentfarbe für Bedienbares** (eigene Regel). Inhalt darf bunt sein, Leisten bleiben dann zurückhaltend.

## Liquid Glass

Das Material der Bedienebene seit iOS 26: Leisten und Knöpfe schweben über dem Inhalt.

- **Geschenkt nehmen:** Standardkomponenten tragen es von selbst. Eigene Hintergründe hinter Leisten, Blättern und Popovers entfernen.
- **Sparsam bei eigenen Elementen,** nur für die wichtigsten; Glas auf Glas vermeiden. Mehrere über `GlassEffectContainer` zusammenfassen.
- **Inhalt bleibt Inhalt:** Karten, Listen und Text nicht aus Glas bauen (eigene Folgerung aus der Trennung in zwei Ebenen).
- **Lesbar beim Scrollen:** eigene Leisten mit `safeAreaBar`, damit der Kanteneffekt des Systems wirkt.
- **Rundungen konzentrisch** zum Behälter (`ConcentricRectangle`) statt fester Radien.
- **Menschen stellen es um:** mit weniger Transparenz, weniger Bewegung und anderem Glas-Aussehen prüfen. iOS 27 bringt laut MacRumors (Sekundärquelle) einen Regler von sehr klar bis getönt.

## App-Symbol

Eine Idee, einfache gefüllte Formen, in Ebenen mit Icon Composer gebaut. Maske, Unschärfe und Glanz setzt das System. In hell, dunkel, klar und getönt ansehen.

## Bewegung und Ton

- **Bewegung erklärt:** woher etwas kommt, wohin es geht, was sich geändert hat. Sie folgt dem Finger und lässt sich unterbrechen (die zweite Hälfte ist unsere Regel).
- **Bild, Ton und [Haptik](../apple-design-system/SKILL.md#haptik) stimmen überein.** Ton ist nie der einzige Hinweis.
- **Häufiges bleibt schnell.** Der besondere Moment gehört an das Ergebnis, nicht vor jeden Schritt (eigene Regel).
- **„Bewegung reduzieren“ beachten:** Überblenden statt Schieben und Zoomen, keine federnden oder wiederholten Bewegungen.

## Zugang für alle

Von Anfang an, nicht am Ende. 2026 gewann eine App genau damit ([Design Awards](../apple-design/references/design-awards.md)).

- **Ziele 44 × 44 pt.** Apples Untergrenze ist 28 × 28 pt; sie ist die Ausnahme, nicht das Maß.
- **Abstand:** etwa 12 pt um Elemente mit Rahmen, 24 pt um solche ohne.
- **Schrift möglichst auf 200 %** oder mehr vergrößerbar.
- **VoiceOver:** Jedes Symbol hat eine Beschriftung, Zusammengehöriges wird gemeinsam gelesen, die Reihenfolge folgt dem Sinn.
- **Jede Geste hat einen sichtbaren Weg.** Keine eigenen Mehrfingergesten für Häufiges.
- **Möglichst nichts verschwindet nach Zeit,** was man lesen oder antippen muss; besser schließt man es selbst.
- **Sprachsteuerung, Schaltersteuerung, Tastatur** kommen durch den Kernablauf.

## Zustände und Wortlaut

| Zustand | Muss leisten |
| --- | --- |
| leer | sagt, was hier entsteht, und bietet den ersten Schritt an |
| lädt | zeigt sofort das Gerüst oder den letzten Stand, kein leerer Bildschirm |
| Fehler | was passiert ist, was erhalten blieb, was jetzt hilft |
| offline | was geht, was wartet; Eingaben gehen nicht verloren |
| erledigt | ruhige Bestätigung, zurück zur Aufgabe |

- **So knapp wie klar:** Knöpfe nennen die Handlung („Rechnung senden“), nicht „OK“.
- **Rückgängig vor Rückfrage,** wo es geht. Gefragt wird bei Unumkehrbarem.

Die Tabelle und die Wortregeln sind unsere Ausführung von Apples Prinzipien Agency, Familiarity und Simplicity.

## Abnahme

- [ ] Kernablauf mit größter Bedienungshilfen-Schrift: nichts Wichtiges abgeschnitten.
- [ ] Kernablauf nur mit VoiceOver, Augen zu.
- [ ] Hell, dunkel, Kontrast erhöht, Transparenz und Bewegung reduziert.
- [ ] Kontrast gemessen, nicht geschätzt.
- [ ] Alle fünf Zustände je Ansicht gesehen.
- [ ] Graustufen: Alles bleibt verständlich.
- [ ] Draußen in der Sonne lesbar, mit einer Hand bedienbar.
- [ ] Flüssig auf dem ältesten unterstützten Gerät.
- [ ] Jede Abweichung vom System hat einen notierten Grund.

## Warnsignale

- Feste Schriftgrößen und Zeilenhöhen im Code.
- Glas auf Karten, Listen und Hintergründen.
- Beim ersten Öffnen ist alles leer, und niemand hat es gestaltet.
- Eine Animation, auf die man wartet.
- Graue Schrift auf grauem Grund, weil es edel aussieht.

## Verwandte Skills

- [apple-design-navigation](../apple-design-navigation/SKILL.md): es hakt am Weg, nicht an der Ausführung
- [apple-design-system](../apple-design-system/SKILL.md): Haptik und Darstellungen außerhalb der App
- [component-spec](../component-spec/SKILL.md): Zustände und Farben je Komponente festhalten
- [brand-identity](../brand-identity/SKILL.md): Schrift, Farbe und Symbol kommen aus einer Marke

## Quellen

Geprüft am 2027-01-02, teils als gespeicherte Kopie; neue Befunde gehen über die [Lernschleife](../apple-design/SKILL.md#lernschleife) zurück.

- Barrierefreiheit mit Zahlen: <https://developer.apple.com/design/human-interface-guidelines/accessibility.md>
- Typografie: <https://developer.apple.com/design/human-interface-guidelines/typography.md>
- Liquid Glass, App-Symbol, Leisten: <https://developer.apple.com/documentation/technologyoverviews/adopting-liquid-glass.md>
- Liquid Glass in iOS 27, Sekundärquelle: <https://www.macrumors.com/2026/06/10/how-liquid-glass-is-changing-in-ios-27/>
- Prinzipien hinter Zuständen und Wortlaut: <https://developer.apple.com/design/human-interface-guidelines/design-principles.md>
