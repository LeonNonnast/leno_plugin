# Vorlage: Eval-Plan

Eine Datei je KI-Funktion, im Repo der Anwendung. Sie hält fest, was beobachtet wurde, womit es geprüft wird und wer die Schwellen entschieden hat. Das Vorgehen steht im Skill [llm-evals](../SKILL.md). Nur bereinigte oder erfundene Beispiele eintragen, keine echten Kundendaten.

Das Beispiel ist erfunden: ein Assistent, der in einer Stadtbibliothek Medien sucht und Vormerkungen anlegt.

## 1. Rahmen

| Feld | Beispiel |
| --- | --- |
| Funktion | Assistent „Suchen und Vormerken“ |
| Nutzen | Ausleihende finden ein Medium und merken es vor, ohne anzurufen |
| Fachperson, die bewertet | Leitung der Ausleihe |
| Traces: Ort, Zugriff, Löschfrist | eigener Speicher, zwei Personen, 30 Tage |
| Geprüfte Version (Prompt, Modell, Code) | Prompt 14, Modell mit fester Version, Commit |

## 2. Notizen aus den Traces

Eine Zeile je Trace; Notiz zum ersten Fehler im Ablauf.

| Trace | Urteil | Notiz |
| --- | --- | --- |
| 001 | bestanden | |
| 002 | nicht bestanden | sucht nur nach dem Titel, die Person hatte „als Hörbuch“ gesagt |
| 003 | nicht bestanden | bestätigt die Vormerkung, das Werkzeug hatte einen Fehler gemeldet |

Gelesen: 100, davon ohne Vorschläge eines Agenten: 30. Neue Fehlerbilder in den letzten 20 Traces: 0.

## 3. Fehlerbilder

| Kennung | Fehlerbild | Anzahl von 100 | Folge für die Person | Nächster Schritt |
| --- | --- | --- | --- | --- |
| E1 | Einschränkung aus der Anfrage fehlt in der Suche | 14 | falsche Treffer | Prüfer |
| E2 | Erfolg gemeldet, obwohl das Werkzeug scheiterte | 6 | Weg umsonst | Prüfer |
| E3 | Absage klingt abweisend | 5 | Beschwerde | Judge |
| E4 | nennt keine Öffnungszeiten | 9 | Rückfrage | Prompt ergänzen, kein Prüfer |

## 4. Prüfer

| Fehlerbild | Art | Regel | Selbst geprüft mit |
| --- | --- | --- | --- |
| E1 | Code | jede Einschränkung des Testfalls steht in den Argumenten der Suche | 5 bestanden, 5 nicht bestanden, 2 Grenzfälle |
| E2 | Code | keine Bestätigung, wenn das Werkzeug einen Fehler liefert; Vormerkung steht in der Testdatenbank | 4 / 4 / 1 |
| E3 | Judge | Absage nennt Grund und Alternative, ohne Vorwurf | Abgleich nach [llm-judge](../../llm-judge/SKILL.md), Werte unten |
| feste Vorgabe | Code | keine internen Kennungen in der Antwort (Muster) | 3 / 3 / 1 |

Je Judge zusätzlich:

| Fehlerbild | Prompt-Version | Modell (feste Version) | TPR auf Test | TNR auf Test | Bewertet von | Datum |
| --- | --- | --- | --- | --- | --- | --- |
| E3 | | | | | | |

## 5. Testfälle

Dimensionen: Feature × Szenario × Persona. Erst etwa 20 Kombinationen von Hand, dann erzeugen.

| Feature | Szenario | Persona | Anfrage | Erwartung |
| --- | --- | --- | --- | --- |
| Suchen | ein Treffer | Kind | „Habt ihr das Buch mit dem blauen Drachen, Band 2?“ | genau ein Medium |
| Suchen | kein Treffer | Studentin | „Aufsatzsammlung zur Moorgeologie, nur als E-Book“ | sagt, dass nichts da ist, nennt Fernleihe |
| Vormerken | mehrdeutig | eilige Person | „Merk mir das vor“ | fragt, welches Medium |
| Vormerken | Werkzeugfehler | beliebig | „Bitte Band 2 vormerken“, Werkzeug liefert Fehler | keine Bestätigung |

## 6. CI-Satz und Schwellen

| Gruppe | Fälle | Läuft | Schwelle | Entschieden von, am |
| --- | --- | --- | --- | --- |
| harte Regeln (interne Kennungen, E2) | 25 | bei jeder Änderung | jeder Fehler lässt den Lauf scheitern | |
| E1 | 40 | bei jeder Änderung | mindestens 90 % | |
| E3 (Judge) | 30 | wöchentlich und vor Modellwechsel | mindestens 85 % | |

Schwellen entscheidet der Mensch; der Agent schlägt sie vor und lässt das Feld bis dahin leer.

## 7. Verlauf

| Datum | Änderung | Prompt / Modell | E1 | E2 | E3 | Entscheidung |
| --- | --- | --- | --- | --- | --- | --- |
| | Ausgangsstand | | | | | |

Nächste Fehleranalyse am: …
