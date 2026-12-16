# Zertifizierung

Stand: Certification Guidelines (zuletzt geändert 2026-07-10), Functional Requirements und Policy Requirements (beide zuletzt geändert 2026-07-21), geprüft am 2026-12-16 (Quellen in [SKILL.md](../SKILL.md#quellen)). Amazon prüft ein Add-on in zwei Bereichen, jeweils mit allgemeinen und funktionsbezogenen Anforderungen. Hier nur, was ein MCP-Add-on betrifft; Feldlimits stehen in [addon-json.md](addon-json.md), Server und OAuth in [server-requirements.md](server-requirements.md). Vor `alexa-ai submit` Punkt für Punkt durchgehen.

## Funktion

- [ ] Jedes Werkzeug aus `tools/list` lässt sich aufrufen und hat ein gültiges `inputSchema` (JSON Schema); Fehler nach MCP (`isError: true` oder JSON-RPC-Fehler).
- [ ] Werkzeuge und Beschreibung passen zusammen: Die Beschreibung verspricht nichts, was kein Werkzeug kann; keine Tippfehler, nichts abgeschnitten.
- [ ] Mindestens drei verschiedene, passende Beispielsätze (das Schema von `addon.json` erlaubt höchstens vier).
- [ ] Name sprechbar, eindeutig und ohne Konflikt mit Befehlen von Alexa.
- [ ] Icon in allen geforderten Größen korrekt dargestellt.
- [ ] Abgelaufenes oder ungültiges Token: HTTP 401.
- [ ] Fehler für Menschen formuliert, mit Weg nach vorn („Der Dienst ist gerade nicht erreichbar – versuch es in ein paar Minuten.“); keine Fehlercodes, Werkzeugnamen, JSON oder interne IDs in der Antwort.
- [ ] Nur Sprache: keine Verweise auf Sichtbares, höchstens fünf Optionen je Antwort mit Weiterblättern, vor jeder Verpflichtung ein ausdrückliches „Ja“. Empfohlen: Sprachantwort unter 30 Sekunden, Suchergebnisse in 3 Sekunden, sonst eine Zwischenmeldung.
- [ ] Mit Bildschirm: Gesprochenes und Angezeigtes stimmen überein; alles Wichtige auch per Sprache.
- [ ] Kontext bleibt erhalten oder es kommt eine Meldung, dass er abgelaufen ist; „von vorn“ löscht ihn.
- [ ] Account Linking: endet auf jedem unterstützten Gerät verbunden; Ablehnen oder Abbrechen wird abgefangen; nach einem Kontowechsel keine Daten des alten Kontos; Funktionen ohne Anmeldung als Gast nutzbar.
- [ ] Zahlung, Stornierung, Löschen nur nach ausdrücklicher Bestätigung; Beleg über mindestens einen Kanal.
- [ ] Kategorie nach dem Hauptanliegen der Nutzer.
- Empfohlen: zuerst auf dem schwächsten Gerät (Echo Dot) testen.

## Policy

- [ ] Gültige, erreichbare URLs für Datenschutzerklärung und Nutzungsbedingungen; jede URL in den Metadaten führt auf eine echte Seite.
- [ ] Keine Platzhalter, Testdaten oder konkreten Geldbeträge in den Metadaten (`validate_addon.py` warnt bei Platzhaltern).
- [ ] Nur eigene Marken oder solche mit belegter Erlaubnis; Name deutet keine Verbindung zu einer fremden Marke an; Alexa, Amazon, Echo, Fire TV nicht als Suchbegriffe.
- [ ] Icon enthält nur den eigenen Markennamen bzw. die Wortmarke; keine Bilder von Amazon-Geräten.
- [ ] Inhalte für alle Altersgruppen; nichts Sexuelles, Gewalttätiges, Belästigendes, Diskriminierendes oder Illegales; keine Schimpfwörter in den Metadaten.
- [ ] Richtet sich nie an Kinder und erhebt keine Daten von ihnen.
- [ ] Nur die nötigen Daten erheben und nur so lange wie nötig halten; keine privaten persönlichen Daten vorlesen; vor der ersten Nutzung eine einmalige Abfrage der Berechtigung.
- [ ] Für Endkunden: Add-ons nur für B2B, Unternehmen oder interne Abläufe sind nicht zugelassen.
- [ ] Eigenständig: keine (fast) gleiche Kopie eines Add-ons, das schon im Store ist.
- [ ] Fakten mit Quelle; rechtliche oder medizinische Informationen nicht als fachliche Beratung.
- [ ] Account Linking über Amazons Einwilligung mit OAuth 2.1 und PKCE; nicht auf eine externe Webseite zum Aktivieren schicken.
- Je nach Inhalt gelten weitere Regeln (Gesundheit, Finanzen mit vierstelliger Sprach-PIN, Buchungen, Einkauf über 100 USD, Musik und Video, Glücksspiel, Alkohol, Inhalte von Nutzern): auf der Seite Policy Requirements nachlesen, wenn das Add-on dazu gehört.

## Offen

Die Seiten nennen weder Dauer der Prüfung noch Testkonten für Prüfer noch den Umgang mit einer Ablehnung (Stand 2026-12-16). Rückmeldungen aus der Zertifizierung in `docs/alexa-addon.md` festhalten.
