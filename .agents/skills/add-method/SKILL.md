---
name: add-method
description: Eine neue Methodik (z. B. Design Sprint, Jobs to be Done, Pre-Mortem, Impact Mapping) oder einen neuen Phasen-Prompt in den Leno Guide aufnehmen – einordnen, nach den sieben Prinzipien rahmen und in der passenden Form ablegen (Eintrag in references/, eigene Referenz, eigener Skill, Prüfung in leno, Ablauf im Mod). Verwenden, wenn der Mensch eine Methode, ein Framework, einen Denkansatz oder ein Leitprinzip „mit reinnehmen“ will, bei „neue Methode“, „neue Phase“, „neuer Prompt“, „neues Prinzip“ oder wenn unklar ist, wohin eine Methode im Leno Guide gehört.
---

# Methodik aufnehmen

So haben wir die Design-Phasen gebaut ([F-0017](../../../docs/features/F-0017-design-phases.md), [I-0019](../../../docs/intents/I-0019-design-phases.md)): Erst brainstormen und einordnen, dann jede Methode an genau einem Ort ablegen, Determinismen nur dort, wo sie etwas prüfbar machen. Neue Methoden gehen denselben Weg. Grundsätze: [CONCEPT.md](../../../CONCEPT.md) (Strategie), Konventionen: [AGENTS.md](../../../AGENTS.md).

## Bausteine, die es schon gibt

| Baustein | Ort | Enthält |
| --- | --- | --- |
| Haltung, sieben Prinzipien, Double Diamond | [leno-guide](../../../leno-guide/skills/leno-guide/SKILL.md) | einziger Ort für Prinzipien und Rahmen |
| Phasen-Skills | `leno-guide/skills/leno-<phase>/SKILL.md` | Rahmen je Phase: Tabelle der sieben Prinzipien, Methoden, Determinismen, Ergebnis, Grenzen, Übergabe |
| Methoden einer Phase | `leno-guide/skills/leno-<phase>/references/methods.md` | je Methode: wozu, wann, wie (2–5 Schritte), Quelle |
| Prüflisten | eigene Datei in `references/`, z. B. `leno-ideate/references/good-design.md` | umfangreiche Kriterien einer Methode |
| Blickwinkel-Skills | `leno-problem-value`, `leno-core-function`, `leno-intent` | werden von Phasen verlinkt, nie kopiert |
| Determinismen | Befehle von `leno`, nur beschrieben in [leno-cli](../../../leno-guide/skills/leno-cli/SKILL.md) | Objekttypen, Prüfungen, `leno phase` |
| Ergebnisorte | [session-start.md](../../../leno-guide/skills/leno-guide/references/session-start.md) | welche Frage in welches Dokument gehört |
| Abläufe im Mod | [leno-guide/workflows/](../../../leno-guide/workflows/README.md) | dünner Prompt je Phase, verweist auf den Skill |

## Vorgehen

### 1. Brainstormen und zuordnen
Mit dem Menschen klären, bevor etwas geschrieben wird:

1. **Wozu?** Welches Problem löst die Methode in unserer Arbeit mit Agenten? (Purpose before Intelligence)
2. **Wohin?** Öffnet oder schließt sie den Raum, Problem oder Lösung? Daraus folgt die Phase: Discover (Problem öffnen), Define (Problem schließen), Ideate (Lösung öffnen), Prototype/Test (Lösung schließen). Gilt sie in jeder Phase, ist sie ein Prinzip oder Leitbild (Haltung), keine Methode.
3. **Schon da?** Mit `leno skills` und einer Suche in `leno-guide/skills/*/references/` prüfen, ob es sie oder eine verwandte gibt. Dann ergänzen statt neu anlegen.

Für größere Vorschläge (neue Phase, mehrere Methoden) den Entwurf als Tabelle je Prompt vorlegen, wie beim Brainstorming der Design-Phasen:

| Prinzip | Im Prompt |
| --- | --- |
| Purpose before Intelligence | … |
| Outcome before Action | … |
| Boundaries before Autonomy | … |
| Understanding before Execution | … |
| Evidence before Trust | … |
| Responsibility before Scale | … |
| Human Value before Automation | … |

Darunter je eine Zeile **Methoden** (Skill-Referenzen), **Determinismen** (`leno`-Befehle oder Skripte), **Ergebnis** (Dateien) und **Iteration** (Wiedereinstieg, Übergabe weiter / zurück / stop). Was neu gebaut werden muss, markieren; offene Fragen nummeriert stellen.

### 2. Form wählen
Die kleinste Form, die reicht:

