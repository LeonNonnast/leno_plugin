---
name: payment-integration
description: Technischer Skill – Abos und Zahlungen an eine eigene Web-App oder einen eigenen MCP-Server anbinden und vorher das passende Muster wählen – Stripe direkt in der App, Merchant of Record (Paddle, Stripe Managed Payments) oder ein zentraler Abrechnungsdienst für mehrere Apps. Mit Entscheidungshilfe nach Aufwand, Gebühren und Steuern, Zugangsregel je Abo-Status, sicheren Webhooks, Coupons und Testphase, Kundenportal und Tests. Verwenden bei „Zahlung einbauen“, „Abo einführen“, „Stripe anbinden“, „Checkout“, „Paddle oder Stripe“, „Lemon Squeezy“, „Merchant of Record“, „zentrale Abrechnung“, „mehrere Apps über ein Stripe-Konto“, „Webhook für Zahlungen“, „wer hat bezahlt“, oder wenn Zugang nach Zahlung, Kündigung oder Zahlungsausfall falsch ist.
---

# Zahlungen und Abos anbinden

Erst das Muster wählen, dann bauen. Der größte Teil der Arbeit in der App ist in allen drei Mustern gleich: eine eigene Tabelle, eine Zugangsregel, ein sicherer Empfang von Meldungen ([gemeinsamer Kern](references/app-core.md)). Die Muster unterscheiden sich darin, wer verkauft, wer die Umsatzsteuer abführt und wer die Webhooks empfängt.

## Muster wählen

| | A – Stripe direkt | B – Merchant of Record | C – zentraler Abrechnungsdienst |
| --- | --- | --- | --- |
| Kurz | Jede App nutzt Stripe Checkout und empfängt ihre Webhooks selbst. | Ein Anbieter ist gegenüber dem Kunden der Verkäufer; die App bindet seinen Checkout und seine Webhooks ein. | Ein eigener Dienst empfängt die Webhooks für mehrere Apps und meldet jeder App nur den Abo-Status. |
| Passt, wenn | eine oder zwei Apps; du willst Kontrolle über Checkout und Rechnung | digitale Produkte an Privatkunden in vielen Ländern; du willst dich nicht um deren Umsatzsteuer kümmern | mehrere Apps im selben Zahlungskonto; Rechnungen, Mails und Auswertung sollen überall gleich sein |
| Passt nicht, wenn | du in viele Länder verkaufst und niemanden für Steuern hast | physische Güter oder Dienstleistungen mit Handarbeit; sehr kleine Beträge | du erst eine App hast |
| Umsatzsteuer und Rechnungen | bei dir | beim Anbieter, in den Ländern, die er abdeckt | wie das Muster dahinter (A oder B) |
| Aufwand in der App | mittel | mittel, dazu Prüfung durch den Anbieter | klein je weiterer App |
| Aufwand daneben | Steuern, Rechnungsangaben | wenig | ein eigener Dienst mit Datenbank, Betrieb und Überwachung |
| Anleitung | [stripe-direct.md](references/stripe-direct.md) | [merchant-of-record.md](references/merchant-of-record.md) | [billing-service.md](references/billing-service.md) |

**Empfehlung ohne weitere Angaben:** mit A beginnen, Verkauf im eigenen Land oder an wenige Länder. Wird die Steuer zum Hindernis, B; Stripe Managed Payments nutzt denselben Checkout wie A, der Wechsel gilt aber nur für neue Abos. C erst, wenn die zweite oder dritte App denselben Code kopiert.

### Was es kostet

