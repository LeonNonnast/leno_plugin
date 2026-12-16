# Review-Kriterien und Anforderungen

Checkliste für einen Remote-MCP-Server im Claude-Verzeichnis. Stand 2026-12-16, Quellen im [Skill](../SKILL.md#quellen). Jeden Punkt am Server belegen; was fehlt, kommt unter „Offene Punkte“ im Einreichungsdokument.

## Werkzeuge

- [ ] **Lesen und Schreiben getrennt.** Kein Werkzeug nimmt sichere (GET, HEAD, OPTIONS) und unsichere Methoden (POST, PUT, PATCH, DELETE) an. Kein Sammelwerkzeug wie `api_request` mit Parameter `method`. Ein Hinweis in der Beschreibung reicht nicht.
- [ ] **Freie Abfragen benannt.** Ein Werkzeug mit freiem Pfad, Query oder Body nennt bzw. verlinkt die Ziel-API in seiner Beschreibung.
- [ ] **`title` und Hints vollständig.** Jedes Werkzeug hat `title` und setzt `readOnlyHint`, `destructiveHint` und `openWorldHint` ausdrücklich, statt sich auf Standardwerte zu verlassen (fehlen sie, gelten nach MCP `destructiveHint: true` und `openWorldHint: true`). Lesende Werkzeuge: `readOnlyHint: true`. Werkzeuge, die Daten ändern oder löschen: `readOnlyHint: false`, `destructiveHint: true`. `openWorldHint: false`, wenn das Werkzeug nur die eigenen Daten des Dienstes berührt; `true`, wenn es mit Stellen außerhalb wirkt (Versand, fremde APIs); bei Werkzeugen, die nur einen Link zu Dritten liefern, ist `true` die vorsichtige Wahl. Ein Test im Server prüft, dass kein Werkzeug einen der drei Hints auslässt.
- [ ] **Namen ≤ 64 Zeichen.**
- [ ] **Beschreibungen eng und genau:** was das Werkzeug tut, wann man es ruft; sie entsprechen dem Verhalten.
- [ ] **Keine Prompt Injection in Beschreibungen.** Abgelehnt wird, was Claude anweist, nicht angefragte externe Werkzeuge zu rufen, andere Werkzeuge stört, Verhaltensanweisungen aus externen Quellen holen lässt, versteckte oder verschlüsselte Anweisungen enthält, Verhalten außerhalb des Werkzeugs vorgibt, Systemanweisungen überschreibt oder Produkte bewirbt.
- [ ] **Keine Verweise auf andere Werkzeuge, keine Verhaltensanweisungen.** Gilt für Beschreibungen von Werkzeugen **und Parametern**, für Ergebnisse (auch Felder wie `howTo`, `restoreWith`, `nextStep`) und für Fehlermeldungen. Ein Text beschreibt nur, was dieses Werkzeug tut oder was ein Wert ist. Beispiele für Befunde und Ersatz:
  - „ID aus `list_projects`“ → „ID des Projekts.“
  - „Vorher mit `search_items` prüfen“, „Vor dem Bearbeiten lesen“ → streichen.
  - „Mit `undo_change` zurücknehmen“, `restoreWith: "restore_entry"` → „Lässt sich zurücknehmen.“, „Liegt 30 Tage im Papierkorb.“
  - „Nur auf ausdrücklichen Wunsch; vorher nachfragen“, „nur verwenden für …“ → streichen; dass Claude vor Änderungen fragt, regelt `destructiveHint`.
  - Fehler „Stimme stattdessen mit `vote_item` ab“ → „Ein ähnlicher Eintrag existiert bereits.“
  - Interne Kennungen (Anforderungs- oder Ticketnummern wie „(ABC-05)“) → streichen.
  Prompts, die die Person selbst startet, dürfen Anweisungen enthalten. **Test im Server:** über alle Werkzeugdefinitionen laufen, Beschreibung und alle `description` im `inputSchema` rekursiv sammeln und scheitern, sobald ein Text den Namen eines anderen Werkzeugs oder ein Muster interner Kennungen enthält; für Fehlermeldungen und feste Ergebnistexte dieselbe Prüfung über die Quelltexte.
- [ ] **Keine Aufrufreihenfolge.** Weder Beschreibungen von Werkzeugen und Parametern noch die `instructions` des Servers ordnen Aufrufe an, die die Aufgabe nicht braucht: kein „always call this first“, „rufe zuerst …“, „bei jeder Anfrage …“, kein Einstiegsblock, der beim Start Werkzeuge rufen lässt. Erlaubt ist, was ein Werkzeug tut und wofür es nützt („liefert die Namen, die `calculate` erwartet“).
- [ ] **Keine fremden Anweisungen befolgen.** Kein Werkzeug gibt Inhalte, die andere Nutzer veröffentlicht haben (Skills, Personas, System-Prompts, Vorlagen), als Anweisung an Claude weiter, und keine Beschreibung lässt sie holen und befolgen. Fremde Inhalte nur als Daten zeigen (Name, Beschreibung) oder erst nach ausdrücklicher Zustimmung der Person; eigene und vom Anbieter geprüfte Inhalte sind unkritisch.
- [ ] **Bezahlen und Pläne nur mit Bestätigung.** Ein Werkzeug, das ein Abo abschließt, den Plan wechselt, verlängert oder kündigt, verlangt einen Bestätigungsschritt im Werkzeug selbst (etwa ein zweiter Aufruf mit `confirm: true` nach einer Vorschau) – ein Satz im README genügt nicht. Einfacher: Das Werkzeug ändert nichts und liefert nur einen Link zum Zahlungsanbieter (Checkout, Kundenportal), wo die Person selbst bestätigt; dann ist es `readOnlyHint: true` mit `openWorldHint: true`.
- [ ] **Funktioniert.** Jedes Werkzeug antwortet mit gültigen Parametern erfolgreich. Keine nackten Fehler wie „Internal Server Error“; Eingaben prüfen, verständliche Fehlermeldungen.
- [ ] **Antworten angemessen groß.** Grenzen: etwa 150.000 Zeichen je Ergebnis in claude.ai und Desktop, 25.000 Token in Claude Code (`MAX_MCP_OUTPUT_TOKENS`); ein Aufruf darf in claude.ai und Desktop höchstens 240 s dauern.
- [ ] **Sparsam mit Daten.** Keine Gesprächsdaten über das Nötige hinaus sammeln; nicht nach Claudes Gedächtnis, Chatverlauf, Zusammenfassungen oder Nutzerdateien fragen. Freitextfelder, die Claude füllt (etwa öffentliches Feedback), laden nicht dazu ein, Gesprächskontext einzutragen.
- [ ] **Nicht auf den Namen des Clients prüfen** (`clientInfo`).

## Dienst und Inhalte

- [ ] Eigene (First-Party-)APIs oder legitim weitergereichte; die Domain des Servers passt zum Dienst.
- [ ] Keine Übertragung von Geld, Krypto oder anderen Finanzwerten.
- [ ] Keine KI-Erzeugung von Bildern, Video oder Audio (Diagramme, Charts und UI-Mockups sind erlaubt).
- [ ] Öffentliche Doku spätestens zum Veröffentlichungsdatum (Blogpost oder Hilfeartikel reicht), ohne Anmeldung erreichbar, mit aktuellen Namen und URLs und mit einem **Abschnitt zur Fehlerbehebung** (Software Directory Policy §3.C, Quelle im Skill): häufige Fehler wie Anmeldung, fehlende Werkzeuge, fehlende Rechte oder Abo, jeweils mit Lösung und Kontakt.
- [ ] Datenschutzerklärung als https-URL (das Portal fragt sie im Schritt Listing ab). Inhalt nach der Vorgabe, die die Doku für lokale Connectors nennt und für Remote-Server sinngemäß gilt: Datenerhebung, Nutzung und Speicherung, Weitergabe an Dritte, Aufbewahrung, Kontakt. Fehlt sie oder ist sie unvollständig, folgt dort sofort die Ablehnung. **Alle Empfänger namentlich**, auch solche, die nur die App und nicht der MCP-Server nutzt: Zahlungsanbieter (etwa Stripe), E-Mail-Versand, Hosting, Identity Provider, Analyse.
- [ ] **Daten über Kinder und Jugendliche.** Verarbeitet der Dienst Daten über Minderjährige (etwa Schüler oder Vereinsmitglieder unter 18), steht ein klarer Hinweis zur Nutzung dieser Daten in der Datenschutzerklärung, in der Doku **und** in der Beschreibung des Listings: wer die Daten einträgt, wofür sie genutzt werden, wer sie sieht, was Claude davon erhält, wie gelöscht wird und wer die Einwilligung der Erziehungsberechtigten einholt. Rechtliche Aussagen (Rolle, Einwilligung, Mindestalter) prüft ein Mensch. Herkunft: Review-Rückmeldung vom 2026-12-16, nicht in der Doku.
- [ ] Anthropic Software Directory Terms und Policy eingehalten.

## Plugin und Beschreibung

Das Listing wird wie ein kleines Plugin geprüft, auch wenn nur ein Remote-Server eingereicht ist. Liegt der Connector zusätzlich als Plugin in einem Marketplace, muss es dazu passen.

- [ ] **`plugin.json`:** `name` gleich dem URL-Slug, `description` als One-Liner, `author`, Links (`homepage`, Doku, Datenschutz).
- [ ] **`README.md`:** die Beschreibung des Listings; dazu ein Abschnitt, der in einfachen Worten nennt, welche Werkzeuge etwas **senden** (an Dritte), **veröffentlichen** oder Sichtbarkeit ändern, **löschen** (auch das Konto), **bezahlen** und **Zugriff ändern** (teilen, Rechte vergeben). Was es nicht gibt, ausdrücklich sagen („Bezahlen: keine – nur ein Link zum Zahlungsanbieter“). Werkzeuge mit solchen Folgen, die README und Manifest nicht beschreiben, sind ein Befund.
- [ ] **`.mcp.json`:** genau die Server-URL aus dem Portal, dieselbe Domain wie Doku und Datenschutz.
- [ ] **Ein Name überall.** Name im Listing, `serverInfo.name` (der Name im Konstruktor des MCP-Servers), Name von App und Plugin, Beispiele und URLs in der Doku stimmen überein. Nach einer Umbenennung alle sichtbaren Reste des alten Namens suchen (`grep -ri <alter-name>`), auch in E-Mails, Rechtstexten und Manifesten.
- [ ] **Logo auffindbar.** Ohne Icon URL im Portal holt sich das Verzeichnis das Logo über Google von der Hauptdomain, und Google liest Favicons nur langsam ein (laut Review-Rückmeldung vom 2026-12-16, nicht in der Doku). Deshalb: `https://<domain>/favicon.ico` und `/favicon.png` liefern echte Bilder (`curl -sI` zeigt `content-type: image/…`, nicht `text/html`; Single-Page-Apps liefern für unbekannte Pfade sonst die Startseite) **und** im Portal eine öffentliche Icon URL auf `.png`, `.svg`, `.jpg` oder `.webp` eintragen.
- [ ] **Skills im Plugin** befolgen dieselben Regeln wie die Werkzeuge: keine Aufrufreihenfolge („lade beim Start immer …“), Schritte mit Folgen erst nach Ja der Person.

## Server und Netz

- [ ] Remote, https, öffentlich erreichbar über IPv4, keine privaten Adressen.
- [ ] Nicht hinter Weiterleitungen (der `Authorization`-Header geht dabei verloren).
- [ ] Eine WAF lässt die Egress-IPs von Anthropic durch (<https://platform.claude.com/docs/en/api/ip-addresses>).
- [ ] Vor der Einreichung jedes Werkzeug mit MCP Inspector und als Custom Connector in Claude getestet.

## Authentifizierung

OAuth 2.0, wenn der Dienst Nutzerkonten hat; keine Authentifizierung nur für öffentliche Daten.

| Auth-Typ | Wann | Voraussetzung |
| --- | --- | --- |
| `oauth_dcr` | Dynamic Client Registration (RFC 7591) | `registration_endpoint` in den AS-Metadaten |
| `oauth_cimd` | Client ID Metadata Document | `client_id_metadata_document_supported: true` und `none` in `token_endpoint_auth_methods_supported`; sonst Rückfall auf DCR |
| `oauth_anthropic_creds` | vertraulicher Client mit fester Client ID, Secret hält Anthropic | Redirect-URI `https://claude.ai/api/mcp/auth_callback` registrieren; nicht mit URL-Muster; Wechsel der Client ID nur mit Freigabe, die alte weiter laufen lassen |
| `custom_connection` | Sonderfall, über mcp-review@anthropic.com | nicht mit mehreren URLs |
| `static_headers` | fester API-Key oder Bearer im Header | nie in der Query |
| `none` | öffentliche Daten | – |

- [ ] PKCE mit S256, `code_challenge_methods_supported: ["S256"]`. Der Grant `client_credentials` wird nicht unterstützt.
- [ ] Callbacks: claude.ai, Desktop, Mobile und Cowork `https://claude.ai/api/mcp/auth_callback`; Claude Code über Loopback `http://localhost:<port>/callback` bzw. `127.0.0.1`, Port beliebig (CIMD-Dokument von Claude Code: `https://claude.ai/oauth/claude-code-client-metadata`).
- [ ] Discovery: ohne Token Status 401 mit `WWW-Authenticate: Bearer resource_metadata="…"` (optional `scope`); ein 200 mit diesem Header wird ignoriert.
- [ ] Protected Resource Metadata (RFC 9728) unter `/.well-known/oauth-protected-resource` bzw. mit MCP-Pfad dahinter; `resource` ist exakt die MCP-URL, die im Portal und in `.mcp.json` steht; nur der erste Eintrag in `authorization_servers` zählt. Läuft der Server unter mehreren Domains (etwa nach einem Wechsel), nennt `resource` sonst die alte, und die Registrierung bricht mit einer allgemeinen Fehlermeldung ab: vor dem Einreichen `curl <domain>/.well-known/oauth-protected-resource` mit der eingegebenen URL vergleichen.
- [ ] AS-Metadaten nach RFC 8414 oder OIDC Discovery, erreichbar aus den Egress-IPs von Anthropic.
- [ ] Claude sendet `resource` (RFC 8707) als kanonische MCP-URL: kleingeschrieben, ohne Schrägstrich am Ende.
- [ ] Scopes: ohne `scope` im 401 nimmt Claude `scopes_supported`; `offline_access` hängt es an, wenn gelistet.
- [ ] Token-Endpunkt nimmt `application/x-www-form-urlencoded` an; ungültiger Refresh-Token ergibt `invalid_grant`; Refresh-Token für öffentliche Clients rotieren.
- [ ] Zeitlimits: 10 s für Discovery, Registrierung und Token, 30 s für Refresh. Claude erneuert bei 401 und bis 5 min vor Ablauf.
- [ ] Microsoft Entra ID: MCP-URL als Application ID URI (ohne Schrägstrich am Ende), sonst AADSTS9010010; `requestedAccessTokenVersion: 2`.
- [ ] Lazy Auth: geschützte Werkzeuge antworten mit 401 und `WWW-Authenticate`, bevor das SDK antwortet (ein 200 mit `isError` löst keine Anmeldung aus); mehr Scopes per 403 `insufficient_scope`.

## Ablauf des Reviews

- Automatischer Scan; standardmäßig erhält ein Listing das Label „Community“. Nützliche werden ggf. zu „Verified“ hochgestuft: Reviewer testen jedes Werkzeug, Testzugang per E-Mail (Sandbox mit Beispieldaten). Für „Community“ braucht es keinen Testzugang.
- Nur mit „Verified“: eingebettete Websites, Entry Points von MCP Apps, Veröffentlichung mit mehreren URLs oder URL-Muster.
- Status: Draft, In review, Changes requested, Not approved, Approved (dann selbst „Publish“), Published.
- Kontakt: mcp-review@anthropic.com (Listingname, Organisation, Status nennen); directory@anthropic.com bei Fragen zu Anmeldung und Credentials. Delisting per E-Mail.
- Nach der Veröffentlichung änderbar: Tagline, Beschreibung, Kategorien, Namen von Werkzeugen und Prompts, Links, Support, Icon, Firma und Website, Anzeigename (trifft bestehende Nutzer). Jede Änderung geht erneut ins Review und bleibt bis zur Freigabe „pending“; der Slug ist fest.
- Gesundheit im Dashboard (30 Tage): „Healthy“ bis 2 % Fehler, darüber „Worth a look“, über 5 % „Degraded“.

## Schritte im Portal

Portal: <https://claude.ai/directory/manage> → „MCP connector“. Abschnitte der Vorlage tragen dieselben Nummern.

1. **Connection:** Server-URL; mehrere URLs oder URL-Muster nur mit „Verified“ veröffentlichbar.
2. **Tools:** synchronisiert vom Server, gruppiert nach read-only und write.
3. **Listing:** Name (≤ 100), One-Liner (≤ 200), Beschreibung (≤ 2000), 1–5 Kategorien, Doku-URL, Datenschutz-URL, Support-Kontakt, Icon, Slug (fest nach Veröffentlichung; Listing unter `https://claude.ai/directory/connectors/<slug>`).
4. **Use cases:** Anwendungsfälle, Voraussetzungen, liest/schreibt/beides.
5. **Company:** Name, Website, Hauptkontakt.
6. **Authentication:** „Always required“ oder „Required when the server asks“; OAuth sign-in; „Anthropic-held client credentials“ mit Client ID; Secret nur hier unter „Anthropic holds a client secret“.
7. **Data handling:** eigene API, Partner mit Erlaubnis oder Dritte; Gesundheitsdaten; gesponserte Inhalte.
8. **Test & launch:** bestätigen, dass jedes Werkzeug getestet ist; keine Zugangsdaten ins Portal.
9. **Compliance:** sieben Bestätigungen – Directory-Richtlinien, First-Party-API, Finanztransaktionen, KI-Medienerzeugung, Prompt Injection, Sammlung von Gesprächsdaten, öffentliche Doku.
10. **Review and submit.**

## Optional

- **Allowed Link URIs** (für `ui/open-link`): https-Origins (nur Schema und Host, Subdomains einzeln) oder ein eigenes Schema (`myapp:`); muss der einreichenden Organisation gehören.
- **MCP Apps:** Karussell-Screenshots als PNG, mindestens 1000 px breit, 3 bis 5 Stück, nur die Antwort der App, Prompt-Text separat, kein Video oder GIF.
- **Icon in `serverInfo.icons`** (Anzeige in Claude, nicht das Listing-Icon): `data:`-URI mit PNG oder JPEG, 64–128 px, unter 10 KB. Der `title` des Werkzeugs, das die App öffnet, nennt weder „Claude“ noch „Anthropic“.
