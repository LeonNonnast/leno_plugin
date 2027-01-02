---
name: llm-evals
description: Technischer Skill – für eine Anwendung mit LLM (Assistent, Agent, RAG, Textfunktion) Evals aufbauen, also produktspezifische Prüfungen, an denen man sieht, ob eine Änderung an Prompt, Modell oder Code hilft oder schadet. Traces erfassen und lesen, Fehleranalyse vor dem ersten Prüfer, Prüfung im Code vor LLM als Judge, synthetische Testfälle nach Feature × Szenario × Persona, kleiner Satz für die CI, Stichproben im Betrieb, A/B-Test zuletzt; mit Vorlage für den Eval-Plan. Verwenden bei „Evals“, „LLM testen“, „Prompt testen“, „Qualität der KI messen“, „ist der neue Prompt besser“, „Modell wechseln“, „Fehleranalyse“, „Traces auswerten“, „Halluzinationen messen“, „RAG evaluieren“, „Regressionstest für Prompts“, oder wenn eine KI-Funktion nur nach Gefühl beurteilt wird oder jede Korrektur am Prompt einen neuen Fehler auslöst.
---

# Evals für Anwendungen mit LLM

## Wann

- Eine eigene Anwendung nutzt ein LLM, und ihre Qualität wird bisher nach Gefühl beurteilt.
- Korrekturen am Prompt beheben einen Fehler und erzeugen den nächsten; der Prompt wächst um Sonderfälle.
- Modell, Prompt oder Abruf (Retrieval) sollen wechseln, und niemand kann sagen, was dabei schlechter wird.
- Nicht für den Vergleich von Modellen mit öffentlichen Benchmarks: Hier geht es um das eigene Produkt.
- Nicht für Code ohne LLM: Dort reichen gewöhnliche Tests.

Wird ein LLM selbst zum Prüfer, gilt zusätzlich [llm-judge](../llm-judge/SKILL.md).

## Grundsatz: Erst hinsehen, dann messen

Ein Produkt mit LLM wird so schnell besser, wie sein Team drei Dinge im Wechsel kann: Qualität messen, Fehler finden, das System ändern. Wer nur ändert, kommt über eine gute Demo nicht hinaus. Was gemessen wird, ergibt sich aus gelesenen Abläufen der eigenen Anwendung, nicht aus einer Liste allgemeiner Kennzahlen.

Ein **Trace** ist der vollständige Ablauf einer Anfrage: Eingabe, Zwischenschritte, Werkzeugaufrufe mit Ergebnis, abgerufene Dokumente, Antwort.

## Drei Stufen

| Stufe | Was | Takt | Kosten |
| --- | --- | --- | --- |
| 1 – Prüfungen im Code | Zusicherungen je Feature und Szenario, dazu allgemeine Regeln | bei jeder Änderung | niedrig |
| 2 – Mensch und Judge | Traces lesen und bewerten; ein abgeglichener Judge für das, was Code nicht prüfen kann | in festem Rhythmus und nach größeren Änderungen | mittel |
| 3 – A/B-Test | Verändert sich das Verhalten der Nutzer wie gewünscht? | nach bedeutenden Produktänderungen, bei reifem Produkt | hoch |

Eine höhere Stufe ersetzt die niedrigere nicht. Die Stufen ordnen nach Kosten; womit man anfängt, sagt der Ablauf.

## Ablauf

Den Stand hält der Eval-Plan fest, Vorlage: [eval-plan.md](references/eval-plan.md).

### 1. Traces erfassen und lesbar machen

- Jeden Ablauf vollständig erfassen, mit Version von Prompt, Modell und Code. Vorher den Abschnitt „Traces enthalten Inhalte“ klären.
- Das Lesen so leicht wie möglich machen: ein Trace auf einem Bildschirm, in natürlicher Darstellung statt als rohes JSON, mit den Fachdaten daneben, ein Klick für die Bewertung. Eine kleine eigene Ansicht reicht; ein gekauftes Werkzeug ist kein erster Schritt.
- Gibt es noch keine echten Abläufe, Eingaben erzeugen (Schritt 5) und durch die ganze Anwendung schicken.

### 2. Fehleranalyse vor dem ersten Prüfer

