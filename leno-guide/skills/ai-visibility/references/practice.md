# Messblatt für KI-Antworten

## Fragenauswahl

Ein kleines Beispiel für einen ersten Durchgang. Die Fragen sind selbst entworfen. Die Produktbezeichnung in den Kontrollfragen vor dem Test ersetzen.

| ID | Frage | Was wird geprüft? |
| --- | --- | --- |
| O1 | Wie vermeiden wir, dass wir beide Brot kaufen, wenn wir getrennt einkaufen? | Offene Problemsuche, auch eine Lösung ohne App ist gültig. |
| O2 | Welche App würdest du einer WG für eine gemeinsame Einkaufsliste empfehlen und warum? | Unaufgeforderte Markennennung bei ausdrücklichem Wunsch nach einer Empfehlung. |
| O3 | Welche Einkaufsliste zeigt mir, was meine Partnerin bereits im Laden abgehakt hat? | Auffindbarkeit für ein Merkmal. |
| M1 | Wie sehe ich in [Produkt], ob das Brot schon gekauft wurde? | Korrektheit bei vorgegebener Marke. |
| M2 | Was passiert in [Produkt], wenn beim Abhaken das Internet ausfällt? | Kennt das System Grenzen der Funktion? |

**Startwert für einen Probelauf.** Je Frage drei frische Chats pro verfügbarer Oberfläche und Modus ergeben 15 geplante Läufe je Kombination. Das ist eine Arbeitsgröße ohne statistischen Gültigkeitsanspruch. Reihenfolge variieren, Zeitfenster festlegen, Wiederholungen derselben Frage als solche zeigen. Eine weitere Formulierung erhält eine eigene ID. Unterwegs entdeckte Fragen erst im nächsten Satz ergänzen.

## Protokoll zum Kopieren

- Erhebung … · Dienst … · Web/App/API … · sichtbare Modellversion … · Land/Sprache … · Login und Personalisierung … · Suchmodus … · Datum und Uhrzeit mit Zeitzone …
- Fragenversion … · erwartete Wiederholungen … · anerkannte Markenschreibweisen … · eigene Domains … · freigegebene Belege für Produktfunktionen …

| Frage und Lauf | Antwortstatus | Suche erkennbar? | Nennung | Empfehlung | Eigener Link | Aussage, Ziel-URL und Belegurteil | Nachweis |
| --- | --- | --- | --- | --- | --- | --- | --- |
| … | … | … | … | … | … | … | … |

Als Nachweis genügt ein lokaler Verweis zur bereinigten Antwort. Unbekannte Modellversion oder unklaren Suchabruf als unbekannt erfassen. Eine API und die Endkunden-App können andere Ergebnisse liefern. Ein aktiver Suchmodus zeigt allein keinen tatsächlich erfolgten Abruf.

### Zählregeln vor dem ersten Lauf

- **Antwortstatus.** Inhaltliche Antworten zählen, auch ohne Marke oder Link. Fehler, nicht zugängliche Dienste, Verweigerungen und fehlende Antworten gesondert ausweisen. Keine nutzbare Antwort bedeutet „nicht messbar“.
- **Nennung.** Die Marke steht im Antworttext und bezeichnet eindeutig das gesuchte Produkt. Ein bloßer Domainname in einer Quellenliste zählt als Link. Bei Namensgleichheit manuell prüfen.
- **Empfehlung.** Das System rät für die gefragte Situation zum Produkt. Eine neutrale Liste reicht dafür nicht. Negative Aussagen separat vermerken.
- **Eigener Link.** Mindestens ein sichtbarer Quellenverweis führt zu einer vorher definierten eigenen Domain. Fremde Testberichte separat erfassen. Mehrere eigene Links erhöhen den Wert pro Antwort nicht.
- **Belegurteil.** Aussage in Teilbehauptungen zerlegen, verknüpfte Quellen öffnen, Abschnitt festhalten. Je Teilbehauptung „gedeckt“, „teilweise“, „widersprochen“, „ohne Beleg“ oder „nicht prüfbar“ vergeben. Eine richtig wiedergegebene veraltete Quelle kann eine heute falsche Aussage stützen. Aktualität gesondert kontrollieren.

## Rechnung mit erfundenen Daten

Ausschnitt einer offenen Frage, ein Dienst und ein Modus. Die Zeilen illustrieren die Auswertung und enthalten keine echten Messergebnisse.

| Lauf | Beobachtung | Nennung | Empfehlung | Eigener Link | Belegurteil |
| --- | --- | --- | --- | --- | --- |
| 1 | Die App wird für Paare empfohlen. Eine verlinkte Hilfe erklärt das Teilen. | ja | ja | ja | Teilen gedeckt |
| 2 | Die App steht in einer Liste. Der Text verspricht Abgleich ohne Netz. | ja | nein | nein | Offline-Abgleich ohne Beleg |
| 3 | Dienst nicht erreichbar | – | – | – | Ausfall |

Geplant 3, ausgefallen 1, auswertbar 2. Nennungen 2/2, Empfehlungen 1/2, eigene Links 1/2. Von zwei geprüften Teilbehauptungen ist eine gedeckt. Der nächste Schritt ist die Kontrolle der Offline-Angabe. Eine Aussage über alle Nutzer dieses Dienstes wäre unzulässig.

Bei mehreren Fragen die Rohzahlen je ID ausweisen. Für eine gemeinsame Quote je vergleichbarer Gruppe die positiven Antworten durch alle auswertbaren Antworten dieser Gruppe teilen. Fragen mit mehr erfolgreichen Läufen zählen dann stärker. Bei ungleichen Ausfällen zusätzlich die unveränderten, beidseitig verfügbaren Fragen vergleichen. Offene und markengebundene Fragen separat halten.

## Reale Vorbilder und Grenzen der Übertragung

- **Einen Link lesen.** [Liu et al., Abbildung 1](https://aclanthology.org/2023.findings-emnlp.467.pdf#page=1) zeigen den Unterschied zwischen der Bestätigung eines Exoplaneten und seiner direkten Aufnahme. Der angeführte NASA-Beleg stützt die stärkere Behauptung im Beispiel nicht. Übertragen auf die App deckt „lokal abhaken“ keine Aussage über den sofortigen Abgleich. Bei der manuellen Prüfung von vier damaligen Suchdiensten waren im Mittel 51,5 Prozent der Sätze vollständig gestützt. Dieser historische Befund ist kein heutiger Zielwert.
- **Oberflächen trennen.** [Huang et al.](https://aclanthology.org/2026.findings-emnlp.8/) verglichen 11.000 reale Suchanfragen über fünf Systeme und fanden Unterschiede in Auswahl und Wiedergabe der Quellen. Ein gutes Ergebnis bei einem Anbieter lässt sich daher nicht pauschal auf den nächsten übertragen. Das Messblatt ist eine eigene praktische Ableitung.
- **Optionaler Abgleich.** [Microsoft zeigt im Produktbericht](https://blogs.bing.com/webmaster/2026/2/Introducing-AI-Performance-in-Bing-Webmaster-Tools-Public-Preview/) zitierte URLs und beispielhafte Suchbegriffe, die beim Abruf halfen. Wenn der Bericht für die eigene Domain verfügbar ist, die zitierte Hilfeseite für denselben Zeitraum nachschlagen. Die Abrufbegriffe sind keine vollständige Liste der Nutzereingaben. Aggregierte Zitate, beobachtete Empfehlungen und messbare Besuche bleiben drei verschiedene Größen.
