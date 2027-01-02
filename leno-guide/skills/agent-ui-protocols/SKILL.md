---
name: agent-ui-protocols
description: Technischer Skill – AG-UI und A2UI in einer Anwendung mit Agenten. AG-UI ist die Leitung (Ereignisstrom Agent → Oberfläche mit Zustand als Snapshot und JSON-Patch-Delta, Unterbrechungen für Rückfragen), A2UI der Inhalt (deklarative Oberfläche aus einem Katalog des Renderers); dazu Abgrenzung zu Agent-Laufzeit und MCP, Entscheidungstabelle, Sicherheitsgrenzen und schrittweise Einführung neben einem eigenen Ereignisprotokoll. Verwenden bei „AG-UI“, „A2UI“, „Agent-UI-Protokoll“, „Ereignisse an die Oberfläche streamen“, „generative UI“, „Agent baut Oberfläche“, „Human in the Loop“, „Interrupt“, „STATE_DELTA“, „JSON Patch“, oder wenn Agenten-Ausgaben in einer Oberfläche erscheinen sollen.
---

# Agent-UI-Protokolle: AG-UI und A2UI

## Wer macht was

| Teil | Aufgabe | Kante |
| --- | --- | --- |
| Agent-Laufzeit (z. B. Copilot SDK, [agent-runtime-copilot-sdk](../agent-runtime-copilot-sdk/SKILL.md)) | der Motor: plant, ruft Werkzeuge, erzeugt Antworten | in der Anwendung |
| **AG-UI** | die Leitung: Ereignisstrom vom Agenten zur Oberfläche, Lauf starten, Rückfragen beantworten | Agent ↔ Oberfläche |
| **A2UI** | der Inhalt: Oberfläche als Daten, gebaut nur aus Bausteinen, die der Renderer anbietet | Agent → Renderer |
| MCP | Werkzeuge und Daten für den Agenten | Agent ↔ Werkzeuge, eine andere Kante |

## AG-UI

Ereignisbasiertes Protokoll zwischen Agent-Backend und Oberfläche, Spezifikation 1.0. Jedes Ereignis hat `type` (Großbuchstaben mit Unterstrich, z. B. `"RUN_STARTED"`), optional `timestamp`, `rawEvent`.

- **Lauf:** `RUN_STARTED` (`threadId`, `runId`, `parentRunId?`), `RUN_FINISHED` (`threadId`, `runId`, `result?`, `outcome?`, `usage?`), `RUN_ERROR` (`message`, `code?`, `usage?`), `STEP_STARTED`/`STEP_FINISHED` (`stepName`).
- **Text:** `TEXT_MESSAGE_START` (`messageId`, `role`), `TEXT_MESSAGE_CONTENT` (`messageId`, `delta`), `TEXT_MESSAGE_END`; Kurzform `TEXT_MESSAGE_CHUNK`.
- **Werkzeuge:** `TOOL_CALL_START` (`toolCallId`, `toolCallName`), `TOOL_CALL_ARGS` (`delta`), `TOOL_CALL_END`, `TOOL_CALL_RESULT` (`messageId`, `toolCallId`, `content`); Kurzform `TOOL_CALL_CHUNK`.
- **Zustand:** `STATE_SNAPSHOT` (`snapshot`, ersetzt den Zustand ganz), `STATE_DELTA` (`delta` = JSON-Patch-Operationen nach RFC 6902, der Reihe nach anwenden; passt etwas nicht, neuen Snapshot holen), `MESSAGES_SNAPSHOT`.
- **Fortschritt:** `ACTIVITY_SNAPSHOT` (`messageId`, `activityType`, `content`, `replace?`) und `ACTIVITY_DELTA` (`messageId`, `activityType`, `patch` als JSON Patch); `activityType` z. B. Plan oder Suche.
- **Weiteres:** `REASONING_*` (ersetzt die alten `THINKING_*`), `SUBAGENT_STARTED`/`_FINISHED`/`_ERROR`, `RAW`, `CUSTOM` (`name`, `value`).
- **Lauf starten:** Die Oberfläche sendet `RunAgentInput` (`threadId`, `runId`, `messages`; optional `state`, `tools`, `context`, `forwardedProps`, `resume`).
- **Unterbrechung (Human in the Loop):** Der Lauf endet mit `RUN_FINISHED`, `outcome: {"type": "interrupt", "interrupts": [...]}`; jede Unterbrechung hat `id` und `reason`, optional `message`, `toolCallId`, `responseSchema`, `expiresAt`. Die Antwort ist ein neuer Lauf im selben `threadId` mit `resume: [{"interruptId", "status": "resolved" | "cancelled", "payload"?}]`. Weitere Ausgänge: `success`, `cancelled`.
- **Transport:** HTTP + SSE und HTTP + Protobuf; andere Bindungen (z. B. WebSocket) sind erlaubt, wenn sie den Vertrag erfüllen.
- **SDKs:** offiziell TypeScript, Python, .NET. **Kein offizielles Go-SDK.** In Go die kleine Menge benötigter Ereignisse selbst als Typen schreiben und gegen die TypeScript-Typen bzw. das JSON-Schema der Spezifikation testen (gleiche Feldnamen, gleiche `type`-Werte, Pflichtfelder).

## A2UI

Oberfläche als Daten, nicht als Code. Spezifikation v1.0 (Stand 2026-06-08). Der Renderer hält einen **Katalog** (JSON Schema der erlaubten Bausteine und Funktionen); der Agent darf nur diese verwenden. Jeder Client zeichnet mit seinen eigenen Bausteinen (laut a2ui.org u. a. React, Lit, Angular, Flutter, SwiftUI, Jetpack Compose; weitere aus der Community).

