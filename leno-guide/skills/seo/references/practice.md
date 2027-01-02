# Suchfrage, Zielseite und Messkarte

## Zwei echte Seiten als Inspiration

| Beobachtung | Übertragung auf eine fiktive Einkaufslisten-App |
| --- | --- |
| [Bring! über das Teilen von Einkaufslisten](https://www.getbring.com/de/features/kollaborativ) nennt Familie und WG, dann konkrete Wege zum Einladen. | Die Auswahlfrage „Wie kaufen wir zu zweit ein?“ mit einer Alltagsszene und einem Versuch beantworten. |
| [Apple über das Teilen auf iCloud.com](https://support.apple.com/de-de/guide/icloud/mm4bb3fa6e/icloud) trennt Befugnisse des Eigentümers von den Schritten für die Teilnehmer. | Die Bedienfrage „Warum kann ich niemanden einladen?“ zur Hilfe führen. Voraussetzungen und den Schritt auf dem zweiten Gerät zeigen. |

Beide Seiten zeigen Gestaltungsmöglichkeiten. Aus ihrer Existenz lässt sich keine Suchposition und keine Wirkung ableiten.

## Aus einer Frage einen Eingriff ableiten

**Beispiel ohne echte Suchdaten.** Im Markt steht jemand mit zwei Broten. „Wie sehe ich, ob mein Partner schon Brot gekauft hat?“

- **Bisher** steht auf der Startseite „Gemeinsam mehr erreichen“. Die eigentliche Antwort steckt in einem Video.
- **Vorschlag für den Titel** „Einkaufsliste teilen und sehen, was schon im Korb liegt“.
- **Einstieg** „Du hakst Brot ab. Auf dem zweiten Handy sieht dein Partner den Haken neben Brot.“ Vor Einsatz am Produkt prüfen. Den Versuch aus der Navigation mit „Einkauf zu zweit ausprobieren“ verlinken.
- **Gegenprobe** „Kann ich die Einladung erneut senden?“ Hier hilft eine Schrittfolge am richtigen Gerät. Den Hilfelink neben der Einladung anbieten. Eine Sammlung fast gleicher Seiten pro Suchwort würde beide Anliegen vermischen.

### Was passiert mit dem QR-Ziel?

| Fall | Entscheidung |
| --- | --- |
| Der gleiche Versuch steht auf der Startseite. | Den QR-Code direkt zum Abschnitt führen. Varianten mit Messparametern auf die saubere Haupt-URL kanonisieren und intern diese verlinken. |
| Die öffentliche Seite `/hi` bietet eine eigenständige Mitmach-Demo, die auch ohne Flyer verständlich ist. | Bei eigenem Suchbedarf erreichbar verlinken und als eigenständige Seite mit passendem Titel und eigener kanonischer URL prüfen. |
| Eine öffentliche Kampagnenseite soll über den Link erreichbar bleiben und aus Google herausbleiben. | Bei dieser Absicht `noindex` per Meta-Tag oder HTTP-Header vorsehen. Googlebot braucht Lesezugriff für diese Regel. |
| Die Einladung zeigt persönliche Daten. | Zugriff durch Authentifizierung und Berechtigungen schützen. Suchmaschinenregeln ersetzen keine Zugriffskontrolle. |

Google behandelt [Canonical-Angaben](https://developers.google.com/search/docs/crawling-indexing/consolidate-duplicate-urls) für gleiche oder sehr ähnliche Inhalte als Präferenz. [Hinweise zu noindex](https://developers.google.com/search/docs/crawling-indexing/block-indexing) erklären die Wechselwirkung mit robots.txt.

## Messkarte zum Ausfüllen

- **Frage und Herkunft** … · **Absicht** … · **URL** … · **gewünschte Handlung** …
- **Befund** … · **Beleg** … · **Zugriff fehlt auf** … · **Änderung und Datum** …
- **Vergleich** … · **Land und Gerät** … · **Markenbezug** … · **Position und Besonderheiten der Trefferseite** …
- **Suchdaten vorher → nachher** … Impressionen · … Klicks · Klickrate = Klicks / Impressionen, bei null Impressionen offen.
- **Produktdaten vorher → nachher** … erfolgreiche Demos / … messbare organische Einstiege. Direktaufrufe vom Flyer separat halten. Suchklicks und gemessene Sitzungen können abweichen.
- **Entscheidung** … · **nächste Prüfung** … · **Störfaktor** … · **optional unveränderte Vergleichsseite** …

Beispielrechnung mit erfundenen Daten für zwei gleich lange Zeiträume nach erneutem Crawling. Die Klicks steigen von 20 auf 30 bei jeweils 1.000 Impressionen, die Klickrate also von 2 auf 3 Prozent. Erfolgreich sind 4 von 16 und danach 4 von 24 messbaren organischen Einstiegen. Es gibt gleich viele abgeschlossene Versuche. Den Übergang zur Demo und die Zusammensetzung des Traffics prüfen. Eine Kausalwirkung des Titels bleibt offen.

**Fehlersuche.** Fehlen Impressionen, zuerst Abruf, Indexstatus, kanonische URL und Nachfrage kontrollieren. Bei vielen Impressionen und wenigen Klicks Suchabsicht, Position und dargestellten Treffer ansehen. Bei Klicks ohne Abschlüsse den ersten Schritt auf dem Gerät nachspielen. Der [Leistungsbericht](https://support.google.com/webmasters/answer/7576553?hl=en) und seine [Gruppierungsregeln](https://support.google.com/webmasters/answer/17011259?hl=en) erklären, warum anonymisierte Suchanfragen in der Zeilenansicht fehlen können.

## Was die Forschung trägt

- **Suchabsicht.** Jansen, Booth und Spink (2008, *Information Processing & Management*, [Originalarbeit](https://faculty.ist.psu.edu/jjansen/academic/pubs/jansen_user_intent.pdf)) ordneten über 1,5 Millionen Anfragen automatisch ein. Gegen 400 manuell eingeordnete Anfragen erreichte die Methode 74 Prozent Genauigkeit. Mehrdeutigkeit bleibt. Die damaligen Anteile bilden kein aktuelles Marktmodell für Apps.
- **Klicks.** Joachims et al. (SIGIR 2005, [Originalarbeit](https://www.cs.cornell.edu/people/tj/publications/joachims_etal_05a.pdf)) verglichen Blickverläufe und Klicks bei veränderter Reihenfolge mit Relevanzurteilen. Die Platzierung verzerrte Klicks. Die damalige Trefferliste liefert keine Zielquote für heutige mobile Suchseiten. Deshalb die eigentliche Handlung zusätzlich beobachten.
