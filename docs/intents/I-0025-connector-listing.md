---
id: I-0025
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Technischer Skill: Connector im Claude-Verzeichnis einreichen'
status: review          # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Skill claude-connector-listing mit Review-Kriterien und Vorlage für das Einreichungsdokument; Test kennt den Skill
    duties: [test]
    covers: []
    status: done
  - id: T2
    title: Skript check_listing.py prüft ein ausgefülltes Einreichungsdokument (Längen, Pflichtfelder, Kategorien, drei Beispiel-Prompts, https, Geheimnisse); Tests mit Vorlage und Beispiel
    duties: [test]
    covers: []
    status: done
  - id: T3
    title: Skill eintragen (Skill leno-guide, README des Plugins, AGENTS.md), Version 0.10.0 in beiden Manifesten, Changelog
    duties: [changelog]
    covers: []
    status: done
  - id: T4
    title: Review gegen die offiziellen Seiten – Aussagen ohne Beleg korrigiert (Rollen, Datenschutz, Änderungen nach Veröffentlichung, Beispiel-Prompts), check_listing.py prüft Autolinks wie Links und übergeht einfache HTML-Tags
    duties: [test]
    covers: []
    status: done
---

## Bezug und Änderung
Kleine Änderung ohne Feature, Vorbild [I-0024](I-0024-agent-skills.md). Leon (2026-12-16) wünscht einen technischen Skill, der hilft, einen eigenen Remote-MCP-Server als Connector im Claude-Verzeichnis einzureichen, und ein Markdown-Dokument mit allen Angaben für die Einreichung (OAuth, One-Liner, Beschreibung, Kategorie, Links zu Doku und Datenschutz, Logo, drei Beispiel-Prompts mit Name und Prompt).

Schnitt: `SKILL.md` hält nur Ablauf und Grenzen; `references/review-criteria.md` die Checkliste, `references/connector-listing-template.md` die Vorlage, die im Repo des Servers als `docs/connector-listing.md` ausgefüllt wird; `scripts/check_listing.py` prüft das Ergebnis deterministisch. Felder stehen als `**Feld:** Wert` bzw. in Tabellen, damit das Skript sie lesen kann. Inhalt nur allgemein, keine Kunden oder Arbeitgeberprojekte. Fakten am 2026-12-16 an den offiziellen Seiten unter claude.com/docs geprüft; der Skill nennt sie unter „Quellen“. Was dort nicht steht (Werte der Kategorien, Icon-Vorgaben fürs Listing, Format der Beispiel-Prompts), sagt der Skill offen und verweist aufs Portal.

Prüfung: `leno-guide/tests/test_skills.py` kennt den Skill; `leno-guide/tests/test_check_listing.py` prüft das Skript mit der unausgefüllten Vorlage (Fehler) und einem ausgefüllten Beispiel (ok); `leno validate`.

## Offene Arbeitsfragen
- Gehören technische Skills dauerhaft in `leno-guide` oder in ein eigenes Plugin? (aus I-0024, weiter offen)
