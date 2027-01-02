---
name: guide-mobile-dev
description: Guide – Sammlung und Reihenfolge der Skills, mit denen eine eigene Web-App am Handy so bedienbar wird wie eine App (mobile PWA) – Grundgerüst, Ebenen, Gesten, Bildschirmtastatur, Benachrichtigungen, Chat und Komponenten. Sagt je Schritt, welcher Skill dran ist, warum jetzt und was man überspringt; die Regeln stehen in den Skills. Verwenden bei „Mobile Dev“, „mobile App bauen“, „App fürs Handy von Anfang bis Ende“, „Web-App aufs Handy bringen“, oder wenn mehrere dieser Themen auf einmal anstehen. Für ein einzelnes Thema direkt dessen Skill nehmen. Nicht für native Apps.
---

# Guide: Web-App fürs Handy

## Wann

- Eine eigene Web-App soll am Handy gut bedienbar und installierbar werden.
- Am Handy hakt es an mehreren Stellen gleichzeitig, und unklar ist, womit man anfängt.
- Nicht, wenn nur ein Thema offen ist: dann direkt dessen Skill.

## Reihenfolge

Den Skill eines Schritts erst laden, wenn der Schritt dran ist.

| Schritt | Skill | Warum an dieser Stelle | Was der nächste Schritt davon braucht |
| --- | --- | --- | --- |
| 1 | [mobile-pwa](../mobile-pwa/SKILL.md) | Einstieg ins Set: Learnings, Grundgerüst und Navigation stehen fest, bevor einzelne Ansichten entstehen. | Navigation, Seiten, Prüfplan am Gerät |
| 2 | [mobile-pwa-layers](../mobile-pwa-layers/SKILL.md) | Gesten, Tastatur und Meldungen setzen voraus, dass Leisten, Menüs und Dialoge geordnet sind. | feste Stufen der Ebenen |
| 3 | [mobile-pwa-keyboard](../mobile-pwa-keyboard/SKILL.md) | Formulare und Eingaben brauchen die geordneten Leisten aus Schritt 2. | Eingaben, die sichtbar bleiben |
| 4 | [mobile-pwa-gestures](../mobile-pwa-gestures/SKILL.md) | Gesten sind Abkürzungen für Aktionen, die es sichtbar schon gibt. | bedienbare Ansichten |
| 5 | [component-spec](../component-spec/SKILL.md) | Was sich bewährt hat und mehrfach vorkommt, mit Zuständen und Screenreader festhalten. | wiederverwendbare Komponenten |
| 6 | [chat-voice-patterns](../chat-voice-patterns/SKILL.md) | Ein Chat nutzt Ebenen, Tastatur und Gesten zugleich; Diktat und Anruf kommen dazu. | fertiger Ablauf im Chat |
| 7 | [mobile-pwa-push](../mobile-pwa-push/SKILL.md) | Benachrichtigungen lohnen sich erst, wenn es etwas gibt, zu dem man zurückkehrt. | – |

## Abkürzungen

| Lage | Weglassen |
| --- | --- |
| Keine Texteingabe | Schritt 3 |
| Kein Wischen und kein langes Drücken | Schritt 4 |
| Einmalige Oberfläche ohne Wiederverwendung | Schritt 5 |
| Kein Chat und keine Sprache | Schritt 6 |
| Kein Anlass, jemanden zurückzuholen | Schritt 7 |

## Pflichten

Was ohne Ausnahme gilt, steht in der Checkliste, Abschnitte [P – Mobile PWA](../leno-guide/references/checklist.md#p--mobile-pwa-web-app-die-sich-am-handy-wie-eine-app-bedient), [D – Komponenten-Spezifikation](../leno-guide/references/checklist.md#d--komponenten-spezifikation) und [C – Chat und Sprache](../leno-guide/references/checklist.md#c--chat-und-sprache-mit-ki-personen). Nach jedem Schritt die Lernschleife aus [mobile-pwa](../mobile-pwa/SKILL.md) gehen.

## Lücken

Dazu gibt es hier keinen Skill:

- native Apps für iOS und Android und ihre Veröffentlichung in den Stores;
- Arbeiten ohne Netz mit Abgleich der Daten.

## Verwandte Skills

- [unslop-design](../unslop-design/SKILL.md): eine Landing- oder Produktseite statt einer App
- [guide-design-awards](../guide-design-awards/SKILL.md): die App soll gestalterisch herausragen
- [guide-agent-loop](../guide-agent-loop/SKILL.md): hinter der App arbeitet ein Agent
- [guide-payment](../guide-payment/SKILL.md): die App soll Geld einnehmen
