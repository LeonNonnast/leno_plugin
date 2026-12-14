# App-Seite: Checkout, Callback, Zugang

Beispiele in TypeScript mit Express und dem npm-Paket `stripe`, für ein Abo (`keyType: customer`). In anderen Sprachen gilt dasselbe: gleiche Felder, gleiche Prüfungen. Namen wie `billing_entitlements` sind Vorschläge; Konventionen der App (Migrationen, RLS, Logging) gehen vor.

## Umgebung

| Variable | Woher | Wozu |
| --- | --- | --- |
| `STRIPE_SECRET_KEY` | Stripe-Dashboard (Test- bzw. Livemodus), von Hand in die Umgebung | Checkout und Kundenportal anlegen |
| `STRIPE_PRICE_LOOKUP_KEY` | gewählter `lookup_key`, z. B. `<appId>-pro-monthly` | Preis finden, ohne Betrag im Code |
| `APP_PUBLIC_URL` | Domain der App | Rücksprung aus Checkout und Portal |
| `HUB_URL` | Secrets-Sync des Hubs | Rückfall-Abruf |
| `HUB_API_KEY` | Secrets-Sync des Hubs | Bearer-Token für `GET /v1/license/{key}` |
| `HUB_CALLBACK_SECRET` | Secrets-Sync des Hubs | Signatur der Callbacks prüfen |

Fehlt eine Variable, startet die App die Bezahlfunktionen nicht und meldet das beim Start; sie gibt nie stillschweigend Zugang.

## Tabelle

```sql
CREATE TABLE billing_entitlements (
  customer_key         text PRIMARY KEY,          -- interne ID, z. B. Workspace-UUID
  stripe_customer_id   text UNIQUE,               -- von der App beim ersten Checkout angelegt
  status               text NOT NULL DEFAULT 'none',
  plan                 text,
  current_period_end   timestamptz,
  cancel_at_period_end boolean NOT NULL DEFAULT false,
  past_due_since       timestamptz,               -- Wechsel active/trialing -> past_due, für die Kulanz
  hub_updated_at       timestamptz,               -- updatedAt aus Callback oder Abruf
  source_event_id      text,
  received_at          timestamptz NOT NULL DEFAULT now()
);
```

Der Callback trägt keine Stripe-Customer-ID. Die App legt den Customer darum selbst an und merkt sich die ID; so findet sie ihn für das Kundenportal und legt pro Schlüssel nie zwei Customer an.

## Checkout

```ts
import Stripe from 'stripe';

const stripe = new Stripe(env.STRIPE_SECRET_KEY);
const APP_ID = '<appId>';

async function stripeCustomerFor(key: string, email: string): Promise<string> {
  const row = await db.oneOrNone('SELECT stripe_customer_id FROM billing_entitlements WHERE customer_key = $1', [key]);
  if (row?.stripe_customer_id) return row.stripe_customer_id;
  const customer = await stripe.customers.create(
    { email, metadata: { app: APP_ID, customer_key: key } },
    { idempotencyKey: `customer-${APP_ID}-${key}` }, // parallele Anfragen bekommen denselben Customer
  );
  await db.none(
    `INSERT INTO billing_entitlements (customer_key, stripe_customer_id) VALUES ($1, $2)
     ON CONFLICT (customer_key) DO UPDATE SET stripe_customer_id = EXCLUDED.stripe_customer_id
     WHERE billing_entitlements.stripe_customer_id IS NULL`,
    [key, customer.id],
  );
  // immer die gespeicherte ID zurückgeben, nie die eben erzeugte
  const saved = await db.one('SELECT stripe_customer_id FROM billing_entitlements WHERE customer_key = $1', [key]);
  return saved.stripe_customer_id;
}

export async function createCheckout(key: string, email: string): Promise<string> {
  if (await hasAccess(key)) return createPortal(key); // kein zweites Abo
  const { data: [price] } = await stripe.prices.list({
    lookup_keys: [env.STRIPE_PRICE_LOOKUP_KEY], active: true, limit: 1,
  });
  if (!price) throw new Error('Preis mit diesem lookup_key fehlt in Stripe');
  const metadata = { app: APP_ID, customer_key: key };
  const session = await stripe.checkout.sessions.create({
    mode: 'subscription',
    customer: await stripeCustomerFor(key, email),
    line_items: [{ price: price.id, quantity: 1 }],
    allow_promotion_codes: true,           // Coupon-Feld; nicht zusammen mit discounts
    billing_address_collection: 'required', // Pflicht laut Hub-Contract
    customer_update: { address: 'auto', name: 'auto' }, // sonst fehlt die Anschrift auf den Abo-Rechnungen
    metadata,
    subscription_data: { metadata },        // Pflicht: sonst fehlen Verlängerung und Kündigung
    client_reference_id: key,
    success_url: `${env.APP_PUBLIC_URL}/billing/success`,
    cancel_url: `${env.APP_PUBLIC_URL}/billing/cancel`,
  });
  return session.url!;
}
```

