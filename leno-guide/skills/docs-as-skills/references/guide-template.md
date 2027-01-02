# Vorlage: Guide

Vorlage zum Skill [docs-as-skills](../SKILL.md). Ein Guide ist ein Skill, der Skills aus verschiedenen Ordnern zu einem Thema sammelt und in eine Reihenfolge bringt. Kopieren nach `guide-<thema>/SKILL.md` im Skill-Ordner des Ziel-Repos (meist `.agents/skills/`), Platzhalter in spitzen Klammern ersetzen.

- **Keine Regeln wiederholen.** Der Guide sagt, welcher Skill wann dran ist und warum; was zu tun ist, steht nur im Skill.
- **Mindestens drei Skills.** Bei weniger genügt der Abschnitt „Verwandte Skills“ im jeweiligen Skill.
- **Links:** Skill im selben Ordner `../<name>/SKILL.md`, an anderer Stelle im Repo ein relativer Link, in einem anderen Plugin oder Repo eine URL als Link oder Name und Ort als Text, z. B. `name` (Plugin x). Ein Guide, der mit einem Plugin ausgeliefert wird, verlinkt relativ nur innerhalb dieses Plugins.

```markdown
---
name: guide-<thema>
description: Guide – Sammlung und Reihenfolge der Skills, mit denen <Ziel> – <Themen in Stichworten>. Sagt je Schritt, welcher Skill dran ist, warum jetzt und was man überspringt; die Regeln stehen in den Skills. Verwenden bei „<Auslöser 1>“, „<Auslöser 2>“, oder wenn mehrere dieser Themen auf einmal anstehen. Für ein einzelnes Thema direkt dessen Skill nehmen.
---

# Guide: <Thema>

## Wann

- <Für wen und in welcher Lage>
- Nicht, wenn nur ein Thema offen ist: dann direkt dessen Skill.

## Reihenfolge

Den Skill eines Schritts erst laden, wenn der Schritt dran ist.

| Schritt | Skill | Warum an dieser Stelle | Was der nächste Schritt davon braucht |
| --- | --- | --- | --- |
| 1 | <Link auf den Skill> | <Grund> | <Ergebnis> |
| 2 | <Name und Ort, wenn er in einem anderen Plugin oder Repo liegt> | <Grund> | <Ergebnis> |

## Abkürzungen

| Lage | Weglassen |
| --- | --- |
| <Lage> | <Schritt> |

## Pflichten

<Nur Links dorthin, wo die Pflichten stehen, z. B. auf Abschnitte einer Checkliste.>

## Lücken

- <Was zum Thema gehört, wozu es aber keinen Skill gibt>

## Verwandte Skills

- <Link>: <wann man dorthin geht, ein Halbsatz>
```

## Vorgabe für AGENTS.md

Im Ziel-Repo unter die Konventionen, damit Sammlungen überall gleich aussehen:

```text
- Sammlungen von Skills sind Guides: ein Skill `guide-<thema>` nach der Vorlage `guide-template.md` aus dem Skill docs-as-skills (Plugin leno-guide). Ein Guide ordnet und verlinkt, er wiederholt keine Regeln. Wird ein Skill umbenannt, verschoben oder entfernt, die Guides im selben Commit nachziehen.
- Guides: <Name, verlinkt> (<Thema in einem Halbsatz>).
```
