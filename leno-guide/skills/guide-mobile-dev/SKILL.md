---
name: guide-mobile-dev
description: Guide – Sammlung und Reihenfolge der Skills, mit denen eine eigene App fürs Handy entsteht, als Web-App (mobile PWA) oder nativ für Apple-Geräte – Wahl des Wegs, Grundgerüst, Ebenen, Gesten, Bildschirmtastatur, Benachrichtigungen, Chat, Komponenten, Deep Links, Systemfunktionen und Handwerk. Sagt je Schritt, welcher Skill dran ist, warum jetzt und was man überspringt; die Regeln stehen in den Skills. Verwenden bei „Mobile Dev“, „mobile App bauen“, „App fürs Handy von Anfang bis Ende“, „Web-App aufs Handy bringen“, „PWA oder native App“, „iPhone-App von Anfang bis Ende“, oder wenn mehrere dieser Themen auf einmal anstehen. Für ein einzelnes Thema direkt dessen Skill nehmen. Nicht für native Android-Apps.
---

# Guide: App fürs Handy

## Wann

- Eine eigene Web-App soll am Handy gut bedienbar und installierbar werden, oder eine native App für iPhone und Co. entsteht.
- Offen ist, welcher der beiden Wege passt.
- Am Handy hakt es an mehreren Stellen gleichzeitig, und unklar ist, womit man anfängt.
- Nicht, wenn nur ein Thema offen ist: dann direkt dessen Skill.

## Reihenfolge

Den Skill eines Schritts erst laden, wenn der Schritt dran ist.

**Zuerst den Weg wählen:**

- **Web-App (Schritte 1 bis 7)**, solange nichts zum Kern der Idee gehört, was [nur die native App kann](../mobile-pwa/SKILL.md#nach-apples-prinzipien).
- **Nativ für Apple (Schritte 8 bis 11)**, wenn doch. Die Web-App zu verpacken ist kein dritter Weg ([Store-Pflichten](../apple-design/SKILL.md#store-pflichten-die-die-gestaltung-betreffen)).
- **Beides geplant:** mit Schritt 8 beginnen, damit sich beide Fassungen gleich bedienen, dann die Web-App, dann ab Schritt 9 weiter.

### Web-App

| Schritt | Skill | Warum an dieser Stelle | Was der nächste Schritt davon braucht |
| --- | --- | --- | --- |
| 1 | [mobile-pwa](../mobile-pwa/SKILL.md) | Einstieg ins Set: Learnings, Grundgerüst und Navigation stehen fest, bevor einzelne Ansichten entstehen. | Navigation, Seiten, Prüfplan am Gerät |
| 2 | [mobile-pwa-layers](../mobile-pwa-layers/SKILL.md) | Gesten, Tastatur und Meldungen setzen voraus, dass Leisten, Menüs und Dialoge geordnet sind. | feste Stufen der Ebenen |
| 3 | [mobile-pwa-keyboard](../mobile-pwa-keyboard/SKILL.md) | Formulare und Eingaben brauchen die geordneten Leisten aus Schritt 2. | Eingaben, die sichtbar bleiben |
| 4 | [mobile-pwa-gestures](../mobile-pwa-gestures/SKILL.md) | Gesten sind Abkürzungen für Aktionen, die es sichtbar schon gibt. | bedienbare Ansichten |
| 5 | [component-spec](../component-spec/SKILL.md) | Was sich bewährt hat und mehrfach vorkommt, mit Zuständen und Screenreader festhalten. | wiederverwendbare Komponenten |
| 6 | [chat-voice-patterns](../chat-voice-patterns/SKILL.md) | Ein Chat nutzt Ebenen, Tastatur und Gesten zugleich; Diktat und Anruf kommen dazu. | fertiger Ablauf im Chat |
| 7 | [mobile-pwa-push](../mobile-pwa-push/SKILL.md) | Benachrichtigungen lohnen sich erst, wenn es etwas gibt, zu dem man zurückkehrt. | – |

### Native Apple-App

| Schritt | Skill | Warum an dieser Stelle | Was der nächste Schritt davon braucht |
| --- | --- | --- | --- |
| 8 | [apple-design](../apple-design/SKILL.md) | Einstieg ins Set: Learnings, Hauptaufgabe, Maßstab und Store-Pflichten stehen fest, bevor etwas gezeichnet wird. | Hauptaufgabe in einem Satz, Eigenart |
| 9 | [apple-design-navigation](../apple-design-navigation/SKILL.md) | Bereiche und Routen tragen alles Weitere; Widgets und Mitteilungen brauchen ein Ziel, das sie öffnen. | Gerüst und Routentabelle |
| 10 | [apple-design-system](../apple-design-system/SKILL.md) | Erst mit laufendem Kernablauf zeigt sich, welche Systemfunktion ihn verbessert. | ausgewählte Funktionen mit Ziel |
| 11 | [apple-design-craft](../apple-design-craft/SKILL.md) | Feinschliff und Abnahme gelten für alle Ansichten, auch die außerhalb der App. | – |

Mehrfach verwendete Komponenten und ein Chat kommen auch nativ vor: Schritte 5 und 6 dann zwischen 9 und 10 einschieben.

## Abkürzungen

| Lage | Weglassen |
| --- | --- |
| Nur Web-App | Schritte 8 bis 11 |
| Nur native App | Schritte 1 bis 4 und 7 |
| Keine Texteingabe | Schritt 3 |
| Kein Wischen und kein langes Drücken | Schritt 4 |
| Einmalige Oberfläche ohne Wiederverwendung | Schritt 5 |
| Kein Chat und keine Sprache | Schritt 6 |
| Kein Anlass, jemanden zurückzuholen | Schritt 7 |

## Pflichten

Was ohne Ausnahme gilt, steht in der Checkliste, Abschnitte [N – Native Apple-App](../leno-guide/references/checklist.md#n--native-apple-app), [P – Mobile PWA](../leno-guide/references/checklist.md#p--mobile-pwa-web-app-die-sich-am-handy-wie-eine-app-bedient), [D – Komponenten-Spezifikation](../leno-guide/references/checklist.md#d--komponenten-spezifikation) und [C – Chat und Sprache](../leno-guide/references/checklist.md#c--chat-und-sprache-mit-ki-personen). Nach jedem Schritt die Lernschleife des Wegs gehen: [Web-App](../mobile-pwa/SKILL.md#lernschleife) oder [nativ](../apple-design/SKILL.md#lernschleife).

## Lücken

Dazu gibt es hier keinen Skill:

- native Apps für Android;
- die Einreichung in den Stores selbst (Signieren, Testverteilung, Store-Seite); zum App Store gibt es nur die Pflichten, die die Gestaltung betreffen;
- Arbeiten ohne Netz mit Abgleich der Daten.

## Verwandte Skills

- [unslop-design](../unslop-design/SKILL.md): eine Landing- oder Produktseite statt einer App
- [guide-design-awards](../guide-design-awards/SKILL.md): die App soll gestalterisch herausragen
- [guide-agent-loop](../guide-agent-loop/SKILL.md): hinter der App arbeitet ein Agent
- [guide-payment](../guide-payment/SKILL.md): die App soll Geld einnehmen
- [guide-sales-marketing](../guide-sales-marketing/SKILL.md): die App ist fertig, aber kaum jemand kennt sie
