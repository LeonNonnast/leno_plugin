# Learnings aus Reviews

Log der Rückmeldungen aus Reviews im Claude-Verzeichnis, neueste oben. Ablauf und Format: [review-feedback.md](../../leno-guide/references/review-feedback.md). Die gültigen Regeln stehen in [review-criteria.md](review-criteria.md); dieses Log hält fest, woher sie kommen.

## 2026-12-16 – Claude-Verzeichnis, Changes requested

Remote-MCP-Server eines Dienstes mit Nutzerkonten und Daten über Minderjährige.

- **Tool- und Parameterbeschreibungen verwiesen auf andere Werkzeuge** („ID aus `list_…`“, „vorher mit … prüfen“) **und enthielten Verhaltensanweisungen** („nur auf ausdrücklichen Wunsch“); dasselbe in Ergebnisfeldern und Fehlermeldungen → eingearbeitet in „Werkzeuge“, Punkt „Keine Verweise auf andere Werkzeuge“, mit Test im Server.
- **Hints unvollständig** → „Werkzeuge“, Punkt „`title` und Hints vollständig“ (`readOnlyHint`, `destructiveHint`, `openWorldHint` ausdrücklich).
- **Daten über Kinder ohne klaren Nutzungshinweis** → „Dienst und Inhalte“, Punkt „Daten über Kinder und Jugendliche“ (Datenschutz, Doku und Listing-Beschreibung); Vorlage, Abschnitt Beschreibung.
- **Kein Logo gefunden:** `/favicon.ico` lieferte die Startseite als HTML, die Icon URL war leer → „Plugin und Beschreibung“, Punkt „Logo auffindbar“; Vorlage, Hinweis zum Icon.
- **Doku ohne Fehlerbehebung (Policy §3.C)**, dazu veraltete Namen und Beispiel-URLs → „Dienst und Inhalte“, Punkt öffentliche Doku.
- **Datenschutzerklärung nannte nicht alle Empfänger** (Zahlungsanbieter fehlte) → „Dienst und Inhalte“, Punkt Datenschutzerklärung.
- **Servername, App- und Plugin-Name wichen voneinander ab** (alter Name nach Umbenennung) → „Plugin und Beschreibung“, Punkt „Ein Name überall“.

## 2026-12-16 – Claude-Verzeichnis, Changes requested

Remote-MCP-Server mit Plugin im Marketplace (eingearbeitet mit I-0029).

- **Listing als Plugin geprüft** (`plugin.json`, `README.md`, `.mcp.json`) → „Plugin und Beschreibung“.
- **Werkzeugtexte ordneten Aufrufe an** („always call this first“) → „Werkzeuge“, Punkt „Keine Aufrufreihenfolge“.
- **Fremde Skills und Personas wurden geholt und befolgt** → „Werkzeuge“, Punkt „Keine fremden Anweisungen befolgen“.
- **Planwechsel ohne Bestätigung** → „Werkzeuge“, Punkt „Bezahlen und Pläne nur mit Bestätigung“.
- **Werkzeuge mit Folgen nicht im README beschrieben** → „Plugin und Beschreibung“, Punkt `README.md`.
- **Aus der Einrichtung, nicht aus dem Review: Anmeldung scheiterte, weil `resource` der PRM nicht die eingegebene URL war** → „Authentifizierung“, Punkt Protected Resource Metadata.