Der `idempotencyKey` gilt bei Stripe 24 Stunden; die Rückgabe der gespeicherten ID sorgt dafür, dass Checkout und Kundenportal immer denselben Customer nutzen.

Der Hub liest Name und Anschrift für Abo-Rechnungen von der Stripe-Rechnung, die sie vom Customer übernimmt. Darum `customer_update: { address: 'auto', name: 'auto' }`, sobald `customer` gesetzt ist.

Testphase statt Coupon: `subscription_data: { metadata, trial_period_days: 14 }`.

## Callback

Die Route muss den Rohbody bekommen. In Express darum **vor** einem globalen `app.use(express.json())` einhängen.

```ts
import { createHmac, timingSafeEqual } from 'node:crypto';
import express from 'express';

function validSignature(raw: Buffer, header: string | undefined): boolean {
  if (!header) return false;
  const expected = Buffer.from(
    'sha256=' + createHmac('sha256', env.HUB_CALLBACK_SECRET).update(raw).digest('hex'),
    'utf8',
  );
  const actual = Buffer.from(header, 'utf8');
  return expected.length === actual.length && timingSafeEqual(expected, actual);
}

app.post(
  '/internal/billing-callback',
  express.raw({ type: 'application/json', limit: '64kb' }),
  async (req, res) => {
    const raw = req.body;
    if (!Buffer.isBuffer(raw) || !validSignature(raw, req.get('x-hub-signature'))) {
      return res.status(401).end();
    }
    const p = JSON.parse(raw.toString('utf8'));
    if (p.appId !== APP_ID || p.keyType !== 'customer' || typeof p.key !== 'string') {
      return res.status(400).end(); // taucht im Hub unter callback-stats auf
    }
    await upsertEntitlement(p);
    res.status(200).json({ ok: true }); // auch bei Duplikat oder veraltetem Stand
  },
);

async function upsertEntitlement(p: {
  key: string; status: string; plan: string | null; currentPeriodEnd: string | null;
  cancelAtPeriodEnd: boolean; updatedAt: string; sourceEventId?: string;
}) {
  await db.none(
    `INSERT INTO billing_entitlements AS e
       (customer_key, status, plan, current_period_end, cancel_at_period_end, hub_updated_at, source_event_id, received_at)
     VALUES ($1, $2, $3, $4, $5, $6, $7, now())
     ON CONFLICT (customer_key) DO UPDATE SET
       status = EXCLUDED.status, plan = EXCLUDED.plan,
       current_period_end = EXCLUDED.current_period_end,
       cancel_at_period_end = EXCLUDED.cancel_at_period_end,
       past_due_since = CASE
         WHEN EXCLUDED.status <> 'past_due' THEN NULL
         WHEN e.status IN ('active', 'trialing') THEN now()
         ELSE e.past_due_since END,
       hub_updated_at = EXCLUDED.hub_updated_at,
       source_event_id = EXCLUDED.source_event_id, received_at = now()
     WHERE e.hub_updated_at IS NULL OR e.hub_updated_at <= EXCLUDED.hub_updated_at`,
    [p.key, p.status, p.plan, p.currentPeriodEnd, Boolean(p.cancelAtPeriodEnd), p.updatedAt, p.sourceEventId ?? null],
  );
}
```

- Unbekannte Felder ignorieren, kein striktes Schema: Der Hub darf Felder ergänzen.
- `200` nur nach gültiger Signatur; alles andere lässt den Hub nach seiner Backoff-Tabelle erneut zustellen (README des Hubs, „Sync-Callback“).
- Keine Inhalte des Callbacks loggen außer `key`, `status` und `sourceEventId`.

