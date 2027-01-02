---
name: claude-connector-listing
description: Technischer Skill – einen eigenen Remote-MCP-Server als Connector im Claude-Verzeichnis (Connector Directory) einreichen. Sammelt die Fakten am Server (Werkzeuge mit title und readOnlyHint/destructiveHint, OAuth-Metadaten, Server-URL), füllt ein Einreichungsdokument mit allen Angaben (Name, One-Liner, Beschreibung, Kategorien, Slug, Authentifizierung, Doku- und Datenschutz-Link, Support, Icon, drei Beispiel-Prompts, Datenumgang, Testzugang, Compliance), prüft es gegen die Review-Kriterien und mit einem Skript und führt durch die Schritte im Portal. Verwenden bei „Connector einreichen“, „Claude Directory“, „Connector Directory“, „Connector-Listing“, „Connector Submission“, „Review Criteria“, „One-Liner“, „Beispiel-Prompts“, „MCP-Server veröffentlichen“, „Verified/Community-Connector“ oder wenn ein MCP-Server für alle Claude-Nutzer auffindbar werden soll.
---

# Connector im Claude-Verzeichnis einreichen

## Wann

- Ein eigener Remote-MCP-Server (https, öffentlich erreichbar) soll im Claude-Verzeichnis erscheinen.
- Ein Listing ist abgelehnt worden oder hat den Status „Changes requested“ und soll nachgebessert werden.
- Nicht für lokale Server: die gibt es im Verzeichnis nur als Plugin.

## Ergebnis

Ein Dokument `docs/connector-listing.md` im Repo des Servers (eine bestehende Ablage für solche Dokumente geht vor), ausgefüllt nach der Vorlage `references/connector-listing-template.md`. Es hält jede Angabe, die das Portal abfragt, dazu offene Punkte. Aus ihm kopiert der Mensch die Werte ins Portal.

## Ablauf

1. **Fakten am Server sammeln, nicht erfinden.**
   - Werkzeuge: `npx @modelcontextprotocol/inspector --cli <server-url> --transport http --method tools/list`, alternativ der Code. Je Werkzeug Name, `title`, `readOnlyHint`/`destructiveHint`, Beschreibung.
   - Authentifizierung: 401-Antwort ohne Token (`WWW-Authenticate` mit `resource_metadata`), `/.well-known/oauth-protected-resource` (bzw. mit MCP-Pfad dahinter), die Metadaten des Authorization Servers (`/.well-known/oauth-authorization-server` oder `/.well-known/openid-configuration`). Daraus folgt der Auth-Typ (Tabelle in `references/review-criteria.md`).
   - Server-URL, Doku-Seite, Datenschutzerklärung, Support-Adresse, Logo aus Repo, README oder Website. Fehlen Doku-Seite oder Datenschutzerklärung oder genügen sie nicht, schreibt sie der Skill [mcp-public-docs](../mcp-public-docs/SKILL.md).
2. **Vorlage ausfüllen.** Vorlage nach `docs/connector-listing.md` kopieren und Feld für Feld füllen. Was sich nicht belegen lässt, bleibt als Platzhalter stehen und kommt unter „Offene Punkte“ mit der Frage an den Menschen. Texte (One-Liner, Beschreibung, Beispiel-Prompts) schreibt der Agent als Vorschlag; die Beschreibung der Detailkarte übernimmt Anthropic unverändert.
3. **Gegen die Review-Kriterien prüfen.** Die Checkliste in `references/review-criteria.md` Punkt für Punkt durchgehen, vor allem: Lesen und Schreiben getrennt, jedes Werkzeug mit `title` und allen drei Hints, keine Anweisungen an Claude, keine Verweise auf andere Werkzeuge und keine Aufrufreihenfolge in Beschreibungen von Werkzeugen und Parametern, Ergebnissen, Fehlermeldungen und Server-`instructions`, keine fremden Skills oder Personas als Anweisung, Abo- und Planwechsel nur mit Bestätigung oder als Link zum Zahlungsanbieter, Werkzeuge mit Folgen (senden, veröffentlichen, löschen, bezahlen, Zugriff ändern) im README beschrieben, `plugin.json`, `README.md` und `.mcp.json` passend zum Listing, `resource` der PRM gleich der eingegebenen URL, ein Name für Server, App und Plugin, Logo als echtes Favicon und Icon URL, Datenschutzerklärung mit allen Empfängern, Hinweis zu Daten über Kinder, öffentliche Doku mit Fehlerbehebung. Jede Lücke als offener Punkt mit Ort im Code festhalten; den Server nur ändern, wenn der Mensch das will.
4. **Skript laufen lassen.** Das Skript `scripts/check_listing.py` aus dem Ordner dieses Skills mit dem Pfad des Dokuments aufrufen (`python3 …/scripts/check_listing.py docs/connector-listing.md`). Es prüft Längen, Pflichtfelder, Platzhalter, Auswahlwerte, Kategorien (1–5), genau drei Beispiel-Prompts, https-Links, offene Häkchen und Werte, die nach Geheimnis aussehen. Exit-Code 1 bei Fehlern; Warnungen ansehen und bewusst stehen lassen oder beheben.
5. **Portal-Schritte durchgehen.** Mit dem Menschen die zehn Schritte unter <https://claude.ai/directory/manage> → „MCP connector“ abgleichen (Liste in `references/review-criteria.md`) und den Status im Dokument nachführen.
6. **Nach dem Review zurückschreiben.** „Changes requested“ oder „Not approved“ ist nicht schlimm. Befunde im Dokument festhalten und beheben, dann verallgemeinert in diesen Skill zurückschreiben: die Regel in `references/review-criteria.md`, einen Eintrag ins Log `references/review-learnings.md`. Ablauf, Format und was gilt, wenn der Skill nur installiert ist: [review-feedback.md](../leno-guide/references/review-feedback.md).

