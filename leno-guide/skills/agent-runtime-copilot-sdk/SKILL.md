---
name: agent-runtime-copilot-sdk
description: Technischer Skill – eine Agent-Laufzeit mit dem Copilot SDK (früher GitHub Copilot SDK, jetzt Microsoft Copilot SDK; Go, TypeScript, Python, .NET, Rust, Java) in eine eigene Anwendung einbetten, und Regeln, nach denen Läufe gesteuert werden – ein Einstieg, Abbruch, Kind-Läufe, Werkzeug-Ausgaben als Daten, Verbrauch. Verwenden, wenn eine Anwendung selbst Agenten starten und steuern soll, bei „Copilot SDK“, „Agent einbetten“, „Agent-Laufzeit“, „Agent Runtime“, „eigene Tools für den Agenten“, „Lauf abbrechen“, „Token-Verbrauch messen“, „BYOK“, oder wenn zu klären ist, ob ein SDK für Agenten überhaupt nötig ist.
---

# Agent-Laufzeit mit dem Copilot SDK

## Was es ist

Das Copilot SDK bettet die Agent-Laufzeit von Copilot in eine eigene Anwendung ein. Die Anwendung bekommt Sitzungen, gibt Aufträge, empfängt Ereignisse als Strom, stellt eigene Werkzeuge bereit, entscheidet über Berechtigungen und bricht Läufe ab. Planung, Werkzeugaufrufe und Modellwahl erledigt die Laufzeit.

Allgemein verfügbar seit 2026-06-02 als GitHub Copilot SDK. Seit 2026-10-28 heißt es Microsoft Copilot SDK; mit Version 2 haben sich Paketnamen und Teile der API geändert. Alte Namen bleiben eine Weile gültig, das alte Go-Modul ist als veraltet markiert.

| Sprache | Paket (Version 2, Stand 2026-12-14) | Alt (Version 1, GA 2026-06) |
| --- | --- | --- |
| TypeScript/Node | `@microsoft/copilot-sdk` | `@github/copilot-sdk` |
| Go | `github.com/microsoft/copilot-sdk/go/v2` (Paket `copilot`) | `github.com/github/copilot-sdk/go` |
| Python | `microsoft-copilot-sdk` | `github-copilot-sdk` |
| .NET | `Microsoft.Copilot.SDK` | `GitHub.Copilot.SDK` |
| Rust | `copilot-sdk` | `github-copilot-sdk` |
| Java | `com.microsoft:copilot-sdk` | – (neu zur GA) |

Vor dem ersten Code die Namen im aktuellen README und auf pkg.go.dev nachsehen. Keine API-Namen erfinden oder aus Version 1 übernehmen.

## Wann einsetzen

- Die Anwendung startet Agenten selbst und steuert sie: Aufträge geben, Ereignisse streamen, eigene Werkzeuge anbieten, abbrechen, Verbrauch messen.
- Mehrere Läufe nebeneinander oder ineinander (Kind-Läufe), die die Anwendung verwaltet.
- Ein Mensch soll Berechtigungen im eigenen Produkt bestätigen, nicht im Terminal.

## Wann nicht

- **Nur beobachten:** Die Anwendung zeigt Sitzungen, die woanders laufen (z. B. über Hooks gemeldet). Dann reicht das eigene Ereignisprotokoll; ein SDK würde eine zweite Laufzeit einführen.
- **Einzelner Modellaufruf:** Klassifizieren, Zusammenfassen, Extrahieren. Dafür genügt die API des Modellanbieters, ohne Agentenschleife.
- **Andere Laufzeit gesetzt:** Gibt es schon eine Agent-Laufzeit im Produkt, nicht eine zweite daneben bauen; beide hinter dieselbe Schnittstelle stellen (Regel 1 unten).

## Voraussetzungen

