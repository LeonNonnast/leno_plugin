---
name: first-run-wizard
description: Technischer Skill – die einmalige Einrichtung einer eigenen Web-App oder eines eigenen MCP-Servers als geführten Wizard für den ersten User bauen statt als versteckte Seite und README-Liste mit Umgebungsvariablen – externe App registrieren (GitHub App, OAuth-Client), Schlüssel für Mail oder Zahlung, erster Admin. Mit Trennung von Betreiber-Einrichtung und Verbindungen je User, Bestimmung des Betreibers, sofortiger Prüfung jedes Werts und Regeln für Geheimnisse. Verwenden bei „First-Run-Wizard“, „Einrichtungsassistent“, „Setup-Seite“, „Ersteinrichtung“, „Onboarding für den Betreiber“, „erster Admin“, „welche Umgebungsvariablen muss ich setzen“, „GitHub App registrieren lassen“, oder wenn jemand an der Einrichtung der eigenen App scheitert.
---

# Ersteinrichtung als Wizard für den ersten User

## Wann

- Eine eigene Web-App oder ein eigener MCP-Server braucht vor der Nutzung eine einmalige Einrichtung durch den Betreiber: eine externe App registrieren (GitHub App, OAuth-Client), Schlüssel für Mail oder Zahlung hinterlegen, den ersten Admin bestimmen.
- Die Einrichtung steht heute in einer README-Liste mit Umgebungsvariablen oder auf einer Seite, die man kennen muss.
- Nicht für die Werte, ohne die die App gar nicht startet oder niemanden anmelden kann (z. B. Datenbank, Schlüssel der Verschlüsselung): die bleiben beim Deployment.

## Warum

Ein Fall aus der Praxis: Betreiber und erster User waren dieselbe Person. Sie fand die versteckte Setup-Seite nicht, sollte ein Token aus dem Hosting kopieren und gab stattdessen einen persönlichen Zugriffstoken ein. Die Meldung war nur „Nicht erlaubt“. Jeder dieser Schritte lässt sich im Wizard vermeiden: Er ist sichtbar, sagt, welcher Wert gemeint ist, und erklärt den Fehler.

## Zwei Ebenen trennen

| Ebene | Wer | Beispiele | Wo |
| --- | --- | --- | --- |
| Einrichtung des Betreibers | einmal, für alle | App bei einem Anbieter registrieren, Mail- und Zahlungsschlüssel | Wizard, nur für den Betreiber |
| Verbindung eines Users | jeder für sich | eigenes Konto verbinden, eigene Freigaben wählen | Einstellungen des Users |

Normale User sehen nie Betreiber-Geheimnisse und keine Schritte, die sie nicht ausführen können. Fehlt die Einrichtung noch, sagt die App ihnen, dass die Funktion noch nicht bereit ist.

## Ablauf

1. **Werte sammeln.** Alle Werte und Handgriffe der Ersteinrichtung auflisten und je Wert entscheiden: Erzeugt ihn die App selbst? Kann sie ihn verschlüsselt speichern, nachdem der Betreiber ihn eingegeben oder ein Anbieter ihn zurückgegeben hat? Nur was danach übrig bleibt, wird Umgebungsvariable. Manche Anbieter liefern Zugangsdaten über einen Ablauf, statt sie abtippen zu lassen (GitHub: App aus einem Manifest registrieren).
2. **Betreiber bestimmen** (siehe unten).
3. **Schritte zeigen.** Nach der Anmeldung sieht der Betreiber die offenen Schritte mit Status (offen, erledigt, Fehler), ohne eine Adresse kennen zu müssen. Der Wizard ist wiederaufnehmbar: Der Status ergibt sich aus dem, was gespeichert und geprüft ist, nicht aus der Position im Browser.
4. **Je Schritt erklären**, kurz: wozu (ein Satz), wer ihn ausführt, wo man den Wert findet (Link auf die Seite des Anbieters), was **nicht** hineingehört (z. B. „kein persönlicher Zugriffstoken“).
5. **Sofort prüfen.** Jeden Wert beim Absenden gegen Format und, wo möglich, mit einem lesenden Aufruf beim Anbieter prüfen. Ein Fehler sagt, was falsch ist und was als Nächstes zu tun ist, nie nur „Nicht erlaubt“. Verwechselbare Werte erkennen und benennen.
6. **Abschluss.** Zeigen, was jetzt geht, und wie man die Einrichtung später ändert.
7. **Prüfen:** Tests für den Zugang (ohne Anmeldung, angemeldet ohne Betreiberrecht, Betreiber), für falsche und vertauschte Werte, für das Wiederaufnehmen und dafür, dass kein Geheimnis in Antwort oder Log steht. Dann den Wizard einmal ohne Vorwissen durchgehen lassen.

