---
id: I-0026
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Technischer Skill: MCP-Server an Alexa+ anbinden'
status: done            # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Skill alexa-plus-mcp aus dem persönlichen Skill übernehmen – allgemein gehalten, Erkenntnisse eingearbeitet, Vorlage addon.json; Test kennt den Skill
    duties: [test]
    covers: []
    status: done
  - id: T2
    title: Skripte nur mit Standardbibliothek – validate_addon.py ohne Pillow, check_mcp_server.py statt Shell-Skript; Tests mit Vorlage, gültigem Beispiel, kaputtem Beispiel und einem lokalen Testserver
    duties: [test]
    covers: []
    status: done
  - id: T3
    title: Querverweise zwischen alexa-plus-mcp und claude-connector-listing; Skill eintragen (Skill leno-guide, README des Plugins, AGENTS.md), Version 0.11.0 in beiden Manifesten, Changelog
    duties: [changelog]
    covers: []
    status: done
  - id: T4
    title: Review – Fakten gegen die Amazon-Seiten (MCP-Add-on, Zertifizierung, Policy- und Functional Requirements), Anforderungen der Zertifizierung ergänzen, Skripte robuster (Issuer mit Pfad, unerwartete Typen, Bild-URLs ohne Endung)
    duties: [test]
    covers: []
    status: done
---

## Bezug und Änderung
Kleine Änderung ohne Feature, Vorbild [I-0024](I-0024-agent-skills.md) und [I-0025](I-0025-connector-listing.md). Leon (2026-12-16) wünscht, dass sein persönlicher Skill `alexa-plus-mcp` (eigener Remote-MCP-Server als Add-on an Alexa+) als technischer Skill ins Plugin `leno-guide` kommt. Das Original bleibt unverändert, wo es liegt.

Umbau:
- **Allgemein statt persönlich:** Verweise auf persönliche Skills, die globale Agentenanweisung des Nutzers und ein älteres Plugin entfallen; Pfade sind relativ zum Skill-Ordner, ohne Claude-spezifische Variablen.
- **Schnitt wie bei `claude-connector-listing`:** `SKILL.md` hält Ablauf, Regeln und Grenzen; `references/server-requirements.md` die Checkliste für den Server samt Konflikt mit anderen Clients, `references/addon-json.md` Felder und Limits, `references/addon.template.json` die Vorlage.
- **Skripte nur mit Standardbibliothek:** Das Shell-Skript brauchte `curl` und `jq` und lief unter Windows nicht; es wird `scripts/check_mcp_server.py` mit `urllib`. `validate_addon.py` brauchte für `--fetch` Pillow; die Bildmaße liest es jetzt selbst aus den Köpfen von PNG, JPEG und WebP.
- **Selbstlernen ohne `LEARNINGS.md`:** Im installierten Plugin liegt der Skill im Plugin-Cache und wird bei jedem Update überschrieben; eine Datei, in die der Agent schreibt, ginge verloren und würde Erkenntnisse aus einem Projekt in den Cache mischen. Deshalb: Die verifizierten Erkenntnisse des Originals stehen jetzt mit Datum und Quelle in Skill und Referenzen; was die Doku offenlässt, steht als eigener Abschnitt. Neue Erkenntnisse hält der Agent getrennt fest – Projektbezogenes (Add-on-ID, Entscheidungen, Stand) im Repo des Servers in `docs/alexa-addon.md`, Allgemeines über Alexa+ in der Abschlussmeldung als Vorschlag für den Skill, mit Datum, Quelle und „geprüft“ bzw. „Vermutung“. Wie bei Behinderungen durch Leno landet so nichts aus dem Projekt im Plugin, und der Mensch entscheidet, was ins Plugin kommt. Den Eingang (`leno note add`) nutzt der Skill dafür nicht: Ein Bezug auf einen technischen Skill landet heute im Eingang des aktuellen Projekts, nicht im Marketplace-Repo (offene Frage unten).
- **Fakten geprüft** am 2026-12-16 an den offiziellen Amazon-Seiten (QuickStart, Entwicklungsumgebung, CLI-Referenz, Coding-Assistant); dabei beantwortet: Installation der CLI über CodeArtifact, die offiziellen Agent Skills, Subcommands von `catalog` und `metrics`, `alexa-ai test --test-suite`, Client Secret als Umgebungsvariable. Der Skill nennt sie unter „Quellen“.

Prüfung: `leno-guide/tests/test_skills.py` kennt den Skill; `leno-guide/tests/test_alexa_plus_mcp.py` prüft `validate_addon.py` (Vorlage ok mit Warnungen, ausgefülltes Beispiel ok ohne Warnungen, kaputte Beispiele mit Fehlern, Bildmaße aus PNG/JPEG/WebP) und `check_mcp_server.py` gegen einen lokalen Testserver; `leno validate`.

## Offene Arbeitsfragen
- `leno note add` erkennt nur Skills `leno-…` als Feedback zum Plugin; Hinweise zu technischen Skills landen im Eingang des aktuellen Repos. Sollen technische Skills dazugehören?
- Gehören technische Skills dauerhaft in `leno-guide` oder in ein eigenes Plugin? (aus I-0024, weiter offen)
