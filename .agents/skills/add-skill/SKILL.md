---
name: add-skill
description: Einen Skill im Leno Guide (leno-guide/skills/) neu anlegen, ändern oder entfernen und dabei die Checkliste MUST / SHOULD / COULD (leno-guide/skills/leno-guide/references/checklist.md) immer mitpflegen – Art des Skills wählen, Aufbau, Anforderungen in die Checkliste übernehmen, an allen Stellen eintragen (Test, Leno Guide, README, AGENTS.md, Manifeste, Changelog), prüfen. Verwenden bei „neuer Skill“, „Skill anlegen“, „Skill ändern“, „Skill entfernen“, „technischer Skill“, „Verweis-Skill“, „Guide anlegen“, „Sammlung von Skills“, „Checkliste aktualisieren“, „MUST/SHOULD/COULD“, oder wenn ein Review oder eine neue Erkenntnis eine Regel in einem Skill ändert.
---

# Skill anlegen oder ändern, Checkliste mitpflegen

Gilt für jede Änderung unter `leno-guide/skills/`. Methoden und Phasen-Prompts ordnet zuerst [add-method](../add-method/SKILL.md) ein; einen neuen Objekttyp [add-object-type](../add-object-type/SKILL.md). Danach gilt dieser Skill für das Eintragen und die Checkliste.

## Grundsatz: Kein Skill ohne Zeile in der Checkliste

