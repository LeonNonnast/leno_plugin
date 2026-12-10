---
id: F-0004
---
# Feature: Installation

## Verhalten und Nutzen

Als Nutzer installiere ich den Marketplace mit seinen Plugins für Claude Code und Codex mit einem Befehl, damit alle Plugins wirken, ohne dass ich sie je Assistent einzeln einrichte. Problem und Richtung: [Konzept der CLI](../../cli/CONCEPT.md).

## Umfang und Grenzen

Dazu gehören: installieren, aktualisieren, anzeigen und entfernen des Marketplace und seiner Plugins für Claude Code und Codex auf dem eigenen Rechner.

Was sich in den Einstellungen eines Clients ändern würde, zeigt `leno` zuerst nur; geändert wird erst mit ausdrücklicher Bestätigung (`--yes`), weil die Einstellungen dem Nutzer gehören (Vorschlag, offen).

Nicht dazu gehören: das Einrichten in einzelnen Projekten (z. B. Leno-Prüfung im Repo), Oberflächen wie Mod oder VS-Code-Erweiterung, Verteilung an andere Personen.

## Akzeptanzkriterien

- AC-01: Ein Befehl installiert den Marketplace mit allen Plugins für jeden vorhandenen Client (Claude Code, Codex); danach sind die Plugins im jeweiligen Client verfügbar.
- AC-02: Derselbe Befehl bringt eine bestehende Installation auf den aktuellen Stand.
- AC-03: Ein mehrfacher Aufruf ändert nichts, wenn schon alles aktuell ist, und richtet keinen Schaden an.
- AC-04: Ein Befehl zeigt je Client, welche Plugins in welcher Version installiert sind.
- AC-05: Fehlt ein Client, meldet die Installation das verständlich und richtet die übrigen trotzdem ein.
- AC-06: Ein Befehl entfernt Marketplace und Plugins wieder aus allen Clients.
- AC-07: Jeder Befehl meldet am Ende in Alltagssprache, was er getan hat; auf Wunsch auch maschinenlesbar.
- AC-08: Wer das Repo zum ersten Mal sieht, findet im README im Stamm, was er braucht und welche Schritte `leno` und die Plugins einrichten, prüfen, aktualisieren und entfernen, ohne weitere Dateien lesen zu müssen.
- AC-09: Antwortet ein Client nicht innerhalb einer kurzen Zeitgrenze, bricht `leno` den Aufruf ab, nennt den Aufruf, der hängt, und die Befehle zum Einrichten bzw. Entfernen von Hand; die übrigen Clients werden trotzdem bearbeitet.

## Grenzfälle und Fehlerfälle

| Situation | Erwartetes Verhalten |
| --- | --- |
| Kein Client installiert | Verständliche Meldung, nichts wird verändert |
| Plugin im Client schon von Hand installiert | Wird erkannt und übernommen, nicht doppelt installiert |
| Installation bricht mittendrin ab | Erneuter Aufruf setzt sauber fort |
| Ein Plugin gibt es für einen Client nicht (z. B. Mod nur Claude Code) | Wird für diesen Client übersprungen und so gemeldet; ein Mod ist erkennbar wie in [ADR-0006](../adr/ADR-0006-cli-children-and-mod-detection.md) |
| Marketplace gleichen Namens ist im Client aus einem anderen Ordner eingetragen | Bleibt beim Einrichten und Entfernen unverändert; Meldung mit beiden Orten und dem nächsten Schritt, der Client wird übersprungen. Entfernen ohne Blick auf den Ort nur, wenn der Name ausdrücklich genannt ist (Vorschlag, offen) |
| Ordner des Marketplace gibt es nicht mehr | Entfernen geht über den Namen des Marketplace; fehlt er, nennt die Meldung die eingetragenen Namen |
| Plugin ohne Versionsangabe | Wird installiert; ob es eine neuere Fassung gibt, ist nicht erkennbar, das wird gemeldet. Aktualisiert wird nur, wenn sich die Version ändert (Vorschlag, offen) |
| Name eines Plugins oder des Marketplace mit unzulässigen Zeichen | Wird übersprungen bzw. abgelehnt und so gemeldet; zulässig sind Buchstaben, Ziffern, Punkt, Unterstrich und Bindestrich, vorne Buchstabe oder Ziffer (Vorschlag, offen) |
| Client antwortet nicht (z. B. hängt `codex plugin list`) | Nach 20 s abgebrochen, Client gilt als gescheitert; Meldung mit dem hängenden Aufruf und den Befehlen von Hand, die übrigen Clients laufen weiter. Die Zeitgrenze ändert `LENO_CLIENT_TIMEOUT` (Vorschlag, offen) |
| Stand nach dem Ändern nicht lesbar | Gilt nicht als erledigt; Meldung, dass der Stand nicht prüfbar ist |
| Aufruf ohne Bestätigung | Zeigt nur, was geschehen würde; nichts wird verändert |
| Keine Schreibrechte im Konfigurationsordner eines Clients | Meldung mit betroffenem Ordner, übrige Clients werden eingerichtet |

## Verweise und offene Fachfragen

- Entscheidungen: [ADR-0001](../adr/ADR-0001-marketplace-cli.md), [ADR-0002](../adr/ADR-0002-go-language.md).
- Offen: Wie kommt `leno` selbst auf den Rechner (Download, Paketverwaltung, Skript)? Bis dahin baut man es aus dem Klon ([README](../../README.md)).
- Claude Code und Codex bringen eigene Befehle mit (`claude plugin …`, `codex plugin …`); `leno` ruft sie auf, statt deren Einstellungen selbst zu schreiben. Codex liest dabei auch `.claude-plugin/marketplace.json`. Erprobt am 2026-12-10 mit Claude Code 2.1.341 und codex-cli 0.168.0 in einem leeren Home-Ordner: Eintragen, Installieren, Aktualisieren (Claude Code `plugin update`, Codex erneutes `plugin add`) und Entfernen.
- Offen: Ob Codex Hooks aus Plugins lädt, ist ungeprüft.
- Woher kommt der Marketplace: zunächst nur ein lokaler Ordner – `--from <ordner>`, sonst `marketplace:` aus der Nutzereinstellung `~/.leno/config.yaml`, sonst das Repo, in dem `leno` aufgerufen wird, wenn es ein Marketplace ist (Vorschlag, offen). Git-Repo oder Release bleiben offen.
