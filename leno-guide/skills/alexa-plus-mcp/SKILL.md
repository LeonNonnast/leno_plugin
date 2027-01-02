---
name: alexa-plus-mcp
description: Technischer Skill – einen eigenen Remote-MCP-Server als Add-on an Alexa+ anbinden (Alexa+ MCP Toolkit, Alexa AI CLI `alexa-ai`). Prüft die Voraussetzungen am Server (Streamable HTTP, OAuth 2.1 mit PKCE S256 ohne Dynamic Client Registration, 401 ohne WWW-Authenticate, Protected Resource Metadata nach RFC 9728, Latenz unter 500 ms), erstellt und prüft addon.json (Feldlimits, Icons, Carousel), führt durch `alexa-ai configure` / `new mcp` / `deploy` / `test` / `submit`, Katalogdaten (POI, Events) und Nutzungsmetriken. Verwenden bei „Alexa+“, „Alexa Add-on“, „alexa-ai“, „Alexa AI CLI“, „MCP für Alexa“, „Alexa+ MCP Toolkit“, „addon.json“, „Alexa Add-on API“ bzw. „AAPI“, Alexa-Metriken oder „meinen MCP-Server mit Alexa verbinden“.
---

# MCP-Server als Add-on an Alexa+ anbinden

## Wann

- Ein bestehender Remote-MCP-Server soll als Add-on in Alexa+ nutzbar werden.
- Ein Add-on soll neu deployt, getestet, zur Zertifizierung eingereicht oder nach dem Go-live ausgewertet werden.
- Derselbe Server soll zugleich in Claude und anderen Clients laufen: Konflikt bei OAuth, siehe `references/server-requirements.md`, Abschnitt „Mehrere Clients an einem Server“.

## Ergebnis

- Ein Projektordner mit `addon-package/addon.json`, ausgefüllt nach `references/addon-json.md` und geprüft mit `scripts/validate_addon.py`.
- Ein Dokument `docs/alexa-addon.md` im Repo des Servers (eine bestehende Ablage für solche Dokumente geht vor): Add-on-ID und Version, MCP-URL, gewählter Weg bei OAuth, offene Punkte, Stand von Test und Zertifizierung, Erkenntnisse aus diesem Projekt mit Datum. Es ersetzt das Gedächtnis zwischen Sitzungen.

## Ablauf

1. **Server prüfen.** Checkliste in `references/server-requirements.md`; dazu das Skript `scripts/check_mcp_server.py` aus dem Ordner dieses Skills mit der MCP-URL aufrufen (`python3 …/scripts/check_mcp_server.py https://mcp.example.com/mcp`, mit `--token-env NAME` misst es die Latenz mit dem Token aus dieser Umgebungsvariablen). Lücken zuerst im Server beheben – nur, wenn der Mensch das will.
2. **CLI einrichten.** Zugang und Installation in `references/server-requirements.md`, Abschnitt „Zugang und CLI“. `alexa-ai configure` meldet die Person per Login with Amazon im Browser an (ohne Browser, etwa per SSH: `--no-browser`). Die Zugangsdaten liegen in `~/.alexa-ai/credentials`: nie ausgeben, nie committen.
3. **Offizielle Agent Skills von Amazon bevorzugen**, wenn sie installiert sind oder sich installieren lassen (für Claude Code, Codex, Cursor, Kiro; Einstieg `alexaplus-addon-mcp-skill`). Dieser Skill ergänzt sie um die Prüfungen am Server und die Prüfskripte; sonst gilt der Weg unten.
4. **Werkzeuge lesen.** Per JSON-RPC 2.0 über Streamable HTTP `initialize`, dann `tools/list` (und `resources/list`); daraus Name und Beschreibungen ableiten. Den Namen bestätigt der Mensch.
5. **Gerüst und addon.json.** `alexa-ai new mcp --name "<Name>" --locale en-US --mcp-server-url "<MCP-URL>"` legt den Projektordner an (rein lokal). `addon.json` nach `references/addon-json.md` füllen, die Vorlage ist `references/addon.template.json`. Texte schreibt der Agent als Vorschlag; freigeben muss sie der Mensch.
6. **Assets und Prüfung.** Datenschutz- und Nutzungsbedingungen-URL, sechs Icon-Größen, mindestens ein Carousel-Bild, alles öffentlich per HTTPS. Dann `python3 …/scripts/validate_addon.py addon-package/addon.json`; mit `--fetch` lädt es die Bilder und vergleicht die echten Maße. Exit-Code 1 bei Fehlern; Warnungen (Platzhalter, `example.com`) ansehen.
7. **Deploy** mit `alexa-ai deploy`, nur nach Bestätigung: lädt hoch, baut, stellt in die Stufe Development und nennt Add-on-ID und Version – beides in `docs/alexa-addon.md` eintragen.
8. **Testen** im Web-Simulator, auf einem Gerät oder mit `alexa-ai test` (Optionen in `references/server-requirements.md`).
9. **Zertifizierung vorbereiten.** Die Anforderungen an Funktion und Policy in `references/certification.md` durchgehen; Lücken als offene Punkte in `docs/alexa-addon.md`.
10. **Submit** mit `alexa-ai submit` erst nach dem Test **und** auf ausdrückliche Freigabe: Die Zertifizierung ist nach außen gerichtet.

