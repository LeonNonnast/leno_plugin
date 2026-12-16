---
id: I-0028
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Technischer Skill: öffentliche Seiten für MCP-Server (Doku, Datenschutz, Nutzungsbedingungen, Support)'
status: review          # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Skill mcp-public-docs mit Matrix der Anforderungen je Plattform (Claude, ChatGPT, Alexa+) und Vorlagen für Doku-Seite, Datenschutzerklärung, Nutzungsbedingungen und Support-Seite, Prüfskript check_public_docs.py nur mit Standardbibliothek (offene Platzhalter, Pflichtabschnitte je Plattform); Test kennt den Skill
    duties: [test]
    covers: []
    status: done
  - id: T2
    title: Tests für check_public_docs.py mit Vorlagen, ausgefülltem Beispiel und Lücken je Plattform
    duties: [test]
    covers: []
    status: done
  - id: T3
    title: Querverweise aus claude-connector-listing und alexa-plus-mcp; Skill eintragen (Skill leno-guide, README des Plugins, AGENTS.md), Version 0.13.0 in beiden Manifesten, Changelog
    duties: [changelog]
    covers: []
    status: done
  - id: T4
    title: Review – Fakten gegen die Seiten von OpenAI, Anthropic und Amazon (Claude-Inhalte der Datenschutzerklärung als abgeleitet markiert, unbelegte Alexa-Aussage zur Store-Beschreibung korrigiert), Vorgabesätze der Vorlagen als Zusagen gekennzeichnet, Skript robuster (Codeblöcke, Überschriften-Varianten, BOM, kleingeschriebene Platzhalter)
    duties: [test]
    covers: []
    status: done
---

## Bezug und Änderung
Kleine Änderung ohne Feature, Vorbild [I-0025](I-0025-connector-listing.md) und [I-0026](I-0026-alexa-skill.md). Leon (2026-12-16) fragt, welche Anforderungen Alexa+, Claude und ChatGPT an die Doku eines eigenen MCP-Servers stellen, und wünscht dazu einen Skill. Gemeint sind die öffentlichen Seiten, die ein Eintrag in den drei Verzeichnissen braucht: Doku-Seite, Datenschutzerklärung, Nutzungsbedingungen, Support-Seite, Website des Herausgebers.

Schnitt:
- **Eine Information, ein Ort:** Claude und Alexa+ haben schon geprüfte Referenzen in [claude-connector-listing](../../leno-guide/skills/claude-connector-listing/references/review-criteria.md) und [alexa-plus-mcp](../../leno-guide/skills/alexa-plus-mcp/references/certification.md). Der neue Skill verlinkt sie und nennt daraus nur, was die öffentlichen Seiten betrifft. Für ChatGPT gibt es keinen Skill; die Anforderungen stehen hier vollständig, soweit sie die Seiten und die Felder mit Links betreffen.
- **Vorlagen für die Schnittmenge:** Je Seite eine Vorlage, die alle drei Plattformen zugleich erfüllt; Pflichtabschnitte als feste Überschriften, damit ein Skript sie findet.
- **Sprache der Vorlagen:** Seitentext englisch, Kommentare für den Agenten deutsch (HTML-Kommentare, unsichtbar auf der fertigen Seite). Begründung: Die drei Verzeichnisse und ihre Prüfer arbeiten englisch, Alexa+ verlangt Inhalte in der Sprache des Locale (meist `en-US`), ChatGPT und Claude listen weltweit. Eine deutsche Fassung ist eine Übersetzung derselben Abschnitte; die Überschriften erkennt das Skript dann nicht, deshalb nennt der Skill den Weg (englische Überschrift beibehalten oder zweisprachig).
- **Keine Rechtsberatung:** Der Skill sammelt Fakten am Server und schreibt Entwürfe; Rechtstexte prüft ein Mensch, bei Bedarf eine Juristin oder ein Jurist. Firma, Anschrift, Fristen und Rechtsgrundlagen werden erfragt, nie erfunden.
- **Fakten geprüft** am 2026-12-16: ChatGPT an den Markdown-Fassungen der Seiten unter `developers.openai.com/plugins/…` (Plugin Guidelines, Submission, App Review, Optimize Metadata); Alexa+ an Policy und Functional Requirements; Claude an Review Criteria und Submission.

Prüfung: `leno-guide/tests/test_skills.py` kennt den Skill; `leno-guide/tests/test_check_public_docs.py` prüft das Skript (Vorlagen melden offene Platzhalter, ausgefülltes Beispiel ist ok, fehlende Pflichtabschnitte je Plattform werden gemeldet); `leno validate`.

## Offene Arbeitsfragen
- Gehören technische Skills dauerhaft in `leno-guide` oder in ein eigenes Plugin? (aus I-0024, weiter offen)
