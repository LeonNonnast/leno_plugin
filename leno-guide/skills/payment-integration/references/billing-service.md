# Muster C: zentraler Abrechnungsdienst für mehrere Apps

Ein eigener kleiner Dienst steht zwischen Zahlungsanbieter und Apps. Er empfängt alle Webhooks, führt je App und Konto den Status und meldet Änderungen an die App. Dahinter kann Muster A oder B liegen.

## Lohnt es sich

Ja, wenn mehrere Apps im selben Zahlungskonto verkaufen und Webhooks, Rechnungen, Mails und Auswertung sonst je App doppelt entstehen. Der Preis dafür: ein Dienst mehr, der laufen muss, ein eigener Vertrag zwischen Dienst und Apps, und ein Fehler darin trifft alle Apps. Für eine App ist Muster A einfacher; der [gemeinsame Kern](app-core.md) bleibt gleich, ein späterer Umstieg wirft ihn nicht weg.

## Aufgaben teilen

| Aufgabe | App | Dienst |
| --- | --- | --- |
| Zugang entscheiden, Tabelle, Zugangsregel | ja | nein |
| Checkout und Kundenportal anlegen, Preis und Coupons wählen | ja | nein |
| Webhooks des Anbieters empfangen und prüfen | nein | ja |
| Status je App und Konto führen, Änderungen melden | nein | ja |
| Rechnungen und Mails, falls nicht vom Anbieter | nein | ja |

Der Checkout kann auch im Dienst liegen; dann braucht keine App einen Schlüssel des Anbieters. Eine der beiden Aufteilungen wählen und festhalten.

## Vertrag zwischen Dienst und App

Der Vertrag steht an einem Ort, im Repo des Dienstes, und jede App verlinkt ihn.

**Kennung.** Jeder Checkout trägt am Abo zwei Metadaten: `app` und `account_id`. Fehlt eine, ordnet der Dienst nichts zu und meldet den Fall.

**Meldung an die App**, z. B. `POST /internal/billing-callback`:

```json
{
  "eventId": "evt_…",
  "app": "notes",
  "accountId": "acc_123",
  "subscriptionId": "sub_…",
  "status": "active",
  "priceId": "price_…",
  "endsAt": null,
  "version": 17
}
```

- `version` zählt je Abo hoch. Die App übernimmt nur eine höhere Version; so braucht sie keinen Vergleich von Zeitstempeln.
- Signatur: HMAC-SHA-256 über `<Zeitstempel>.<unveränderter Body>`, beides im Header, eigenes Geheimnis je App. Die App vergleicht in konstanter Zeit und lehnt Zeitstempel ab, die älter als fünf Minuten sind.
- Antwort 2xx heißt übernommen oder schon bekannt. Bei allem anderen wiederholt der Dienst mit wachsendem Abstand; nach dem letzten Versuch benachrichtigt er einen Menschen.
- Neue Felder und neue Statuswerte sind erlaubt: Die App übergeht unbekannte Felder und behandelt einen unbekannten Status als „kein Zugang“.

**Abruf als Rückfall**, z. B. `GET /v1/subscriptions?accountId=…` mit einem Schlüssel je App: für die Erfolgsseite nach dem Checkout und den täglichen Abgleich, nie bei jeder Nutzeraktion. Ein Schlüssel liest nur die eigene App.

## In der App

Der [gemeinsame Kern](app-core.md) mit zwei Änderungen: Statt der Signatur des Anbieters wird die des Dienstes geprüft, und statt des Abrufs schreibt die App den Inhalt der Meldung, wenn `version` höher ist (Spalte `version` ergänzen, Bedingung im `UPDATE`). Ist der Dienst nicht erreichbar, gilt die eigene Tabelle weiter.

## Eine neue App anschließen

1. Kennung der App festlegen und im Dienst eintragen: Adresse für Meldungen, Angaben für Rechnung und Absender.
2. Je App eigene Geheimnisse erzeugen, direkt in die Umgebungen schreiben, nicht über Chat oder Repo.
3. Preise und Coupons beim Anbieter anlegen.
4. App ausliefern, dann den Weg in der Testumgebung durchspielen: Checkout, Meldung, Zugang, Kündigung.
5. Livebetrieb mit Zustimmung des Menschen.

## Betrieb

- Einen Webhook-Endpunkt beim Anbieter für das ganze Konto; die Apps legen keinen eigenen an.
- Überwachen: Alter der ältesten nicht zugestellten Meldung je App, abgelehnte Signaturen, Ereignisse ohne `app`.
- Eine hängende App darf die anderen nicht aufhalten: Zustellung je App getrennt.
- Geheimnisse mit Übergang wechseln: Während des Wechsels gelten altes und neues.

## Quellen

Aufteilung und Vertrag sind ein Vorschlag ohne eigene Quelle. Die Regeln zu Signatur, Reihenfolge und Wiederholung folgen den Webhooks der Anbieter: <https://docs.stripe.com/webhooks>, <https://developer.paddle.com/webhooks/about/respond-to-webhooks/> (geprüft am 2026-12-30).