Die [Checkliste](../../../leno-guide/skills/leno-guide/references/checklist.md) fasst zusammen, was die Skills verlangen, je Anforderung mit Stufe und Quelle. Sie stimmt nur, wenn jede Änderung an einem Skill sie im selben Intent nachzieht. Die Regel selbst bleibt im Skill; die Checkliste hält nur die Kurzform und verlinkt ([Eine Information, ein Ort](../../../leno-guide/skills/leno-guide/SKILL.md#haltung)). Der Test `test_checklist_covers_every_skill` in `leno-guide/tests/test_skills.py` scheitert, wenn ein Skill in keiner Zeile als Quelle steht.

## Vorgehen

### 1. Art wählen

| Art | Wann | Kennzeichen |
| --- | --- | --- |
| Blickwinkel- oder Phasen-Skill (`leno-*`) | Haltung und Vorgehen mit Leno | Einordnung über [add-method](../add-method/SKILL.md); Zeile in der Blickwinkel-Tabelle von leno-guide |
| Technischer Skill | allgemeines Wissen zu einer Technik oder Plattform, unabhängig vom Vorgehen | keine Kunden, Arbeitgeberprojekte oder internen Paketnamen; `## Quellen` mit „Geprüft am“ |
| Verweis-Skill | ein fremder Skill soll im Leno Guide auffindbar sein | keine eigenen Anweisungen; lädt vom festgehaltenen Commit ([external-skills.md](../../../leno-guide/skills/leno-guide/references/external-skills.md)) |
| Guide (`guide-<thema>`) | mindestens drei Skills aus verschiedenen Ordnern gehören zu einem Vorhaben, und die Reihenfolge zählt | nach der [Vorlage](../../../leno-guide/skills/docs-as-skills/references/guide-template.md); ordnet und verlinkt, wiederholt keine Regeln; Checkliste S-16 |

Vorher mit `leno skills` und einer Suche in `leno-guide/skills/` prüfen, ob es den Skill oder einen verwandten schon gibt. Dann ergänzen statt neu anlegen.

### 2. Skill schreiben

- Ordner `leno-guide/skills/<name>/`, Ordnername gleich `name` im Frontmatter, englisch; Inhalt deutsch.
- `description`: was der Skill tut und wann er gilt, mit typischen Auslösern in den Worten der Person.
- Gliederung wie die vorhandenen Skills derselben Art (Checkliste, S-10). Lange Kataloge und Vorlagen in `references/`, Prüfskripte in `scripts/` mit Test in `leno-guide/tests/`.
- Abschnitt `## Verwandte Skills` mit ein bis fünf Skills, vor `## Quellen`, bei Phasen-Skills vor `## Übergabe`, sonst am Ende. Je Zeile ein Link und ein Halbsatz, wann man dorthin geht, z. B. `- [clean-code](../clean-code/SKILL.md): beim Umsetzen und Refactoring`. Liegt der Skill in einem anderen Plugin oder Repo: URL als Link oder Name und Plugin als Text, z. B. `name` (Plugin x). Passt die Gegenrichtung, den neuen Skill auch dort eintragen; beim Entfernen alle Links auf ihn mitnehmen.
- `leno`-Aufrufe nur verlinken ([leno-cli](../../../leno-guide/skills/leno-cli/SKILL.md)); Links bleiben im Plugin.
- Führt der Skill zu einer Prüfung durch Dritte (Verzeichnis, Store, Zertifizierung), verlinkt er [review-feedback.md](../../../leno-guide/skills/leno-guide/references/review-feedback.md).

### 3. Checkliste nachziehen

Den neuen oder geänderten Skill Satz für Satz lesen und jede Anforderung einordnen:

1. **Was ist eine Anforderung?** Etwas, das am Ergebnis prüfbar ist und das ein Review oder eine Plattform verlangt, oder ein Verbot (nie, nur, immer). Erklärungen, Hintergrund und Abläufe sind keine Zeile.
2. **Stufe** nach dem Wortlaut des Skills und den Folgen:
   - **MUST**: „nie“, „Pflicht“, „verlangt“, „nur“ als Verbot (nicht als Einschränkung einer Empfehlung), eine Prüfung oder ein Review lehnt sonst ab, oder es entsteht Schaden an Daten, Geheimnissen oder Freigaben.
   - **SHOULD**: der empfohlene Standard des Skills („bevorzugen“, „in dieser Reihenfolge“, „Empfehlung“); Abweichen mit Grund.
   - **COULD**: Ausbau, Option, „wenn …“, „lohnt sich“.
   Im Zweifel die niedrigere Stufe und die Frage dem Menschen vorlegen.
3. **Abschnitt** nach Anlass: V (Vorgehen mit Leno), S (Aufbau von Skills), M (Web-App oder MCP-Server), A (Agenten in einer Anwendung), E (fremde Skills). Passt keiner, einen neuen Abschnitt mit eigenem Buchstaben und einem Satz zum Anlass anlegen.
4. **Erst zusammenführen, dann anfügen.** Sagt eine vorhandene Zeile schon dasselbe, den Skill dort als weitere Quelle ergänzen, statt eine zweite Zeile zu schreiben.
5. **Neue Zeile:** nächste freie ID im Abschnitt (IDs nie neu vergeben, auch nicht nach dem Löschen), innerhalb des Abschnitts nach Stufe einsortiert (MUST, SHOULD, COULD), ein Satz, Quelle als Link auf die `SKILL.md`.
6. **Geänderte Regel:** Zeile anpassen; ändert sich die Stufe, die Zeile mitziehen. **Entfallene Regel oder entfernter Skill:** Quelle aus der Zeile nehmen; bleibt keine Quelle, die Zeile löschen (die ID bleibt verbraucht).
7. **Gegenprobe:** Jede Zeile mit diesem Skill als Quelle muss sich im Skill wiederfinden; jede MUST-Regel des Skills steht in einer Zeile.

### 4. Eintragen

Je nach Art an diesen Stellen, im selben Intent:

| Stelle | Was |
| --- | --- |
| `leno-guide/tests/test_skills.py` | Name in `MIGRATED`, `TECHNICAL`, `GUIDES` oder `REFERENCE_SKILLS` |
| [leno-guide](../../../leno-guide/skills/leno-guide/SKILL.md) | Zeile in der passenden Tabelle („Blickwinkel“, Guides, technische Skills beim passenden Thema oder Verweis-Skills); gehört ein neuer Skill in einen Guide, auch dort |
| `leno-guide/README.md` | Aufzählung unter „Inhalt“ |
| `AGENTS.md` | Liste der technischen Skills, Guides bzw. Verweis-Skills in der Zeile `leno-guide/skills/<name>/` |
| [external-skills.md](../../../leno-guide/skills/leno-guide/references/external-skills.md) | nur Verweis-Skills: Repo, festgehaltener Commit und Name in der Tabelle „Quellen“ |
| `leno-guide/.claude-plugin/plugin.json`, `leno-guide/.codex-plugin/plugin.json` | Version in beiden gleich erhöhen (Regel: `leno-guide/README.md`, Abschnitt „Version“); `description`, wenn sich der Umfang des Plugins ändert |
| `CHANGELOG.md` | Eintrag mit Intent |
| Checkliste | Schritt 3 |

### 5. Prüfen

Die Befehle aus `AGENTS.md`, mindestens:

```bash
(cd leno-guide && PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover tests)
leno validate
```

Danach ein Review durch einen Subagenten, der nicht geschrieben hat, mit dem Auftrag, Skill und Checkliste gegeneinander zu lesen (Gegenprobe aus Schritt 3).

## Warnsignale

- Ein Skill ändert eine Regel, aber die Checkliste nicht.
- Eine Zeile der Checkliste erklärt mehr als der Skill oder sagt etwas anderes.
- Zwei Zeilen sagen dasselbe mit unterschiedlicher Stufe.
- Fast alles ist MUST: Dann trennt die Checkliste nicht mehr, was zählt.
- Eine Anforderung steht nur in der Checkliste und in keinem Skill.

## Verwandte Skills

- [add-method](../add-method/SKILL.md): zuerst, wenn es um eine Methode oder einen Phasen-Prompt geht
- [add-object-type](../add-object-type/SKILL.md): ein Objekttyp statt eines Skills
- [docs-as-skills](../../../leno-guide/skills/docs-as-skills/SKILL.md): Architektur-Skills für andere Repos, mit Vorlage
