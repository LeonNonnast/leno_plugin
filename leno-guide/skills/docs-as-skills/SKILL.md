---
name: docs-as-skills
description: Technischer Skill – Architektur, Abstraktionen und Erweiterungspunkte eines Repos als Skills dokumentieren (Doku als Skill), damit spätere Kolleg:innen und Agenten den Code warten, Fehler suchen und erweitern können. Je Thema ein Skill unter .agents/skills/<name>/SKILL.md mit fester Gliederung (Entscheidung, Warum, Schnittstellen und Verantwortlichkeiten, Erweitern als Rezept mit Dateien und Test, Fehlersuche, offene Fragen, verwandte Skills, Belege), Pflege im selben Commit wie der Code, Verweise statt Code-Kopien, Abgrenzung zu Feature und ADR, Eintrag in AGENTS.md; mit Vorlage, auch für Guides, die mehrere Skills zu einem Thema sammeln. Verwenden bei „Doku als Skill“, „DocsAsSkill“, „Architektur dokumentieren“, „Erweiterungspunkte dokumentieren“, „wie erweitere ich X“, „neuen Adapter/Anbieter hinzufügen“, „Skill fürs Repo anlegen“, „AGENTS.md pflegen“, „Guide anlegen“, „Sammlung von Skills“, „Onboarding für Agenten“, oder wenn nach einem Refactoring niemand weiß, wo man etwas ergänzt.
---

# Architektur als Skills dokumentieren

## Wann

- Ein Repo hat Abstraktionen, Adapter, Registries oder Schichten, die man kennen muss, um es sicher zu ändern.
- Nach einem Refactoring ([clean-code](../clean-code/SKILL.md)) sind neue Modulgrenzen oder Erweiterungspunkte entstanden.
- Agenten oder neue Kolleg:innen sollen eine Erweiterung („neuer Anbieter“, „neue Route“, „neues Panel“) ohne Rückfrage richtig umsetzen.
- Nicht für fachliche Anforderungen (die stehen im Feature) und nicht für die Abwägung einer Entscheidung (die steht im ADR); der Skill verlinkt beide.

## Grundsatz: Der Skill ist die Bedienungsanleitung des Codes

Ein Architektur-Skill beantwortet die Fragen, die jemand vor einer Änderung stellt: Was gilt hier? Warum? Wo sind die Grenzen? Wie erweitere ich es, und woran sehe ich, dass es geklappt hat? Wenn es schiefgeht: woran liegt es? Er liegt im Repo neben dem Code, wird mit ihm geändert und ist für Menschen wie Agenten im Format `SKILL.md` lesbar. Damit wird Doku Teil der Änderung, nicht eine Aufgabe danach.

## Regeln

### Ablage und Auffindbarkeit

- **Ein Skill je Thema** unter `.agents/skills/<name>/SKILL.md`; Ordnername gleich `name` im Frontmatter, kurz, englisch, in Kleinbuchstaben mit Bindestrichen (z. B. `provider-adapters`, `http-routes`, `persistence`).
- **`description` mit Auslösern:** was der Skill beschreibt und wann er gilt, in den Worten derer, die ihn brauchen („neuen Anbieter anbinden“, „Webhook kommt nicht an“). Nur über die `description` findet ein Agent den Skill.
- **AGENTS.md verlinkt jeden Skill mit einem Satz** (bzw. `CLAUDE.md`, wenn das Repo nur diese hat). Ein Skill ohne Eintrag gilt als nicht vorhanden. Claude Code liest `AGENTS.md` nur, wenn es keine `CLAUDE.md` gibt; hat das Repo beide, bindet `CLAUDE.md` sie mit `@AGENTS.md` ein.
- **Für Claude Code und Codex lesbar:** reines `SKILL.md`-Format ohne werkzeugspezifische Variablen. Codex liest Repo-Skills aus `.agents/skills`, Claude Code nur aus `.claude/skills`; wird das Repo mit Claude Code bearbeitet, ist `.claude/skills` deshalb ein Symlink auf `.agents/skills`.
- **Schnitt nach Erweiterungspunkt, nicht nach Ordner:** ein Skill für „Anbieter-Adapter“ statt einer für `src/lib`. Zu einem Thema gehört, was man gemeinsam verstehen muss, um es zu ändern.
- **Guide für eine Sammlung.** Braucht ein Vorhaben mindestens drei Skills aus verschiedenen Ordnern in einer bestimmten Reihenfolge, entsteht ein Skill `guide-<thema>` nach der [Vorlage für Guides](references/guide-template.md). Er ordnet und verlinkt, wiederholt keine Regeln und steht wie jeder Skill in AGENTS.md.

