# Vorlage: Architektur-Skill

Vorlage zum Skill [docs-as-skills](../SKILL.md). Kopieren nach `.agents/skills/<name>/SKILL.md` im Ziel-Repo, Platzhalter in spitzen Klammern ersetzen, nicht zutreffende Rezepte streichen. Pfade im echten Skill als relative Markdown-Links schreiben (hier in Backticks, weil die Dateien nur im Ziel-Repo existieren).

```markdown
---
name: <name, gleich dem Ordnernamen>
description: <Was der Skill beschreibt> – <Muster und Grenze in einem Halbsatz>. Verwenden bei „<Auslöser 1>“, „<Auslöser 2>“, „<typische Fehlermeldung>“, oder wenn <Anlass>.
---

# <Thema>

## Entscheidung

<Was gilt, in zwei bis vier Sätzen: Muster (z. B. Adapter-Interface mit Registry), Grenze (wer kennt wen), Regel (was nie passieren darf).>

## Warum

Mit ADR: <ein Satz> Abwägung: <Link auf ADR-xxxx>. Ohne ADR: <Grund in einem Absatz>. Fachliche Regeln: <Link auf F-xxxx>.

## Schnittstellen und Verantwortlichkeiten

| Baustein | Datei und Symbol | Zuständig für | Nicht zuständig für |
| --- | --- | --- | --- |
| Port | `<pfad/zum/port>` – `<Interface>` | Vertrag, den jeder Adapter erfüllt | Transport, Konfiguration |
| Registry | `<pfad/zur/registry>` – `<registerX>` | Adapter nach Schlüssel finden | Fachlogik |
| Adapter | `<pfad/zu/adapters/>` | einen Anbieter anbinden | andere Anbieter kennen |
| Verdrahtung | `<pfad/zum/start>` | Adapter beim Start registrieren, Konfiguration lesen | – |

Abhängigkeiten zeigen von außen nach innen: <Rand> → <Kern>; der Kern importiert keinen Adapter.

## Erweitern

### <Neuen Anbieter hinzufügen>

1. Datei `<pfad/zu/adapters/<anbieter>>` anlegen, `<Interface>` umsetzen; Vorbild: `<vorhandener Adapter>`.
2. In `<pfad/zur/registry oder zum start>` registrieren.
3. Konfiguration: `<UMGEBUNGSVARIABLE>` in `<.env.example o. ä.>` ergänzen.
4. Test `<pfad/zum/test>` nach Vorbild `<vorhandener Test>`; prüft mindestens <Verhalten>.
5. Prüfen: `<Testbefehl>`.
6. Diesen Skill ergänzen, falls sich Schnittstelle oder Regel geändert hat.

### <Weiterer Erweiterungsfall, z. B. neue Route oder neues Panel>

<Gleiches Schema: Dateien, Eintrag, Test, Prüfung.>

## Fehlersuche

| Symptom | Wahrscheinliche Ursache | Prüfung |
| --- | --- | --- |
| <Fehlermeldung oder Verhalten> | <Ursache> | <Befehl, Log-Stelle oder Test> |
| Neuer Adapter wird nicht gefunden | nicht in der Registry eingetragen | `<Registry-Datei>` und Start-Log |

## Offene Fragen

- <Frage> (offen, <Datum oder Verweis>)

## Verwandte Skills

- <Link auf `../<name>/SKILL.md`>: <wann man dorthin geht, ein Halbsatz>
- <Skill an anderer Stelle im Repo, relativer Link auf seine `SKILL.md`>: <wann>
- <Skill außerhalb des Repos: URL, oder Name und Plugin als Text>: <wann>

## Belege

- Tests: `<pfad/zu/tests>`
- Entscheidung: <ADR-Link>; Feature: <Feature-Link>
- Externe Doku: <URL>
```

## Eintrag in AGENTS.md

Ein Satz je Skill, der Name als relativer Link auf `.agents/skills/<name>/SKILL.md`:

```text
Der Skill <name, verlinkt> beschreibt <Thema in einem Halbsatz, mit dem wichtigsten Erweiterungsfall>.
```
