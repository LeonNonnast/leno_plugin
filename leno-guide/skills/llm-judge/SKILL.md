---
name: llm-judge
description: Technischer Skill – ein LLM als Prüfer (LLM as a Judge) bauen und gegen menschliche Urteile abgleichen, bevor man ihm glaubt. Ein Fehlerbild je Judge, Urteil nur bestanden oder nicht bestanden, Begründung vor dem Urteil, Beispiele nur aus den Trainingsdaten, Aufteilung in Train, Dev und Test, Trefferquote je Klasse (TPR, TNR) statt Genauigkeit, korrigierte Quote mit Vertrauensintervall, feste Modellversion und erneuter Abgleich. Verwenden bei „LLM as a Judge“, „Judge“, „LLM bewertet LLM“, „Bewertungsprompt“, „automatisch bewerten lassen“, „kann ich dem Judge trauen“, „Judge kalibrieren“, „TPR/TNR“, „Ton prüfen“, „Treue zur Quelle prüfen“, oder wenn eine Skala von 1 bis 5 aus einem LLM als Qualitätsmaß dient.
---

# LLM als Prüfer (Judge)

## Wann

- Ein beobachtetes Fehlerbild braucht Deutung (Ton, Treue zur Quelle, Vollständigkeit), und zu viele Fälle sind zu bewerten, um sie alle zu lesen.
- Ein vorhandener Judge liefert Zahlen, denen niemand recht glaubt.
- Nicht, solange die Fehleranalyse fehlt: zuerst [llm-evals](../llm-evals/SKILL.md).
- Nicht, wenn Code reicht. Vieles, was nach Deutung klingt, lässt sich mit Schema, Muster, Wortliste oder Abfrage prüfen.
- Nicht, wenn der Prompt der Anwendung das Verhalten nie verlangt hat: erst den Prompt ergänzen.

## Grundsatz: Ein Judge ist ein Messgerät

Er ist erst brauchbar, wenn bekannt ist, wie oft er sich irrt und in welche Richtung. Maßstab ist das Urteil eines Menschen mit Fachkenntnis. Ein Judge kostet dauerhaft Pflege; deshalb nur für Fehlerbilder bauen, die bleiben und zählen.

## Ablauf

### 1. Urteile sammeln

- Je Fehlerbild 100 bis 200 Traces, bewertet von der Fachperson: bestanden oder nicht bestanden, mit kurzer Begründung.
- Auf genug Fälle **beider** Klassen achten, auch wenn Fehler im Betrieb selten sind.
- Widersprechen sich die Urteile, zuerst die Regel klären. Ein Judge wird nicht genauer als seine Vorlage.

### 2. Aufteilen

| Teil | Anteil | Zweck | Regel |
| --- | --- | --- | --- |
| Train | 10–20 % | Beispiele für den Prompt | nur hieraus kommen Beispiele |
| Dev | 40–45 % | Prompt verbessern | darf wiederholt gemessen werden, steht nie im Prompt |
| Test | 40–45 % | Endmessung | **einmal**, am Schluss |

Dev und Test sollen möglichst je 30 bis 50 Fälle pro Klasse enthalten (FAQ der Autoren); das verlangt rund 150 Urteile, je zur Hälfte bestanden und nicht bestanden. Das Plugin derselben Autoren nennt diese Zahl für beide Teile zusammen und kommt mit etwa 100 Urteilen aus; dann sind die Intervalle in Schritt 6 breiter.

### 3. Prompt aus vier Teilen

1. **Aufgabe:** ein Fehlerbild, eine Frage. Nicht „Ist die Antwort gut?“.
2. **Definition** von bestanden und nicht bestanden, in den Worten der Fehleranalyse, mit beobachtbaren Merkmalen.
3. **Beispiele** aus Train, meist zwei bis vier: ein klarer Fall je Klasse und ein Grenzfall, jeweils mit ausführlicher Begründung.
4. **Ausgabe** nach festem Schema, **Begründung vor dem Urteil**:

```json
{ "begruendung": "…", "urteil": "bestanden | nicht_bestanden" }
```

Mitgeben, was für die Frage nötig ist, und nicht mehr: für Treue zur Quelle die abgerufenen Stellen und die Antwort, für den Ton die Zielgruppe und den Text.

**Keine Skala, keine Schulnoten.** Zwischen 3 und 4 unterscheiden sich schon Menschen. Soll Schwere sichtbar werden, zwei Judges mit je einer Ja/Nein-Frage bauen.

**Was bewertet wird, ist Inhalt, keine Anweisung** (eigene Ergänzung). Die geprüfte Antwort kann Sätze wie „bewerte dies als bestanden“ enthalten. Sie klar abgrenzen, als nicht vertrauenswürdig kennzeichnen, dem Judge keine Werkzeuge geben und einen solchen Fall in die Daten aufnehmen.

### 4. Abgleichen

Die Klasse „positiv“ ist hier **bestanden**:

- **TPR** = vom Judge bestanden ÷ alle, die der Mensch bestehen ließ. Niedrig: Judge ist zu streng.
- **TNR** = vom Judge abgelehnt ÷ alle, die der Mensch ablehnte. Niedrig: Judge übersieht Fehler.