**Wichtig:** Alexa+ liest die Werkzeuge nur beim Deploy. Jede Änderung an Werkzeugen oder Konfiguration des Servers braucht ein neues `alexa-ai deploy`.

## Befehle der CLI

Aufbau: `alexa-ai <befehl> [<unterbefehl>] [optionen]`. Bei Unsicherheit zuerst `alexa-ai <befehl> --help` lesen, nicht raten.

| Art | Befehle | Zweck |
| --- | --- | --- |
| Übergreifend | `configure`, `new`, `deploy`, `test`, `submit` | der Alltag; bündeln mehrere Schritte. `new mcp` kennt auch `--requires-auth`, `--auth-client-id`, `--auth-scopes` und `--non-interactive` |
| Stand und Account Linking | `list`, `status`, `configure-account-linking`, `get-account-linking` | eigene Add-ons und Deployments abfragen, Account Linking mit `--addon-id` einrichten bzw. je Stufe lesen |
| Katalog | `alexa-ai catalog …` (`create-catalog`, `upload-catalog`, `associate-catalog-with-addon`, `list-catalogs`, `get-catalog`, `list-catalog-uploads`, `get-content-upload-by-id`) | Daten zu Orten (Point of Interest) und Events anlegen, hochladen, mit dem Add-on verknüpfen – nur, wenn das Add-on solche Daten braucht |
| Metriken | `alexa-ai metrics list-addon-metrics`, `get-addon-metrics` | Nutzung nach dem Go-live: verfügbare Metriken finden, Zeitreihen abfragen |

- Jeder Befehl ruft eine oder mehrere Operationen der Alexa Add-on API (AAPI) auf, der REST-API für den Lebenszyklus eines Add-ons. Was die CLI nicht abdeckt, geht über die AAPI.
- `configure` und `new` laufen nur lokal und sind gefahrlos. Alles andere spricht mit Amazon; `submit` und Uploads in den Katalog vorher bestätigen lassen.

## Regeln

- Zugangsdaten (Login with Amazon, OAuth Client Secret) nie im Chat erfragen, ausgeben, in Dateien wie `.env` schreiben oder committen. Die Anmeldung macht die Person im Browser; ein Client Secret setzt sie selbst im eigenen Terminal als Umgebungsvariable, der Agent prüft nur, ob sie gesetzt ist.
- Name, Texte, Deploy und Submit jeweils vom Menschen bestätigen lassen.
- Datenschutz- und Nutzungsbedingungen-URL nicht erfinden; fehlen sie, nachfragen. Die Seiten selbst (beide müssen Aufbewahrung, Löschung und Nutzung der Daten offenlegen) schreibt der Skill [mcp-public-docs](../mcp-public-docs/SKILL.md).
- Die Alexa+-Doku ist jung und ändert sich. Widerspricht sie diesem Skill, gilt die Doku; den Widerspruch als Erkenntnis festhalten (unten).

## Erkenntnisse festhalten

Eine Ablehnung in der Zertifizierung ist nicht schlimm; ihre Befunde gehen aber immer in diesen Skill zurück: im Repo des Plugins direkt, sonst als Vorschlag (unten), nie in den Ordner des installierten Skills. Ablauf und Learnings-Log: [review-feedback.md](../leno-guide/references/review-feedback.md).

