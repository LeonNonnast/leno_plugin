---
name: leno-core-function
description: Leno Guide – Blickwinkel Kernfunktion und Einfachheit. Bestimmt den zusammenhängenden Kern eines Artefakts, begrenzt den Umfang bewusst und beschreibt Features mit Story, nummerierten Akzeptanzkriterien und Grenzfällen in docs/features/. Verwenden beim Anlegen oder Schärfen eines Features oder einer User Story, beim Schreiben von Akzeptanzkriterien und Definition of Done, beim Schneiden von Umfang oder wenn der Umfang wächst.
---

# Kernfunktion und Einfachheit

## Haltung

**Problem und Kern zuerst.** Eine sorgfältig gestaltete, zusammenhängende Kernfunktion und bewusst begrenzter Umfang. Weitere Funktionen brauchen einen nachvollziehbaren Nutzen. Einfach heißt nicht „möglichst wenig“, sondern verlässlich zum gewünschten Ergebnis kommen.

Das Feature ist der maßgebliche Ort für fachliches Verhalten und Akzeptanzkriterien. Intent, TRD und ADR verweisen darauf. Arbeitsstatus nur im Intent; allgemeine Definition of Done verlinken, nicht kopieren. Bei kleinen Änderungen genügt der Intent.

## Features anlegen

- **Ort und Name:** `docs/features/F-xxxx-<slug>.md`, englischer Slug; den Ordner ändert `features_dir` in `leno.yaml`.
- **Kennung:** `F-` und vier Ziffern, im Dateinamen und im Kopf (`id: F-xxxx`). Sie bleibt, auch wenn sich Titel oder Slug ändern, und wird nie neu vergeben, auch nicht nach dem Löschen. Andere Dateien nennen das Feature mit der Kennung.
- **Anlegen:** aus der Vorlage über `leno`; es vergibt die Kennung ([Aufruf](../leno-cli/SKILL.md)). Danach fachlich ausfüllen. Ein Repo mit Features ohne Kennung stellt `leno` in einem Schritt um.
- **Schema:** die `##`-Überschriften der Feature-Vorlage in `leno` ([nachlesen](../leno-cli/SKILL.md)). Nicht umbenennen, keine weiteren `##`-Abschnitte; Teilfälle als `###` unter „Umfang und Grenzen“.
- **Ein Feature = eine Datei.** Alles, was zum Feature gehört, steht darin – auch, wie ein Objekttyp erkannt, ausgelesen und dargestellt wird. Keine zweite Beschreibungsdatei daneben.
- **Akzeptanzkriterien:** nummeriert (`AC-01`, `AC-02` …), beobachtbar und fachlich. Kennungen werden nie neu vergeben. Annahmen als „(Vorschlag, offen)“ kennzeichnen.
- **Entscheidungen:** Offene Entscheidungen unter „Verweise und offene Fachfragen“ benennen; wesentliche werden ADRs.

## Als Maßstab

- Welcher zusammenhängende Ablauf stiftet den zentralen Nutzen?
- Welche Funktion unterstützt ihn konkret?
- Was lassen wir vorerst weg?
- Woran ist beobachtbar, dass der Kern funktioniert (Akzeptanzkriterien)?

## Warnsignale

- Viele Funktionen, aber keine wirklich gut.
- Umfang wächst, ohne dass jemand den Nutzen benennen kann.
- Ein Akzeptanzkriterium beschreibt Technik statt beobachtbares Verhalten.
- Zum selben Feature gibt es eine zweite Datei.

## Referenzen

- Quellen: [references/sources.md](references/sources.md)
- Projektüberschreibungen: `../leno-guide/references/file-tools.md`; Aufrufe und Optionen: [leno-cli](../leno-cli/SKILL.md)
- Inhaltszuordnung: `../leno-guide/references/session-start.md`

## Verwandte Skills

- [leno-problem-value](../leno-problem-value/SKILL.md): erst Problem und Nutzen klären
- [leno-define](../leno-define/SKILL.md): das Feature als Phase eines Vorhabens schreiben
- [leno-intent](../leno-intent/SKILL.md): das Feature in Tasks umsetzen
- [leno-test](../leno-test/SKILL.md): die Akzeptanzkriterien prüfen
