---
name: claude-widgets
description: Technischer Skill – einen eigenen Remote-MCP-Server (Connector) so bauen, dass Claude-Widgets auf dem Home-Bildschirm (iPhone, iPad, Android) schnelle Infos aus ihm zeigen können. Ordnet Widgets als Konsumentenebene ein (Fast Track: ein Blick statt ein Chat), beantwortet „reichen Tools oder braucht es UI (MCP Apps)?“, nennt die Tools, die ein Connector dafür braucht (kompakte Lese-Tools mit readOnlyHint, structuredContent und outputSchema, harmlose Schreibaktionen mit passendem Hint), Anforderungen an Anmeldung und Datenschutz sowie einen Ablauf zum Prüfen. Verwenden bei „Claude-Widget“, „Home-Screen-Widget“, „Widget für meinen Connector“, „Daten fürs Widget bereitstellen“, „Fast Track“, „Infos auf einen Blick“, „reicht ein Tool oder braucht es UI“, „MCP App fürs Widget“, oder wenn ein MCP-Server auf dem Home-Bildschirm nutzbar werden soll.
---

# Connector für Claude-Widgets vorbereiten

## Wann

- Ein eigener Remote-MCP-Server soll Daten für Claude-Widgets auf dem Home-Bildschirm liefern.
- Es ist unklar, ob dafür Tools reichen oder eine eigene Oberfläche nötig ist.
- Ein Widget mit dem eigenen Connector lädt nicht im Hintergrund, verlangt zu oft „Tap again“ oder zeigt zu viel.
- Nicht für MCP Apps im Chat: Die Doku zu MCP Apps nennt deren eingebettete Oberfläche ebenfalls „widget“. Das ist etwas anderes (siehe unten).

## Einordnung: Konsumentenebene für den schnellen Blick

Ein Claude-Widget ist eine **Konsumentenebene** über dem Connector. Es ersetzt keinen Chat und keine App, sondern beantwortet eine wiederkehrende Frage mit einem Blick: „Wann ist das nächste Training?“, „Was ist heute fällig?“. Das ist der **Fast Track**: Die Information kommt ohne Prompt, ohne Chat und ohne App-Start.

| Ebene | Wer baut die Oberfläche | Wofür |
| --- | --- | --- |
| Eigene App oder Website | der Anbieter | alles, auch Formulare und Freigaben |
| Chat mit Connector | Claude, als Text; optional eine MCP App des Anbieters | Fragen, Planen, Ändern im Gespräch |
| **Widget** | Claude, einmal beim Anlegen, für genau diesen Nutzer | ein Blick, ein Tippen |

Daraus folgt: Der Anbieter liefert **Daten und Aktionen, keine Widget-Oberfläche**. Der Nutzer beschreibt im Chat, was er sehen will; Claude baut daraus das Widget und legt fest, welche Tools des Connectors es aufruft.

## Reichen Tools oder braucht es UI?

**Tools reichen.** Begründung, Stand der Quellen unten:

- Ein Widget nutzt höchstens eine verbundene App (Connector) oder freigegebene Websites, dazu optional Claude. Nach dem „Allow“ in der Claude-App nutzt es den Connector auch bei geschlossener App (Anthropic). Laut Erfahrungsbericht eines Anbieters ruft es dabei die Tools des Connectors direkt auf, über die bestehende Verbindung des Nutzers, ohne eigenen Schlüssel im Widget.
- Die Oberfläche des Widgets schreibt Claude. Die Hilfeseiten zu Widgets erwähnen MCP Apps nicht; dass ein Widget die `ui://`-Ressource eines Connectors anzeigt, ist nirgends beschrieben. Eine MCP App lohnt sich für den Chat, nicht für das Widget.
- Was der Server beeinflusst, ist die **Form der Daten** und die **Annotationen der Tools**. Daran entscheidet sich, ob das Widget im Hintergrund lädt, ob ein Tippen reicht und wie robust die Anzeige ist.

Eine MCP App kann trotzdem sinnvoll sein, wenn dieselben Daten im Chat interaktiv erscheinen sollen. Sie nutzt dann dieselben Lese-Tools und dasselbe `structuredContent`, ist aber eine eigene Aufgabe.

## Welche Tools der Connector braucht

Die Checkliste mit Beispiel steht in `references/widget-tools.md`. Kurz:

