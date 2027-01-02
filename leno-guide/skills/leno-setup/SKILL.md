---
name: leno-setup
description: Richtet die Leno-Prüfung (Intent → Task → Commit) in einem Git-Repository über die CLI leno ein oder aktualisiert sie – leno.yaml, Intent-Ordner, commit-msg-Hook, CI-Schritt und die Agenten-Hooks des Plugins. Verwenden bei „Leno einrichten“, „Leno-Prüfung aktivieren“, wenn der Sitzungshinweis eine fehlende Leno-Prüfung meldet, die CI die Prüfung übernehmen soll oder ein Repo noch die alte Python-Prüfung in .leno/ nutzt.
---

# Leno-Prüfung einrichten

## Haltung

**Eine Prüfung, ein Werkzeug.** Prüfen, Anlegen, Stand und Sperre laufen über die CLI `leno` (im Repo my-plugins: `docs/adr/ADR-0004-intent-logic-in-cli.md`): lokal im Hook, in der CI und für Agenten dieselben Regeln und Meldungen. Aufrufe stehen nur im Skill [leno-cli](../leno-cli/SKILL.md); hier steht, was in welcher Reihenfolge geschieht und warum.

## Vorgehen

1. **`leno` bereitstellen.** `leno` muss im `PATH` liegen, auf jedem Rechner und in der CI. Ohne `leno` lässt der commit-msg-Hook keinen Commit zu und sagt das.
2. **Einrichten** (Befehl „setup“ in [leno-cli](../leno-cli/SKILL.md)). Angelegt wird, was fehlt: `leno.yaml`, der Intent-Ordner und der commit-msg-Hook; ein bestehender Hook bleibt erhalten, ein Eintrag der alten Python-Prüfung wird ersetzt. Gefahrlos wiederholbar.
3. **`leno.yaml` anpassen.** Liegen ADRs oder TRDs schon woanders, die Pfade dorthin setzen statt umzuziehen. Muster für Tests, Doku und Abhängigkeiten prüfen. Bestehende Projektvorlagen anhand der Inhaltszuordnung in `../leno-guide/references/session-start.md` prüfen; doppelte Anforderungen durch Verweise ersetzen und eigene, relevante Projektfragen erhalten.
4. **Sanft einsteigen.** In ein laufendes Projekt mit `mode: warn` einsteigen und nach den ersten Intents auf `strict` stellen. `mode: warn` gilt für Commit-Prüfung und Sperre gleich: Beide melden nur.
5. **Grundlagen nur bei Bedarf.** Fehlende Grundlagen nur bei eigenständigem Informationsbedarf anbieten: `CONCEPT.md` (Blickwinkel `leno-problem-value`) und eine `CHANGELOG.md` (Blickwinkel `leno-usage-onboarding`). Neue Dateien über `leno` aus der Vorlage anlegen, nicht durch Kopieren. Für den Changelog gibt es noch keine Vorlage.
6. **CI-Schritt ergänzen.** Die CI prüft jeden Commit des Pull Requests erneut, auch wenn lokal `--no-verify` genutzt wurde; Voraussetzung ist die vollständige Historie. Beispiel für GitHub Actions: Skill [leno-cli](../leno-cli/SKILL.md#ci).
7. **Prüfen.** Den Stand des Branches abfragen und einen Test-Commit auf einem Intent-Branch machen.

`leno.yaml` und der Intent-Ordner gehören ins Repository. Der Hook gilt nur lokal; jede Person richtet ihn einmal ein.

## Agenten-Hooks

Das Plugin leno-guide bringt zwei Hooks für Agenten mit (`hooks/hooks.json` im Plugin, wirksam mit seiner Installation):

- **Sitzungsstart:** Der Stand des Branches erscheint als Hinweis, z. B. „Kein Intent aktiv“ oder „I-0012 ist in Arbeit; weiter mit T2“.
- **Vor dem Schreiben:** Ohne aktiven Intent (Status `in_progress` oder `review`) wird eine Änderung an einer Datei abgefangen, die keine Planungsdatei ist; die Meldung nennt den nächsten Schritt. Planungsdateien (Intent, Feature, ADR, TRD, Eingang, Konzept) bleiben frei.

Commit- und CI-Prüfung bleiben das Sicherheitsnetz: Änderungen über die Shell erreicht der Hook nicht, Clients ohne Hooks (z. B. Codex, ungeprüft) haben weder Sperre noch Sitzungshinweis. Ob gesperrt oder nur gewarnt wird und was geschieht, wenn `leno` fehlt oder abbricht, steht als Vorschlag im Feature intent-workflow (im Repo my-plugins: `docs/features/F-0005-intent-workflow.md`) (offene Fachfragen).

## Umstieg von der Python-Prüfung

Repos, die noch `.leno/leno_check.py` nutzen, richten die Prüfung einmal über `leno` neu ein (Schritt 2); der Hook-Eintrag wird dabei ersetzt. Danach den CI-Schritt auf `leno` umstellen und `.leno/` entfernen. Die Python-Prüfung kennt neuere Regeln wie L7 nicht und wird nicht weiter gepflegt.

Arbeitsweise und Regeln: Skill [leno-intent](../leno-intent/SKILL.md). Dateivorlagen, Vorlagenwerte und Ablageorte lassen sich in `leno.yaml` überschreiben: `../leno-guide/references/file-tools.md`. Die Einführung am SessionStart wird unabhängig von der Einrichtung der Commit-Prüfung übergeben.

## Verwandte Skills

- [leno-intent](../leno-intent/SKILL.md): wie danach gearbeitet wird
- [leno-cli](../leno-cli/SKILL.md): Aufrufe und CI-Schritt im Einzelnen
