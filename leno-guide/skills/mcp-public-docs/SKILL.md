---
name: mcp-public-docs
description: Technischer Skill – die öffentlichen Seiten für einen eigenen Remote-MCP-Server schreiben, die die Verzeichnisse von Claude (Connector Directory), ChatGPT (Plugin-Verzeichnis, früher Apps SDK) und Alexa+ (Add-ons) verlangen – Doku-Seite (Einrichtung, Nutzung, Grenzen, erhobene Datenarten), Datenschutzerklärung (Datenarten, Zwecke, Empfänger, Aufbewahrung und Löschung, Nutzerkontrollen, Kontakt), Nutzungsbedingungen, Support-Seite und Website des Herausgebers. Matrix je Plattform, Vorlagen für die Schnittmenge, Prüfskript für Platzhalter und Pflichtabschnitte. Verwenden bei „Doku für MCP-Server“, „Datenschutzerklärung für Connector/App/Add-on“, „Privacy Policy“, „Terms of Use“, „Terms of Service“, „Nutzungsbedingungen“, „Support-Seite“, „Anforderungen an Doku Claude ChatGPT Alexa“ oder wenn eine Einreichung an fehlenden oder unvollständigen öffentlichen Seiten hängt.
---

# Öffentliche Seiten für einen MCP-Server

## Wann

- Ein eigener Remote-MCP-Server soll in einem oder mehreren Verzeichnissen erscheinen (Claude, ChatGPT, Alexa+), und die Links auf Doku, Datenschutzerklärung, Nutzungsbedingungen oder Support fehlen oder genügen nicht.
- Eine Einreichung wurde wegen dieser Seiten abgelehnt (etwa: Werkzeuge geben Daten zurück, die die Datenschutzerklärung nicht nennt).
- Die Einreichung selbst beschreiben [claude-connector-listing](../claude-connector-listing/SKILL.md) und [alexa-plus-mcp](../alexa-plus-mcp/SKILL.md); dieser Skill liefert die Seiten, auf die sie verlinken. Für ChatGPT gibt es keinen eigenen Skill; dessen Anforderungen stehen vollständig in `references/requirements.md`.

## Was verlangt wird

Kurzfassung, Stand 2026-12-16; Inhalte je Seite, Feldnamen, Limits und Quellen in `references/requirements.md`.

| Seite | Claude | ChatGPT | Alexa+ |
| --- | --- | --- | --- |
| Doku-Seite (Einrichtung, Nutzung) | Pflicht bis zur Veröffentlichung | nicht verlangt | nicht verlangt |
| Datenschutzerklärung | Pflicht | Pflicht | Pflicht |
| Nutzungsbedingungen | nicht verlangt | Pflicht | Pflicht |
| Support | Pflicht (Kontakt: E-Mail oder URL; Abschnitt der Doku-Seite genügt) | Pflicht (Seite) | nicht verlangt |
| Website des Herausgebers | im Schritt „Company“ | Pflicht | nicht verlangt (aber jede URL muss echt sein) |

Die Vorlagen erfüllen alle drei zugleich. Wer nur eine Plattform bedient, lässt weg, was dort „nicht verlangt“ ist – eine Doku- und Support-Seite schaden aber nie.

## Ergebnis

Vier Seiten als Markdown im Repo des Servers, z. B. unter `docs/public/` (eine bestehende Website oder Ablage geht vor), aus den Vorlagen `references/templates/docs-page.md`, `references/templates/privacy-policy.md`, `references/templates/terms-of-use.md` und `references/templates/support-page.md` – dazu eine Liste offener Punkte für den Menschen. Veröffentlicht werden sie unter https auf der Domain des Herausgebers; die URLs trägt der Mensch in die Einreichungen ein.

## Ablauf

1. **Fakten am Server sammeln, nicht erfinden.** Das Gerüst jeder Datenschutzerklärung ist, was der Server tatsächlich tut:
   - Werkzeuge aus `tools/list` (oder dem Code): je Werkzeug, welche Daten es **annimmt**, welche es **liest oder schreibt** und welche es **zurückgibt** – auch verschachtelte Felder, Debug-Ausgaben, IDs, Zeitstempel. Was ein Werkzeug an personenbezogenen Daten zurückgibt, muss in der Datenschutzerklärung stehen; besser noch: unnötige Felder aus der Antwort entfernen (ChatGPT lehnt sonst ab).
   - Anmeldung: welcher Identity Provider, welche Scopes, welche Profilangaben (E-Mail, Name, Konto-ID) der Server speichert.
   - Speicherorte und Dauer: Datenbank, Logs, Caches, Backups, Region; wie lange jeweils, wie gelöscht wird.
   - Dritte: Hosting, Identity Provider, Analyse, E-Mail, KI-Dienste, an die der Server Daten weitergibt.
   - Was nicht erhoben wird, ausdrücklich festhalten (etwa keine Daten über die Alexa-Umgebung, keine Gesprächsverläufe).