1. **Ein kompaktes Lese-Tool je Widget-Frage.** Ein Aufruf beantwortet die Frage ganz, z. B. „nächste Termine über alle Bereiche“, statt erst eine Liste und dann je Eintrag Details. Kleine, flache Antwort, Standardgrenze (z. B. 5 Einträge), Zeitfenster als Parameter.
2. **`readOnlyHint: true` an jedem Lese-Tool**, dazu `title`. Anthropic sagt: Änderungen laufen normalerweise erst nach einem Tippen. Laut Erfahrungsbericht eines Anbieters lädt ein Widget im Hintergrund nur Tools mit `readOnlyHint`; ein Tool ohne diesen Hint läuft erst nach einem Tippen, ein Sammel-Tool, das auch schreiben kann, also nie im Hintergrund. Die Review-Kriterien verlangen den Hint ohnehin.
3. **`structuredContent` mit `outputSchema`.** Feste Feldnamen, Listen in einem Objekt (`{"items": [...]}`), Zeiten als ISO 8601 mit Zeitzone, Anzahlen als Zahlen, ein https-Link je Eintrag zurück in die eigene App. Daneben eine kurze Textfassung in `content` für Clients ohne strukturierte Ausgabe.
4. **Schreibaktionen klein und nach den Review-Kriterien annotiert.** Eine Aktion je Tool (abhaken, zusagen), idempotent, mit wenigen Parametern. Die Review-Kriterien verlangen `destructiveHint: true` für Tools, die Daten ändern oder löschen; solche Tools fragen im Chat immer nach. Im Widget zeigen Löschen und Ähnliches meist „Tap again“ (Android). Ob ein anderer Hint im Widget ein Tippen spart, ist nicht dokumentiert; den Hint dafür nicht senken.
5. **Keine Aktion, die eine Rückfrage braucht.** Tools mit eigenem Freigabeformular oder vielen Pflichtfeldern gehören in den Chat oder die App. Android erlaubt kurze Texteingaben (über die Claude-App oder „Send to widget“, bis 500 Zeichen); für iOS ist keine Eingabe dokumentiert.

## Anmeldung und Datenschutz

- **OAuth mit Refresh-Token.** Das Widget nutzt die Verbindung des Nutzers über Tage weiter. Ein Access-Token, das nach Minuten abläuft, ohne Refresh, lässt das Widget ausfallen.
- **Refresh-Rotation mit Kulanz.** Wenn der Server ein schon rotiertes Refresh-Token als Diebstahl wertet und die ganze Verbindung trennt, können sich Chat und Widget gegenseitig abmelden, sobald beide fast gleichzeitig erneuern. Abhilfe: das alte Token für ein kurzes Fenster (etwa 60 s) noch annehmen und dieselben neuen Tokens liefern. Ob Claude Refreshes je Verbindung nacheinander schickt, ist nicht dokumentiert; das Risiko ist vermutet, nicht beobachtet.
- **Datensparsam für den Home-Bildschirm.** Das Widget ist für jeden sichtbar, der das Gerät sieht. Lese-Tools fürs Widget liefern standardmäßig Anzahlen und Titel, keine Namen Dritter, keine Gesundheits- oder Finanzwerte; mehr nur per Parameter. Claude ist angewiesen, Passwörter, Konto-, Karten- und Ausweisnummern nicht anzuzeigen, was aus dem Connector kommt, kann trotzdem erscheinen.
- **Kategorie beachten.** Die meisten Apps für Finanzen, Gesundheit und Fitness gehen in Widgets nicht, dazu einige Connectors, die das Verzeichnis unter Finanzen oder Gesundheit führt, und Connectors, die Claude-Code-Sitzungen starten. Selbst hinzugefügte Connectors sind laut Hilfeseite ein Weg, über den solche Daten trotzdem ins Widget kommen; eine Einordnung im Verzeichnis als Finanzen oder Gesundheit ist für ein Widget-Ziel daher ein Risiko.

## Ergebnis

Ein Dokument `docs/claude-widgets.md` im Repo des Servers (eine bestehende Ablage für solche Dokumente geht vor): die Widget-Fragen, je Frage das Tool mit Hints und Antwortform, die Lücken mit Ort im Code, der Stand der Anmeldung und was der Test auf dem Gerät gezeigt hat.

## Ablauf