### Gliederung

Ein Architektur-Skill folgt dieser Gliederung (Vorlage: [template.md](references/template.md)); ein Abschnitt entfällt nur, wenn er nichts zu sagen hat, etwa „Erweitern“ bei einer reinen Regel ohne Erweiterungspunkt:

| Abschnitt | Inhalt |
| --- | --- |
| Entscheidung | Was gilt, in wenigen Sätzen: Muster, Grenze, Regel. |
| Warum | Gibt es ein ADR: ein Satz und der Link. Gibt es keins, steht der Grund hier in einem Absatz; dann ist der Skill der eine Ort dafür. |
| Schnittstellen und Verantwortlichkeiten | Je Baustein Datei und Symbol als Link, wofür er zuständig ist und was er nicht tut; Richtung der Abhängigkeiten. |
| Erweitern | Rezept Schritt für Schritt je Erweiterungsfall („neuen Anbieter hinzufügen“): welche Dateien, welcher Eintrag in Registry oder Konfiguration, welcher Test, wie man es prüft. |
| Fehlersuche | Tabelle Symptom → wahrscheinliche Ursache → Prüfung (Befehl, Log, Test). |
| Offene Fragen | als „(offen)“ gekennzeichnet, mit Datum oder Verweis; Abschnitt entfällt, wenn es keine gibt. |
| Verwandte Skills | Ein bis fünf Skills, zu denen man von hier aus geht, je mit Link und einem Halbsatz, wann: im selben Ordner `../<name>/SKILL.md`, an anderer Stelle im Repo ein relativer Link, außerhalb eine URL oder Name und Plugin als Text, z. B. `name` (Plugin x). |
| Belege | Tests, die das Verhalten absichern, und Quellen (ADR, Feature, externe Doku). |

### Pflege

- **Im selben Commit wie der Code.** Ändert sich eine Schnittstelle, ein Erweiterungspunkt oder eine Regel, wird der Skill in demselben Commit oder Task nachgezogen. Ein Review lehnt eine solche Änderung ohne Skill-Update ab.
- **Eine Information, ein Ort.** Fachliche Regeln stehen im Feature, Entscheidungsgründe im ADR (sofern es eines gibt), die Befehlsreferenz in der Doku des Werkzeugs; der Skill verlinkt sie und wiederholt sie nicht. Prüf- und Testbefehle des Repos gehören ins Rezept.
- **Verweise statt Code-Kopien.** Datei als relativen Link und Symbol nennen (etwa `server/providers/registry.ts`, `registerProvider`), keinen Code einfügen, der veraltet. Ein kurzes Beispiel nur, wenn es eine Form zeigt, die kein Symbol trägt (etwa ein Konfigurationsschnipsel), und dann mit Verweis auf die Datei, aus der es stammt.
- **Jedes Rezept hat einen Test.** Ein Erweiterungsrezept nennt den Test, der die neue Variante prüft, oder die Vorlage dafür. Ohne Test ist das Rezept unvollständig; ein Review lehnt es ab.
- **Offenes kennzeichnen.** Was nicht entschieden oder nicht geprüft ist, steht als offene Frage, nicht als Tatsache.

## Ablauf