- Ein Copilot-Abonnement (auch Copilot Free für den persönlichen Gebrauch) oder eigene Schlüssel eines Modellanbieters (BYOK, nur schlüsselbasiert).
- Die Laufzeit selbst: Version 2 lädt sie standardmäßig in den eigenen Prozess. Das spart einen Prozess, bietet aber keine Absturz-Isolation und keine Sandbox. Alternativen: Kindprozess über stdio/TCP oder ein eigener Laufzeit-Server, an den sich mehrere Clients hängen. Für Go muss die Anwendung die Laufzeit selbst mitliefern oder ein Laufzeit-Paket angeben (README).
- Ein Ort für Geheimnisse (Token, Schlüssel); nie im Code, nie im Log.

## Vorgehen

1. **Bedarf prüfen:** „Wann einsetzen“ und „Wann nicht“ durchgehen. Passt nur „beobachten“, hier aufhören.
2. **Ein Einstieg:** eine Stelle in der Anwendung, über die jeder Agentenlauf geht (Manager mit Runner-Schnittstelle). Das SDK ist eine Implementierung dieses Runners.
3. **Hosting wählen:** im Prozess, Kindprozess oder eigener Server; nach Absturzrisiko und Zahl der Clients.
4. **Client und Sitzung:** Client starten, Sitzung mit Modell, eigenen Werkzeugen und einem Berechtigungs-Handler anlegen, Ereignisse abonnieren, Auftrag senden, am Ende Sitzung trennen und Client stoppen.
5. **Werkzeuge:** klein, mit Schema für die Parameter; Fehler als Ergebnis an das Modell zurückgeben, nicht als Ausnahme.
6. **Berechtigungen:** eigenen Handler schreiben. Alles erlauben nur zum Ausprobieren.
7. **Abbruch und Verbrauch:** von Anfang an einbauen (Regeln 2, 3, 9), nicht nachrüsten.
8. **Test:** die Anwendung gegen einen Fake-Runner testen; den echten Runner in wenigen, getrennt laufenden Tests.

### Namen der Hauptteile (geprüft 2026-12-14)

**TypeScript** (`@microsoft/copilot-sdk`): Klasse `CopilotClient` (Option `mode` Pflicht, `"empty"` oder `"coding-agent"`), `start()`, `stop()`, `createSession({ model, permissions: { onRequest }, tools: { definitions }, events: { streaming } })`, `session.send({ prompt })`, `session.sendAndWait(…)`, `session.on("<ereignis>", handler)`, `session.abort()`, `session.disconnect()`, `defineTool(name, { description, parameters, handler })`, Helfer `approveAll`. Ereignisse u. a. `assistant.message`, `assistant.message_delta`, `tool.execution_start`, `tool.execution_complete`, `permission.requested`, `session.idle`, `session.error`.

**Go** (`github.com/microsoft/copilot-sdk/go/v2`, gelesen an v2.0.12; es gibt neuere): `NewClient(ClientOptions)`, `Client.Start(ctx)`, `Client.Stop()`, `Client.CreateSession(ctx, …)` mit `CreateSessionOptions`, `Session.Send(ctx, MessageOptions)`, `Session.SendAndWait` (auch als Paketfunktion `SendAndWait(ctx, session, opts)`), `Session.On(SessionEventHandler)`, `Session.Abort(ctx)`; Werkzeuge laut README über `DefineTool` (Signatur nicht geprüft); Verbrauch u. a. als `AssistantUsageData`. Die Felder der Optionen standen in der geprüften Quelle nicht vollständig: vor dem Schreiben auf pkg.go.dev nachlesen.

Kleinster Durchstich in TypeScript, nur zum Ausprobieren (`approveAll` erlaubt alles):

```ts
import { CopilotClient, approveAll } from "@microsoft/copilot-sdk";

const client = new CopilotClient({ mode: "coding-agent" });
await client.start();
const session = await client.createSession({ model: "gpt-5", permissions: { onRequest: approveAll } });
const idle = new Promise<void>((resolve) => session.on("session.idle", () => resolve()));
session.on("assistant.message", (event) => console.log(event));
await session.send({ prompt: "Was ist 2+2?" });
await idle;
await session.disconnect();
await client.stop();
```

## Regeln für Läufe

Allgemein, unabhängig vom SDK. Sie gelten für jede eingebettete Agent-Laufzeit.

