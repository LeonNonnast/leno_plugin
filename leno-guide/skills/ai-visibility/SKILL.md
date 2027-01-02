---
name: ai-visibility
description: "KI-Sichtbarkeit prüfen. Verwenden bei Fragen wie „Empfiehlt ChatGPT unsere App?“, „Welche Quellen nennt Perplexity?“ oder „Sind wir bei Claude und Gemini sichtbar?“. Liefert ein wiederholbares Messprotokoll mit Nennungen, Empfehlungen, Quellen und Fehlern. Für Änderungen am Text gilt geo."
---

# Sichtbarkeit in KI-Antworten prüfen

## Wann

Eine einzelne Antwort wirkt überzeugend oder besorgniserregend. Wie oft taucht das Produkt bei einer klar abgegrenzten Menge von Fragen auf? Sind die verlinkten Aussagen richtig? Die Antwort gilt für die untersuchten Läufe. Aus ihr lässt sich kein Marktanteil ableiten.

## Ablauf

1. **Ziel und Fragen vorab bestimmen.** Nimm freigegebene öffentliche Fragen aus [Content-Marketing](../content-marketing/SKILL.md) oder entwirf gekennzeichnete Testfragen. Offene Fragen zur Entdeckung getrennt von Fragen mit vorgegebenem Markennamen behandeln. Lege auch Aliasse, eigene Domains und Kriterien für Empfehlungen fest.
2. **Läufe planen.** Das [Messblatt mit Rechenbeispiel](references/practice.md) je Dienst, Oberfläche und Suchmodus führen. Dieselbe Frage in frischen Sitzungen wiederholen. Modell, Datum, Sprache, Region und Personalisierung soweit bekannt festhalten. Bei einem Vergleich die Fragen unverändert lassen.
3. **Zugriff klären.** Nur freigegebene öffentliche Inhalte an Dritte geben. Verfügbare, erlaubte Oberflächen oder bereitgestellte Antworten verwenden. Ohne Zugang einen Testplan liefern und die Messung als ausstehend kennzeichnen. Keine Antworten eines fremden Dienstes simulieren und als Beobachtung ausgeben.
4. **Kodieren.** Pro Antwort Nennung, ausdrückliche Empfehlung und Link zur eigenen Quelle unabhängig voneinander zählen. Die zugehörigen Aussagen an den tatsächlich verlinkten Fundstellen prüfen. Treffer mit unklarer Identität zur Nachprüfung markieren.
5. **Berichten.** Rechenbeispiele und reale Beobachtungen strikt trennen. Ausfälle, Nenner, getrennte Kennzahlen und Ergebnis der Belegprüfung zeigen. Bei kleinen Stichproben Einzelbefunde hervorheben. Optional mit einem Plattformbericht abgleichen.
6. **Entscheiden.** Bei einer falschen Produktangabe die öffentliche Fundstelle über [GEO](../geo/SKILL.md) prüfen. Ist die Seite gar nicht erreichbar, hilft [SEO](../seo/SKILL.md). Nach einer Änderung dieselben Fragen erneut prüfen. Eine zeitliche Veränderung allein belegt keine Ursache.

## Verwandte Skills

- [geo](../geo/SKILL.md): eine falsche Angabe an der öffentlichen Fundstelle beheben
- [seo](../seo/SKILL.md): die Seite ist gar nicht erreichbar
- [content-marketing](../content-marketing/SKILL.md): echte Fragen für die Messung finden

## Quellen

Geprüft am 2026-12-30. [Liu, Zhang und Liang, Findings of EMNLP 2023](https://doi.org/10.18653/v1/2023.findings-emnlp.467) prüfen, welche Aussagen durch ihre Quellen gedeckt sind. [Huang et al., Findings of EMNLP 2026](https://aclanthology.org/2026.findings-emnlp.8/) vergleichen die Quellenauswahl mehrerer Systeme. [Bing Webmaster Tools](https://blogs.bing.com/webmaster/2026/2/Introducing-AI-Performance-in-Bing-Webmaster-Tools-Public-Preview/) dokumentiert aggregierte Zitate. [Praxisfälle und Grenzen](references/practice.md).
