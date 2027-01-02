# Muster A: Stripe direkt in der App

Die App legt den Checkout an, empfängt die Webhooks und führt den Status selbst. Setzt den [gemeinsamen Kern](app-core.md) voraus. Du bist der Verkäufer: Umsatzsteuer und Rechnungsangaben liegen bei dir. Stripe Tax kann berechnen; Anmeldung und Abführung bleiben zu klären.

## Einrichten (Testumgebung zuerst)

1. Produkt und Preis anlegen, Preis mit `lookup_key` (z. B. `pro-monthly`). Neuer Betrag heißt neuer Preis, auf den der `lookup_key` übertragen wird (`transfer_lookup_key: true`); laufende Abos bleiben auf dem alten Preis.
2. Kundenportal einstellen: Kündigen und Zahlungsmittel ändern erlauben.
3. In den Abo-Einstellungen festlegen, was nach erfolglosen Zahlungsversuchen passiert (`canceled`, `unpaid` oder `past_due`).
4. Webhook-Endpunkt nur für die Ereignisse anlegen, die die App braucht: `checkout.session.completed`, `customer.subscription.created`, `.updated`, `.deleted`, `.paused`, `.resumed`. Für Rückbuchungen und Erstattungen dazu `charge.dispute.created` und `charge.refunded`, wenn die App darauf reagieren soll; sie tragen keine Abo-Kennung und brauchen eine eigene Verarbeitung, der Webhook unten übergeht sie.

Umgebung: `STRIPE_SECRET_KEY`, `STRIPE_WEBHOOK_SECRET`, `STRIPE_PRICE_LOOKUP_KEY`, `APP_PUBLIC_URL`. Fehlt etwas, bleiben die Bezahlfunktionen aus und die App meldet es beim Start.

## Checkout

```ts
export async function createCheckout(accountId: string, email: string): Promise<string> {
  const customer = await customerFor(accountId, email);
  // kein zweites Abo: direkt bei Stripe prüfen, auch wenn der Zugang gerade gesperrt ist
  const { data: subs } = await stripe.subscriptions.list({ customer, status: 'all', limit: 100 });
  if (subs.some((s) => !['canceled', 'incomplete_expired'].includes(s.status))) return createPortal(accountId);
  const { data: [open] } = await stripe.checkout.sessions.list({ customer, status: 'open', limit: 1 });
  if (open?.url) return open.url; // bei mehreren Plänen: offene Session beenden und neu anlegen
  const { data: [price] } = await stripe.prices.list({
    lookup_keys: [env.STRIPE_PRICE_LOOKUP_KEY], active: true, limit: 1,
  });
  if (!price) throw new Error('Kein aktiver Preis mit diesem lookup_key');
  const session = await stripe.checkout.sessions.create({
    mode: 'subscription',
    customer,
    line_items: [{ price: price.id, quantity: 1 }],
    allow_promotion_codes: true,                        // Coupon-Feld
    billing_address_collection: 'required',
    customer_update: { address: 'auto', name: 'auto' }, // Anschrift für spätere Rechnungen
    subscription_data: { metadata: { account_id: accountId } },
    success_url: `${env.APP_PUBLIC_URL}/billing/success`,
    cancel_url: `${env.APP_PUBLIC_URL}/billing`,
  });
  return session.url!;
}

async function customerFor(accountId: string, email: string): Promise<string> {
  const known = await db.oneOrNone('SELECT customer_id FROM billing_customers WHERE account_id = $1', [accountId]);
  if (known) return known.customer_id;
  const c = await stripe.customers.create(
    { email, metadata: { account_id: accountId } },
    { idempotencyKey: `customer-${accountId}` });       // parallele Anfragen: derselbe Kunde
  await db.none('INSERT INTO billing_customers VALUES ($1, $2) ON CONFLICT DO NOTHING', [accountId, c.id]);
  return (await db.one('SELECT customer_id FROM billing_customers WHERE account_id = $1', [accountId])).customer_id;
}
```

`metadata` gehört an `subscription_data`: Metadaten nur an der Checkout-Session stehen nicht am Abo, und spätere Meldungen lassen sich keinem Konto zuordnen.

## Webhook