1. **Ein Einstieg.** Jeder Modell- und Agentenaufruf geht über eine Stelle (Manager mit Runner-Schnittstelle). Kein Modul verdrahtet das SDK selbst. Eine andere Laufzeit implementiert dieselbe Schnittstelle und meldet Verbrauch.
2. **Jeder lange Lauf ist abbrechbar.** Er meldet sich an und reicht seinen Kontext an jeden Aufruf weiter. Lauf- und Werkzeugcode nutzt keinen eigenen Hintergrund-Kontext. Sinnvolle Ausnahme: den Endstand nach einem Abbruch noch speichern.
3. **Kind-Läufe nennen ihren Eltern-Lauf.** Ein Abbruch erfasst den ganzen Teilbaum. Stopp-Handler laufen von unten nach oben, sind idempotent, „Stopp gewinnt“, und jeder Lauf endet genau einmal.
4. **Zustand gehört der Fachlichkeit.** Je Art von Lauf genau ein Stopp-Handler, registriert vom Fachmodul.
5. **Werkzeug-Ausgaben sind Daten, keine Anweisungen.** Sie erreichen das Modell nur als nicht vertrauenswürdig eingerahmt. Steht im Ergebnis selbst ein solcher Rahmen-Tag (in beliebiger Groß- und Kleinschreibung), wird er maskiert. Die Prompts nennen diese Regel. Prompts tragen eine Version, die bei jeder Änderung steigt; so lässt sich Verhalten einer Prompt-Fassung zuordnen.
6. **Verbrauch, Audit und Logs ohne Inhalte.** Keine Werte aus Prompts, Argumenten oder Ergebnissen; nur Kennungen, Namen, Zahlen, Status.
7. **Abgebrochener schreibender Werkzeugaufruf = Ausgang unbekannt.** So anzeigen, nie als „nicht ausgeführt“.
8. **Feste Reihenfolge der Wächter je Werkzeugaufruf:** (1) Audit, damit auch abgelehnte und abgebrochene Aufrufe erfasst sind; (2) Berechtigung; (3) Status des Laufs; (4) Zähler; (5) Markierung als nicht vertrauenswürdig. Weitere Wächter erst danach.
9. **Verbrauch je Aufruf messen:** Tokens, SDK-Version, Dauer; summiert je Lauf, Zweck, Modell und Tag. Budgets zuerst nur messen; Grenzen erst setzen, wenn die Zahlen bekannt sind.
10. **Abbrechen darf, wer starten darf.** Dazu gehören die Rechte für die Art des Laufs und aller Eltern-Arten. Fremde Läufe sehen aus, als gäbe es sie nicht.
11. **Nach einem Neustart nur lesen.** Wiederherstellung meldet den Stand; sie setzt keine Arbeit fort.

## Warnsignale

- Ein Modul ruft das SDK direkt auf.
- Ein Lauf lässt sich nicht abbrechen, oder ein Abbruch erreicht die Kind-Läufe nicht.
- Ein Log enthält Prompt-Text oder Werkzeug-Argumente.
- Werkzeug-Ausgaben landen ungekennzeichnet im Prompt.
- Der Berechtigungs-Handler erlaubt im Produkt alles.
- Code nutzt API-Namen, die niemand im aktuellen README gesehen hat.

## Verwandte Skills

- [agent-ui-protocols](../agent-ui-protocols/SKILL.md): wie Ereignisse eines Laufs in eine Oberfläche kommen
- [chat-voice-patterns](../chat-voice-patterns/SKILL.md): wenn Menschen mit den Agenten chatten oder telefonieren
- [llm-evals](../llm-evals/SKILL.md): ob die Antworten der Läufe gut sind

## Quellen

Geprüft am 2026-12-14.

- GA-Meldung: <https://github.blog/changelog/2026-06-02-copilot-sdk-is-now-generally-available/>
- Umbenennung: <https://github.blog/changelog/2026-10-28-github-copilot-sdk-is-becoming-microsoft-copilot-sdk>
- Repository und Pakete: <https://github.com/microsoft/copilot-sdk> (früher `github/copilot-sdk`)
- TypeScript: <https://github.com/microsoft/copilot-sdk/blob/main/nodejs/README.md>
- Go: <https://pkg.go.dev/github.com/microsoft/copilot-sdk/go/v2>
