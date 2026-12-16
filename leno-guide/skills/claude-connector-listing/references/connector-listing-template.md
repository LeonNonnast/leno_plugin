# Connector-Listing: <Servername>

> Vorlage aus dem Skill `claude-connector-listing`. Im Repo des Servers als `docs/connector-listing.md` ablegen und ausfüllen.
> Form: je Feld eine Zeile `**Feld:** Wert`; Werte in spitzen Klammern sind Platzhalter. Trifft ein Feld nicht zu, `entfällt` eintragen.
> Zeilen mit `>` sind Hinweise und werden nicht geprüft. Häkchen `- [x]` erst setzen, wenn es belegt ist.
> Nie hier eintragen: Client Secret, Passwörter, Tokens, Zugangsdaten des Testkontos. Die gehören ins Portal bzw. in die E-Mail an die Reviewer.
> Abschnitte 1–9 folgen den Schritten im Portal (https://claude.ai/directory/manage → „MCP connector“).

**Status:** Draft
**Stand:** <JJJJ-MM-TT>

> Status: Draft | In review | Changes requested | Not approved | Approved | Published.

## 1 Verbindung

**Server-URL:** <https-URL des MCP-Endpunkts>
**Verbindungsart:** <eine URL | mehrere URLs | URL-Muster>

> Server öffentlich über IPv4 erreichbar, nicht hinter Weiterleitungen. Mehrere URLs oder ein URL-Muster lassen sich nur mit „Verified“ veröffentlichen.

## 2 Werkzeuge

> Aus `tools/list` übernehmen. Art: `readOnlyHint` oder `destructiveHint` (je Werkzeug genau eines davon `true`); am Server setzt jedes Werkzeug zusätzlich `openWorldHint` ausdrücklich. Name ≤ 64 Zeichen. Beschreibungen ohne Verweise auf andere Werkzeuge.

| Name | title | Art | Beschreibung |
| --- | --- | --- | --- |
| <werkzeug_name> | <Titel> | <readOnlyHint \| destructiveHint> | <was es tut, wann man es ruft> |

## 3 Listing

**Servername:** <Anzeigename, ≤ 100 Zeichen>
**One-Liner:** <Kurzbeschreibung, ≤ 200 Zeichen>
**Kategorien:** <1 bis 5, durch Komma getrennt>
**URL-Slug:** <kleinbuchstaben-und-bindestriche>
**Dokumentation:** <https-URL der öffentlichen Doku>
**Datenschutz:** <https-URL der Datenschutzerklärung>
**Support-Kontakt:** <E-Mail-Adresse oder https-URL>
**Icon:** <Pfad zur Datei oder https-URL>

> Kategorien: Die erlaubten Werte nennt nur das Portal – dort auswählen und hier eintragen.
> Slug: nach der Veröffentlichung fest; Listing unter https://claude.ai/directory/connectors/SLUG.
> Icon: Format und Größe für das Listing stehen nicht in der Doku – im Portal ablesen. Öffentliche Icon URL auf `.png`, `.svg`, `.jpg` oder `.webp` eintragen, nicht leer lassen; ohne sie zählt das Favicon der Hauptdomain, das Google nur langsam einliest (laut Review-Rückmeldung). Name und Icon besser ohne „Claude“ oder „Anthropic“ (Empfehlung, keine Regel aus der Doku).
> Jede Änderung am veröffentlichten Listing geht erneut ins Review.

### Beschreibung

<Text der Detailkarte, ≤ 2000 Zeichen. Was der Connector kann, für wen, was man braucht. Anthropic übernimmt ihn unverändert. Verarbeitet der Dienst Daten über Kinder oder Jugendliche, gehört ein Absatz zur Nutzung dieser Daten hierher.>

### Datenschutzerklärung deckt ab

- [ ] Datenerhebung
- [ ] Nutzung und Speicherung
- [ ] Weitergabe an Dritte
- [ ] Aufbewahrung
- [ ] Kontakt

## Beispiel-Prompts

> Genau drei, je Name und Prompt. Die Doku nennt kein eigenes Portalfeld dafür (nur Prompts zu den Screenshots von MCP Apps) – im Portal abgleichen. Jeder Prompt soll mit dem Connector funktionieren.

| Name | Prompt |
| --- | --- |
| <Name 1> | <Prompt 1> |
| <Name 2> | <Prompt 2> |
| <Name 3> | <Prompt 3> |

## 4 Anwendungsfälle

**Anwendungsfälle:** <wofür Menschen den Connector nutzen>
**Voraussetzungen:** <was Nutzer brauchen, z. B. Konto oder Plan beim Dienst>
**Zugriff:** <liest | schreibt | liest und schreibt>

## 5 Firma

**Firma:** <Name der einreichenden Organisation>
**Website:** <https-URL>
**Hauptkontakt:** <Name und E-Mail-Adresse>

## 6 Authentifizierung

**Auth-Typ:** <oauth_dcr | oauth_cimd | oauth_anthropic_creds | custom_connection | static_headers | none>
**Anmeldung:** <immer | wenn der Server fragt>
**Client ID:** <nur bei oauth_anthropic_creds, sonst entfällt>
**Redirect-URI:** <bei OAuth https://claude.ai/api/mcp/auth_callback, sonst entfällt>
**Scopes:** <Liste der Scopes, sonst entfällt>
**PKCE:** <S256, ohne OAuth entfällt>
**Protected-Resource-Metadaten:** <https-URL von /.well-known/oauth-protected-resource…, ohne OAuth entfällt>
**Authorization-Server:** <Issuer-URL (erster Eintrag in authorization_servers), ohne OAuth entfällt>

> „immer“ = „Always required“, „wenn der Server fragt“ = „Required when the server asks“ (Lazy Auth).
> Das Client Secret gibt der Mensch nur im Portal ein („Anthropic holds a client secret“).
> Claude Code meldet sich über Loopback an (`http://localhost:PORT/callback`); den Port nicht festnageln.

## 7 Datenumgang

**Datenherkunft:** <eigene API | Partner mit Erlaubnis | Dritte>
**Gesundheitsdaten:** <ja | nein>
**Gesponserte Inhalte:** <ja | nein>
**Allowed Link URIs:** <https-Origins oder eigenes Schema, sonst entfällt>
**Screenshots:** <bei MCP Apps 3–5 PNG-Dateien, je mit Prompt-Text, sonst entfällt>

> Allowed Link URIs: nur Schema und Host, Subdomains einzeln, Eigentum der einreichenden Organisation.
> Screenshots: PNG, mindestens 1000 px breit, nur die Antwort der App, kein Video oder GIF.

## 8 Test und Launch

**Testzugang:** <wie Reviewer an ein Sandbox-Konto mit Beispieldaten kommen (Zugangsdaten per E-Mail); für „Community“ entfällt>

- [ ] Jedes Werkzeug mit MCP Inspector getestet
- [ ] Als Custom Connector in Claude getestet
- [ ] Jedes Werkzeug antwortet mit gültigen Parametern erfolgreich

## 9 Compliance

- [ ] Directory-Richtlinien (Software Directory Terms und Policy) eingehalten
- [ ] Nur eigene (First-Party-) oder legitim weitergereichte APIs
- [ ] Keine Finanztransaktionen
- [ ] Keine KI-Erzeugung von Bildern, Video oder Audio
- [ ] Keine Prompt Injection in Werkzeugbeschreibungen
- [ ] Keine Sammlung von Gesprächsdaten über das Nötige hinaus
- [ ] Öffentliche Doku zum Veröffentlichungsdatum

## Offene Punkte

> Lücken aus der Prüfung gegen die Review-Kriterien, je mit Ort im Code oder Frage an den Menschen. Leer lassen, wenn nichts offen ist.
