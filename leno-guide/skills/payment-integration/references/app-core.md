# Gemeinsamer Kern in der App

Gilt für alle drei Muster. Beispiele in TypeScript mit Express und PostgreSQL; `db` steht für den Datenbankzugriff der App (`db.tx` = Transaktion). Namen sind Vorschläge, Konventionen der App gehen vor.

## Tabellen

```sql
-- ein Eintrag je Abo, nicht je Konto: ein altes Abo überschreibt so nie ein neues
CREATE TABLE billing_subscriptions (
  subscription_id text PRIMARY KEY,      -- Kennung beim Anbieter
  account_id      text NOT NULL,         -- interne ID, an der die Rechte hängen
  status          text NOT NULL,
  price_id        text,
  ends_at         timestamptz,           -- geplante Kündigung, sonst NULL
  past_due_since  timestamptz,           -- Beginn der Kulanz
  updated_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ON billing_subscriptions (account_id);

CREATE TABLE billing_customers (
  account_id  text PRIMARY KEY,
  customer_id text NOT NULL UNIQUE       -- Kunde beim Anbieter, fürs Kundenportal
);

-- Eingang der Meldungen: fängt Doppelte ab und erlaubt erneutes Verarbeiten
CREATE TABLE billing_events (
  event_id     text PRIMARY KEY,
  subject_id   text NOT NULL,            -- Kennung des Abos
  received_at  timestamptz NOT NULL DEFAULT now(),
  processed_at timestamptz,
  attempts     int NOT NULL DEFAULT 0,
  next_try_at  timestamptz NOT NULL DEFAULT now()
);
```

## Zugang

```ts
const GRACE_MS = 7 * 24 * 60 * 60 * 1000;
const KNOWN = new Set(['canceled', 'unpaid', 'paused', 'incomplete', 'incomplete_expired']);

type Sub = { status: string; ends_at: Date | null; past_due_since: Date | null };

export function grantsAccess(s: Sub, now = new Date()): boolean {
  if (s.ends_at && s.ends_at <= now) return false;
  switch (s.status) {
    case 'active':
    case 'trialing':
      return true;
    case 'past_due': // nur nach vorherigem Zugang, mit fester Frist
      return s.past_due_since !== null && now.getTime() < s.past_due_since.getTime() + GRACE_MS;
    default:
      if (!KNOWN.has(s.status)) console.warn('Unbekannter Abo-Status', s.status);
      return false; // beendet, pausiert, offen, unbekannt
  }
}

export async function hasAccess(accountId: string): Promise<boolean> {
  const subs = await db.any(
    'SELECT status, ends_at, past_due_since FROM billing_subscriptions WHERE account_id = $1', [accountId]);
  return subs.some((s: Sub) => grantsAccess(s));
}
```

