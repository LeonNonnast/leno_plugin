---
name: guide-agent-connector
description: Guide – Sammlung und Reihenfolge der Skills, mit denen ein eigener Remote-MCP-Server als Connector für eine Agentenschleife (Agent Loop) entsteht und bis ins Verzeichnis kommt – Live-Stand, Ersteinrichtung, Zahlungen, Admin-Sicht, Widgets, öffentliche Seiten, Einreichung bei Claude und Alexa+. Sagt je Schritt, welcher Skill dran ist, warum jetzt und was man überspringt; die Regeln stehen in den Skills. Verwenden bei „Connector für Agent Loop“, „MCP-Server veröffentlichen“, „MCP-Server von Anfang bis Ende“, „was fehlt noch bis zum Listing“, „Connector live bringen“, oder wenn mehrere dieser Themen auf einmal anstehen. Für ein einzelnes Thema direkt dessen Skill nehmen.
---

# Guide: Connector für Agenten, vom MCP-Server bis zum Listing

## Wann

- Ein eigener Remote-MCP-Server gibt Agenten Werkzeuge und Daten, im eigenen Agent Loop oder in fremden Clients wie Claude. Er läuft oder entsteht gerade und soll von anderen genutzt werden, mit oder ohne Eintrag in einem Verzeichnis.
- Mehrere Themen stehen an, und die Reihenfolge ist unklar.
- Nicht, wenn nur ein Thema offen ist: dann direkt dessen Skill.

## Reihenfolge

Den Skill eines Schritts erst laden, wenn der Schritt dran ist.

| Schritt | Skill | Warum an dieser Stelle | Was der nächste Schritt davon braucht |
| --- | --- | --- | --- |
| 1 | [healthz-live-commit](../healthz-live-commit/SKILL.md) | Alle weiteren Schritte prüfen am laufenden Server; dafür muss erkennbar sein, welcher Stand läuft. | Endpunkt mit Version und Commit |
| 2 | [first-run-wizard](../first-run-wizard/SKILL.md) | Der Betreiber und die externen Schlüssel stehen fest, bevor Admin-Sicht und Zahlungen darauf aufbauen. | bestimmter Betreiber, hinterlegte Schlüssel |
| 3 | [payment-integration](../payment-integration/SKILL.md) | Was bezahlt wird, bestimmt Zugang, Nutzungsbedingungen und Angaben bei der Einreichung. | Muster, Pläne und Zugangsregel |
| 4 | [admin-view](../admin-view/SKILL.md) | Vor den ersten fremden Nutzern steht fest, welche Fragen der Betreiber beantworten will. | erhobene Daten, für die Datenschutzerklärung |
| 5 | [claude-widgets](../claude-widgets/SKILL.md) | Widgets brauchen passende Lese-Tools; die Tools sollen stehen, bevor Doku und Einreichung sie beschreiben. | endgültige Liste der Tools |
| 6 | [mcp-public-docs](../mcp-public-docs/SKILL.md) | Die Verzeichnisse verlinken diese Seiten; Tools, Daten und ob es etwas kostet stehen jetzt fest. | öffentliche URLs der Seiten |
| 7 | [claude-connector-listing](../claude-connector-listing/SKILL.md) | Einreichen kommt zuletzt, weil das Review Server, Tools und Seiten zusammen prüft. | Befunde aus dem Review, auch für Schritt 8 |
| 8 | [alexa-plus-mcp](../alexa-plus-mcp/SKILL.md) | Zweites Verzeichnis mit eigenen Anforderungen an Anmeldung und Antwortzeit. | – |

## Abkürzungen

| Lage | Weglassen |
| --- | --- |
| Server nur für dich oder dein Team, kein Verzeichnis | Schritte 5 bis 8 nach Bedarf |
| Keine Einrichtung außer den Werten zum Starten | Schritt 2 |
| Kostenlos und ohne Abo | Schritt 3 |
| Kein Nutzen auf einen Blick | Schritt 5 |
| Nur ein Verzeichnis | Schritt 7 oder 8 |
| Alexa+ ist ein Ziel, auch neben Claude | Schritt 8 vor dem Festlegen der Anmeldung lesen |

## Pflichten

Was ohne Ausnahme gilt, steht in der Checkliste, Abschnitte [M – Web-App oder MCP-Server](../leno-guide/references/checklist.md#m--eigene-web-app-oder-remote-mcp-server-betreiben-und-einreichen), [W – Ersteinrichtung](../leno-guide/references/checklist.md#w--ersteinrichtung-wizard-für-den-ersten-user) und [Z – Zahlungen](../leno-guide/references/checklist.md#z--zahlungen-und-abos). Vor Schritt 7 die Zeilen mit MUST der zutreffenden Abschnitte durchgehen. Befunde aus dem Review gehen nach [review-feedback.md](../leno-guide/references/review-feedback.md) in die Skills zurück.

## Lücken

Dazu gibt es hier keinen Skill:

- den Server selbst bauen: Schnitt der Tools, Anmeldung mit OAuth von Grund auf;
- die Einreichung bei ChatGPT; nur die Anforderungen an die öffentlichen Seiten stehen in [mcp-public-docs](../mcp-public-docs/SKILL.md).

## Verwandte Skills

- [guide-agent-loop](../guide-agent-loop/SKILL.md): die Schleife selbst bauen, die den Connector nutzt
- [guide-payment](../guide-payment/SKILL.md): Schritt 3 ausführlich, von den Preisen bis zur Auswertung
- [clean-code](../clean-code/SKILL.md): den Server umbauen, ohne sein Verhalten zu ändern
- [leno-guide](../leno-guide/SKILL.md): Nutzen, Kern und kleinsten Stand klären, bevor gebaut wird
- [guide-sales-marketing](../guide-sales-marketing/SKILL.md): der Connector ist gelistet, aber kaum bekannt
