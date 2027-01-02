# Zuständigkeit der Dokumente

Welche Frage an welchem Ort beantwortet wird. Haltung, Vorgehen und Blickwinkel stehen im Skill [leno-guide](../SKILL.md), Befehle nur in [leno-cli](../../leno-cli/SKILL.md).

## Eine Information, ein Ort

Kläre jede Frage an genau einer maßgeblichen Stelle. Prüfe zuerst vorhandene Inhalte und verlinke auf den konkreten Abschnitt, statt ihn zu kopieren oder umzuformulieren. Ein kurzer Orientierungssatz darf den Link erklären; Anforderungen, Befehle, Status und Begründungen werden nur an ihrem zuständigen Ort gepflegt. Änderungen betreffen diese Quelle und gegebenenfalls ihre Verweise.

| Ort | Welche Frage gehört hierher? |
|---|---|
| Erkundung (`docs/discovery/`) | Was haben wir beim Erkunden gefunden, das noch kein Konzept ist: Frage, Beobachtungen, Referenzen mit Quelle, Annahmen, offene Fragen? |
| CONCEPT | Welches übergreifende Problem, welche Richtung und Grenzen gelten? Bei Produkten ggf. das [erste Erlebnis unter Nutzen](../../leno-problem-value/SKILL.md#erstes-erlebnis-im-konzept) beschreiben. Details verlinken. |
| Feature oder vorhandene Spezifikation | Welches beobachtbare Verhalten wird erwartet, einschließlich fachlicher Akzeptanzkriterien und Grenzfälle? Für den ersten Besuch etwa Einstiegsweg, Probe, Übergänge und zugängliche Alternative. |
| Intent | Welche Änderung bearbeiten wir, in welchen Tasks mit welchen Pflichten und welchem Status? Die Spezifikation verlinken. |
| ARCHITECTURE | Welche Leitideen und Qualitätsziele prägen die Lösung? Keine Komponenten (die leitet `leno` ab), Entscheidungen nur als Verweis auf ADRs. |
| ADR | Welche wesentliche Entscheidung wurde warum getroffen, welche Alternativen und Folgen wurden abgewogen? Nach Annahme unveränderlich. |
| TRD (technische Beschreibung eines Bausteins) | Wie funktioniert die aktuelle technische Lösung, welche Verträge und technischen Randbedingungen gelten? Bei Änderungen pflegen. |
| README bzw. bestehende Nutzungsdokumentation | Wie steigt man ein und nutzt, entwickelt oder prüft das Projekt? Pro Ablauf genau eine Anleitung. |
| AGENTS / CLAUDE | Welche zusätzlichen projektspezifischen Anweisungen brauchen Agenten? Auf Einstieg, Befehle und Fachdokumente verweisen. |
| Changelog | Welche für Nutzer oder Betrieb relevante Änderung wurde ausgeliefert? Ein kurzer Eintrag mit Verweis genügt. |

Die Zuordnung beschreibt Inhaltsrollen, kein vorgeschriebenes Ablageformat: Auch strukturierte Daten oder eine Präsentationsquelle können Dokumentation tragen. Abgeleitete Darstellungen werden aus ihren Quellen aktualisiert statt unabhängig gepflegt. Technisch geprüfte Dateiformate, etwa das Intent-Frontmatter, bleiben verbindlich.

Das ist eine Zuordnung, keine Liste anzulegender Dateien. Bestehende Projektablagen haben Vorrang. Kein Dokument ohne eigenständige offene Frage; Abschnitte ohne relevante Antwort weglassen. Bei einer kleinen Änderung ohne eigene Spezifikation genügt die kurze Ziel- und Prüfbeschreibung im Intent. Bei späterer Auslagerung den Inhalt verschieben und den bisherigen Ort durch einen Link ersetzen. Der Arbeitsstatus steht ausschließlich im Intent; Pull Requests und Boards verweisen darauf oder zeigen abgeleitete Werte. ADR-Entscheidungsstatus und veröffentlichte Versionen haben eine andere Bedeutung.

Ein Feature verlangt nicht automatisch ein TRD, eine Konzeptänderung nicht automatisch ein ADR. Task-Pflichten ergeben sich aus dem tatsächlichen Änderungsbedarf. Ein Changelog-Eintrag enthält keine zweite Featurebeschreibung und keine technischen Entwurfsnotizen. Auch eigene Projektvorlagen müssen diese Trennung einhalten. Doppelte Inhalte bei der aktuellen Arbeit an ihrem maßgeblichen Ort zusammenführen, ohne bestätigte historische Entscheidungen umzuschreiben.

## Weiter

- Neue Dateien anlegen: Befehl in [leno-cli](../../leno-cli/SKILL.md), Projektüberschreibungen in [file-tools.md](file-tools.md).
- Änderungen nachvollziehen (Intent → Task → Commit): [leno-intent](../../leno-intent/SKILL.md), Einrichtung in [leno-setup](../../leno-setup/SKILL.md).
