---
name: stripe-hub-integration
description: Eine eigene App an den Abrechnungsdienst stripe-hub (privates Repo LeonNonnast/stripe-hub) anbinden oder eine bestehende Anbindung an ihn prüfen – Abo-Plan und Preis in Stripe, Checkout im App-Backend mit Coupons (Promotion Codes), signierter Sync-Callback und lokale Freischaltung, Kundenportal, Registrierung der App im Hub und Go-Live. Nur verwenden, wenn stripe-hub ausdrücklich genannt wird, das Repo HUB_URL, HUB_API_KEY oder HUB_CALLBACK_SECRET nutzt oder eine Route /internal/billing-callback hat, z. B. bei „bind die App an stripe-hub an“, „Abo über stripe-hub“, „neue App im Hub registrieren“. Nicht für Stripe-Anbindungen ohne stripe-hub.
---

# Stripe-Hub-Anbindung

Alle Apps teilen sich einen Stripe-Account. Der Hub `stripe-hub` übernimmt alles **nach** der Zahlung: Webhooks empfangen, Status je Kunde führen, die App per signiertem Callback benachrichtigen, Rechnungen als PDF erzeugen und mailen. Checkout, Preise, Coupons und das Kundenportal bleiben in der App. Dieser Skill sagt, was eine App und das Hub-Repo dafür tun.

## Haltung

- **Der Contract steht im README von `stripe-hub`, nicht hier.** Lies dort vor dem ersten Schritt „Contract“, „Go-Live pro App“ und die Learnings aus dem ersten Go-Live. Weicht dieser Skill vom README ab, gilt das README; melde die Abweichung dem Menschen.
- **Die App entscheidet lokal.** Jede Nutzeraktion prüft den Zugang gegen die eigene Tabelle, nie synchron gegen den Hub. Der Hub schiebt Änderungen per Callback; der Abruf beim Hub ist nur Rückfall.
- **Fail-closed.** Ohne `metadata.app` verwirft der Hub ein Event; ein unbekannter Status heißt in der App „kein Zugang“. Lieber eine sichtbar fehlende Freischaltung als eine falsche.
- **Beträge stehen in Stripe, nicht im Code.** Die App findet ihren Preis über den `lookup_key`; einen Preis ändern heißt einen neuen Preis in Stripe anlegen und den `lookup_key` auf ihn übertragen (`transfer_lookup_key: true`), kein Deploy. Laufende Abos bleiben auf dem alten Preis.
- **Secrets nie ins Repo, ins Log oder in den Chat.** `HUB_API_KEY` und `HUB_CALLBACK_SECRET` schreibt der Secrets-Sync des Hubs direkt in die Umgebung der App.

## Vorab mit dem Menschen klären

Frag nur, was das Repo der App nicht schon beantwortet. Fehlt eine Antwort, nimm die Vorgabe und sag es.

| Frage | Vorgabe |
| --- | --- |
| `appId` (klein, ohne Leerzeichen; zugleich `metadata.app`) | Name des Repos in Kleinbuchstaben |
| Modell: Abo (`keyType: customer`) oder Einmalkauf (`keyType: resource`) | Abo |
| Welche interne ID ist der Schlüssel (`customer_key`)? Nutzer, Workspace, Mandant – wer bezahlt und wer bekommt Zugang? | die Einheit, an der in der App die Rechte hängen |
| Pläne und Preise, Intervall (monatlich, jährlich) | ein Plan, monatlich |
| Gibt es einen kostenlosen Plan? | nein |
| Testphase (`trial_period_days`) oder nur über Coupons? | keine Testphase; Probezeit über Coupons |
| Coupons im Checkout erlauben? | ja (`allow_promotion_codes`) |
| Railway-Projekt und -Service der App, öffentliche Domain des Backends | aus dem Repo ablesen, sonst fragen |
| Rechnungsbild: Logo als SVG, Akzentfarbe, Wortmarke, Domainzeile | aus Logo und Favicon der App ablesen |

`lookup_key` je Preis: `<appId>-<plan>-<intervall>`, z. B. `<appId>-pro-monthly`. Der Hub reicht ihn als `plan` an die App durch.

## Ablauf

Jeder Schritt ist im Repo, in dem er passiert, eine eigene Änderung mit Tests.

