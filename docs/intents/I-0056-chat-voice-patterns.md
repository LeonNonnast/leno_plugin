---
id: I-0056
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Technischer Skill chat-voice-patterns'
status: done          # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Skill chat-voice-patterns ist angelegt, eingetragen und in der Checkliste
    duties: [test, changelog, 'file:leno-guide/skills/chat-voice-patterns/SKILL.md']
    status: done            # open | in_progress | done | cancelled
---

## Bezug und Änderung
Neuer technischer Skill `chat-voice-patterns` nach [add-skill](../../.agents/skills/add-skill/SKILL.md), auf Wunsch von Leon: die Learnings aus einer App mit Gruppenchat, Threads, Diktat und Anruf über OpenAI als Muster mit Pseudocode. Prüfung: Tests des Plugins, `leno validate`, unabhängiges Review.

## Annahmen (nicht von Leon entschieden)
- Ein Skill mit vier Referenzen statt mehrerer Skills, weil die Muster aufeinander verweisen.
- Weil das Repo öffentlich ist, ohne Namen der App und ihrer Figuren; Beispielgruppe Ada, Ben, Cem.
- „Ohne Anzeige“ ist doppelt gelesen: Diktat ohne Live-Wörter und Anruf, ohne hinzusehen. Das zweite ist abgeleitet, nicht gebaut.
- Version 0.31.0, weil 0.27.0 bis 0.30.0 auf offenen Branches vergeben oder vorgesehen sind; Abschnitt C, weil G, U und Z belegt sind.

## Offene Arbeitsfragen
- Die Muster für den Anruf sind mit dem echten Modell nur zum Teil bestätigt; Erkenntnisse daraus gehen in die Fehlerliste zurück.