1. **Bestand aufnehmen.** Vorhandene Skills, AGENTS.md, ADRs und Features lesen; prüfen, ob ein bestehender Skill das Thema abdeckt. Dann ergänzen statt neu anlegen.
2. **Erweiterungspunkte finden.** Wo kommen neue Varianten hinzu (Registries, Adapter-Interfaces, Routen, Panels, Befehle, Migrationen)? Je Punkt ein Rezept.
3. **Skill aus der Vorlage schreiben** ([template.md](references/template.md)): Entscheidung, Warum, Schnittstellen mit Links auf Dateien, Rezepte, Fehlersuche, offene Fragen, verwandte Skills, Belege.
4. **Rezept nachspielen.** Die Schritte gegen den Code lesen oder an einer Attrappe durchgehen: stimmen Dateien, Symbole und Testbefehl?
5. **Eintragen:** ein Satz mit Link in AGENTS.md; für Claude Code der Symlink `.claude/skills` → `.agents/skills`, falls er fehlt.
6. **Gegenlesen lassen** von jemandem, der den Code nicht geschrieben hat: Findet die Person mit dem Skill allein die richtige Stelle?

## Warnsignale

- Der Skill nennt Dateien oder Symbole, die es nicht mehr gibt.
- Ein Erweiterungsrezept ohne Test oder ohne Prüfung.
- Der Skill wiederholt Akzeptanzkriterien aus dem Feature oder die Abwägung aus dem ADR, statt zu verlinken.
- Codeblöcke, die aus dem Quelltext kopiert sind und von ihm abweichen.
- Ein Skill je Ordner statt je Thema; oder ein Skill, der „alles zur Architektur“ enthält.
- AGENTS.md nennt einen Skill nicht, oder nennt einen, den es nicht gibt.
- Eine Codeänderung an einer Schnittstelle ohne Änderung am zugehörigen Skill.

## Grenzen

- Der Skill ersetzt weder ADR noch Feature, sondern führt zu ihnen.
- Prüfen lässt sich vieles nur von Hand. Wo es geht, prüft ein Test, dass genannte Dateien existieren und jeder Skill in AGENTS.md steht (offen: allgemeines Prüfskript).

## Verwandte Skills

- [clean-code](../clean-code/SKILL.md): erst umbauen, dann die neuen Grenzen dokumentieren
- [component-spec](../component-spec/SKILL.md): UI-Komponenten statt Architektur beschreiben
- [leno-core-function](../leno-core-function/SKILL.md): fachliche Anforderungen als Feature
- [leno-ideate](../leno-ideate/SKILL.md): Entscheidungen als ADR vorlegen

## Quellen

Geprüft am 2026-12-19.

- Agent Skills, Spezifikation des Formats (`SKILL.md`, Pflichtfelder `name` gleich Ordnername und `description`): <https://agentskills.io/specification>
- Claude Code, Skills (Projekt-Skills unter `.claude/skills/<name>/SKILL.md`): <https://code.claude.com/docs/en/skills>
- Claude Code, Memory (`AGENTS.md` nur ohne `CLAUDE.md`, sonst `@AGENTS.md` in `CLAUDE.md`): <https://code.claude.com/docs/en/memory>
- Codex, Skills (Repo-Skills unter `.agents/skills` vom Arbeitsverzeichnis bis zur Wurzel des Repos): <https://learn.chatgpt.com/docs/build-skills>
- AGENTS.md, Anweisungsdatei für Coding-Agenten: <https://agents.md/>
- Write the Docs, Docs as Code (Doku mit denselben Werkzeugen wie Code, Review und Tests): <https://www.writethedocs.org/guide/docs-as-code/>
- Michael Nygard, Documenting Architecture Decisions (ADR): <https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions>
- Diátaxis (vier Arten von Doku): „Erweitern“ entspricht einem How-to, „Schnittstellen“ der Referenz, „Warum“ der Erklärung; Tutorials gehören nicht in den Skill: <https://diataxis.fr/>