## Wer ist der Betreiber

Nicht „wer zuerst kommt“ ohne Nachweis: Sonst übernimmt die App, wer sie vor dem Betreiber findet. Zwei Wege:

- **Admin-Adresse aus der Umgebung**, verglichen nur mit einer bestätigten Adresse (siehe [admin-view](../admin-view/SKILL.md), Regeln).
- **Einmaliges Bootstrap-Geheimnis:** ein langer Zufallswert, den der Betreiber als Umgebungsvariable setzt; die App schreibt ihn nicht ins Log. Nur ein angemeldetes Konto kann ihn einlösen, mit begrenzten Versuchen. Die App speichert die Einlösung dauerhaft, sodass derselbe Wert auch nach einem neuen Deployment nicht erneut gilt, und bindet das Betreiberrecht an dieses Konto. Die Doku sagt, wie es entzogen wird.

## Regeln

- **Geheimnisse nie anzeigen oder loggen**, auch nicht in Fehlermeldungen. Ein gespeicherter Wert erscheint höchstens als „gesetzt“ mit Datum.
- **Gespeicherte Geheimnisse verschlüsseln**; der Schlüssel liegt nicht neben den Daten.
- **Ersetzen nur mit ausdrücklicher Bestätigung**, die nennt, was dadurch ungültig wird (z. B. bestehende Verbindungen der User).
- **Sicherheitsabwägungen dem Menschen vorlegen.** Macht ein Schutz die Einrichtung umständlich, ihn nicht still entfernen, sondern Alternativen mit Folgen nennen.
- **Rückrufe eines Anbieters** (z. B. der Code aus dem Manifest-Ablauf) nur für den angemeldeten Betreiber und nur mit passendem, an seine Sitzung gebundenem, einmaligem `state` annehmen; die Formulare des Wizards gegen CSRF schützen. Sonst schiebt ein Angreifer dem Betreiber fremde Zugangsdaten unter.
- **Prüfung auf dem Server** bei jedem Schritt; ein ausgeblendeter Menüpunkt ist kein Schutz.

## Verwandte Skills

- [admin-view](../admin-view/SKILL.md): was der Betreiber nach der Einrichtung sieht
- [payment-integration](../payment-integration/SKILL.md): Schlüssel und Webhooks des Zahlungsanbieters, die der Wizard abfragt
- [healthz-live-commit](../healthz-live-commit/SKILL.md): prüfen, ob der Dienst läuft und in welchem Stand

## Quellen

Geprüft am 2026-12-25. Ablauf, Trennung der Ebenen und Bestimmung des Betreibers sind Erfahrungswissen; belegt werden nur:

- App aus einem Manifest registrieren; der Anbieter liefert App-ID, Schlüssel und Webhook-Geheimnis zurück: <https://docs.github.com/en/apps/sharing-github-apps/registering-a-github-app-from-a-manifest>
- Geheimnisse nie loggen, verschlüsselt speichern, Schlüssel nicht daneben; Umgebungsvariablen für Geheimnisse wo möglich vermeiden: <https://cheatsheetseries.owasp.org/cheatsheets/Secrets_Management_Cheat_Sheet.html>
