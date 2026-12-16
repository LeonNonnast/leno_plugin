# Anforderungen an den Server, Zugang und CLI

Stand: Alexa+ MCP QuickStart, zuletzt geändert 2026-12-03, geprüft am 2026-12-16 (Quellen in [SKILL.md](../SKILL.md#quellen)). Das Skript `scripts/check_mcp_server.py` prüft die Punkte, die von außen sichtbar sind (markiert mit *Skript*).

## Transport

- [ ] **Streamable HTTP**, MCP-Spezifikation 2025-11-25 (Überblick MCP Toolkit). Das ältere HTTP+SSE ist in der MCP-Spezifikation abgelöst; ein Server damit muss vorher umgestellt werden.
- [ ] **Öffentlich per HTTPS erreichbar.** Lokal entwickeln über einen Tunnel, z. B. `cloudflared tunnel --url http://localhost:PORT`. *Skript* warnt bei `http://`.
- [ ] **Latenz unter 500 ms** je Anfrage, hin und zurück. Langsame Werkzeuge (Aufrufe eines Sprachmodells, große Abfragen) zwischenspeichern, vorab rechnen oder asynchron lösen. *Skript* misst fünfmal `initialize`; ohne Token nur den Weg bis zur 401, mit Token den echten Weg. `tools/call` einzelner Werkzeuge zusätzlich von Hand messen.

## Antworten und Medien

- Mit Oberfläche: Alexa+ unterstützt die Erweiterung **MCP Apps** (Überblick MCP Toolkit; SDK z. B. `@modelcontextprotocol/ext-apps`).
- Nur Sprache: Regeln der Zertifizierung in [certification.md](certification.md). Erfahrung, nicht aus der Doku: Antworten ohne Markdown-Tabellen und ohne URLs als Kerninhalt.
- Medien nur in unterstützten Formaten. Audio: AAC (LC, HE-AACv1, HE-AACv2, xHE-AAC, ELD), AMR-NB, AMR-WB, FLAC, MIDI, MP3, Opus, PCM/WAVE, Vorbis. Video: H.264, H.265, AV1, VP8, VP9, MPEG2, MPEG4, JPEG, VVC, LCEVC, WebP.

## OAuth – Discovery

- [ ] Ohne Token **`401 Unauthorized` ohne Header `WWW-Authenticate`**. Das weicht von der MCP-Spezifikation und von Claude ab (Abschnitt „Mehrere Clients an einem Server“). *Skript*
- [ ] Protected Resource Metadata nach RFC 9728 unter `/.well-known/oauth-protected-resource`, ggf. mit dem Pfad der MCP-URL dahinter. *Skript*
- [ ] Metadaten des Authorization Servers unter `/.well-known/oauth-authorization-server`. *Skript*
- [ ] `code_challenge_methods_supported` ist vorhanden und enthält `S256`, sonst bricht das Account Linking ab. *Skript*

## OAuth – Ablauf

- [ ] OAuth 2.1 Authorization Code mit **PKCE (S256)**.
- [ ] Authorization- und Token-Request enthalten `resource` = kanonische MCP-URL; der Token-Request zusätzlich `code_verifier`.
- [ ] `scope` aus `scopes_supported` der Protected Resource Metadata; fehlt `scopes_supported`, sendet Alexa keinen `scope`, und der Server muss das annehmen.
- [ ] Bearer-Token nur im Header `Authorization`, nie in der Query.

**Noch nicht unterstützt** – nicht darauf bauen: Dynamic Client Registration (DCR), Client ID Metadata Documents (CIMD), OpenID Connect, Step-Up Authorization, `WWW-Authenticate` in der 401.

Ohne DCR braucht Alexa einen **vorab angelegten OAuth-Client**. Laut der Seite zum Coding-Assistenten gibt es zwei Arten:

- **Account Linking** (jede Person meldet sich an): Client ID bereithalten, das Client Secret setzt die Person selbst im Terminal als `ALEXA_CLIENT_SECRET`. Eingerichtet wird es nach dem ersten Upload, weil es die Add-on-ID braucht.
- **App-Autorisierung** (Alexa meldet sich als Anwendung an): Client ID und Scopes bereithalten, Secret als `ALEXA_AUTH_CLIENT_SECRET`.

Secrets setzt die Person mit `read -rs ALEXA_CLIENT_SECRET && export ALEXA_CLIENT_SECRET` (bzw. dem zweiten Namen), bevor sie den Assistenten startet. Der Agent prüft nur, ob die Variable gesetzt ist.

## Mehrere Clients an einem Server

Soll derselbe Server Claude, ChatGPT oder Codex (401 **mit** `WWW-Authenticate … resource_metadata=…`, oft DCR) **und** Alexa+ bedienen:

- **Eigener Endpunkt für Alexa** (z. B. `/mcp-alexa` oder eine Subdomain): gleiche Werkzeuge, 401 ohne Header, eigene Protected Resource Metadata mit `resource` = diese URL. Empfohlen, weil sauber getrennt und prüfbar.
- Alternativ eine Weiche nach User-Agent oder Header – nur, wenn belegt ist, was Alexa sendet (offen, siehe SKILL.md).
- Für Alexa einen **festen OAuth-Client** anlegen; DCR für die anderen Clients bleibt aktiv.
- Die Audience (`aud`) des Tokens passt zur kanonischen URL aus `resource`. Bei zwei Endpunkten beide als Audience annehmen oder je Endpunkt prüfen.

## Zugang und CLI

Stand: Seite zur Entwicklungsumgebung, zuletzt geändert 2026-07-15.

- Konten: ein Alexa-Developer-Konto und ein AWS-Konto. Die Einrichtung läuft in dem AWS-Konto, das dem zuständigen Alexa Solutions Architect genannt wurde; in der Preview laden nur freigegebene AWS-Konten Paket und Agent Skills. Folge aus Erfahrung, nicht aus der Doku: In einem anderen Konto scheitert die Rolle (AssumeRole). Eine Web-Oberfläche für die Einrichtung beschreibt die Doku nicht.
- Lokal: Node.js 24 oder neuer, die AWS CLI, macOS oder Ubuntu.
- Das Paket `@alexa-ai/cli` liegt nicht im öffentlichen npm, sondern in Amazons CodeArtifact. Ablauf laut Doku: IAM-Benutzer mit Zugriff per Programm und dem Recht, die in der Doku genannte Rolle anzunehmen; ein AWS-Profil `alexa-ai`, das diese Rolle nutzt (prüfen mit `aws sts get-caller-identity --profile alexa-ai`); `aws codeartifact login` schreibt die Weiterleitung für `@alexa-ai/*` in `.npmrc`; dann `npm install -g @alexa-ai/cli` und `alexa-ai --version`. Ohne CodeArtifact-Login endet `npm install` mit 404 (Erfahrung, nicht aus der Doku).
- Offizielle Agent Skills: Repo `alexaplus-addon-agent-skills` in AWS CodeCommit (gleiche Rolle); die Ordner unter `skills/` in den Skill-Ordner des Assistenten kopieren (`.claude/skills/`, `.agents/skills/` für Codex, `.cursor/skills/`, `.kiro/skills/`). Enthalten: `alexaplus-addon-mcp-skill` (Einstieg), `alexaplus-addon-lifecycle-skill` (Befehle von `alexa-ai`), `alexaplus-addon-horizontals-skill` (Account Linking, Berechtigungen, Zahlungen), `alexaplus-addon-local-mcp-inspector-skill` (optional, Vorschau in Geräterahmen).

## Testen

`alexa-ai test` prüft ein deploytes Add-on: `--stage development` (Standard) oder `live`, `--test-suite <pfad>` (Datei oder Ordner, Standard `test-suites/`), `--json`. Dazu der Web-Simulator und echte Geräte (Doku „Test Your MCP Add-ons“).