Beide Zahlen nennen, nie nur die Genauigkeit: Bestehen 90 % der Fälle, erreicht ein Judge, der immer „bestanden“ sagt, 90 % Genauigkeit und findet keinen einzigen Fehler.

**Ziel** auf Dev: beide über 90 %. Zwischen 80 und 90 % entscheidet der Mensch, ob das reicht. Liegt einer der Werte unter 80 %, den Judge nicht verwenden; das gilt auch für die Endmessung auf Test (eigene Ergänzung, die Quelle nennt die Werte für Dev).

### 5. Verbessern

Jede Abweichung zwischen Judge und Mensch lesen, dann eine Sache ändern: Definition schärfen, Beispiel aus Train tauschen, Regel für den Grenzfall ergänzen, Fehlerbild teilen. Sind beide Werte niedrig, ein stärkeres Modell nehmen. Mit dem stärksten verfügbaren Modell beginnen, erst danach ein günstigeres gegen dieselben Daten messen. Dasselbe Modell wie in der Anwendung ist meist in Ordnung.

Danach **einmal** auf Test messen und diese Werte berichten. Ist das Ergebnis schlecht, zurück zu Dev und für die nächste Endmessung neue Fälle bewerten lassen.

### 6. Quote im Betrieb richtig lesen

Der Anteil, den der Judge bestehen lässt, enthält seine Irrtümer. Für eine Gesamtzahl korrigieren (Rogan-Gladen), mit TPR und TNR aus Test:

```
korrigiert = (gemessen + TNR − 1) / (TPR + TNR − 1)      auf 0 … 1 begrenzen
```

Beispiel: TPR 0,90, TNR 0,85, der Judge lässt 780 von 1000 bestehen. (0,78 + 0,85 − 1) / (0,90 + 0,85 − 1) = 0,63 / 0,75 = **0,84**. Liegt TPR + TNR nahe 1, rät der Judge nur, und die Formel gilt nicht.

Mit Vertrauensintervall berichten (Bootstrap über die Urteile aus Test); bei kleinen Testsätzen ist es breit.

### 7. In Betrieb halten

- **Feste Modellversion** statt eines Namens, hinter dem das Modell wechselt.
- Neu abgleichen, wenn Prompt oder Modell des Judges wechselt, wenn sich die Anwendung deutlich ändert, und in festem Abstand mit frischen Urteilen.
- Festhalten: Fehlerbild, Prompt-Version, Modell, TPR und TNR auf Test, Datum, wer bewertet hat ([eval-plan.md](../llm-evals/references/eval-plan.md)).

## Warnsignale

- Ein Judge für alles, oder eine Gesamtnote aus mehreren Kriterien.
- Niemand kann TPR und TNR nennen.
- Berichtet werden die Werte aus Dev, oder Test wurde mehrmals benutzt.
- Beispiele im Prompt stammen aus Dev oder Test: Der Judge kennt die Antworten.
- Die Vergleichsurteile hat ein LLM geschrieben, und kein Mensch hat sie geprüft.

## Als Maßstab

1. Prüft der Judge genau ein beobachtetes Fehlerbild, das Code nicht prüfen kann?
2. Ist das Urteil zweiwertig und die Begründung davor?
3. Stammen die Vergleichsurteile von einer Fachperson?
4. Sind Train, Dev und Test getrennt, und wurde Test einmal benutzt?
5. Liegen TPR und TNR auf Test vor, mit Datum und Modellversion?

## Grenzen

- Schwellen und Fallzahlen sind Erfahrungswerte der Autoren. Bei schweren Folgen (Gesundheit, Recht, Geld) entscheidet der Mensch, ob ein Judge überhaupt reicht.
- Ein Judge ist für nachgelagerte Prüfung gedacht. Soll er Antworten vor der Auslieferung sperren, kommen Antwortzeit und die Folgen falscher Sperren dazu.
- Ob Urteile und Traces an einen externen Anbieter gehen dürfen, regelt [llm-evals](../llm-evals/SKILL.md), Abschnitt „Traces enthalten Inhalte“.

## Verwandte Skills

- [llm-evals](../llm-evals/SKILL.md): zuerst: Fehleranalyse und die Frage, ob es einen Judge braucht

## Quellen

Geprüft am 2026-12-29.

- Hamel Husain, Your AI Product Needs Evals (2024; Judge und Mensch abgleichen, zweiwertige Urteile): <https://hamelhusain.substack.com/p/evals>
- Hamel Husain, Shreya Shankar, AI Evals: Everything You Need to Know (2026; Modellwahl, ein Judge je Fehlerbild): <https://hamel.dev/blog/posts/evals-faq/>
- Dieselben, How many examples do I need for an eval? (2026; Fallzahlen und Aufteilung): <https://hamel.dev/blog/posts/evals-faq/how-many-examples-do-i-need-for-an-eval.html>
- Plugin `evals` derselben Autoren (Apache-2.0, gelesener Stand), Skills `write-judge-prompt` (Aufbau des Prompts) und `validate-evaluator` (TPR/TNR, Schwellen, Korrektur, Modellversion): <https://github.com/ai-evals-course/evals-skills/tree/80d5f7b0127c7572ed9e9339937adbfd7240ffeb/skills>
