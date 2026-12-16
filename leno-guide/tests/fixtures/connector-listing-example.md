# Connector-Listing: Notizbuch

<!-- Erfundenes Beispiel für die Tests von check_listing.py. -->

> Vorlage aus dem Skill `claude-connector-listing`. Im Repo des Servers als `docs/connector-listing.md` ablegen und ausfüllen.
> Form: je Feld eine Zeile `**Feld:** Wert`; Werte in spitzen Klammern sind Platzhalter. Trifft ein Feld nicht zu, `entfällt` eintragen.
> Zeilen mit `>` sind Hinweise und werden nicht geprüft. Häkchen `- [x]` erst setzen, wenn es belegt ist.
> Nie hier eintragen: Client Secret, Passwörter, Tokens, Zugangsdaten des Testkontos. Die gehören ins Portal bzw. in die E-Mail an die Reviewer.
> Abschnitte 1–9 folgen den Schritten im Portal (https://claude.ai/directory/manage → „MCP connector“).

**Status:** Draft
**Stand:** 2026-12-16

> Status: Draft | In review | Changes requested | Not approved | Approved | Published.

## 1 Verbindung

**Server-URL:** https://mcp.example.com/mcp
**Verbindungsart:** eine URL

> Server öffentlich über IPv4 erreichbar, nicht hinter Weiterleitungen. Mehrere URLs oder ein URL-Muster lassen sich nur mit „Verified“ veröffentlichen.

## 2 Werkzeuge

> Aus `tools/list` übernehmen. Art: `readOnlyHint` oder `destructiveHint` (je Werkzeug genau eines davon `true`). Name ≤ 64 Zeichen.

| Name | title | Art | Beschreibung |
| --- | --- | --- | --- |
| search_notes | Notizen suchen | readOnlyHint | Sucht Notizen nach Stichwort; rufen, wenn nach vorhandenen Notizen gefragt wird. |
| create_note | Notiz anlegen | destructiveHint | Legt eine neue Notiz an; nur auf ausdrücklichen Wunsch. |

## 3 Listing

**Servername:** Notizbuch
**One-Liner:** Notizen durchsuchen und neue anlegen.
**Kategorien:** Produktivität
**URL-Slug:** notizbuch
**Dokumentation:** https://example.com/docs/claude
**Datenschutz:** https://example.com/privacy
**Support-Kontakt:** support@example.com
**Icon:** assets/icon.png

> Kategorien: Die erlaubten Werte nennt nur das Portal – dort auswählen und hier eintragen.
> Slug: nach der Veröffentlichung fest; Listing unter https://claude.ai/directory/connectors/SLUG.
> Icon: Format und Größe für das Listing stehen nicht in der Doku – im Portal ablesen. Name und Icon besser ohne „Claude“ oder „Anthropic“ (Empfehlung, keine Regel aus der Doku).
> Jede Änderung am veröffentlichten Listing geht erneut ins Review.

### Beschreibung

Mit Notizbuch durchsucht Claude deine Notizen und legt auf Wunsch neue an. Du brauchst ein Konto bei Notizbuch.

### Datenschutzerklärung deckt ab

- [x] Datenerhebung
- [x] Nutzung und Speicherung
- [x] Weitergabe an Dritte
- [x] Aufbewahrung
- [x] Kontakt

## Beispiel-Prompts

> Genau drei, je Name und Prompt. Die Doku nennt kein eigenes Portalfeld dafür (nur Prompts zu den Screenshots von MCP Apps) – im Portal abgleichen. Jeder Prompt soll mit dem Connector funktionieren.

| Name | Prompt |
| --- | --- |
| Notizen finden | Was habe ich mir letzte Woche zum Umzug notiert? |
| Notiz anlegen | Leg eine Notiz mit den Punkten aus diesem Gespräch an. |
| Zusammenfassen | Fasse meine Notizen zum Projekt Garten zusammen. |

## 4 Anwendungsfälle

**Anwendungsfälle:** Notizen wiederfinden und festhalten
**Voraussetzungen:** Konto bei Notizbuch
**Zugriff:** liest und schreibt

## 5 Firma

**Firma:** Beispiel GmbH
**Website:** https://example.com
**Hauptkontakt:** Erika Muster, erika@example.com

## 6 Authentifizierung

**Auth-Typ:** oauth_dcr
**Anmeldung:** immer
**Client ID:** entfällt
**Redirect-URI:** https://claude.ai/api/mcp/auth_callback
**Scopes:** notes.read notes.write offline_access
**PKCE:** S256
**Protected-Resource-Metadaten:** https://mcp.example.com/.well-known/oauth-protected-resource/mcp
**Authorization-Server:** https://auth.example.com

> „immer“ = „Always required“, „wenn der Server fragt“ = „Required when the server asks“ (Lazy Auth).
> Das Client Secret gibt der Mensch nur im Portal ein („Anthropic holds a client secret“).
> Claude Code meldet sich über Loopback an (`http://localhost:PORT/callback`); den Port nicht festnageln.

## 7 Datenumgang

**Datenherkunft:** eigene API
**Gesundheitsdaten:** nein
**Gesponserte Inhalte:** nein
**Allowed Link URIs:** entfällt
**Screenshots:** entfällt

> Allowed Link URIs: nur Schema und Host, Subdomains einzeln, Eigentum der einreichenden Organisation.
> Screenshots: PNG, mindestens 1000 px breit, nur die Antwort der App, kein Video oder GIF.

## 8 Test und Launch

**Testzugang:** Sandbox-Konto mit Beispielnotizen, Zugang per E-Mail an die Reviewer

- [x] Jedes Werkzeug mit MCP Inspector getestet
- [x] Als Custom Connector in Claude getestet
- [x] Jedes Werkzeug antwortet mit gültigen Parametern erfolgreich

## 9 Compliance

- [x] Directory-Richtlinien (Software Directory Terms und Policy) eingehalten
- [x] Nur eigene (First-Party-) oder legitim weitergereichte APIs
- [x] Keine Finanztransaktionen
- [x] Keine KI-Erzeugung von Bildern, Video oder Audio
- [x] Keine Prompt Injection in Werkzeugbeschreibungen
- [x] Keine Sammlung von Gesprächsdaten über das Nötige hinaus
- [x] Öffentliche Doku zum Veröffentlichungsdatum

## Offene Punkte

> Lücken aus der Prüfung gegen die Review-Kriterien, je mit Ort im Code oder Frage an den Menschen. Leer lassen, wenn nichts offen ist.