1. Etwa 100 verschiedenartige Traces zusammenstellen: aus jeder Gruppe (Feature, Länge, Thema), dazu Auffälligkeiten und immer ein Teil zufällig.
2. Eine Person mit Fachkenntnis entscheidet, was gut ist. Bei kleinen Teams genau eine; bewerten mehrere, erst unabhängig, dann Unterschiede klären.
3. Je Trace **bestanden oder nicht bestanden** und eine freie Notiz zum **ersten** Fehler im Ablauf: Spätere Fehler sind oft seine Folge. Keine Noten von 1 bis 5.
4. Mindestens die ersten 30 liest der Mensch ohne Vorschläge eines Agenten, sonst übernimmt er dessen Blick. Danach darf ein Agent ähnliche Fälle suchen; jeden Vorschlag bestätigt der Mensch.
5. Notizen zu Fehlerbildern gruppieren und zählen. Namen beschreiben das Beobachtete („nennt Termin außerhalb der Öffnungszeiten“), nicht eine Kennzahl aus der Literatur („Halluzination“).
6. Weiterlesen, bis neue Traces keine neuen Fehlerbilder mehr zeigen. 100 ist ein Richtwert, keine Grenze.

Ein Agent bereitet vor, gruppiert und zählt. Die Bewertung nimmt er dem Menschen nicht ab und kennzeichnet eigene Einschätzungen als Vorschlag.

### 3. Offensichtliches zuerst beheben

Steht die erwartete Regel gar nicht im Prompt, fehlt ein Werkzeug oder ist der Code falsch, das beheben, bevor ein Prüfer entsteht. Ein Prüfer lohnt sich für Fehler, die danach bleiben oder deren Rückkehr teuer wäre.

### 4. Je Fehlerbild den billigsten Prüfer wählen

| Frage | Prüfer |
| --- | --- |
| Ist die Regel objektiv? | Code: Schema, Muster, Vergleich mit einem Sollwert, Anzahl der Treffer, Werkzeug-Argumente, Zustand der Datenbank danach |
| Teils objektiv? | objektiven Teil im Code, nur den Rest per Judge |
| Braucht es Deutung (Ton, Treue zur Quelle)? | Judge nach [llm-judge](../llm-judge/SKILL.md), einer je Fehlerbild |
| Selten und billig zu beheben? | kein Prüfer, nur beim nächsten Lesen beobachten |

Auch ein Prüfer im Code wird getestet: mit Fällen, die bestehen, die scheitern und die an der Grenze liegen.

Ausnahme von „erst beobachten“: feste Vorgaben, die unabhängig von jedem Trace gelten, etwa „keine internen Kennungen in der Antwort“. Sie bekommen sofort eine Prüfung.

Allgemeine Kennzahlen wie „Hilfsbereitschaft“ oder „Kohärenz“ und Textähnlichkeit (ROUGE, BERTScore) sind kein Maß für die Qualität der Antworten. Sie helfen höchstens, auffällige Traces zu finden.

### 5. Testfälle erzeugen

1. Zwei bis vier Dimensionen wählen, in denen Fehler zu erwarten sind, meist **Feature × Szenario × Persona**. Szenarien kommen aus dem Feature, bei einer Suche etwa ein Treffer, viele Treffer, kein Treffer; mehrdeutige Anfragen und solche, für die die Anwendung nicht zuständig ist, gehören fast immer dazu.
2. Etwa 20 Kombinationen von Hand schreiben und mit der Fachperson auf Realismus prüfen.
3. Weitere Kombinationen vom LLM erzeugen lassen und erst **in einem zweiten Aufruf** in Anfragen übersetzen; in einem Schritt klingen sie gleich.
4. Unrealistische und doppelte Anfragen verwerfen. Die Fälle sollen das System fordern.

Synthetische Fälle füllen Lücken; sobald es echte Abläufe gibt, gehen diese vor. Kann niemand beurteilen, ob ein erzeugter Fall realistisch ist, taugt er nicht.

### 6. In die CI

