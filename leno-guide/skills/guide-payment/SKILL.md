---
name: guide-payment
description: Guide – Sammlung und Reihenfolge der Skills, mit denen eine eigene App Geld einnimmt – Preise durchrechnen, Zahlungen und Abos anbinden, Schlüssel bei der Ersteinrichtung hinterlegen, Nutzungsbedingungen, zahlende Nutzer in der Admin-Sicht. Sagt je Schritt, welcher Skill dran ist, warum jetzt und was man überspringt; die Regeln stehen in den Skills. Verwenden bei „Payment von Anfang bis Ende“, „App monetarisieren“, „Bezahlung einführen, was brauche ich alles“, „Preise und Abo einführen“, oder wenn mehrere dieser Themen auf einmal anstehen. Für ein einzelnes Thema direkt dessen Skill nehmen.
---

# Guide: Geld einnehmen

## Wann

- Eine eigene App oder ein eigener MCP-Server soll erstmals Geld einnehmen.
- Zahlungen laufen schon, aber Preise, Einrichtung, Bedingungen oder Auswertung fehlen.
- Nicht, wenn nur ein Thema offen ist: dann direkt dessen Skill.

## Reihenfolge

Den Skill eines Schritts erst laden, wenn der Schritt dran ist.

| Schritt | Skill | Warum an dieser Stelle | Was der nächste Schritt davon braucht |
| --- | --- | --- | --- |
| 1 | [interactive-calculator](../interactive-calculator/SKILL.md) | Ob Preis und Plan die Kosten tragen, klärt sich billiger am Rechner als nach dem Anbinden. | Pläne und Preise, mit Annahmen |
| 2 | [payment-integration](../payment-integration/SKILL.md) | Muster wählen und anbinden: Davon hängen Schlüssel, Bedingungen und Kennzahlen ab. | Muster, Abo-Status, nötige Schlüssel |
| 3 | [first-run-wizard](../first-run-wizard/SKILL.md) | Erst jetzt ist klar, welche Schlüssel und Webhook-Geheimnisse der Betreiber hinterlegt. | eingerichteter Betrieb |
| 4 | [mcp-public-docs](../mcp-public-docs/SKILL.md) | Die Bedingungen sagen, ob die App kostenlos oder bezahlt ist, die Datenschutzerklärung nennt den Zahlungsanbieter; geschrieben für MCP-Server, die Vorlagen für andere Apps anpassen. | veröffentlichte Seiten |
| 5 | [admin-view](../admin-view/SKILL.md) | Mit den ersten Zahlungen zählen Umsatz, Kündigungen und Zahlungsausfälle. | – |

## Abkürzungen

| Lage | Weglassen |
| --- | --- |
| Preis steht fest und ist durchgerechnet | Schritt 1 |
| Nur du betreibst die App und setzt die Schlüssel beim Deployment | Schritt 3 |
| Bedingungen und Datenschutzerklärung gibt es schon | Schritt 4, aber Anbieter und Daten ergänzen |
| Noch keine zahlenden Nutzer | Schritt 5 zurückstellen |

## Pflichten

Was ohne Ausnahme gilt, steht in der Checkliste, Abschnitte [Z – Zahlungen](../leno-guide/references/checklist.md#z--zahlungen-und-abos), [W – Ersteinrichtung](../leno-guide/references/checklist.md#w--ersteinrichtung-wizard-für-den-ersten-user), [M – Web-App oder MCP-Server](../leno-guide/references/checklist.md#m--eigene-web-app-oder-remote-mcp-server-betreiben-und-einreichen) und [R – Interaktive Rechner](../leno-guide/references/checklist.md#r--interaktive-rechner). Vor dem Livebetrieb die Zeilen mit MUST der zutreffenden Abschnitte durchgehen.

## Lücken

Dazu gibt es hier keinen Skill:

- verbindliche Antworten zu Steuern und Recht; der Agent legt diese Fragen dem Menschen vor;
- Bedingungen für bezahlte Dienste (Widerruf, Kündigung, Zahlung); `mcp-public-docs` deckt sie nicht ab, sie gehören dem Menschen vorgelegt;
- eine öffentliche Preisseite; am nächsten kommt [unslop-design](../unslop-design/SKILL.md) für Produktseiten;
- Käufe über die App-Stores.

## Verwandte Skills

- [guide-agent-connector](../guide-agent-connector/SKILL.md): das Produkt ist ein MCP-Server, der in ein Verzeichnis soll
- [guide-agent-loop](../guide-agent-loop/SKILL.md): bezahlt werden Läufe von Agenten, deren Verbrauch man begrenzen muss
- [unslop-design](../unslop-design/SKILL.md): die Seite, die das Produkt erklärt
- [leno-problem-value](../leno-problem-value/SKILL.md): Nutzen und Zielgruppe klären, bevor ein Preis entsteht
- [guide-sales-marketing](../guide-sales-marketing/SKILL.md): es fehlen Menschen, die das Produkt ausprobieren
