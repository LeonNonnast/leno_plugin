# Feature: Installation

## Verhalten und Nutzen

Als Nutzer installiere ich den Marketplace mit seinen Plugins für Claude Code und Codex mit einem Befehl, damit alle Plugins wirken, ohne dass ich sie je Assistent einzeln einrichte. Problem und Richtung: [Konzept der CLI](../../CONCEPT.md).

## Umfang und Grenzen

Dazu gehören: installieren, aktualisieren, anzeigen und entfernen des Marketplace und seiner Plugins für Claude Code und Codex auf dem eigenen Rechner.

Nicht dazu gehören: das Einrichten in einzelnen Projekten (z. B. Leno-Prüfung im Repo), Oberflächen wie Mod oder VS-Code-Erweiterung, Verteilung an andere Personen.

## Akzeptanzkriterien

- [ ] AC-01: Ein Befehl installiert den Marketplace mit allen Plugins für jeden vorhandenen Client (Claude Code, Codex); danach sind die Plugins im jeweiligen Client verfügbar.
- [ ] AC-02: Derselbe Befehl bringt eine bestehende Installation auf den aktuellen Stand.
- [ ] AC-03: Ein mehrfacher Aufruf ändert nichts, wenn schon alles aktuell ist, und richtet keinen Schaden an.
- [ ] AC-04: Ein Befehl zeigt je Client, welche Plugins in welcher Version installiert sind.
- [ ] AC-05: Fehlt ein Client, meldet die Installation das verständlich und richtet die übrigen trotzdem ein.
- [ ] AC-06: Ein Befehl entfernt Marketplace und Plugins wieder aus allen Clients.
- [ ] AC-07: Jeder Befehl meldet am Ende in Alltagssprache, was er getan hat; auf Wunsch auch maschinenlesbar.

## Grenzfälle und Fehlerfälle

| Situation | Erwartetes Verhalten |
| --- | --- |
| Kein Client installiert | Verständliche Meldung, nichts wird verändert |
| Plugin im Client schon von Hand installiert | Wird erkannt und übernommen, nicht doppelt installiert |
| Installation bricht mittendrin ab | Erneuter Aufruf setzt sauber fort |
| Ein Plugin gibt es für einen Client nicht (z. B. Mod nur Claude Code) | Wird für diesen Client übersprungen und so gemeldet |
| Keine Schreibrechte im Konfigurationsordner eines Clients | Meldung mit betroffenem Ordner, übrige Clients werden eingerichtet |

## Verweise und offene Fachfragen

- Entscheidungen: [ADR-0001](../adr/ADR-0001-marketplace-cli.md), [ADR-0002](../adr/ADR-0002-go-language.md).
- Offen: Wie kommt `leno` selbst auf den Rechner (Download, Paketverwaltung, Skript)?
- Offen: Wie Codex Plugins installiert und ob Codex Hooks aus Plugins lädt, ist ungeprüft.
- Offen: Woher kommt der Marketplace – lokaler Ordner, Git-Repo oder Release?