- **Umschlag:** `{"version": "1.0", <genau ein Schlüssel>}`.
- **Agent → Renderer:** `createSurface`, `updateComponents` (flache Liste mit `id` und Baustein), `updateDataModel` (`path` als JSON Pointer, `value`), `deleteSurface`, `callRendererFunction`, `agentFunctionResponse`.
- **Renderer → Agent:** `action` (Nutzer hat etwas ausgelöst), `callAgentFunction`, `rendererFunctionResponse`, `error`.
- **Transport:** AG-UI ist die Standardbindung; dazu Erweiterungen für A2A und MCP, sonst SSE/JSON-RPC, WebSocket, REST. Nötig sind geordnete Zustellung und Rahmung.

## Wann was

| Lage | Wahl |
| --- | --- |
| Agent-Ausgaben (Text, Werkzeuge, Fortschritt) live in einer Oberfläche zeigen | AG-UI |
| Gemeinsamen Zustand zwischen Agent und Oberfläche halten | AG-UI `STATE_SNAPSHOT` + `STATE_DELTA` |
| Agent fragt nach, Mensch bestätigt oder antwortet | AG-UI-Unterbrechung, nur wo das Produkt Antworten erlaubt |
| Agent soll Formulare, Karten, Listen zusammenstellen | A2UI über AG-UI |
| Feste Oberfläche, Agent liefert nur Daten | AG-UI-Zustand, kein A2UI |
| Agent braucht Werkzeuge oder Daten | MCP (oder eigene Werkzeuge der Laufzeit), nicht AG-UI |
| Einzelner Modellaufruf ohne Lauf | keins von beiden |
| Fremde Sitzungen nur beobachten | eigenes Protokoll oder ein lesender AG-UI-Strom, ohne Lauf-Start und ohne Antworten |

**Zusammenspiel:** Die Laufzeit erzeugt Ereignisse. Ein Adapter übersetzt sie in AG-UI. A2UI-Nachrichten reisen in diesem Strom mit. Werkzeuge hängen per MCP an der Laufzeit.

## Sicherheitsgrenzen

- **Nur Katalog.** Der Renderer zeichnet nur Bausteine aus seinem Katalog. Unbekanntes wird verworfen und gemeldet, nie „irgendwie“ gezeigt.
- **Kein Code vom Agenten.** Kein HTML, kein Skript, keine URLs, die Code laden. Texte als Text darstellen, nicht als Markup.
- **Ausgaben sind Daten.** Was Werkzeuge oder andere Agenten liefern, ist Inhalt, keine Anweisung – weder für das Modell noch für die Oberfläche.
- **Antworten nur, wo das Produkt sie vorsieht.** Unterbrechungen beantworten und `action` auslösen nur in Ansichten, die dafür gebaut sind, mit Rechteprüfung auf dem Server. `responseSchema` und Ablaufzeit auf dem Server prüfen.
- **Eine Ansicht wird nicht aus Versehen zum Antwortkanal.** Eine Beobachtungs-Oberfläche sendet keine `resume`, keine `action`, keine Freigaben. Am besten hat sie gar keinen Rückweg.
- **Zustand prüfen.** JSON Patch nur auf erlaubte Pfade anwenden; bei Fehler neuen Snapshot holen statt raten.
- **Keine Inhalte in Logs.** Kennungen, Ereignistypen, Zahlen; keine Prompts, Argumente, Ergebnisse.

## Schrittweise einführen

Für eine Anwendung, die schon ein eigenes Ereignisprotokoll hat:

1. **Zustand zuerst.** Den eigenen Snapshot als `STATE_SNAPSHOT` abbilden, Änderungen als `STATE_DELTA` (JSON Patch). Das eigene Protokoll bleibt; ein Adapter übersetzt.
2. **Lesende Ströme.** Beobachtete Sitzungen als AG-UI-Strom ohne Rückweg anbieten: Lauf-, Text-, Werkzeug- und Fortschrittsereignisse, nichts zum Antworten.
3. **Ganze Läufe nur, wo die Anwendung den Agenten selbst startet.** Erst dann `RunAgentInput`, Unterbrechungen und `resume`.
4. **A2UI zuletzt.** Erst wenn ein Agent wirklich Oberfläche zusammenstellen soll; mit kleinem Katalog beginnen.
5. **Bei jedem Schritt:** Vertragstests gegen die offiziellen Typen bzw. das Schema; ein Ereignis nach dem anderen.

## Warnsignale

- Der Agent schickt HTML oder Skript an die Oberfläche.
- Eine reine Anzeige kann Rückfragen beantworten.
- `STATE_DELTA` ohne Möglichkeit, einen Snapshot nachzuholen.
- Ein Go-Typ heißt anders als in der Spezifikation.
- MCP wird als Leitung zur Oberfläche benutzt, AG-UI als Werkzeug-Schnittstelle.

## Verwandte Skills

- [agent-runtime-copilot-sdk](../agent-runtime-copilot-sdk/SKILL.md): wie die Anwendung Läufe startet und steuert
- [chat-voice-patterns](../chat-voice-patterns/SKILL.md): Muster für den Chat selbst: wer antwortet, Threads, Diktat, Anruf
- [component-spec](../component-spec/SKILL.md): die Komponenten des Katalogs so beschreiben, dass ein Renderer sie ohne Raten baut

## Quellen

Geprüft am 2026-12-14.

- AG-UI Ereignisse: <https://docs.ag-ui.com/concepts/events>
- AG-UI Spezifikation 1.0 und Schema: <https://docs.ag-ui.com/spec/1.0/>, <https://docs.ag-ui.com/spec/1.0/schema.md>
- A2UI: <https://a2ui.org/>
- A2UI Spezifikation v1.0: <https://a2ui.org/specification/v1.0-a2ui/>
