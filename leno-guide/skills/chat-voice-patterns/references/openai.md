# Abbildung auf OpenAI

Stand 2027-01-01. Modellnamen ändern sich; vor dem Bauen in der Doku prüfen. Geprüft wurden Abrufe der unten verlinkten Seiten, die teils einige Wochen alt waren. Widerspricht die Doku, gilt die Doku.

| Aufgabe | Muster | Modell (Stand) | Schnittstelle |
| --- | --- | --- | --- |
| Antworten mit Werkzeugen | G3 bis G6 | `gpt-6-luna` | `POST /v1/responses`, `stream: true` |
| Diktat, maßgeblicher Text | S1 | `gpt-transcribe` | `POST /v1/audio/transcriptions` |
| Diktat, Live-Anzeige | S2 | `gpt-live-transcribe` | `POST /v1/realtime/client_secrets`, dann `/v1/realtime/calls` über WebRTC |
| Anruf | S3 bis S9 | `gpt-live-1.2` | `POST /v1/live/sessions` über WebRTC |

Der API-Schlüssel bleibt immer auf dem Server; der Browser bekommt nur die SDP-Antwort.

## Responses: die Schleife

```text
POST /v1/responses
{ model, instructions: auftrag(person), input: verlauf,
  store: false, stream: true, max_output_tokens,
  tools, tool_choice: "auto" | "none",      # "none" in der letzten Runde
  reasoning: {effort: "low"} }

response.output_text.delta   → Text anhängen
response.completed           → output: alle Elemente
response.incomplete          → abgeschnitten, trotzdem verwenden, loggen
response.failed | error      → Lauf fehlgeschlagen
nächste Runde: input += output + function_call_output je call_id
```

- Mit `store: false` liegt der Verlauf nur in der eigenen Datenbank. Dann müssen **alle** Ausgabe-Elemente samt Reasoning in der Reihenfolge zurück, sonst passen Werkzeugaufruf und Denken nicht zusammen. Die Reasoning-Elemente tragen `encrypted_content` inzwischen von selbst; der `include`-Wert wird weiter angenommen ([Reasoning](https://developers.openai.com/api/docs/guides/reasoning)).
- Serverseitig gespeicherte Unterhaltungen des Anbieters passten nicht: Jede Person liest einen anderen Ausschnitt desselben Gesprächs (T3).

## Live-Anzeige beim Diktat

```text
POST /v1/realtime/client_secrets
{ session: { type: "transcription", audio: { input: {
    transcription: {model: "gpt-live-transcribe", languages: ["de"]},
    turn_detection: null }}}}
→ value
POST /v1/realtime/calls   Authorization: Bearer <value>
  Content-Type: application/sdp,  Body: Angebot des Browsers → SDP-Antwort

Ereignisse conversation.item.input_audio_transcription.delta | .completed
  mit item_id
```

`turn_detection` muss für dieses Modell `null` sein oder fehlen ([Transkription](https://developers.openai.com/api/docs/guides/realtime-transcription)). Auch den kurzlebigen Schlüssel muss der Browser nicht sehen, wenn der Server das Angebot weiterreicht.

## Anruf mit GPT-Live

```text
POST /v1/live/sessions
{ session: { model: "gpt-live-1.2", instructions: auftrag,
             delegation: {type: "client"},
             audio: {output: {voice}} },
  transport: {type: "webrtc", sdp: angebot} }
→ transport.sdp, session.id;  Ereignisse über den Datenkanal
```

| Ereignis | Bedeutung | Muster |
| --- | --- | --- |
| `session.started` | bereit; jetzt erst Anweisungen schicken | S5 |
| `session.input_transcript.delta`, `session.output_transcript.delta` | Mitschrift beider Seiten | S3, S6 |
| `session.delegation.created` | Aufgabe an die App, mit `delegation.id` | S3 |
| `session.closed` | beendet, mit Grund | S11 |

| Senden | Wirkung | Muster |
| --- | --- | --- |
| `session.commentary.append` | wird ausgesprochen, in eigenen Worten | S3 |
| `session.thinking.append` | wird gewusst, nicht ausgesprochen | S6, S9 |
| `session.instructions.append` | Anweisung für die Sitzung, kann laufendes Sprechen unterbrechen | S5 |
| `session.close` | beenden | S11 |

Was die Doku festlegt und die Muster prägt ([Delegation](https://developers.openai.com/api/docs/guides/live-delegation), [Sitzungen](https://developers.openai.com/api/docs/guides/live-conversations)):

- **Die Delegation enthält nicht, was gefragt wurde.** Die App liest es aus der Mitschrift und dem eigenen Zustand.
- Deltas tragen `start_ms` und `end_ms` (ungefähr), aber keine Kennung der Äußerung, und kein Ereignis meldet das Ende eines Redebeitrags. Gruppieren muss die App.
- Alle drei `append` nehmen `content` als Text mit höchstens 500 Token und `delegation_id` (`null` für die ganze Sitzung). Lange Antworten kürzen.
- Unterbrechen stoppt nur das Sprechen; die Arbeit im Hintergrund läuft weiter. Ergebnisse überholter Aufträge verwirft die App.
- Die Stimme gilt ab Start; für eine andere eine neue Sitzung.

**Warum Client-Delegation:** Bei der Responses-Delegation führt OpenAI die Werkzeuge. Das wäre ein zweiter Weg neben dem Chat-Lauf, mit eigenen Regeln (Grundsatz 2). Sinnvoll ist sie, wenn es keinen Chat daneben gibt.

## Nicht genutzt, nicht erprobt

Steht in der Doku und löst vermutlich Schwächen der Muster. Zuerst prüfen, wenn man neu baut:

| Möglichkeit | Statt |
| --- | --- |
| `start_ms`, `end_ms` und `offset_ms` der Delegation zum Gruppieren | Pausen nach Ankunftszeit im Browser (S3, S6) |
| `session.input` beim Start: bis 128 Nachrichten, zusammen 8.192 Token, mit Rollen | Verlauf als Text im Auftrag (S8) |
| Server hängt sich mit `wss://api.openai.com/v1/live/sessions/{id}/attach` an und schickt `session.close` ([Server-side controls](https://developers.openai.com/api/docs/guides/voice-server-controls)) | Sprechzeit nur im Browser durchgesetzt (S11) |
| nach `session.close` auf `session.closed` warten, erst dann trennen | sofort trennen; könnte letzte Wörter kosten (S7) |
| `delegation.acknowledgement_delay_ms` für automatische „Moment“-Sätze | nur der Auftrag regelt sie (S3) |