1. **Fragen sammeln.** Welche ein bis drei Fragen will ein Nutzer ohne Chat beantwortet sehen? Je Frage festhalten: Daten, Zeitfenster, was ein Tippen tun soll.
2. **Server abgleichen.** `tools/list` holen (z. B. `npx @modelcontextprotocol/inspector --cli <server-url> --transport http --method tools/list`) und je Frage prüfen: gibt es ein Tool, das sie in einem Aufruf beantwortet, mit `readOnlyHint`, `title`, `outputSchema` und `structuredContent`? Lücken mit Ort im Code im Ergebnis-Dokument festhalten.
3. **Tools ergänzen** nach `references/widget-tools.md`. Bestehende Tools nicht umdeuten; ein neues, kompaktes Tool ist meist einfacher als ein breites umzubauen.
4. **Auth prüfen.** Refresh-Token vorhanden, Laufzeit in Tagen, Verhalten bei wiederverwendetem Refresh-Token.
5. **Auf dem Gerät testen.** Im Claude-App einen Chat starten: „Mach mir ein Widget, das … aus <Connector> zeigt.“ Prüfen: Wird es ohne Tippen aktuell (nach 15 bis 60 Minuten)? Fragt eine harmlose Aktion nur einmal? Bleibt die Anzeige knapp?
6. **Bei Änderungen an Annotationen eines gelisteten Connectors:** Neue oder geänderte Hints ändern die Angaben des Listings; dafür gilt der Skill [claude-connector-listing](../claude-connector-listing/SKILL.md).

## Was die Doku offenlässt

Nicht auf den öffentlichen Seiten (Stand 2026-12-16), daher beim Test beobachten und mit Datum festhalten:

- Zeitlimit, Größenlimit und Zahl der Tool-Aufrufe je Widget-Lauf. Klein und schnell bleiben, ein Aufruf je Frage.
- Ob Widgets `structuredContent` bevorzugen oder den Text lesen. Beides liefern.
- Ob ein Widget Formulare (MCP Elicitation) oder MCP Apps eines Connectors je anzeigt.
- Wie Claude Refreshes eines Connectors zwischen Chat und Widget ordnet.
- Ob das Hintergrundladen an `readOnlyHint` hängt und ob `destructiveHint: false` im Widget ein Tippen spart (bisher nur ein Erfahrungsbericht).

## Erkenntnisse festhalten

Was der Test zeigt, gehört zum Projekt: ins Ergebnis-Dokument im Repo des Servers, mit Datum. Allgemeines über Widgets (z. B. ein beobachtetes Limit) nennt der Agent in der Abschlussmeldung als Vorschlag für diesen Skill, mit Datum, Quelle und „geprüft“ bzw. „Vermutung“; der Mensch entscheidet, was ins Plugin kommt. Rückmeldungen aus dem Review eines Connectors gehen nach [review-feedback.md](../leno-guide/references/review-feedback.md) in den zuständigen Skill.

## Grenzen

- Widgets sind Beta (Pro, Max, Ultra; iOS 26.4+, Android 12+ mit Android System WebView 140+); Verhalten und Grenzen ändern sich.
- Öffnet der Nutzer die Claude-App etwa sieben Tage nicht, bekommen Widgets mit Connector keine neuen Daten mehr („Update in Claude“). Das ist kein Fehler des Servers. Vor Arbeit an einem Server die Quellen neu prüfen.
- Der Skill baut keine Widgets; das tut der Nutzer im Chat mit Claude.
- Ein Widget nutzt einen Connector. Wer mehrere Quellen zusammenführen will, braucht eine geplante Aufgabe oder ein Tool, das die Zusammenfassung schon liefert.
- Fragen eines Widgets an Claude sind begrenzt (30 je Widget, Tag und Gerät) und zählen gegen die Nutzungsgrenzen. Je mehr die Tools fertig aufbereitet liefern, desto weniger muss das Widget Claude fragen.

## Verwandte Skills

- [claude-connector-listing](../claude-connector-listing/SKILL.md): den Connector im Verzeichnis einreichen, samt Regeln für Annotationen
- [mcp-public-docs](../mcp-public-docs/SKILL.md): Datenschutz und Doku des Servers veröffentlichen

## Quellen

Geprüft am 2026-12-16.

- Widgets auf iOS: <https://support.claude.com/en/articles/18999074-make-your-own-home-screen-widgets-with-claude-for-ios>
- Widgets auf Android: <https://support.claude.com/en/articles/18999073-make-your-own-home-screen-widgets-with-claude-for-android>
- Ankündigung: <https://claude.com/blog/make-widgets>, <https://claude.com/changelog/home-screen-widgets-from-claude>
- Annotationen und Review: <https://claude.com/docs/connectors/building/review-criteria>
- MCP Apps (andere Bedeutung von „widget“): <https://claude.com/docs/connectors/building/mcp-apps/getting-started>, <https://claude.com/docs/connectors/building/mcp-apps/instance-supersession>
- Strukturierte Ausgabe: <https://modelcontextprotocol.io/specification/latest/server/tools#structured-content>
- Erfahrungsbericht eines Anbieters (nicht Anthropic) zu Hintergrundladen und „Tap again“: <https://upstash.com/blog/claude-home-screen-widgets-upstash-mcp>
