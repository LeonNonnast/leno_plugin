# Muster B: Merchant of Record

Gegenüber dem Kunden verkauft der Anbieter. Er berechnet, erhebt und meldet die Umsatzsteuer in den Ländern, die er abdeckt, stellt die Rechnung an den Kunden und bearbeitet Rückbuchungen. Dafür ist er teurer, entscheidet bei Erstattungen mit und prüft vorher, was du verkaufst. Einkommen- und Körperschaftsteuer und die Buchung der Auszahlungen bleiben bei dir; wie, klärt der Mensch mit der Steuerberatung.

## Anbieter wählen

| | Stripe Managed Payments | Paddle |
| --- | --- | --- |
| Passt, wenn | Stripe schon da ist oder du später zwischen A und B wechseln willst | du einen Anbieter willst, der nur so arbeitet |
| Verkäufer aus | über 35 Ländern, darunter Deutschland, Österreich und Schweiz | siehe Anbieter |
| Was | nur digitale, vollautomatische Produkte mit zugelassenem Steuercode | siehe Richtlinien des Anbieters |
| Steuer | über 80 Länder, darunter die ganze EU; für andere bleibst du zuständig | siehe Anbieter |
| Preis | 3,5 % zusätzlich zur Zahlungsgebühr | 5 % + 0,50 $ |
| Auf der Kartenabrechnung | `LINK.COM*` und dein Text | siehe Anbieter |
| Prüfung vorab | Eignungsprüfung durch Stripe | Prüfung von Unternehmen und Domain; Seiten mit Bedingungen, Datenschutz, Erstattung und Preisen müssen stehen |

## Stripe Managed Payments

Technisch Muster A mit anderem Checkout. [Kern](app-core.md), Webhook und Kundenportal aus [stripe-direct.md](stripe-direct.md) bleiben. Änderungen:

1. Im Dashboard aktivieren; API-Version ab `2025-03-31.basil`.
2. Jedem Produkt einen zugelassenen Steuercode geben.
3. Am Checkout `managed_payments: { enabled: true }` setzen.
4. Entfernen, was Stripe dann selbst steuert, bei Abos vor allem `customer_update`, `automatic_tax`, `tax_id_collection`, `payment_method_types` und `subscription_data.invoice_settings`. Die ganze Liste steht in der Doku.

Vorher wissen:

- Gilt nur für neue Abos aus einem solchen Checkout; laufende lassen sich nicht umstellen.
- Nur mit Stripe Checkout oder Payment Links, ohne eigene Domain.
- Kunden sehen „Sold through Link“ und können dort selbst kündigen. Die App erfährt das über den Webhook.
- Stripe kann innerhalb von 60 Tagen erstatten. Geeignete Anfragen genehmigt es in der Voreinstellung automatisch und ohne Rückfrage (umstellbar im Dashboard); fragt es nach und du antwortest nicht binnen 48 Stunden, kann es ebenfalls erstatten.
- Verlangt ein Kunde die Löschung seiner Daten, beendet Stripe seine Abos und löscht die Objekte auch in deinem Konto. Findet der Abruf das Abo nicht mehr, gibt `fetchSubscription` den Wert `'gone'` zurück; der Kern behandelt es als beendet.

## Paddle

[Kern](app-core.md) bleibt, Checkout und Webhook sind anders.

1. **Testumgebung** ist ein eigenes Konto; Produkte, Preise, Schlüssel und Webhook-Ziele später im Livekonto neu anlegen. Server: `sandbox-api.paddle.com` bzw. `api.paddle.com`.
2. **Checkout** mit `custom_data: { account_id }`. Bei wiederkehrenden Positionen übernimmt Paddle die Daten vom Checkout ins Abo. Die Transaktion auf dem Server anlegen und nur ihre Kennung an den Browser geben; Daten aus dem Browser könnten ein fremdes Konto nennen. Ob das Abo die Daten auch dann übernimmt, sagt die Doku nicht ausdrücklich: in der Testumgebung prüfen.
3. **Webhook:** `subscription.created` und `subscription.updated` reichen für Zugang, Kündigung und Zahlungsausfall.

```ts
app.post('/webhooks/paddle', express.raw({ type: 'application/json' }), async (req, res) => {
  let event;
  try {
    event = await paddle.webhooks.unmarshal(
      req.body.toString('utf8'), env.PADDLE_WEBHOOK_SECRET, req.get('paddle-signature') ?? '');
  } catch {
    return res.status(400).end();
  }
  if (event.eventType.startsWith('subscription.')) await accept(event.eventId, event.data.id);
  res.status(200).end();
});
```

4. **Aktueller Stand:** Abo über die API abrufen; `endsAt` ist `scheduled_change.effective_at`, wenn `scheduled_change.action` gleich `cancel` ist.
5. **Fristen:** innerhalb von fünf Sekunden mit genau 200 antworten, sonst gilt die Zustellung als gescheitert. Die Hilfsfunktion lehnt Signaturen ab, die älter als fünf Sekunden sind; die Uhr des Servers muss stimmen.
6. **Wiederholungen:** im Livebetrieb bis zu 60 Versuche über etwa zwei Tage, Reihenfolge nicht garantiert.
7. **Kundenportal und zweites Abo:** Beim Verarbeiten die Kundenkennung des Abos in `billing_customers` speichern; damit legt der Server eine Sitzung fürs Kundenportal an. Vor einem neuen Checkout wie in Muster A prüfen, ob schon ein nicht beendetes Abo besteht. Aufrufe in der Doku der API nachschlagen, sie sind hier nicht geprüft.

## Lemon Squeezy

Nicht mehr für Neues wählen: keine neuen Anmeldungen, Ende am 31. März 2027. Wer es noch nutzt, plant den Umzug jetzt; der Anbieter rät, spätestens Mitte Januar 2027 zu beginnen, und bietet für geeignete Shops einen geführten Umzug zu Stripe Managed Payments. Abos, die über PayPal bezahlt werden, lassen sich nicht übernehmen: Diese Kunden müssen neu abschließen. Belege und Steuerunterlagen vorher herunterladen.

## Quellen

Geprüft am 2026-12-30:

- Managed Payments: <https://docs.stripe.com/payments/managed-payments/how-it-works>, <https://docs.stripe.com/payments/managed-payments/eligibility>, <https://docs.stripe.com/payments/managed-payments/update-checkout.md>, <https://docs.stripe.com/payments/managed-payments/tax-compliance.md>
- Paddle: <https://paddle.com/pricing>, <https://developer.paddle.com/webhooks/about/signature-verification/>, <https://developer.paddle.com/webhooks/about/respond-to-webhooks/>, <https://developer.paddle.com/build/subscriptions/provision-access-webhooks/>, <https://developer.paddle.com/api-reference/about/custom-data/>, <https://developer.paddle.com/build/go-live-checklist/>
- Lemon Squeezy: <https://www.lemonsqueezy.com/blog/2026-update>, <https://docs.lemonsqueezy.com/migration/faq>
