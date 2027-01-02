---
name: admin-view
description: Technischer Skill – eine Admin-Sicht für eine eigene Web-App oder einen eigenen MCP-Server planen und bauen, ausgehend von den Fragen, die sie beantworten soll – Nutzer und Wachstum, zahlende Nutzer und Umsatz, Aktivierung und Nutzung, Bindung, Kosten und Betrieb, Inhalte und Missbrauch, Feedback. Mit Katalog der Fragen samt Kennzahl und Definition, Zugang über eine Liste von Admin-Adressen in einer Umgebungsvariable, Regeln für Datenschutz und Reihenfolge des Baus. Verwenden bei „Admin-Sicht“, „Admin-Bereich“, „Admin-Dashboard“, „wie viele Nutzer haben wir“, „wie viele zahlen“, „Kennzahlen für meine App“, „was soll das Admin sehen“, „Feedback der Nutzer sammeln und bearbeiten“, oder wenn eine App Nutzer hat und niemand ihren Stand auf einen Blick sieht.
---

# Admin-Sicht nach Fragen bauen

## Wann

- Eine eigene Web-App oder ein eigener MCP-Server hat Nutzer, und der Betreiber will auf einen Blick sehen, wie es um die App steht.
- Es gibt schon Admin-Endpunkte oder Tabellen, aber keine Sicht, die eine Frage beantwortet.
- Nutzer sollen Feedback geben, das ein Admin liest, bündelt und bearbeitet.
- Nicht für die Analyse des Verhaltens einzelner Nutzer zu Werbezwecken und nicht für Monitoring der Infrastruktur (Logs, Traces): das bleibt beim Hosting.

## Grundsatz: Fragen vor Kacheln

Eine Admin-Sicht ist kein Ort für alle Zahlen, die die Datenbank hergibt. Jede Kachel, Tabelle oder Liste beantwortet eine **Frage, die zu einer Entscheidung führt**. Gibt es keine Entscheidung, die von der Antwort abhängt, kommt die Kachel nicht in die Sicht.

Die erste Frage an den Menschen ist deshalb nicht „welche Zahlen?“, sondern: **„Was willst du nach einem Blick auf die Sicht anders machen können?“** Typische Antworten: Preise anpassen, ein Feature verbessern oder streichen, Nutzer anschreiben, Missbrauch stoppen, Kosten senken.

## Die Fragen

Der vollständige Katalog mit Kennzahl, Definition und Fallstricken steht in `references/question-catalog.md`. Kurz, nach Bereich, in der Reihenfolge, in der eine junge App sie braucht:

| Bereich | Leitfrage | Erste Kennzahlen |
| --- | --- | --- |
| Nutzer | Wie viele Menschen nutzen die App, und kommen neue dazu? | Nutzer gesamt, neu in 7 und 30 Tagen, aktiv in 7 und 30 Tagen |
| Zahlende Nutzer | Wie viele zahlen, in welchem Tarif, und was bringt das ein? | Zahlende Nutzer je Tarif, wiederkehrender Monatsumsatz (MRR), Anteil zahlend |
| Aktivierung | Kommen neue Nutzer beim Kern der App an? | Anteil neuer Nutzer, die die Kernhandlung mindestens einmal ausgeführt haben |
| Nutzung | Welche Funktionen werden genutzt, welche nicht? | Kernhandlungen je Woche, Nutzung je Funktion oder Werkzeug |
| Bindung | Bleiben Nutzer, und wer schläft ein? | Anteil einer Monatskohorte, der nach 30 Tagen noch aktiv ist; zahlende Nutzer ohne Aktivität |
| Kosten und Betrieb | Was kostet ein Nutzer, wo hakt es? | Fehlerquote je Werkzeug, Aufrufe externer Dienste (z. B. KI-Modell), Limits erreicht |
| Inhalte und Missbrauch | Gibt es etwas, das ein Mensch prüfen muss? | Gemeldete oder abgelehnte Inhalte, Konten mit auffälligem Verhalten |
| Feedback | Was wünschen sich Nutzer, was stört sie? | Neue Einträge, offene Einträge, häufigste Themen |