| Form | Wann | Beispiel |
| --- | --- | --- |
| **Eintrag in `methods.md`** der Phase (Standard) | Methode wird innerhalb einer Phase gewählt | 5 Whys in Discover |
| **Eigene Referenzdatei** in `references/` | Prüfliste oder Kriterien, die zu lang für einen Eintrag sind | Rams' zehn Prinzipien in Ideate |
| **Verweis auf vorhandenen Skill** | ein Blickwinkel-Skill deckt die Methode schon ab | Define verweist auf leno-core-function |
| **Neuer Phasen-Skill** | eigener Aufruf, eigenes Ergebnis, eigene Übergabe | leno-discover |
| **Prinzip oder Leitbild** | gilt immer, nicht nur in einer Phase | Responsibility before Scale, Good Design |
| **Determinismus in `leno`** | ein Ergebnis soll prüfbar oder ableitbar sein | Objekttyp Erkundung, `leno phase` |

Ein eigener Skill nur für eine Methode ist die Ausnahme: Methoden sind Werkzeuge einer Phase, keine eigenen Prompts.

### 3. Ablegen
- **Methode:** Eintrag in `methods.md` im vorhandenen Aufbau (wozu, wann, wie, Quelle); im Phasen-Skill nur verlinken, falls sie die Auswahl ändert. Quelle immer angeben (Evidence before Trust).
- **Prinzip:** nur in der Haltung von [leno-guide](../../../leno-guide/skills/leno-guide/SKILL.md); danach in jedem Phasen-Skill eine Zeile in der Prinzipien-Tabelle ergänzen, wie die Phase es umsetzt – ohne den Text des Prinzips zu kopieren.
- **Neuer Phasen-Skill:** Ordner `leno-guide/skills/leno-<name>/`, Ordnername = `name` im Frontmatter, Gliederung wie die vorhandenen Phasen-Skills (Zweck, Einordnen/Wiedereinstieg, Prinzipien-Tabelle, Methoden, Determinismen, Ergebnis, Grenzen, Übergabe); Zeile in der Blickwinkel-Tabelle von leno-guide; Ablauf in `leno-guide/workflows/`, danach in `cli` `go generate ./...`.
- **Neues Ergebnis (Datei):** zuerst klären, ob ein vorhandener Ort reicht ([session-start.md](../../../leno-guide/skills/leno-guide/references/session-start.md)). Braucht es einen neuen Ort, wird er ein Objekttyp: Skill [add-object-type](../add-object-type/SKILL.md), Entscheidung als ADR.
- **Befehle** nennen Skills nur mit Namen und verlinken auf leno-cli; beschrieben werden sie nur dort (ein Test prüft das).

### 4. Iterierbar halten
Jede Phase und jede Methode, die ein Ergebnis erzeugt, muss erneut aufrufbar sein: mit Kennung ergänzen statt neu anlegen, Übergabe weiter / zurück / stop durch den Menschen, Phase abgeleitet statt gespeichert (`leno phase`).

### 5. Umsetzen und prüfen
Wie jede Änderung: Intent (Skill [leno-intent](../../../leno-guide/skills/leno-intent/SKILL.md)), bei neuem Verhalten Feature mit Akzeptanzkriterien, bei einer Entscheidung mit Alternativen ein ADR. Umsetzung, Review und Doku über Subagenten. Danach die Prüfungen aus [AGENTS.md](../../../AGENTS.md), mindestens die Tests in `leno-guide/tests` (Frontmatter, Links, Befehle nur in leno-cli, Blickwinkel vorhanden). Eintragen, Version, Changelog und Checkliste MUST / SHOULD / COULD: Skill [add-skill](../add-skill/SKILL.md).

## Warnsignale
- Eine Methode steht an zwei Orten oder ein Phasen-Skill erklärt, was ein Blickwinkel-Skill schon sagt.
- Ein Prinzip wird außerhalb von leno-guide ausformuliert.
- Ein neues Ergebnis ohne festen Ort oder ein gespeicherter Stand, der sich ableiten ließe.
- Eine Methode ohne Quelle oder ohne Angabe, wann sie passt.
- Eine Methode wird zum eigenen Prompt, obwohl sie nur ein Werkzeug einer Phase ist.

## Verwandte Skills

- [add-skill](../add-skill/SKILL.md): den Skill eintragen und die Checkliste nachziehen
- [add-object-type](../add-object-type/SKILL.md): das Ergebnis der Methode soll in der Projektübersicht sichtbar werden
- [leno-guide](../../../leno-guide/skills/leno-guide/SKILL.md): die sieben Prinzipien, nach denen gerahmt wird