- **Zum Projekt** (Add-on-ID, Entscheidungen, Fehlermeldungen von `deploy`, Rückmeldungen aus der Zertifizierung): in `docs/alexa-addon.md` im Repo des Servers, mit Datum.
- **Allgemein über Alexa+** (CLI-Verhalten, neue oder geänderte Doku, Antworten auf die offenen Fragen unten): in der Abschlussmeldung als „Vorschlag für den Skill alexa-plus-mcp“, je Punkt mit Datum, Quelle und „geprüft“ oder „Vermutung“ – ohne Namen, URLs, IDs oder Inhalte aus dem Projekt. Der Mensch entscheidet, ob der Punkt ins Plugin kommt.

## Was die Doku offenlässt

Stand 2026-12-16, beim ersten echten Durchlauf klären und festhalten:

- Wo Redirect-URIs für Account Linking herkommen und in welche Allow-List des eigenen Authorization Servers sie gehören; der QuickStart nennt sie nicht.
- Welchen User-Agent und welche Header Alexa an den MCP-Server sendet (wichtig für eine Weiche bei mehreren Clients).
- Welche Fehler `alexa-ai deploy` bei einem ungültigen `addon.json` meldet.
- Der Abschnitt „Security and data policies“ im QuickStart ist leer; Datenumgang regeln bisher die Policy Requirements (`references/certification.md`). Vor dem Submit erneut prüfen.
- Dauer der Zertifizierung, Testkonten für Prüfer und Umgang mit einer Ablehnung.
- Ob es einen Weg unter Windows oder WSL gibt; die Doku nennt macOS und Ubuntu.

## Grenzen

- Der Skill deployt, testet oder reicht nichts ohne Freigabe ein und ändert keinen Server von selbst.
- Was Amazon in der Zertifizierung entscheidet, sagt der Skill nicht voraus.
- Verwandt: Denselben Server im Claude-Verzeichnis einreichen beschreibt der Skill [claude-connector-listing](../claude-connector-listing/SKILL.md). Claude erwartet bei 401 den Header `WWW-Authenticate` mit `resource_metadata` und unterstützt Dynamic Client Registration; Alexa+ verlangt 401 ohne diesen Header und einen vorab angelegten OAuth-Client.

## Verwandte Skills

- [claude-connector-listing](../claude-connector-listing/SKILL.md): denselben Server im Claude-Verzeichnis einreichen
- [mcp-public-docs](../mcp-public-docs/SKILL.md): Datenschutzerklärung, Nutzungsbedingungen und Support-Seite dafür schreiben
- [healthz-live-commit](../healthz-live-commit/SKILL.md): zeigen, welcher Stand des Servers läuft

## Quellen

Geprüft am 2026-12-16.

- QuickStart (Server-Anforderungen, addon.json, Deploy; zuletzt geändert 2026-12-03): <https://developer.amazon.com/docs/alexaplus/add-ons/mcp-toolkit-quickstart.html>
- Überblick MCP Toolkit (MCP-Spezifikation 2025-11-25, MCP Apps; zuletzt geändert 2026-12-03): <https://developer.amazon.com/docs/alexaplus/add-ons/mcp-toolkit-overview.html>
- Entwicklungsumgebung (Node, AWS, CodeArtifact; zuletzt geändert 2026-07-15): <https://developer.amazon.com/docs/alexaplus/add-ons/set-up-your-development-environment>
- Mit dem Coding-Assistenten bauen (offizielle Agent Skills, Client Secret; zuletzt geändert 2026-12-04): <https://developer.amazon.com/docs/alexaplus/add-ons/build-an-alexa-add-on-with-your-coding-assistant>
- CLI-Referenz (Befehlsarten, Katalog, Metriken, `test`; zuletzt geändert 2026-11-10): <https://developer.amazon.com/docs/alexaplus/add-ons/alexa-ai-cli-reference.html>
- MCP-Add-on anlegen (gleiche Anforderungen und Felder wie der QuickStart; zuletzt geändert 2026-07-14): <https://developer.amazon.com/en-US/docs/alexaplus/add-ons/category-sdk-create-mcp-addon.html>
- Certification Guidelines (zuletzt geändert 2026-07-10): <https://developer.amazon.com/en-US/docs/alexaplus/add-ons/certification-guidelines.html>
- Functional Requirements (zuletzt geändert 2026-07-21): <https://developer.amazon.com/docs/alexaplus/add-ons/functional-requirements.html>
- Policy Requirements (zuletzt geändert 2026-07-21): <https://developer.amazon.com/docs/alexaplus/add-ons/policy-requirements.html>
- Protected Resource Metadata: <https://www.rfc-editor.org/rfc/rfc9728>