## Was nur der Mensch tut

- Im Portal einreichen; dafür braucht es einen bezahlten Plan (Pro, Max, Ultra, Team, Enterprise), bei Team und Enterprise die Rolle Owner, bei Enterprise auch eine eigene Rolle mit dem Recht „Directory“.
- Ein Client Secret nur im Portal eingeben („Anthropic holds a client secret“). Nie ins Dokument, nie in den Chat, nie ins Repo.
- Den URL-Slug bewusst wählen: nach der Veröffentlichung ist er fest.
- Jedes Werkzeug selbst testen (MCP Inspector und als Custom Connector in Claude) und die sieben Compliance-Bestätigungen abgeben.
- Testzugang für Reviewer (Sandbox mit Beispieldaten) bereitstellen; Zugangsdaten gehen per E-Mail, nie ins Portal oder ins Dokument.
- Nach „Approved“ selbst auf „Publish“ klicken.

## Was die Doku offenlässt

Nicht auf den öffentlichen Seiten (Stand 2026-12-16), daher im Portal ablesen und im Dokument nachtragen:

- die erlaubten Werte der Kategorien,
- Format, Größe und Seitenverhältnis des Icons fürs Listing,
- ob und wo das Portal Beispiel-Prompts abfragt, mit welcher Anzahl und Länge; die Doku nennt Prompts nur als Begleittext zu den Screenshots von MCP Apps. Die Vorlage hält drei Stück mit Name und Prompt fest – für Doku, Anwendungsfälle und Screenshots,
- ob und wie die `instructions` aus `initialize` im Review zählen.

## Grenzen

- Der Skill reicht nichts ein und ändert keinen Server von selbst.
- Bewertet wird nur, was sich am Server, im Code oder auf öffentlichen Seiten belegen lässt; Aussagen über Datenhaltung kommen vom Menschen.
- Was Anthropic im Review entscheidet (Community oder Verified), sagt der Skill nicht voraus.
- Verwandt: Denselben Server als Add-on an Alexa+ anbinden beschreibt der Skill [alexa-plus-mcp](../alexa-plus-mcp/SKILL.md). Alexa+ verlangt bei 401 das Gegenteil (keinen Header `WWW-Authenticate`) und kennt keine Dynamic Client Registration, sondern nur einen vorab angelegten OAuth-Client; dient ein Server beiden, hilft ein eigener Endpunkt für Alexa.
- Verwandt: Denselben Server für Claude-Widgets auf dem Home-Bildschirm vorbereiten (kompakte Lese-Tools, Annotationen, Anmeldung) beschreibt der Skill [claude-widgets](../claude-widgets/SKILL.md).

## Verwandte Skills

- [mcp-public-docs](../mcp-public-docs/SKILL.md): die öffentlichen Seiten schreiben, die das Verzeichnis verlangt
- [claude-widgets](../claude-widgets/SKILL.md): den Connector für Widgets auf dem Home-Bildschirm vorbereiten
- [alexa-plus-mcp](../alexa-plus-mcp/SKILL.md): denselben Server an Alexa+ anbinden

## Quellen

Geprüft am 2026-12-16.

- Review-Kriterien: <https://claude.com/docs/connectors/building/review-criteria>
- Software Directory Policy (u. a. §3.C Dokumentation mit Fehlerbehebung): <https://support.claude.com/en/articles/13145358-anthropic-software-directory-policy>
- Einreichen: <https://claude.com/docs/connectors/building/submission>, <https://claude.com/docs/directory/publish>
- Authentifizierung: <https://claude.com/docs/connectors/building/authentication>, <https://claude.com/docs/connectors/building/lazy-authentication>
- Testen und Fehlersuche: <https://claude.com/docs/connectors/building/testing>, <https://claude.com/docs/connectors/building/troubleshooting>
- Nach der Veröffentlichung: <https://claude.com/docs/connectors/building/managing-your-listing>, <https://claude.com/docs/connectors/building/after-publishing>, <https://claude.com/docs/directory/submission-status>
- Überblick und Verified: <https://claude.com/docs/connectors/building/index>, <https://claude.com/docs/connectors/verification>
- MCP Apps: <https://claude.com/docs/connectors/building/mcp-apps/design-guidelines>