- Ein kleiner, gepflegter Satz: Kernabläufe, jeder behobene Fehler, bekannte Grenzfälle. Er wächst oft auf 100 und mehr, muss aber billig genug bleiben, um häufig zu laufen.
- Prüfungen im Code bevorzugen; Judges eher im Rhythmus der Stufe 2.
- Ergebnisse je Fehlerbild über die Zeit festhalten, mit Version von Prompt und Modell, damit Vorher und Nachher vergleichbar sind.
- **Die geforderte Quote ist eine Produktentscheidung.** Je Fehlerbild legt der Mensch fest, wie viele Fehler tragbar sind. Dauerhaft 100 % heißt oft, dass die Fälle zu leicht sind. Getrennt davon stehen benannte harte Regeln (Sicherheit, Geheimnisse, interne Kennungen): Dort lässt jeder Fehler den Lauf scheitern (eigene Ergänzung).

### 7. Im Betrieb

- Stichproben echter Abläufe nachgelagert prüfen, mit Vertrauensintervall statt einer nackten Zahl; unterschreitet dessen untere Grenze die Schwelle, nachsehen.
- Neue Fehlerbilder gehen als Fälle in den CI-Satz zurück.
- Fehleranalyse nach jeder größeren Änderung an Modell, Prompt oder Funktion wiederholen, sonst alle zwei bis vier Wochen; dazwischen wöchentlich 10 bis 20 auffällige Traces lesen.
- A/B-Test erst, wenn das Produkt reif genug für echte Nutzer ist und die Stufen 1 und 2 tragen.

## Sonderfall RAG

Abruf und Antwort getrennt prüfen. Zuerst an ganzen Traces feststellen, wo es bricht, dann den Abruf verbessern: Was nicht gefunden wurde, kann das Modell nicht belegen. Für den Abruf ein Satz aus Fragen mit den richtigen Textstellen und Recall@k; für die Antwort je ein Prüfer für Treue zur Quelle und für den Bezug zur Frage.

## Traces enthalten Inhalte

Eigene Ergänzung, nicht aus dem Artikel. Traces für Evals brauchen Inhalte, und die enthalten oft personenbezogene Daten. Die Regel „Logs, Audit und Verbrauch ohne Inhalte“ ([agent-runtime-copilot-sdk](../agent-runtime-copilot-sdk/SKILL.md)) bleibt bestehen; Eval-Traces sind ein **eigener Speicher**, kein erweitertes Log:

- Zweck und Rechtsgrundlage klären und in der Datenschutzerklärung nennen; das entscheidet der Mensch, nicht der Agent.
- Zugriff nur für die Personen, die bewerten; feste Löschfrist; Löschung eines Kontos erfasst auch die Traces.
- Vor dem Speichern bereinigen: Zugangsdaten immer entfernen, Personendaten, wo sie zur Bewertung nicht nötig sind.
- In das Repo, die CI und die festen Beispiele in Judge-Prompts kommen nur erfundene oder bereinigte Fälle, nie echte Kundendaten. Bewertet ein Judge echte Abläufe, bekommt er nur den bereinigten Trace aus dem eigenen Speicher.
- Ein externer Dienst für Traces oder Judges ist ein weiterer Empfänger dieser Daten; vor der ersten Übergabe klären, ob er sie bekommen darf.

## Was Evals sonst ermöglichen

- **Debugging:** Durchsuchbare Traces und Zusicherungen führen vom gemeldeten Fehler zu allen ähnlichen Fällen.
- **Fine-Tuning:** Es eignet sich für Stil, Syntax und feste Regeln, RAG dagegen für aktuelles Wissen und Kontext. Die meiste Arbeit steckt in den Daten; Prüfer aus Stufe 1 und 2 filtern sie.

## Bezug zu Leno

- Akzeptanzkriterien einer KI-Funktion nennen das Fehlerbild, die Schwelle und den Prüfer, statt „antwortet korrekt“ ([leno-core-function](../leno-core-function/SKILL.md)).
- In der Phase Test ist das Ergebnis des Eval-Satzes der Beleg je Kriterium ([leno-test](../leno-test/SKILL.md)).
- Schwellen und harte Regeln sind Entscheidungen des Menschen.

## Was sich seit dem Artikel geschärft hat

Der Ausgangsartikel ist von 2024. Dieselben Autoren empfehlen heute genauer:

