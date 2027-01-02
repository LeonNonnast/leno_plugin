# Antwort und Gegenprobe

## Echte Inspiration zum Nachvollziehen

1. Öffne [Todoist zur Offline-Nutzung](https://www.todoist.com/help/todoist/features/use-todoist-while-offline-4rbaZw). Die Hilfe erklärt zuerst, was lokal möglich ist, dann, wann der Abgleich erfolgt. Eine Warnung nennt Handlungen, bei denen ausstehende Änderungen verloren gehen können.
2. Öffne [Apples Anleitung zum Teilen einer Liste](https://support.apple.com/de-de/guide/icloud/mm4bb3fa6e/icloud). Die Seite trennt die Rechte der Person, der die Liste gehört, von denen der Teilnehmer und nennt Grenzen der Weboberfläche.
3. Übertrage das Muster auf die eigene Hilfe. Die entscheidenden Fragen lauten „Wer?“, „Wann?“ und „Unter welcher Bedingung?“. Beide Hersteller dokumentieren ihr jeweiliges Produkt. Ob eine bestimmte KI sie zitiert, bleibt offen.

## Aus einer Szene eine überprüfbare Antwort machen

**Fiktiver Entwurf für eine Einkaufslisten-App.** Angenommen, eine Änderung wird lokal gespeichert und nach erneutem Verbindungsaufbau übertragen.

| Schritt | Text oder Prüfung |
| --- | --- |
| Frage | „Ich stehe im Funkloch. Sieht mein Partner, dass ich das Brot schon habe?“ |
| Missverständlicher Ausgangstext | „Eure Liste ist immer synchron.“ |
| Überarbeitung | „Wenn du im Laden kein Netz hast, bleibt der Haken bei Brot zunächst auf deinem Handy. Dein Partner sieht ihn in der gemeinsamen Einkaufsliste, sobald beide Geräte die Änderung über das Internet abgeglichen haben.“ |
| Nachweis vor Veröffentlichung | Mit zwei freigegebenen Testgeräten und einer leeren Testliste prüfen. Gerät A offline stellen, Brot abhaken, Ansicht auf B kontrollieren. A wieder verbinden, auf B erneut kontrollieren. Ergebnis mit Version und Datum in der öffentlichen Anleitung belegen. Bei abweichendem Verhalten den Satz ändern. |
| Gegenfrage | „Bei mir fehlt der Haken. Heißt das, mein Partner hat das Brot noch nicht gekauft?“ Bis zum Abgleich kann sein Gerät die Änderung noch für sich behalten. |
| Offene Grenze | Die Probe sagt nichts über zwei gleichzeitig widersprüchliche Änderungen aus. Diesen Fall gesondert untersuchen, wenn er für das Versprechen zählt. |

Für den Einstieg auf [der Landingpage](../../unslop-design/SKILL.md) kann ein Tipp auf „Brot“ die zweite Ansicht aktualisieren. Eine Simulation als solche kenntlich machen. Die Hilfe erklärt zusätzlich den Grenzfall und bleibt ohne Animation lesbar.

### Optionales Quellenregister

| Aussage | Öffentlicher Beleg mit Abschnitt | Stand und Geltungsbereich | Befund | Nächste Prüfung |
| --- | --- | --- | --- | --- |
| In Todoist werden lokal erledigte Aufgaben später abgeglichen. | [Todoist, erster Absatz](https://www.todoist.com/help/todoist/features/use-todoist-while-offline-4rbaZw) | Stand der Seite 04.09.2026, bereits angemeldet | Abgleich nach Rückkehr ins Netz belegt | Bei Änderung der Offline-Funktion |
| Die fiktive App zeigt den Haken auf dem zweiten Gerät. | Beleg fehlt | Beispielannahme | offen | Zweigeräteversuch und öffentliche Anleitung |

## Welche technische Maßnahme hilft bei welcher Frage?

- **Google.** Laut [Leitfaden zu generativen Suchfunktionen](https://developers.google.com/search/docs/fundamentals/ai-optimization-guide) brauchen Seiten weder spezielles Schema-Markup noch eine bestimmte Absatzlänge. Google Search ignoriert `llms.txt`. Bei einem unlesbaren Demo-Video zuerst eine sichtbare Erklärung ergänzen.
- **ChatGPT.** [OpenAI](https://developers.openai.com/api/docs/bots) beschreibt `OAI-SearchBot` für die Suche, `GPTBot` für mögliches Modelltraining und `ChatGPT-User` für nutzerveranlasste Aktionen. Ein Betreiber kann automatischen Suchzugriff erlauben und den Trainingscrawler ausschließen. Aus einem Abruf folgt keine Quellenangabe.
- **Andere Anbieter.** Erst die aktuelle Anbieter-Dokumentation und die Entscheidung des Betreibers prüfen. Die Regeln eines Dienstes lassen sich nicht pauschal übertragen.

## Was die Studien tatsächlich messen

- **Quellensichtbarkeit.** [Aggarwal et al., *GEO*, Abschnitte 3 und 4, Tabelle 1](https://arxiv.org/html/2311.09735v3) entwickelten einen Datensatz mit 10.000 Fragen, davon 1.000 im Test. Im zentralen Versuch erhielt GPT-3.5 Turbo die fünf vorab gefundenen Quellen je Frage. Die Autoren variierten deren Formulierung. Quellenhinweise, Zahlen oder passende Zitate verbesserten teils die gemessene Präsenz im Antworttext, bloße Schlagworthäufung schnitt schwach ab. Die Kennzahlen berücksichtigten unter anderem Textanteil und Position. Daraus lässt sich weder die Chance ableiten, überhaupt unter die fünf Quellen zu kommen, noch die Zahl späterer Besuche.
- **Belegqualität.** [Gao et al., *ALCE*](https://aclanthology.org/2023.emnlp-main.398/) bewerteten Abruf und Antwort gemeinsam, mit getrennten Maßen für sprachliche Qualität, Korrektheit und Belege. Bei ELI5 fehlte selbst starken damaligen Systemen in rund der Hälfte der Fälle vollständige Quellenstützung. Darum jede einzelne Aussage gegen die Fundstelle prüfen. Die Arbeit bewertet generierte Antworten und liefert keinen Nachweis für eine bestimmte Seitengestaltung.