2. **Angaben erfragen, die der Code nicht zeigt:** Herausgeber (Firma oder Person), ladungsfähige Anschrift, Kontaktadresse, Support-Kanal und Antwortzeit, Fristen, Rechtsgrundlagen, anwendbares Recht, Gerichtsstand, Altersgrenze. Nie raten; was fehlt, bleibt als Platzhalter `<…>` stehen und kommt auf die Liste offener Punkte.
3. **Seiten aus den Vorlagen schreiben.** Je Seite die Vorlage kopieren, Platzhalter füllen, die deutschen Kommentare (`<!-- … -->`) als Hinweise lesen und danach entfernen oder stehen lassen (sie sind auf der Seite unsichtbar). Die `##`-Überschriften der Pflichtabschnitte nicht umbenennen – das Skript sucht sie. Abschnitte, die für den Server nicht zutreffen, nicht löschen, sondern mit einem Satz beantworten („We do not share personal data with third parties for their own purposes.“). Die vorformulierten Sätze der Vorlagen (etwa „We do not sell personal data“, „We do not collect your conversation history“) sind Aussagen über den Server: nur stehen lassen, was belegt ist.
4. **Gegen die Anforderungen prüfen.** Die Matrix in `references/requirements.md` je Zielplattform durchgehen; dazu das Skript `scripts/check_public_docs.py` aus dem Ordner dieses Skills:

   ```bash
   python3 …/scripts/check_public_docs.py docs/public --platform all
   ```

   Es erwartet im Ordner die Dateinamen der Vorlagen (abweichende Namen per `--docs`, `--privacy`, `--terms`, `--support`), meldet fehlende Seiten und Pflichtabschnitte je Plattform (`claude`, `chatgpt`, `alexa`, `all`), leere Abschnitte und offene Platzhalter. Exit-Code 1 bei Fehlern; Warnungen (`example.com`, fehlendes Datum) ansehen.
5. **Mit den Texten der Einreichung abgleichen.** Beschreibung im Verzeichnis, Doku-Seite und Datenschutzerklärung müssen dasselbe sagen: gleiche Werkzeuge, gleiche Datenarten, gleicher Herausgeber. Bei Alexa+ erfahren Kunden vor der ersten Nutzung, welche Daten an den Dienst gehen; die Beschreibung im Store (`fullDescription`, siehe [addon-json.md](../alexa-plus-mcp/references/addon-json.md)) darf die Datenarten nennen, aber nicht zur Angabe persönlicher Daten auffordern.
6. **Offene Punkte übergeben:** Liste für den Menschen mit allem, was erfragt oder rechtlich geprüft werden muss.

## Regeln

- **Keine Rechtsberatung.** Der Agent schreibt Entwürfe auf Grundlage der Fakten am Server. Ob eine Datenschutzerklärung oder Nutzungsbedingungen rechtlich genügen (DSGVO, CCPA, Verbraucherrecht, Impressumspflicht), prüft ein Mensch, bei Bedarf eine Juristin oder ein Jurist. Das steht ausdrücklich in den offenen Punkten.
- **Nur belegte Aussagen.** Jede Aussage über Datenhaltung muss sich am Code, an der Konfiguration oder an einer Angabe des Menschen festmachen lassen. Lieber ein offener Platzhalter als eine erfundene Frist.
- **Nichts versprechen, was der Server nicht tut**, etwa „Daten werden nach 30 Tagen gelöscht“, wenn es keinen Löschlauf gibt. Die Seite verpflichtet: ChatGPT und Alexa+ verlangen, dass der Dienst sich an seine Datenschutzerklärung hält.
- **Sprache:** Seitentext englisch, Kommentare für den Agenten deutsch. Die Verzeichnisse und ihre Prüfer arbeiten englisch, Alexa+ verlangt die Sprache des Locale. Eine weitere Sprache als eigene Seite mit denselben Abschnitten; die Prüfung per Skript gilt für die englische Fassung.
- **Eine Seite je URL, öffentlich ohne Anmeldung, https.** Die Seiten nennen denselben Herausgeber wie die Einreichung (ChatGPT prüft das).
- Keine Zugangsdaten, internen Hostnamen oder Kundennamen auf öffentlichen Seiten.

## Grenzen

- Der Skill veröffentlicht nichts und ändert keinen Server von selbst; ob Felder aus Werkzeugantworten entfernt werden, entscheidet der Mensch.
- Er ersetzt keine Prüfung durch Fachleute für Datenschutz oder Recht und sagt nicht voraus, wie ein Review ausgeht.
- Inhalte für Sonderfälle (Gesundheit, Finanzen, Zahlungen, Kinder, sensible Daten) deckt er nicht ab; dafür die Regeln der Plattform direkt lesen (Links in `references/requirements.md`). Einzige Ausnahme: Für Daten über Kinder, die Nutzer eintragen, nennt die Vorlage der Datenschutzerklärung den Hinweis, den das Claude-Review verlangt hat.
- Rückmeldungen aus einem Review zu den Seiten gehen nach [review-feedback.md](../leno-guide/references/review-feedback.md) in diesen Skill zurück.

## Verwandte Skills

- [claude-connector-listing](../claude-connector-listing/SKILL.md): den Server im Claude-Verzeichnis einreichen
- [alexa-plus-mcp](../alexa-plus-mcp/SKILL.md): den Server an Alexa+ anbinden
- [healthz-live-commit](../healthz-live-commit/SKILL.md): den laufenden Stand auf der Vertrauensseite zeigen

## Quellen

Geprüft am 2026-12-16.

- Claude: Review-Kriterien <https://claude.com/docs/connectors/building/review-criteria>, Einreichen <https://claude.com/docs/connectors/building/submission>; ausgewertet in [review-criteria.md](../claude-connector-listing/references/review-criteria.md)
- ChatGPT: Plugin Guidelines <https://developers.openai.com/plugins/plugin-guidelines>, Einreichen <https://developers.openai.com/plugins/deploy/submission>, Review <https://developers.openai.com/plugins/deploy/app-review> (Seiten ohne Datum; Markdown-Fassung mit `.md` am Ende)
- Alexa+: Policy Requirements (zuletzt geändert 2026-07-21) <https://developer.amazon.com/docs/alexaplus/add-ons/policy-requirements.html>, Functional Requirements (2026-07-21) <https://developer.amazon.com/docs/alexaplus/add-ons/functional-requirements.html>; ausgewertet in [certification.md](../alexa-plus-mcp/references/certification.md)