Listenpreise für Verkäufer in Deutschland, Karten aus dem Europäischen Wirtschaftsraum, geprüft am 2026-12-30. Vor der Entscheidung neu nachsehen (Links unter [Quellen](#quellen)).

| | Gebühr je Zahlung | Bei 10 € | Bei 50 € |
| --- | --- | --- | --- |
| A – Stripe | 1,5 % + 0,25 €, für Abos dazu 0,7 % (Billing); Steuerberechnung (Stripe Tax) optional 0,5 % | 0,47 € | 1,35 € |
| B – Stripe Managed Payments | 3,5 % zusätzlich zur normalen Zahlungsgebühr | ab 0,75 € | ab 2,75 € |
| B – Paddle | 5 % + 0,50 $, für Produkte unter 10 $ Preis auf Anfrage | etwa 1 € | etwa 3 € |
| C – eigener Dienst | wie A oder B, dazu Betrieb des Dienstes | | |

Überschlag ohne Steuer, Währungsumrechnung, Rückbuchungen und Karten von außerhalb. Bei Managed Payments nennt die Preisseite die Billing-Gebühr nicht ausdrücklich, darum „ab“; vorher beim Anbieter klären.

## Vorab mit dem Menschen klären

Nur fragen, was das Repo nicht schon beantwortet. Fehlt eine Antwort, die Vorgabe nehmen und es sagen.

| Frage | Vorgabe |
| --- | --- |
| Muster A, B oder C? | Empfehlung oben, mit Grund; der Mensch entscheidet |
| Wer verkauft, aus welchem Land, an wen (privat, Firmen, welche Länder)? | nachfragen, bestimmt Steuer und Muster |
| Wer bezahlt und wer bekommt Zugang: Nutzer, Workspace, Mandant? | die Einheit, an der in der App die Rechte hängen |
| Pläne, Preise, Intervall; Preis mit oder ohne Steuer? | ein Plan, monatlich |
| Kostenloser Plan, Testphase oder Coupons? | kein kostenloser Plan, Testphase über Coupon |
| Wie lange Zugang bei fehlgeschlagener Zahlung? | 7 Tage Kulanz |

Steuern, Pflichtangaben auf Rechnungen, Bestellknopf, Widerruf und Kündigung sind Rechtsfragen: Der Agent benennt sie und stellt sie dem Menschen, er beantwortet sie nicht verbindlich.

## Regeln für jedes Muster

- **Die App entscheidet lokal.** Jede Nutzeraktion prüft den Zugang gegen die eigene Tabelle, nie live beim Anbieter.
- **Zugang nur durch bestätigte Meldung.** Die Erfolgsseite nach dem Checkout schaltet nichts frei; das tut nur ein geprüfter Webhook oder ein Abruf vom Server beim Anbieter.
- **Im Zweifel kein Zugang.** Unbekannter Status heißt „nein“ und kommt als Warnung ins Log.
- **Signatur über den unveränderten Body prüfen**, vor jedem JSON-Parser, mit der Bibliothek des Anbieters.
- **Reihenfolge und Doppelte aushalten.** Kein Anbieter garantiert die Reihenfolge, und jede Meldung kann mehrfach kommen.
- **Schnell antworten:** Meldung speichern, mit 2xx bestätigen, danach verarbeiten.
- **Beträge stehen beim Anbieter, nicht im Code.** Die App kennt nur eine Kennung des Preises.
- **Den Schlüssel der App selbst setzen.** Welches Konto bezahlt, legt der Server beim Anlegen des Checkouts fest, nie ein Wert aus dem Browser.
- **Geheimnisse nie ins Repo, ins Log oder in den Chat**; Test- und Livebetrieb haben getrennte Schlüssel, Preise und Webhook-Geheimnisse.
- **Kein zweites Abo.** Vor jedem Checkout prüfen, ob schon ein nicht beendetes Abo oder ein offener Checkout besteht, auch wenn der Zugang gerade gesperrt ist.
- **Links zu Checkout und Kundenportal nur an den angemeldeten Nutzer des Kontos.** Bei mehreren Apps hat jede eigene Geheimnisse und sieht nur ihre eigenen Abos.
- **Livebetrieb nur mit Zustimmung des Menschen:** Preise anlegen, Webhook eintragen, Schlüssel setzen, Erstattungen.

## Zugangsregel

Genau eine Funktion entscheidet, ob ein Konto Zugang hat. Code dazu im [gemeinsamen Kern](references/app-core.md#zugang).

| Zustand | Stripe | Paddle | Zugang |
| --- | --- | --- | --- |
| bezahlt oder in Testphase | `active`, `trialing` | `active`, `trialing` | ja; bei geplanter Kündigung bis zu deren Datum |
| Zahlung fehlgeschlagen | `past_due` | `past_due` | Kulanz mit fester Frist ab dem Wechsel, danach nein; Hinweis mit Link ins Kundenportal |
| erste Zahlung offen | `incomplete` | – | nein |
| pausiert | `paused` | `paused` | nein |
| beendet | `canceled`, `unpaid`, `incomplete_expired` | `canceled` | nein |
| kein Eintrag oder unbekannt | | | nein |

Paddle empfiehlt, bei `past_due` den vollen Zugang zu lassen; die feste Frist ist die Vorgabe dieses Skills. „Nein“ sperrt bezahlte Funktionen und schickt bei einem noch bestehenden Abo ins Kundenportal, sonst zum Checkout. Daten der Nutzer bleiben unangetastet.

## Ablauf

1. Muster wählen, Fragen klären, Entscheidung mit Grund festhalten (als ADR, wenn das Repo ADRs führt).
2. Beim Anbieter in der Testumgebung Produkt, Preis und gegebenenfalls Coupon anlegen.
3. [Gemeinsamen Kern](references/app-core.md) bauen: Tabellen, Zugangsregel, Empfang der Meldungen, Tests.
4. Checkout, Webhook und Kundenportal nach der Anleitung des Musters anbinden.
5. In der Testumgebung durchspielen (siehe [Fertig, wenn](#fertig-wenn)).
6. Livebetrieb Schritt für Schritt mit dem Menschen, danach eine echte Zahlung prüfen und erstatten.

## Fertig, wenn

- Ein Test-Checkout mit und ohne Coupon schaltet genau das richtige Konto frei.
- Kündigen im Kundenportal lässt den Zugang bis zum Ende des bezahlten Zeitraums und sperrt danach.
- Eine fehlgeschlagene Verlängerung führt in die Kulanz und nach der Frist zur Sperre.
- Dieselbe Meldung zweimal und zwei Meldungen in falscher Reihenfolge ergeben den richtigen Stand.
- Eine Meldung mit falscher Signatur wird abgelehnt und ändert nichts.
- Bleiben Meldungen aus oder scheitern, fällt es jemandem auf (Alarm oder täglicher Abgleich).

## Warnsignale

- Die Erfolgsseite setzt „bezahlt“.
- Nach einer Sperre führt der Weg zum Checkout, obwohl das alte Abo noch läuft.
- Der Zugang hängt an einem Betrag oder am Namen eines Plans statt am Status.
- Ein altes, gekündigtes Abo überschreibt das neue, weil je Konto nur eine Zeile existiert.
- Der Zeitstempel einer Meldung entscheidet über die Reihenfolge, obwohl der Anbieter davon abrät (Stripe: `created` ist nur sekundengenau).
- Ein zentraler Dienst für eine einzige App.
- Neue Anbindung an Lemon Squeezy: Der Dienst nimmt keine Anmeldungen mehr an und schließt am 31. März 2027 ([Umzug](references/merchant-of-record.md#lemon-squeezy)).

## Verwandte Skills

- [admin-view](../admin-view/SKILL.md): zahlende Nutzer und Umsatz in der Admin-Sicht
- [first-run-wizard](../first-run-wizard/SKILL.md): Schlüssel des Zahlungsanbieters bei der Ersteinrichtung abfragen
- [interactive-calculator](../interactive-calculator/SKILL.md): Preise und Gebühren durchrechnen
- [mcp-public-docs](../mcp-public-docs/SKILL.md): Nutzungsbedingungen und Datenschutzerklärung

## Quellen

Geprüft am 2026-12-30. Einteilung der Muster, Empfehlung und Kulanzfrist sind Vorschläge dieses Skills; belegt sind:

- Stripe, Preise für Deutschland: <https://stripe.com/en-de/pricing>
- Stripe, Webhooks (Signatur, Reihenfolge, Doppelte, Wiederholungen): <https://docs.stripe.com/webhooks>
- Stripe, Status und Ereignisse von Abos: <https://docs.stripe.com/billing/subscriptions/webhooks>
- Stripe Managed Payments, Preis: <https://stripe.com/ie/managed-payments/pricing>, Voraussetzungen: <https://docs.stripe.com/payments/managed-payments/eligibility>
- Paddle, Preis: <https://paddle.com/pricing>, Status und Zugang: <https://developer.paddle.com/build/subscriptions/provision-access-webhooks/>
- Lemon Squeezy, Ende des Dienstes: <https://www.lemonsqueezy.com/blog/2026-update>, <https://docs.lemonsqueezy.com/migration/faq>

Weitere Quellen stehen in den Anleitungen der Muster.