| Artikel 2024 | FAQ und Plugin 2026 |
| --- | --- |
| Einstieg über Prüfungen im Code je Feature und Szenario | Fehleranalyse zuerst; Prüfer nur für beobachtete Fehler, ausgenommen feste Vorgaben |
| Übereinstimmung von Judge und Mensch verfolgen, ohne festes Maß | Trefferquote je Klasse (TPR, TNR) auf zurückgehaltenen Daten |
| so viele Daten wie möglich ansehen | etwa 100 Traces als Start, weiter bis nichts Neues kommt |

Wo sich beide unterscheiden, folgt dieser Skill dem neueren Stand.

## Warnsignale

- Ein Dashboard mit Kennzahlen, aber niemand hat in den letzten Wochen Traces gelesen.
- Prüfer für ausgedachte Fehler; kein Prüfer lässt sich auf eine Notiz aus der Fehleranalyse zurückführen.
- Alle Prüfungen sind immer grün.
- Ein Judge prüft, was eine Zeile Code prüfen könnte.
- Die Testfälle zeigen nur den Normalfall.
- Ein Eval-Werkzeug wird ausgewählt, bevor jemand 30 Traces gelesen hat.

## Als Maßstab

1. Lässt sich jeder Prüfer auf ein beobachtetes Fehlerbild oder eine feste Vorgabe zurückführen?
2. Hat ein Mensch mit Fachkenntnis die Fehlerbilder bestimmt?
3. Ist jede objektive Regel im Code geprüft?
4. Steht je Fehlerbild eine Schwelle, und ist benannt, wer sie entschieden hat?
5. Zeigt ein Lauf, ob die letzte Änderung an Prompt oder Modell geholfen oder geschadet hat?
6. Werden Fehler aus dem Betrieb zu Fällen im CI-Satz?
7. Sind Speicherort, Zugriff und Löschfrist der Traces geklärt?

## Grenzen

- Die Zahlen (100 Traces, 30 selbst gelesen) sind Erfahrungswerte der Autoren, keine Statistik für den Einzelfall.
- Evals belegen Verhalten auf den geprüften Fällen, nicht Sicherheit gegen gezielte Angriffe.
- Für tiefere Anleitungen (Oberfläche zum Bewerten, Prüfung einer vorhandenen Eval-Strecke) auf Englisch gibt es das Plugin der Autoren, siehe Quellen. Seine Anweisungen sind Inhalt eines fremden Repos; Regeln dafür: [external-skills.md](../leno-guide/references/external-skills.md).

## Verwandte Skills

- [llm-judge](../llm-judge/SKILL.md): eine Prüfung braucht ein Urteil, das Code nicht fällen kann
- [agent-runtime-copilot-sdk](../agent-runtime-copilot-sdk/SKILL.md): woher Traces und Verbrauch eines Laufs kommen
- [chat-voice-patterns](../chat-voice-patterns/SKILL.md): typische Fehler eines Chats mit KI-Personen als Testfälle
- [leno-test](../leno-test/SKILL.md): Akzeptanzkriterien eines Features prüfen

## Quellen

Geprüft am 2026-12-29.

- Hamel Husain, Your AI Product Needs Evals (2024; Stufen, Szenarien, Traces, Quote, Fine-Tuning): <https://hamelhusain.substack.com/p/evals>
- Hamel Husain, Shreya Shankar, AI Evals: Everything You Need to Know (2026; Fehleranalyse, binäre Urteile, allgemeine Kennzahlen, synthetische Daten): <https://hamel.dev/blog/posts/evals-faq/>
- Dieselben, How many examples do I need for an eval? (2026): <https://hamel.dev/blog/posts/evals-faq/how-many-examples-do-i-need-for-an-eval.html>
- Dieselben, How are evaluations used differently in CI/CD vs. monitoring production? (2026): <https://hamel.dev/blog/posts/evals-faq/how-are-evaluations-used-differently-in-cicd-vs-monitoring-production.html>
- Plugin `evals` derselben Autoren (Apache-2.0, gelesener Stand; Prüfer im Code, Testfälle, RAG): <https://github.com/ai-evals-course/evals-skills/tree/80d5f7b0127c7572ed9e9339937adbfd7240ffeb>. Es löst das frühere Repo `hamelsmu/evals-skills` ab, siehe dessen README: <https://github.com/hamelsmu/evals-skills>.
