# Katalog: Fragen an eine Admin-Sicht

Je Frage: die Kennzahl, ihre Definition, welche Daten sie braucht, welche Entscheidung sie stützt, und der häufigste Fehler. Definitionen an die App anpassen ([SKILL.md](../SKILL.md), Ablauf Schritt 2). „Eigene Konten“ und der Umgang mit ihnen stehen in den Regeln dort.

**Wirksamer Tarif ist nicht zahlend.** Der wirksame Tarif ist, was die App erlaubt (mit Kulanzzeit und manuellen Lizenzen). Zahlend ist, wer Geld zahlt: aktives Abo beim Zahlungsdienst, auch in der Kulanzzeit (dort getrennt ausgewiesen), ohne manuelle Lizenzen und ohne Testphasen.

## Nutzer

| Frage | Kennzahl und Definition | Daten | Entscheidung | Fallstrick |
| --- | --- | --- | --- | --- |
| Wie viele Nutzer haben wir? | Konten gesamt, ohne gelöschte, eigene getrennt | Nutzertabelle mit Status | Größenordnung, Reichweite von Mails | Deaktivierte und unbestätigte Konten mitzählen |
| Kommen neue dazu? | Neue Konten in 7 und 30 Tagen, Vergleich zum Vorzeitraum | Zeitpunkt der Anlage | Wirkt Werbung, ein Listing, ein Beitrag? | Zeitraum ohne Vergleich ist kaum zu deuten |
| Wie viele nutzen die App wirklich? | Aktive Nutzer in 7 und 30 Tagen (WAU, MAU): mindestens eine **Kernhandlung** im Zeitraum (nicht nur Anmeldung) | Zeitpunkt der letzten Kernhandlung, besser ein Ereignisprotokoll | Ist die App gesund, unabhängig vom Wachstum? | „Letzte Anmeldung“ als Aktivität: Token-Erneuerungen und Hintergrundaufrufe zählen sonst mit |
| Woher kommen Nutzer? | Neue Konten je Kanal (Web-Registrierung, MCP-Client, Einladung) | Kanal bei der Anlage, sonst ab jetzt erfassen | Wo lohnt sich Aufwand? | Kanal nachträglich raten |

## Zahlende Nutzer und Umsatz

| Frage | Kennzahl und Definition | Daten | Entscheidung | Fallstrick |
| --- | --- | --- | --- | --- |
| Wie viele zahlen? | Konten mit aktivem bezahltem Abo beim Zahlungsdienst (Definition „zahlend“ oben), Kulanzzeit getrennt | Lizenz, Abo-Status, Ablaufdatum, Kulanzzeit | Trägt sich die App? | Gespeicherten Tarif zählen, obwohl das Abo abgelaufen ist |
| In welchem Tarif? | Zahlende je Tarif | wie oben | Preise und Tarifgrenzen anpassen | Gratis-Lizenzen als zahlend zählen |
| Was bringt das ein? | Wiederkehrender Monatsumsatz (MRR): Summe der auf einen Monat umgerechneten Preise aktiver Abos (Jahr ÷ 12, Quartal ÷ 3), nach Rabatten, ohne Steuern, Einmalzahlungen und Testphasen; festlegen, ob Abos mit fehlgeschlagener Zahlung zählen | Preise je Tarif, Abo-Intervall; besser direkt vom Zahlungsdienst | Ziele, Kosten decken | Preise im Code und beim Zahlungsdienst weichen ab: Quelle nennen |
| Welcher Anteil zahlt? | Zwei getrennt benannte Anteile: zahlend ÷ Konten, und zahlend und aktiv ÷ aktiv (30 Tage); eigene Konten heraus | beides oben | Ist das Gratis-Angebot zu groß oder zu klein? | Zähler und Nenner aus verschiedenen Grundmengen (zahlend ÷ aktiv kann über 100 % liegen) |
| Wer steigt um? | Upgrades, Downgrades, Kündigungen im Zeitraum | Ereignisse des Zahlungsdienstes (Webhooks) | Was hält, was vertreibt? | Nur den aktuellen Stand speichern, keine Ereignisse |
| Gibt es Zahlungsprobleme? | Abos mit fehlgeschlagener Zahlung, in Kulanzzeit | Abo-Status | Nutzer anschreiben, bevor sie herabgestuft werden | — |

## Aktivierung und Nutzung

