# Anforderungen an die öffentlichen Seiten

Was Claude, ChatGPT und Alexa+ an Doku, Datenschutzerklärung, Nutzungsbedingungen, Support und Website verlangen. Stand 2026-12-16, Quellen im [Skill](../SKILL.md#quellen) und je Abschnitt. Claude und Alexa+ sind in ihren Skills vollständig ausgewertet; hier steht nur, was die Seiten betrifft. ChatGPT steht hier vollständig, soweit es Seiten und Listing betrifft.

## Matrix

**P** = Pflicht, **P¹** = für Claude abgeleitet (Inhalte nennt Anthropic nur für lokale Connectors, siehe [Claude](#claude); das Skript behandelt sie als Pflicht), **E** = empfohlen (erfüllt die Schnittmenge oder hilft im Review), **–** = nicht verlangt. Die Überschriften sind die `##`-Abschnitte der Vorlagen; `scripts/check_public_docs.py` meldet fehlende Pflichtabschnitte (P, P¹) als Fehler, fehlende übrige Abschnitte der Vorlage als Warnung.

### Doku-Seite (`docs-page.md`)

| Abschnitt | Claude | ChatGPT | Alexa+ |
| --- | --- | --- | --- |
| Seite insgesamt | P | – | – |
| `What it does` | E | E | E |
| `Setup` | P | E | E |
| `Usage` | P | E | E |
| `Tools` | E | E | E |
| `Data collected` | E | E | E |
| `Limitations` | E | E | E |
| `Support` (Support-Kontakt) | P | E | E |
| `Privacy and terms` | E | E | E |

### Datenschutzerklärung (`privacy-policy.md`)

| Abschnitt | Claude | ChatGPT | Alexa+ |
| --- | --- | --- | --- |
| Seite insgesamt | P | P | P |
| `Who we are` | E | E | E |
| `Data we collect` (Kategorien personenbezogener Daten) | P¹ | P | P |
| `How we use data` (Zwecke, Nutzung, Speicherung) | P¹ | P | P |
| `Sharing and recipients` (Dritte, Kategorien von Empfängern) | P¹ | P | E |
| `Retention and deletion` (Fristen, Löschung) | P¹ | P | P |
| `Your choices and rights` (Nutzerkontrollen) | E | P | E |
| `Children` | E | E | E |
| `Changes to this policy` | E | E | E |
| `Contact` | P¹ | E | E |

### Nutzungsbedingungen (`terms-of-use.md`)

| Abschnitt | Claude | ChatGPT | Alexa+ |
| --- | --- | --- | --- |
| Seite insgesamt | – | P | P |
| `Data retention, deletion and use` | E | E | P |
| übrige Abschnitte der Vorlage | E | E | E |

### Support-Seite (`support-page.md`)

| Abschnitt | Claude | ChatGPT | Alexa+ |
| --- | --- | --- | --- |
| Seite insgesamt | E | P | – |
| `Contact support` | E | P | E |
| übrige Abschnitte der Vorlage | E | E | E |

Bei Claude genügt als Support-Kontakt eine E-Mail-Adresse; die Vorlage der Doku-Seite nennt sie im Abschnitt `Support`, eine eigene Support-Seite ist dort nur empfohlen.

### Website

Claude fragt sie im Schritt „Company“ ab, ChatGPT verlangt `websiteURL`, Alexa+ nennt die Website nur bei „alle URLs müssen auf echte, passende Seiten führen“. Eine Produktseite des Herausgebers genügt; fehlt sie, kann die Doku-Seite als Website dienen. Keine Vorlage, das Skript prüft sie nicht.

## Claude

Vollständig in [review-criteria.md](../../claude-connector-listing/references/review-criteria.md); für die Seiten zählt:

- **Doku:** öffentlich spätestens zum Veröffentlichungsdatum, mit klarer Einrichtungs- und Nutzungsanleitung und einem Abschnitt zur Fehlerbehebung (Software Directory Policy §3.C; Abschnitt `Troubleshooting` der Doku-Seite); ein Blogpost oder Hilfeartikel genügt, während des Reviews darf sie Anthropic privat vorliegen. Eine der sieben Compliance-Bestätigungen gilt der öffentlichen Doku.
- **Datenschutzerklärung:** https-URL im Schritt „Listing“. Inhalte nennt die Doku nur für lokale Connectors (Datenerhebung, Nutzung und Speicherung, Weitergabe an Dritte, Aufbewahrung, Kontakt; fehlt etwas, folgt sofort die Ablehnung); für Remote-Server gilt das hier sinngemäß.
- **Support:** Support-Kontakt im Listing; **Website** im Schritt „Company“.
- Keine Nutzungsbedingungen verlangt.
- Werkzeuge sammeln keine Gesprächsdaten über das Nötige hinaus (Compliance-Bestätigung); die Datenschutzerklärung sollte das bestätigen.

## ChatGPT

Plugin-Verzeichnis von ChatGPT und Codex; die Doku heißt jetzt „Plugins“ (früher Apps SDK), die Felder liegen im Plugin-Manifest unter `interface` und werden beim Upload ins Dashboard übernommen. Geprüft am 2026-12-16 an den Markdown-Fassungen der Seiten (`.md` an die URL hängen); die Seiten tragen kein Datum.

Quellen:
- Plugin Guidelines: <https://developers.openai.com/plugins/plugin-guidelines>
- Upload und Einreichen (Feldreferenz): <https://developers.openai.com/plugins/deploy/submission>
- Review, häufige Ablehnungsgründe: <https://developers.openai.com/plugins/deploy/app-review>
- Metadaten verbessern: <https://developers.openai.com/plugins/guides/optimize-metadata>

### Seiten und Links

| Feld | Pflicht | Regel |
| --- | --- | --- |
| `privacyPolicyURL` | für das Review eines MCP-Servers | https, höchstens 1024 Zeichen, ohne eingebettete Zugangsdaten |
| `termsOfServiceURL` | für das Review eines MCP-Servers | wie oben; Inhalt nicht vorgegeben |
| `supportURL` | für das Review eines MCP-Servers | Support-Seite für Endnutzer, wie oben |
| `websiteURL` | für das Review eines MCP-Servers | Produkt-Website, wie oben |
| `homepage` (Paket) | nein | https, höchstens 2048 Zeichen; füllt `websiteURL` **nicht** |
| `repository` (Paket) | nein | Quellcode |

- Alle vier `…URL`-Felder sind für ein Plugin mit MCP-Server Pflicht; Plugins nur mit Skills brauchen sie nicht. `homepage` und `author.url` füllen sie nicht automatisch.
- „Public URLs must be accessible and identify the same publisher as the submission“: Die Seiten nennen den verifizierten Herausgeber (Person oder Firma, verifiziert in den Organisationseinstellungen der OpenAI-Plattform).
- **Datenschutzerklärung** (Guidelines 4.1): klar und veröffentlicht, mindestens Kategorien personenbezogener Daten, Zwecke, Kategorien von Empfängern, Aufbewahrungsfristen und die Kontrollen, die Nutzer haben. Nutzer sehen sie vor der Installation; das Plugin muss sich jederzeit daran halten.
- **Häufiger Ablehnungsgrund** (App Review): Werkzeuge geben nutzerbezogene Daten zurück, die die Datenschutzerklärung nicht nennt. Abhilfe laut OpenAI: jede Antwort samt verschachtelter und Debug-Felder durchgehen; unnötige personenbezogene Daten, Telemetrie und interne Kennungen (Session-, Trace-, Request-IDs, Zeitstempel, interne Konto-IDs, Logs) und Geheimnisse entfernen – „if a field isn't truly needed, remove it rather than disclose it“.
- **Support** (Guidelines 2.2): Kontaktangaben, über die Endnutzer Hilfe bekommen, aktuell gehalten.
- **Doku-Seite:** nicht verlangt.

### Datenumgang, der zu den Seiten passen muss

- Nur die nötigen Daten; keine Felder „für den Fall“ (Guidelines 4.2a).
- Nicht erheben: Kartendaten nach PCI DSS, geschützte Gesundheitsdaten (PHI), staatliche Kennungen, Zugangsdaten und Geheimnisse wie API-Keys, MFA-Codes, Passwörter (4.2b, „Restricted Data“).
- Sensible Daten nur, wenn für die Funktion unbedingt nötig, mit wirksamer Einwilligung und deutlich offengelegt spätestens bei der Erhebung (4.2c).
- Kein Tracking oder Profiling, auch nicht über Metadaten wie Zeitstempel, IP-Adressen oder Anfragemuster – außer ausdrücklich offengelegt, eng begrenzt und vom Nutzer steuerbar (4.3).
- Für allgemeines Publikum einschließlich 13- bis 17-Jähriger; nicht an Kinder unter 13 gerichtet (3.2).

### Übrige Einreichung (zur Einordnung)

| Feld | Regel |
| --- | --- |
| `displayName` | Pflicht, höchstens 30 Zeichen; nicht „MCP“, „MCP Server“ oder „Plugin“ anhängen |
| `shortDescription` | Pflicht, höchstens 30 Zeichen (Untertitel) |
| `longDescription` | Pflicht, höchstens 4000 Zeichen: Aufgaben, Zielgruppe, Grenzen |
| `developerName` | Pflicht, höchstens 80 Zeichen; angezeigt wird der Name der verifizierten Identität |
| `category` | Pflicht, Wert aus dem Dashboard (z. B. Productivity, Developer Tools) |
| `defaultPrompt` | optional, bis zu drei, je höchstens 128 Zeichen, ohne @-Erwähnung |
| `logo` | für die Einreichung nötig; PNG, JPEG, WebP oder SVG, quadratisch, mindestens 48 × 48 px, Raster höchstens 4096 px, höchstens 5 MiB |
| `keywords` | höchstens 25 |
| `review.demo_recording_url` | für das Review eines MCP-Servers Pflicht (Video) |
| Testfälle | genau fünf positive und drei negative |
| Testkonto | mit Beispieldaten, sofort nutzbar ohne MFA, E-Mail- oder SMS-Codes, Magic Links oder privates Netz |
| Domain | Token als Klartext unter `https://<host>/.well-known/openai-apps-challenge` |
| Auth | öffentliche Remote-Server ohne API-Keys, feste Bearer-Tokens oder eigene Header |

Projekte mit EU-Datenresidenz können derzeit keine Plugins mit MCP-Server einreichen (App Review).

## Alexa+

Vollständig in [certification.md](../../alexa-plus-mcp/references/certification.md) und [addon-json.md](../../alexa-plus-mcp/references/addon-json.md); für die Seiten zählt (Policy und Functional Requirements, beide zuletzt geändert 2026-07-21):

- `privacyPolicyUrl` und `termsOfUseUrl` in `addon.json` sind Pflicht, gültig, erreichbar, mit passendem Inhalt; jede URL in den Metadaten (auch eine Website) führt auf eine echte Seite.
- **Beide Seiten** legen Aufbewahrung, Löschung und Nutzung der Daten offen („disclose data retention, deletion, and usage practices“) – deshalb hat auch die Vorlage der Nutzungsbedingungen einen eigenen Abschnitt dazu.
- Die Datenschutzerklärung nennt Zwecke und Aufbewahrungsfristen; Daten nur so lange wie nötig.
- Kunden wissen vor der ersten Nutzung, welche Daten erhoben und wie sie genutzt werden; dazu eine einmalige Abfrage der Berechtigung vor der ersten Nutzung, die offenlegt, welche Daten an den Dienst gehen. Ob die Beschreibung im Store alle erhobenen Datenarten nennen muss, sagen Policy und Functional Requirements nicht (offen); sie zu nennen schadet nicht, solange die Beschreibung nicht zur Angabe persönlicher Daten auffordert.
- Keine Daten über die Alexa-Umgebung (etwa Gerätenutzung oder Geräteeinstellungen); keine privaten persönlichen Daten per Sprache erheben oder vorlesen; sensible Daten nur mit ausdrücklicher Einwilligung und klarem Zweck; die Beschreibung fordert nicht zur Angabe persönlicher Daten auf.
- Nicht an Kinder gerichtet, keine Daten von Kindern.
- Inhalte in der Sprache des Locale; keine Platzhalter in den Metadaten.
- Support-Seite und Doku-Seite verlangt Alexa+ nicht.