**Klein anfangen.** Für eine App mit wenigen hundert Nutzern reichen zuerst die Bereiche Nutzer, Zahlende Nutzer und Feedback, dazu eine Liste der Nutzer mit Tarif und letzter Aktivität. Weitere Bereiche kommen dazu, wenn jemand eine Frage aus ihnen stellt.

## Ablauf

1. **Entscheidungen erfragen.** Mit dem Menschen klären, was er nach einem Blick anders machen will (siehe Grundsatz). Daraus die Fragen aus dem Katalog wählen, höchstens fünf für den ersten Stand.
2. **Definitionen festlegen, bevor gezählt wird.** Für jede gewählte Frage aus dem Katalog die Definition übernehmen und an die App anpassen: Was ist „aktiv“ (welche Handlung, nicht nur Anmeldung)? Was ist „zahlend“ (siehe Katalog: wirksamer Tarif ist nicht dasselbe wie zahlend)? Welche Konten sind eigene (siehe Regeln)?
3. **Daten am Code prüfen, nicht erfinden.** Für jede Kennzahl nachsehen, ob die Daten existieren: Zeitstempel für Anlage und letzte Aktivität, Tarif und Status des Abos, Ereignisse des Zahlungsdienstes, Protokoll der Werkzeugaufrufe. Fehlt etwas, eine Lücke notieren und vorschlagen, es ab jetzt zu erfassen; Vergangenheit nicht schätzen.
4. **Bestehendes nutzen.** Viele Apps haben schon Admin-Endpunkte oder Abfragen. Die Sicht ruft sie auf, statt Zahlen ein zweites Mal zu berechnen. Eine Zahl, ein Ort.
5. **Zugang festlegen** (siehe Regeln): Liste der Admin-Adressen in einer Umgebungsvariable, Prüfung auf dem Server bei jedem Aufruf.
6. **Sicht bauen**, in dieser Reihenfolge: Kennzahlen oben (eine Zahl je Frage, mit Vergleich zum Vorzeitraum, wo er hilft), darunter Listen zum Handeln (Nutzer, Feedback), ganz unten Aktionen mit Bestätigung. Zuerst nur lesen; schreibende Aktionen (Tarif ändern, Konto sperren, Feedback zusammenführen) einzeln und mit Rückfrage dazunehmen.
7. **Prüfen:** Tests für den Zugang (ohne Anmeldung 401, angemeldet ohne Admin 403, Admin-Adresse ohne Bestätigung 403, Admin 200) und für jede Kennzahl mit kleinen Testdaten, deren Ergebnis man von Hand kennt. Dann mit echten Daten gegen eine zweite Quelle abgleichen (z. B. zahlende Nutzer gegen das Dashboard des Zahlungsdienstes).

## Feedback in der Admin-Sicht

Feedback ist ein eigener Bereich, weil der Admin dort nicht nur liest, sondern bearbeitet. Datenmodell, Aktionen des Admins und die Abwägung „öffentliches Board oder nur Admin“ in `references/feedback.md`. Kurz:

- Nutzer senden Feedback über die Oberfläche der App oder über ein Werkzeug des MCP-Servers; beides schreibt in dieselbe Tabelle.
- Ein Eintrag hat einen Status (neu, geplant, erledigt, abgelehnt), eine Kategorie und optional einen Verweis auf einen Haupteintrag, wenn er ein Duplikat ist. Der Admin kann Titel und Text korrigieren; der Originaltext bleibt erhalten.
- Ob Feedback öffentlich sichtbar wird, entscheidet der Mensch. Eine Freigabe je Eintrag hält den Weg zu einem öffentlichen Board offen, ohne ihn jetzt zu gehen.

## Regeln