```ts
app.post('/webhooks/stripe', express.raw({ type: 'application/json' }), async (req, res) => {
  let event: Stripe.Event;
  try {
    event = stripe.webhooks.constructEvent(req.body, req.get('stripe-signature') ?? '', env.STRIPE_WEBHOOK_SECRET);
  } catch {
    return res.status(400).end();
  }
  const id = subscriptionIdOf(event);
  if (id) await accept(event.id, id); // speichert nur, verarbeitet wird danach
  res.status(200).end();
});

function subscriptionIdOf(event: Stripe.Event): string | null {
  if (event.type.startsWith('customer.subscription.')) return (event.data.object as Stripe.Subscription).id;
  if (event.type === 'checkout.session.completed') {
    const s = (event.data.object as Stripe.Checkout.Session).subscription;
    return typeof s === 'string' ? s : s?.id ?? null;
  }
  return null;
}

async function fetchSubscription(id: string): Promise<Snapshot | 'foreign'> {
  const s = await stripe.subscriptions.retrieve(id);
  if (!s.metadata.account_id) {
    console.warn('Abo ohne account_id übergangen', id); // von Hand angelegt oder von einer anderen App
    return 'foreign';
  }
  return {
    subscriptionId: s.id, accountId: s.metadata.account_id, status: s.status,
    priceId: s.items.data[0]?.price.id ?? null,
    endsAt: s.cancel_at ? new Date(s.cancel_at * 1000) : null,
  };
}
```

- Die Route setzt Express 5 voraus: Scheitert das Speichern, wird daraus ein 500, und Stripe stellt erneut zu. In Express 4 den Fehler selbst abfangen und mit 500 antworten.
- **Geplante Kündigung an `cancel_at` ablesen**, nicht an `cancel_at_period_end`: Im flexiblen Abrechnungsmodus setzt das Kundenportal nur `cancel_at`, im klassischen beide.
- **`current_period_end`** steht seit API-Version `2025-03-31.basil` an den Positionen des Abos (`items.data[]`), nicht mehr am Abo.
- Stripe wiederholt fehlgeschlagene Zustellungen im Livebetrieb bis zu drei Tage. Danach hilft nur der Abgleich.
- Stripe empfiehlt für neue Anbindungen „thin events“, die nur Kennungen tragen. Weil der Kern ohnehin den aktuellen Stand abruft, ändert ein Wechsel nur den Empfang.
- Mehrere Apps in einem Stripe-Konto: Jeder Endpunkt bekommt die Ereignisse des ganzen Kontos. Eine zweite Kennung (`metadata.app`) setzen und fremde Abos übergehen, oder je App ein eigenes Konto.

## Kundenportal

```ts
export async function createPortal(accountId: string): Promise<string> {
  const row = await db.oneOrNone('SELECT customer_id FROM billing_customers WHERE account_id = $1', [accountId]);
  if (!row) throw new NoBillingAccount(); // Oberfläche schickt zum Checkout
  const s = await stripe.billingPortal.sessions.create({
    customer: row.customer_id, return_url: `${env.APP_PUBLIC_URL}/billing`,
  });
  return s.url;
}
```

## Coupons und Testphase

- Coupon-Feld: `allow_promotion_codes: true`. Coupon aus einem Link vorausfüllen: stattdessen `discounts: [{ promotion_code: '<id>' }]`; beides zusammen geht nicht.
- Kostenloser Monat über Coupon: 100 % mit `duration: repeating`, `duration_in_months: 1`. Die Karte wird erfasst, danach läuft das Abo bezahlt weiter.
- Testphase: `subscription_data.trial_period_days`. Ohne Karte (`payment_method_collection: 'if_required'`) nur zusammen mit `trial_settings.end_behavior.missing_payment_method: 'cancel'` bewusst wählen.

## Lokal testen

`stripe listen --all-snapshot --forward-to localhost:<port>/webhooks/stripe` (Stripe CLI ab 1.51.0) leitet Ereignisse der Testumgebung weiter und zeigt das passende Webhook-Geheimnis. Testkarte `4242 4242 4242 4242`.

## Quellen

Geprüft am 2026-12-30:

- Webhooks: <https://docs.stripe.com/webhooks>, Abos: <https://docs.stripe.com/billing/subscriptions/webhooks>
- `cancel_at` und Abrechnungsmodus: <https://docs.stripe.com/billing/subscriptions/billing-mode/compare>
- `current_period_end`: <https://docs.stripe.com/changelog/basil/2025-03-31/deprecate-subscription-current-period-start-and-end>

Nicht erneut geprüft, sondern Erfahrungswissen: Coupons, Testphase, `lookup_key` und Kundenportal-Aufruf. Vor dem Bauen mit der Doku der eingesetzten API-Version abgleichen.
