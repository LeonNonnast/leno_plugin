<!--
Vorlage Datenschutzerklärung für einen Remote-MCP-Server (Skill mcp-public-docs).
Pflicht für Claude, ChatGPT und Alexa+. Mindestinhalt der Schnittmenge:
Datenarten, Zwecke (Nutzung und Speicherung), Empfänger und Dritte, Aufbewahrung und Löschung, Nutzerkontrollen, Kontakt.
KEINE RECHTSBERATUNG: Entwurf aus den Fakten am Server; rechtliche Prüfung (DSGVO, CCPA usw.) durch einen Menschen.
Alles, was Werkzeuge an personenbezogenen Daten zurückgeben (auch verschachtelte Felder, IDs, Zeitstempel), muss unter "Data we collect" stehen –
oder besser aus der Antwort entfernt werden (ChatGPT lehnt sonst ab).
Vorformulierte Sätze (kein Verkauf, keine Werbung, kein KI-Training, keine Gesprächsverläufe, Verträge mit Dienstleistern,
Löschung bei Trennung) sind Zusagen: nur stehen lassen, was am Server belegt oder vom Menschen bestätigt ist.
Seitentext englisch, Kommentare deutsch. Platzhalter <…> füllen; Unbekanntes erfragen, nie erfinden.
Die ##-Überschriften nicht umbenennen – check_public_docs.py sucht sie.
-->
# <Service name> – Privacy Policy

Last updated: <YYYY-MM-DD>

## Who we are

<!-- Verantwortlicher: Person oder Firma wie in der Einreichung (ChatGPT prüft "same publisher"), Anschrift, ggf. Datenschutzbeauftragter. -->
<Service name> is provided by <Publisher name>, <Postal address> ("we", "us"). This policy explains how we handle personal data when you use <Service name> through AI assistants such as Claude, ChatGPT and Alexa+ ("the service").

## Data we collect

<!--
Je Kategorie: welche Daten, woher (Anmeldung, Eingaben über Werkzeuge, Antworten der Werkzeuge, technische Logs).
Quelle: tools/list (annimmt, liest, schreibt, zurückgibt), OAuth-Scopes, gespeicherte Profilfelder, Logs.
Alexa+: KEINE Daten über die Alexa-Umgebung (Gerätenutzung, Geräteeinstellungen) – das ausdrücklich sagen.
-->
- **Account data:** <e.g. email address and account ID received from your identity provider when you sign in>.
- **Content you provide:** <e.g. the search terms and items you create or change through the service>.
- **Data returned to your assistant:** <e.g. titles and dates of your items; list every user-related field the tools return>.
- **Technical data:** <e.g. request time, error codes; say whether IP addresses are logged>.

We do not collect your conversation history with the assistant, data about your devices or your Alexa environment, or <other data explicitly not collected>.

## How we use data

<!-- Zwecke je Kategorie; wo und wie gespeichert (Region, Anbieter). Rechtsgrundlage nur, wenn der Mensch sie nennt. Kein Tracking/Profiling ohne Offenlegung. -->
We use this data only to provide the service:

- <Purpose, e.g. "to sign you in and show only your own data">
- <Purpose>

Data is stored <where, e.g. "in data centers of our hosting provider in the EU">. We do not sell personal data and do not use it for advertising or for training AI models.

## Sharing and recipients

<!-- Kategorien von Empfängern: Hosting, Identity Provider, E-Mail, Analyse, KI-Dienste, Zahlungsanbieter. Jeden Empfänger namentlich nennen, auch wenn nur die App und nicht der MCP-Server ihn nutzt (ein fehlender Zahlungsanbieter war ein Befund im Claude-Review). Auch: die Plattform des Assistenten erhält die Antworten der Werkzeuge. -->
We share personal data only with service providers that help us run the service, under contracts that limit their use of it:

- <Recipient category, e.g. "Hosting: name of the hosting provider">
- <Recipient category>

The AI assistant you use (for example Claude, ChatGPT or Alexa+) receives the results of the actions you ask for; its provider's own privacy policy applies to that data. We disclose data to authorities only where the law requires it.

## Retention and deletion

<!-- Je Kategorie eine Frist, die der Server wirklich einhält (Löschlauf, Log-Rotation, Backups). Alexa+: Aufbewahrung, Löschung, Nutzung offenlegen; nur so lange wie nötig. -->
- <Data category>: kept <retention period>, then deleted.
- Logs: kept <retention period>.
- Backups: overwritten within <retention period>.

When you disconnect the service or delete your account, we delete your data within <deletion period>, except where the law requires us to keep it.

## Your choices and rights

<!-- Nutzerkontrollen (ChatGPT Pflicht): trennen, löschen lassen, Auskunft, Berichtigung, Widerspruch; wie genau. Rechte nach DSGVO/CCPA nur nach rechtlicher Prüfung ausformulieren. -->
- **Disconnect:** remove <Service name> in the settings of your assistant at any time. <What happens to stored data>.
- **Delete your data:** <how, e.g. "email us from the address linked to your account">.
- **Access and correction:** <how>.

Depending on where you live, you may have further rights, such as the right to object or to lodge a complaint with a supervisory authority.

## Children

<!-- ChatGPT: allgemeines Publikum ab 13, nicht an Kinder unter 13. Alexa+: nie an Kinder gerichtet, keine Daten von Kindern. Altersgrenze vom Menschen bestätigen lassen. Tragen Nutzer Daten über Kinder oder Jugendliche ein (etwa Lehrkräfte über ihre Klasse), genügt der Satz unten nicht: einen eigenen Absatz ergänzen, wer die Daten einträgt, wofür, wer sie sieht, was der Assistent erhält, wie gelöscht wird und wer die Einwilligung der Erziehungsberechtigten einholt; denselben Hinweis in Doku-Seite und Beschreibung im Verzeichnis (Claude-Review). -->
The service is not directed at children. We do not knowingly collect personal data from children under <Minimum age>.

## Changes to this policy

We will post changes on this page and update the date above. <How significant changes are announced>.

## Contact

<!-- Erreichbare Adresse für Datenschutzanfragen; dieselbe Organisation wie oben. -->
Questions about privacy: <Privacy contact email>, <Postal address>.