- **Zugang über eine Liste von Adressen in einer Umgebungsvariable** (z. B. `ADMIN_EMAILS=a@example.com,b@example.com`), getrimmt und kleingeschrieben verglichen. Verglichen wird nur eine **bestätigte** Adresse (bestätigter Anmeldelink, `email_verified` beim Identity Provider); sonst wird Admin, wer sich mit einer Admin-Adresse registriert. Die Prüfung läuft auf dem Server bei jeder Anfrage der Admin-Sicht; das Ausblenden eines Menüpunkts ist kein Schutz. Empfehlung: Die Liste ist die einzige Quelle, ein Eintrag entfernt das Recht sofort. Speichert die App zusätzlich ein Admin-Kennzeichen, steht in der Doku des Projekts, wie es wieder entzogen wird.
- **Keine Adressen im Repo.** Die echte Liste steht nur in der Umgebung des Hostings; im Code und in Beispielen stehen Platzhalter.
- **So wenig personenbezogene Daten wie nötig.** Kennzahlen als Summen; Listen einzelner Nutzer nur, wo der Admin handeln muss (Support, Missbrauch, Tarif). Keine Inhalte der Nutzer (Einträge, Nachrichten, Dokumente) in der Übersicht, nur Anzahlen. Dass Betreiber Daten einzelner Nutzer einsehen (Zweck, Empfänger), gehört in die Datenschutzerklärung.
- **Kennzahlen mit Definition.** Jede Zahl hat einen Hilfetext mit ihrer Definition und dem Zeitraum, übernommen aus dem Katalog und an die App angepasst. Eine Zahl ohne Definition führt zu falschen Entscheidungen.
- **Eigene Konten herausrechnen.** Eigene Konten sind Admins, Testkonten und manuell vergebene Gratis-Lizenzen für Admins, Tester und Freunde (nicht ein Gratis-Tarif echter Nutzer). Sie verfälschen bei kleinen Zahlen jede Quote. Entweder herausrechnen oder getrennt ausweisen.
- **Wirksamer Stand, nicht gespeicherter.** Tarif, Abo-Status und Limits so zählen, wie die App sie anwendet (abgelaufene Abos, Kulanzzeit, manuelle Lizenzen), nicht aus einer einzelnen Spalte.
- **Schreibende Aktionen nur mit Bestätigung** und mit Eintrag im Protokoll (wer, wann, was). Zahlungsrelevante Änderungen laufen über den Zahlungsdienst, nicht an ihm vorbei.
- **Keine Werkzeuge für Admins im öffentlichen MCP-Server**, solange sie nicht nötig sind. Admin-Funktionen gehören in die Web-Oberfläche; ein Werkzeug, das nur Admins nutzen dürfen, ist sichtbar, sofern der Server `tools/list` nicht nach Rolle filtert, und muss im Verzeichnis-Review erklärt werden.

## Verwandte Skills

- [payment-integration](../payment-integration/SKILL.md): woher der Abo-Status für die Fragen zu zahlenden Nutzern kommt
- [first-run-wizard](../first-run-wizard/SKILL.md): wie der erste Admin sicher bestimmt wird
- [healthz-live-commit](../healthz-live-commit/SKILL.md): welcher Stand gerade läuft
- [interactive-calculator](../interactive-calculator/SKILL.md): wenn aus den Kosten ein Was-wäre-wenn-Rechner werden soll
- [community-building](../community-building/SKILL.md): öffentliche Gespräche statt Feedback in der App

## Quellen

Geprüft am 2026-12-16. Der Katalog ist Erfahrungswissen; belegt werden hier nur die Begriffe mit fester Bedeutung.

- MRR und Kennzahlen von Abos (Definitionen eines Zahlungsdienstes): <https://docs.stripe.com/billing/subscriptions/analytics>, <https://docs.stripe.com/billing/subscriptions/analytics/glossary>
- Annotationen von MCP-Werkzeugen (`readOnlyHint`, `destructiveHint`, `idempotentHint`, `openWorldHint`): <https://blog.modelcontextprotocol.io/posts/2026-03-16-tool-annotations/>
- Datenminimierung (DSGVO Art. 5 Abs. 1 lit. c): <https://eur-lex.europa.eu/eli/reg/2016/679/oj>
