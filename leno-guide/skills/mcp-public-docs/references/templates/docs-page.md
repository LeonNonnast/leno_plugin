<!--
Vorlage Doku-Seite für einen Remote-MCP-Server (Skill mcp-public-docs).
Pflicht für Claude (Einrichtung, Nutzung, Support-Kontakt); für ChatGPT und Alexa+ empfohlen.
Seitentext englisch, Kommentare deutsch. Platzhalter <…> füllen; Unbekanntes erfragen, nie erfinden.
Die ##-Überschriften nicht umbenennen – check_public_docs.py sucht sie.
Inhalt muss zur Beschreibung im Verzeichnis und zur Datenschutzerklärung passen (gleiche Werkzeuge, gleiche Datenarten).
-->
# <Service name> – connector documentation

Last updated: <YYYY-MM-DD>

Published by <Publisher name>.

## What it does

<!-- Zwei, drei Sätze: wofür der Dienst da ist, für wen, was man mit dem Assistenten damit erledigt. Keine Werbung, keine Vergleiche. -->
<Service name> lets you <main task> from AI assistants such as Claude, ChatGPT and Alexa+. <Who it is for>.

## Setup

<!--
Schritte je Plattform, die der Server tatsächlich bedient; andere streichen.
Alexa+: keine Anleitung, die zum Aktivieren auf eine externe Website schickt – die Kontoverknüpfung läuft in der Alexa-App.
Konto nötig? Kostenlos oder bezahlt? Hier sagen, aber keine Preise oder Rabatte bewerben.
-->
You need <account requirement, e.g. "an account with the service">.

**Claude:** Open Settings → Connectors, search for "<Service name>", select Connect and sign in with your <Service name> account.

**ChatGPT:** Open the plugin directory, search for "<Service name>", select it and sign in with your <Service name> account.

**Alexa+:** In the Alexa app, search for "<Service name>" among add-ons, enable it and link your <Service name> account when asked.

**Other MCP clients:** Add the remote MCP server `<MCP server URL>` (Streamable HTTP). Sign-in uses OAuth.

## Usage

<!-- Drei Beispiel-Prompts, die je ein echtes Werkzeug treffen; dieselben wie in den Einreichungen. Kurz erklären, was passiert. -->
Ask your assistant in plain language, for example:

- "<Example prompt 1>"
- "<Example prompt 2>"
- "<Example prompt 3>"

<What happens, e.g. which actions ask for confirmation before changing data>.

## Tools

<!-- Je Werkzeug eine Zeile, aus tools/list abgeleitet: Titel, liest oder ändert, was es tut. Schreibende Werkzeuge klar kennzeichnen. -->
| Tool | Access | What it does |
| --- | --- | --- |
| <Tool title> | read | <What it does> |
| <Tool title> | write | <What it does> |

## Data collected

<!--
Alle Datenarten, die der Server bei der Nutzung erhebt, verarbeitet oder zurückgibt – dieselben wie in der Datenschutzerklärung.
Ausdrücklich sagen, was nicht erhoben wird – den vorformulierten Satz unten nur stehen lassen, wenn er für den Server stimmt.
-->
To provide the service, <Service name> processes:

- <Data type, e.g. "your account email address, to identify your account">
- <Data type>

We do not collect your conversation history or data about your devices. Details: privacy policy (link below).

## Limitations

<!-- Ehrlich: was der Dienst nicht kann, Grenzen bei Menge, Sprache, Regionen, Kontoarten; bekannte Einschränkungen je Plattform. -->
- <Limitation>
- <Limitation>

## Troubleshooting

<!-- Für Claude Pflicht (Software Directory Policy §3.C), fehlte im Review. Häufige Fehler mit Lösung: Anmeldung scheitert, Werkzeuge fehlen, fehlende Rechte oder Abo, Verbindung trennen und neu verbinden. Liegt eine Support-Seite mit Troubleshooting vor, hier kurz zusammenfassen und verlinken. -->
- **<Problem, e.g. "Sign-in does not finish">:** <Solution>
- **<Problem, e.g. "Tools are missing">:** <Solution>

## Support

<!-- Für Claude Pflicht (Support-Kontakt). E-Mail oder Support-Seite; Antwortzeit nur nennen, wenn sie eingehalten wird. -->
Contact <support email or support page URL>. <Expected response time>.

## Privacy and terms

- Privacy policy: <Privacy policy URL>
- Terms of use: <Terms of use URL>