1. **Stripe (Dashboard, Testmodus zuerst):** Produkt und Preis(e) mit `lookup_key` anlegen; Coupons und Promotion Codes anlegen (siehe [Coupons und Testphase](#coupons-und-testphase)); Kundenportal so einstellen, dass Kündigen und Zahlungsmittel ändern erlaubt sind. Einen Webhook-Endpoint legst du **nicht** an: Der Hub hat den einen für den ganzen Account.
2. **App:** Umgebung, Tabelle, Checkout, Callback, Zugangsregel, Kundenportal, Rückfall-Abruf. Code und Prüfliste: [references/app-side.md](references/app-side.md). Dazu im App-Repo eine kurze `HUB_INTEGRATION.md` (oder ein Abschnitt in der vorhandenen Doku): `appId`, Schlüssel, Pläne mit `lookup_key`, Route, Env-Namen.
3. **Hub-Repo:** die App registrieren (Seed, Rechnungslogo, Ziel für den Secrets-Sync, Doku). Schritte: [references/hub-registration.md](references/hub-registration.md).
4. **Go-Live** nach „Go-Live pro App“ im README des Hubs: Seed, `sync:secrets --execute`, `callbackUrl` setzen, App deployen, Test-Checkout mit Coupon, `sync:secrets --finalize`. Schritte, die Produktion ändern (Seed gegen die Hub-DB, Secrets-Sync, Registry-PATCH, Livemodus in Stripe), nur nach Zustimmung des Menschen.

## Coupons und Testphase

- **Coupon-Feld im Checkout:** `allow_promotion_codes: true`. Der Kunde tippt einen Promotion Code (z. B. `LEHRE2027`), der auf einen Coupon zeigt.
- **Coupon vorausfüllen** (etwa aus einem Link `?code=…`): stattdessen `discounts: [{ promotion_code: '<id>' }]`. Eine Session trägt höchstens einen Coupon oder Promotion Code; `discounts` und `allow_promotion_codes` nicht zusammen setzen.
- **Coupon-Arten:** `percent_off` oder `amount_off`; bei Abos `duration` = `once`, `repeating` (mit `duration_in_months`) oder `forever`. Begrenzen über `max_redemptions`, `redeem_by`, Promotion-Code-`expires_at` und `restrictions.first_time_transaction`.
- **Probemonat ohne Free-Tier:** Coupon 100 % mit `duration: repeating`, `duration_in_months: 1`. Die Karte wird trotzdem erfasst (Standard `payment_method_collection: 'always'`), danach läuft das Abo bezahlt weiter. Alternativ `subscription_data.trial_period_days`; der Status ist dann meist `active`, zeitweise `trialing`. Beide geben Zugang.
- **Ohne Karte testen lassen** (`payment_method_collection: 'if_required'`) nur bewusst und immer mit `subscription_data.trial_settings.end_behavior.missing_payment_method: 'cancel'`; sonst bleibt ein Abo ohne Zahlungsmittel zurück.
- **Rechnung:** Der Hub druckt den Rabatt als eigene Zeile mit Prozentsatz, aber ohne den Namen des Coupons (der steht nicht im Event). Ob eine Rechnung über 0 € entsteht und gemailt wird, beim Test-Checkout mit 100-%-Coupon prüfen und dem Menschen zeigen.

## Zugangsregel

Der Callback und `GET /v1/license/{key}` liefern `status`, `plan`, `currentPeriodEnd`, `cancelAtPeriodEnd`. Die App leitet daraus genau eine Funktion `hasAccess(key, now)` ab:

| `status` | Zugang |
| --- | --- |
| `active`, `trialing` | ja; bei `cancelAtPeriodEnd: true` bis `currentPeriodEnd`, danach kommt `canceled` |
| `past_due` | nur als Kulanz: 7 Tage ab dem Wechsel von `active` oder `trialing` nach `past_due`, danach nein; kommt `past_due` ohne vorheriges `active`, nein. In der Oberfläche „Zahlung fehlgeschlagen“ mit Link ins Kundenportal. Der Hub bildet auch Stripes `unpaid` und `incomplete` auf `past_due` ab, und `currentPeriodEnd` taugt hier nicht als Frist (je nach Event altes oder neues Periodenende). |
| `canceled`, `none` | nein |
| kein Eintrag, Hub antwortet `404` | nein (nie gekauft) |
| jeder andere Wert | nein, und als Warnung loggen (neue Enum-Werte sind laut Contract möglich) |

Ohne Free-Tier sperrt „nein“ die bezahlten Funktionen und zeigt den Weg zum Checkout; Daten der Nutzer bleiben unangetastet.

## Stolpersteine

- `metadata.app` und `customer_key` gehören auf Checkout-Session **und** `subscription_data.metadata` (und auf den Stripe-Customer). Fehlt es auf der Subscription, kommen Verlängerungen und Kündigungen nicht an.
- `billing_address_collection: 'required'` ist Pflicht; ohne Adresse entsteht eine Rechnung ohne Anschrift.
- Die Signatur gilt für den **Rohbody**. Den Body auf der Callback-Route vor jedem JSON-Parser als Bytes lesen, sonst schlägt jede Prüfung fehl.
- Ein Callback, der mit `401` scheitert (falsches Secret), staut alle späteren für denselben Schlüssel. Nach einer Secret-Änderung `GET /v1/admin/callback-stats` im Hub ansehen.
- Testmodus und Livemodus haben in Stripe getrennte Preise, Coupons und Webhook-Secrets. `lookup_key` und Codes in beiden anlegen.
- Erfolg steht im Log des Hubs (`Processed event …`, `Callback delivery … delivered`, `Invoice … sent to …`); Stille nach einem Event ist ein Fehlersignal.
- Nach dem Übertragen eines `lookup_key` meldet der Hub für Abos auf dem alten Preis als `plan` dessen Preis-ID. Bei nur einem Plan den Zugang darum nie an den Wert von `plan` knüpfen; bei mehreren Plänen alte Preis-IDs in der App zuordnen.
- Ein Stripe-Resend eines schon verarbeiteten Events bewirkt nichts. Für einen echten zweiten Durchlauf einen neuen Test-Checkout machen.

## Fertig, wenn

- Test-Checkout mit und ohne Coupon schaltet den Schlüssel frei; Kündigen im Kundenportal setzt `cancelAtPeriodEnd` und sperrt nach Periodenende.
- `GET /v1/license/{key}` liefert den erwarteten Status, die Rechnung liegt unter `GET /v1/invoices/{key}` und kam per Mail an.
- `GET /v1/admin/callback-stats` zeigt die Zustellung als `delivered`, die Tabelle der App ist aktualisiert.
- Tests der App decken Signaturprüfung (gültig, falsch, fehlend), veraltete Callbacks und die Zugangsregel ab.
