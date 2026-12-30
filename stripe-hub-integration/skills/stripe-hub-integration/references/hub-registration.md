# Hub-Seite: App im Repo stripe-hub registrieren

Eine Änderung im Repo `stripe-hub` je neuer App. Vorbild ist der Commit, mit dem die zuletzt angebundene App registriert wurde (`git log --oneline -- prisma/seed.ts`); daran Umfang und Wortlaut ausrichten. Die Liste unten nennt die Stellen, die bisher dazugehörten. Neue Stellen findest du mit `grep -rn '<letzte appId>' --exclude-dir=node_modules .`.

## Dateien

| Datei | Was hinein kommt |
| --- | --- |
| `prisma/seed.ts` | Eintrag mit `appId`, `keyType`, `metadataAppFilter` (= `appId`), `callbackUrl` (bekannt: eintragen; offen: weglassen und in Go-Live Schritt 3 setzen), `invoiceNumberPrefix` (`INV-<appId>`), `invoiceBranding` (`logoMotif`, `accentColor`, `inkColor`, `wordmark`, `wordmarkFont`, `domainLine`); Kommentar mit Plan, Schlüssel und Route |
| `src/invoicing/invoice-logos.ts` | `case '<appId>'` und eine Zeichenfunktion, die das App-Logo als Vektor nachzeichnet (Quelle im Kommentar nennen) |
| `src/invoicing/invoice-pdf.service.spec.ts` | `appId` in die Liste der Apps mit Logo |
| `scripts/sync-app-secrets.ts` | Ziel in `RAILWAY_TARGETS`: Railway-Projekt, Umgebung, Service, der die Callback-Route bedient; unbestätigte Werte als „ANNAHME, NICHT VERIFIZIERT“ kommentieren |
| `scripts/sync-app-secrets.spec.ts` | Test für das neue Ziel |
| `scripts/generate-sample-invoices.ts` | Beispielrechnung mit fiktiven Kundendaten und dem echten Planpreis, damit `npm run samples:generate` das Logo zeigt |
| `README.md` | Zahl der Apps und Aufzählungen anpassen; Zeilen in „Angebundene Apps“ und „`invoiceBranding` je App“; „Status“ |
| `package.json` | Aufzählung der Apps in `description` |

Backfill-Adapter braucht nur eine App mit Bestandskunden aus einer früheren eigenen Stripe-Anbindung.

## Prüfen

```bash
npm test && npm run lint
npm run samples:generate   # Rechnung der neuen App in samples/ ansehen
```

## Danach

Commit, Pull Request, nach dem Merge `main` pushen: Jede Änderung einer Env-Variable im Hub baut aus GitHub neu, ein veralteter `main` holt ein altes Image zurück (Learnings im README). Erst dann Go-Live: Seed gegen die Hub-DB, Secrets-Sync, `callbackUrl` per `PATCH /v1/admin/apps/<appId>`, Test-Checkout, `--finalize`. Jeder dieser Schritte ändert Produktion und braucht die Zustimmung des Menschen.