## Zugang

```ts
const GRACE_MS = 7 * 24 * 60 * 60 * 1000;

type Row = {
  status: string; current_period_end: Date | null;
  cancel_at_period_end: boolean; past_due_since: Date | null;
};

export function accessFrom(row: Row | null, now = new Date()): boolean {
  if (!row) return false;
  switch (row.status) {
    case 'active':
    case 'trialing':
      if (!row.cancel_at_period_end) return true; // Verlängerung kommt per Callback
      return row.current_period_end !== null && row.current_period_end > now;
    case 'past_due': // Kulanz nur nach vorherigem Zugang, feste Frist
      return row.past_due_since !== null && now.getTime() < row.past_due_since.getTime() + GRACE_MS;
    default:
      return false; // none, canceled, unbekannt
  }
}

export async function hasAccess(key: string): Promise<boolean> {
  return accessFrom(await db.oneOrNone(
    'SELECT status, current_period_end, cancel_at_period_end, past_due_since FROM billing_entitlements WHERE customer_key = $1', [key]));
}
```

Ein unbekannter Status bedeutet kein Zugang; logge ihn einmal als Warnung. `active` mit abgelaufenem `currentPeriodEnd` sperrt bewusst nicht: Fällt ein Callback aus, soll ein zahlender Kunde nicht ausgesperrt werden; die Kündigung kommt als `canceled`. Den Zugang nie an den Wert von `plan` knüpfen, solange es nur einen Plan gibt.

## Rückfall-Abruf

Der Callback kommt meist Sekunden nach dem Checkout. Auf der Erfolgsseite (oder beim ersten Aufruf ohne Zeile) einmal beim Hub nachfragen und das Ergebnis über denselben Upsert speichern:

```ts
async function pullLicense(key: string) {
  const r = await fetch(`${env.HUB_URL}/v1/license/${encodeURIComponent(key)}`, {
    headers: { authorization: `Bearer ${env.HUB_API_KEY}` },
    signal: AbortSignal.timeout(5000),
  });
  if (r.status === 404) return null; // nie gekauft
  if (!r.ok) throw new Error(`Hub antwortet ${r.status}`);
  const l = await r.json();
  await upsertEntitlement({ ...l, sourceEventId: undefined });
  return l;
}
```

Ist der Hub nicht erreichbar, gilt die lokale Zeile weiter. Nie bei jeder Nutzeraktion abrufen.

## Kundenportal

```ts
export async function createPortal(key: string): Promise<string> {
  const row = await db.oneOrNone('SELECT stripe_customer_id FROM billing_entitlements WHERE customer_key = $1', [key]);
  if (!row?.stripe_customer_id) throw new NoBillingAccount(); // Oberfläche schickt zum Checkout
  const s = await stripe.billingPortal.sessions.create({
    customer: row.stripe_customer_id,
    return_url: `${env.APP_PUBLIC_URL}/billing`,
  });
  return s.url;
}
```

Kündigen, Zahlungsmittel und Rechnungsadresse ändert der Kunde dort. Die Rechnungen kommen vom Hub per Mail; in der App lassen sie sich über `GET /v1/invoices/{key}` und `GET /v1/invoices/{invoiceId}/pdf` zeigen.

## Apps ohne eigene Oberfläche

Ein MCP-Server oder eine CLI gibt die Links aus Checkout und Portal als Ergebnis eines Werkzeugs bzw. Befehls zurück, nur an den angemeldeten Nutzer des Schlüssels. Gesperrte Werkzeuge antworten mit einem klaren Hinweis und diesem Link statt mit einem Fehler ohne Ausweg.

## Tests

- Signatur: gültig → 200, falsches Secret → 401, fehlender Header → 401, umformatierter Body → 401.
- Reihenfolge: ein Callback mit älterem `updatedAt` ändert die Zeile nicht und antwortet 200.
- Zugang: je Status der Tabelle in SKILL.md, `past_due` nach `active` innerhalb und nach der Kulanz, `past_due` ohne vorheriges `active`, unbekannter Status.
- Checkout: `metadata` und `subscription_data.metadata` tragen `app` und `customer_key`, `billing_address_collection` ist `required`, `allow_promotion_codes` und `customer_update` sind gesetzt (Stripe-Client gemockt).