`active` ohne Meldung über die Verlängerung sperrt bewusst nicht: Fällt ein Webhook aus, soll kein zahlender Kunde ausgesperrt werden. Dafür gibt es den [Abgleich](#abgleich).

## Meldungen empfangen und verarbeiten

Zwei Schritte: Der Empfang prüft die Signatur, speichert die Kennung und antwortet. Die Verarbeitung holt danach den **aktuellen Stand** des Abos beim Anbieter und schreibt ihn. So ist egal, in welcher Reihenfolge und wie oft Meldungen kommen.

```ts
// Empfang, nach der Signaturprüfung des Anbieters
async function accept(eventId: string, subscriptionId: string) {
  await db.none(
    'INSERT INTO billing_events (event_id, subject_id) VALUES ($1, $2) ON CONFLICT DO NOTHING',
    [eventId, subscriptionId]);
}

// Verarbeitung: im Hintergrund, wiederholbar
async function processNext(fetchSubscription: (id: string) => Promise<Snapshot | 'foreign' | 'gone'>) {
  const event = await db.oneOrNone(
    `SELECT event_id, subject_id FROM billing_events
     WHERE processed_at IS NULL AND next_try_at <= now() ORDER BY received_at LIMIT 1`);
  if (!event) return;
  try {
    await apply(event, fetchSubscription);
  } catch (err) { // zurückstellen, damit die übrigen Meldungen weiterlaufen
    await db.none(
      `UPDATE billing_events SET attempts = attempts + 1,
         next_try_at = now() + LEAST(power(2, attempts), 360) * interval '1 minute' WHERE event_id = $1`,
      [event.event_id]);
    console.error('Meldung nicht verarbeitet', event.event_id, (err as Error).message); // ab mehreren Versuchen: Alarm
  }
}

async function apply(
  event: { event_id: string; subject_id: string },
  fetchSubscription: (id: string) => Promise<Snapshot | 'foreign' | 'gone'>,
) {
  await db.tx(async (t: any) => {
    // je Abo nur eine Verarbeitung zugleich, sonst gewinnt evtl. der ältere Abruf
    await t.any('SELECT pg_advisory_xact_lock(hashtext($1))', [event.subject_id]);
    const s = await fetchSubscription(event.subject_id);
    if (s === 'gone') { // beim Anbieter gelöscht: beendet
      await t.none(
        `UPDATE billing_subscriptions SET status = 'canceled', past_due_since = NULL, updated_at = now()
         WHERE subscription_id = $1`, [event.subject_id]);
    } else if (s !== 'foreign') await t.none( // fremdes Abo im selben Konto: nur abhaken
      `INSERT INTO billing_subscriptions AS b
         (subscription_id, account_id, status, price_id, ends_at, past_due_since)
       VALUES ($1, $2, $3, $4, $5, NULL)
       ON CONFLICT (subscription_id) DO UPDATE SET
         status = EXCLUDED.status, price_id = EXCLUDED.price_id, ends_at = EXCLUDED.ends_at,
         past_due_since = CASE
           WHEN EXCLUDED.status <> 'past_due' THEN NULL
           WHEN b.status IN ('active', 'trialing') THEN now()
           ELSE b.past_due_since END,
         updated_at = now()`,
      [s.subscriptionId, s.accountId, s.status, s.priceId, s.endsAt]);
    await t.none('UPDATE billing_events SET processed_at = now() WHERE event_id = $1', [event.event_id]);
  });
}

type Snapshot = {
  subscriptionId: string; accountId: string; status: string;
  priceId: string | null; endsAt: Date | null;
};
```

- Scheitert die Verarbeitung, wird die Meldung mit wachsendem Abstand zurückgestellt und hält die übrigen nicht auf. Ab mehreren Versuchen einen Menschen benachrichtigen.
- Fehlt die `accountId` am Abo oder gibt es das Konto nicht, nichts freischalten und melden.
- Die Kulanz beginnt, wenn die App den Wechsel verarbeitet, nicht mit dem Zahlungsausfall. Sieht sie ein Abo zuerst als `past_due`, gibt es bewusst keine Kulanz.
- Im Log nur Kennung der Meldung, Kennung des Abos und Status, keine Inhalte.
- Die Route für Webhooks von CSRF-Prüfung und globalem JSON-Parser ausnehmen.

## Nach dem Checkout

Die Meldung kommt meist Sekunden nach der Zahlung. Die Erfolgsseite zeigt „Zahlung wird bestätigt“ und fragt die eigene App nach dem Zugang. Dauert es länger, holt der Server das Abo einmal beim Anbieter und schreibt es über denselben Weg.

## Abgleich

Einmal am Tag die laufenden Abos beim Anbieter mit der Tabelle vergleichen und Abweichungen melden. Das findet verlorene Meldungen, bevor ein Kunde schreibt.

## Apps ohne eigene Oberfläche

Ein MCP-Server oder eine CLI gibt die Links zu Checkout und Kundenportal als Ergebnis zurück, nur an den angemeldeten Nutzer des Kontos. Gesperrte Werkzeuge antworten mit einem klaren Hinweis und diesem Link.

## Tests

- Signatur: gültig, falsches Geheimnis, fehlender Header, veränderter Body.
- Dieselbe Meldung zweimal; Meldungen in falscher Reihenfolge.
- Zugang je Status aus der Tabelle im [Skill](../SKILL.md#zugangsregel), Kulanz innerhalb und nach der Frist, `past_due` ohne vorherigen Zugang, unbekannter Status, geplante Kündigung vor und nach dem Datum.
- Altes gekündigtes und neues aktives Abo desselben Kontos: Zugang bleibt.
- Eine Meldung, deren Verarbeitung scheitert, hält spätere nicht auf; fremde und gelöschte Abos.
- Checkout bei gesperrtem, aber bestehendem Abo führt ins Kundenportal; zweiter Aufruf nutzt den offenen Checkout.
- Checkout: Die Konto-ID kommt aus der Anmeldung, nicht aus der Anfrage.
