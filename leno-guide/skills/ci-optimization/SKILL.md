---
name: ci-optimization
description: CI/CD-Pipelines prüfen, beschleunigen und günstiger machen, geschrieben für GitHub Actions, gültig für jede CI und Sprache; Verweis auf den Skill von Robin-Manuel Thiel. Verwenden, wenn CI schneller oder billiger werden soll, Pipelines langsam, wackelig oder teuer sind, Dockerfiles oder Container-Builds für CI optimiert werden sollen, Runnern Platte, Speicher oder CPU ausgehen, Testläufe zu lange dauern oder Workflow-YAML auf Effizienz zu prüfen ist, auch ohne das Wort „optimieren“.
---

# CI optimieren (Verweis)

Dieser Skill hat keine eigenen Anweisungen. Er verweist auf den Skill `ci-optimization` aus [robinmanuelthiel/agent-skills](https://github.com/robinmanuelthiel/agent-skills) von Robin-Manuel Thiel (MIT-Lizenz), festgehalten auf einem geprüften Stand. Wie Verweis-Skills geladen, geprüft und aktualisiert werden: `../leno-guide/references/external-skills.md`.

**Worum es geht:** Baseline messen, unnötige Arbeit streichen, Caches, die wirklich treffen, betroffene Tests auswählen und aufteilen, schnellere Werkzeuge, passende Runner, Gewinn mit Vorher-nachher-Zahlen belegen. Pflichtprüfungen werden dabei nicht optional.

## Vorgehen

1. Anweisungen vom festgehaltenen Stand laden und befolgen (englisch): https://raw.githubusercontent.com/robinmanuelthiel/agent-skills/54c1c2bffb56617e16fbbd408107e35957c0d48c/skills/ci-optimization/SKILL.md
2. Dateien, die der Skill nennt, erst bei Bedarf laden, relativ zu https://raw.githubusercontent.com/robinmanuelthiel/agent-skills/54c1c2bffb56617e16fbbd408107e35957c0d48c/skills/ci-optimization/ – dort liegen Referenzen zu GitHub Actions, Docker, Tests, Werkzeugketten und Laufhistorie sowie ein optionales Skript, das die Laufhistorie mit `gh` sammelt.
3. Das Sammelskript liegt nicht in diesem Plugin. Vor dem Ausführen vom festgehaltenen Stand in einen eigenen, leeren Ordner laden, lesen und erst dann mit `python3 -I` starten; die Person vorher fragen.
4. Ohne Netz oder bei häufiger Nutzung: die Person fragen, ob sie Robins Plugin direkt installieren will (Wege im README des Upstream-Repos). Dann diesen Verweis nicht zusätzlich nutzen, sonst gibt es den Skill doppelt.

**Voraussetzungen:** Für das optionale Sammelskript Python ab 3.9 und ein angemeldetes `gh`.

## Verwandte Skills

- [setup-agent-environment](../setup-agent-environment/SKILL.md): dieselben Werkzeuge und Caches für einen Cloud-Agenten einrichten
- [healthz-live-commit](../healthz-live-commit/SKILL.md): nach dem Deploy sehen, welcher Commit läuft

## Quellen

- Skill: https://github.com/robinmanuelthiel/agent-skills/tree/54c1c2bffb56617e16fbbd408107e35957c0d48c/skills/ci-optimization
- Lizenz: https://github.com/robinmanuelthiel/agent-skills/blob/54c1c2bffb56617e16fbbd408107e35957c0d48c/LICENSE

Geprüft am 2026-12-17 (Commit `54c1c2b`).