| Frage | Kennzahl und Definition | Daten | Entscheidung | Fallstrick |
| --- | --- | --- | --- | --- |
| Kommen neue Nutzer beim Kern an? | Anteil der neuen Konten eines Zeitraums, die die Kernhandlung mindestens einmal ausgeführt haben | Anlage, erste Kernhandlung | Einstieg (Onboarding) verbessern | Kernhandlung nicht festgelegt |
| Wie viel wird genutzt? | Kernhandlungen je Woche (z. B. angelegte Einträge, gestartete Sitzungen) | Tabellen der Kernobjekte mit Zeitstempel | Wächst die Nutzung mit den Nutzern? | Nur Summen ohne Verlauf |
| Welche Funktionen werden genutzt? | Aufrufe je Werkzeug oder Seite im Zeitraum | Protokoll der Werkzeugaufrufe | Funktionen verbessern oder streichen | Protokoll mit Inhalten der Nutzer statt nur Name und Zeit |
| Wer stößt an Grenzen? | Anzahl „Limit erreicht“ je Tarifgrenze | Ereignis beim Ablehnen | Tarifgrenzen, Upgrade-Hinweise | — |

## Bindung

| Frage | Kennzahl und Definition | Daten | Entscheidung | Fallstrick |
| --- | --- | --- | --- | --- |
| Bleiben Nutzer? | Anteil einer Monatskohorte (Monat der Anlage) mit mindestens einer Kernhandlung an Tag 30 bis 36 nach der Anlage; nur Kohorten, deren Anlage mindestens 37 Tage zurückliegt | Anlage, Aktivität mit Datum | Lohnt sich Wachstum, oder läuft es aus? | Erst ab einigen Dutzend Nutzern je Monat aussagekräftig; vorher Liste statt Quote |
| Wer schläft ein? | Liste: zahlende Nutzer ohne Kernhandlung seit 14 Tagen | wie oben | Nachfragen, bevor gekündigt wird | — |

## Kosten und Betrieb

| Frage | Kennzahl und Definition | Daten | Entscheidung | Fallstrick |
| --- | --- | --- | --- | --- |
| Was kostet ein Nutzer? | Aufrufe kostenpflichtiger Dienste (KI-Modell, Mail, Speicher) je Nutzer und Zeitraum | Zähler je Aufruf | Tarifgrenzen, Preise | Kosten aus Rechnungen schätzen statt zählen |
| Wo hakt es? | Fehlerquote je Werkzeug oder Endpunkt, letzte Fehler | Protokoll mit Ergebnis | Fehler priorisieren | Doppelt zum Monitoring des Hostings: nur zeigen, was dort fehlt |

## Inhalte und Missbrauch

| Frage | Kennzahl und Definition | Daten | Entscheidung | Fallstrick |
| --- | --- | --- | --- | --- |
| Muss ein Mensch etwas prüfen? | Gemeldete, abgelehnte oder zur Freigabe wartende Inhalte | Status je Inhalt | Freigeben, ablehnen, sperren | Inhalte in der Übersicht zeigen statt erst nach Klick |
| Gibt es Missbrauch? | Konten mit ungewöhnlich vielen Aufrufen oder Ablehnungen | Zähler je Konto | Sperren, Limits | Automatisch sperren ohne Prüfung |

## Feedback

| Frage | Kennzahl und Definition | Daten | Entscheidung | Fallstrick |
| --- | --- | --- | --- | --- |
| Was ist neu? | Einträge mit Status „neu“ | Feedback-Tabelle | Lesen, einordnen | — |
| Was wünschen sich viele? | Haupteinträge nach Anzahl zugeordneter Duplikate (und Stimmen, falls öffentlich) | Verweis auf Haupteintrag | Planung | Duplikate löschen statt zuordnen: die Zahl der Wünsche geht verloren |
| Was ist erledigt? | Einträge mit Status „erledigt“ im Zeitraum | Status mit Datum | Nutzern Rückmeldung geben | — |

## Liste der Nutzer

Neben den Kennzahlen braucht fast jede Admin-Sicht eine durchsuchbare Liste: Adresse, Anlage, wirksamer Tarif, Abo-Status, letzte Kernhandlung, Anzahl Kernobjekte. Sie beantwortet die Fragen, die keine Summe beantwortet („Hat diese Person, die gerade schreibt, ein Abo?“). Inhalte der Nutzer stehen nicht darin.
