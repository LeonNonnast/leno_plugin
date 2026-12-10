---
name: leno-setup
description: Richtet die Leno-Prüfung (Intent → Task → Commit) in einem Git-Repository ein oder aktualisiert sie – leno.yaml, .leno/ (leno_check.py, leno_common.py), commit-msg-Hook und CI-Schritt. Verwenden bei „Leno einrichten“, „Leno-Prüfung aktivieren“, wenn der Sitzungshinweis eine fehlende oder veraltete Leno-Prüfung meldet oder die CI die Prüfung übernehmen soll.
---

# Leno-Prüfung einrichten

## Vorgehen

1. Im Repository ausführen: `python3 scripts/leno_check.py install` (Pfad relativ zu diesem Skill). Das Skript
   - kopiert sich und das gemeinsame Modul `leno_common.py` (aus `../leno-guide/scripts/`) nach `.leno/`, damit Repository und CI ohne Plugin prüfen können; beide tragen dieselbe Version,
   - legt `leno.yaml` und den Intent-Ordner an, falls sie fehlen,
   - trägt sich in den commit-msg-Hook ein; ein bestehender Hook bleibt erhalten.
2. `leno.yaml` an das Projekt anpassen. Liegen ADRs oder TRDs schon woanders, die Pfade dorthin setzen statt umzuziehen. Muster für Tests, Doku und Abhängigkeiten prüfen. Bestehende Projektvorlagen anhand der Inhaltszuordnung in `../leno-guide/references/session-start.md` prüfen; doppelte Anforderungen durch Verweise ersetzen und eigene, relevante Projektfragen erhalten.
3. In ein laufendes Projekt mit `mode: warn` einsteigen und nach den ersten Intents auf `strict` stellen.
4. Nur bei eigenständigem Informationsbedarf fehlende Grundlagen anbieten: `CONCEPT.md` (Vorlage im Blickwinkel `leno-problem-value`) und eine `CHANGELOG.md` (Vorlage im Blickwinkel `leno-usage-onboarding`). Neue Dateien mit `../leno-guide/scripts/create.py concept` bzw. `../leno-guide/scripts/create.py changelog` anlegen, nicht durch Kopieren der Vorlage. Die Changelog-Vorlage folgt mit `leno-usage-onboarding`; bis dahin eine eigene Vorlage über `leno.yaml` (`files.changelog.template`) angeben.
5. CI-Schritt ergänzen (unten).
6. Prüfen: `python3 .leno/leno_check.py status` und ein Test-Commit auf einem Intent-Branch.

`leno.yaml`, `.leno/` (beide Dateien) und der Intent-Ordner gehören ins Repository. Der Hook gilt nur lokal; jede Person führt `install` einmal aus. Ein erneutes `install` aktualisiert beide Dateien und ist gefahrlos wiederholbar.

## CI

Die CI prüft jeden Commit des Pull Requests erneut, auch wenn lokal `--no-verify` genutzt wurde. Voraussetzung ist die vollständige Historie.

GitHub Actions:

```yaml
- uses: actions/checkout@v4
  with:
    fetch-depth: 0
- run: python3 .leno/leno_check.py range "origin/${{ github.base_ref }}" HEAD --branch "${{ github.head_ref }}"
```

Azure Pipelines:

```yaml
- checkout: self
  fetchDepth: 0
- script: python3 .leno/leno_check.py range "origin/$(System.PullRequest.TargetBranchName)" HEAD
```

## Weitere Befehle

| Befehl | Zweck |
|---|---|
| `next-id` | nächste freie Intent-ID über alle lokalen und entfernten Branches |
| `status [--json]` | Übersicht der Intents; JSON etwa für Taskflow |
| `range <basis> <kopf>` | alle Commits eines Bereichs prüfen |
| `version` | gemeinsame Version von `leno_check.py` und `leno_common.py` |

Arbeitsweise und Regeln: Skill `leno-intent`.

Dateivorlagen, Vorlagenwerte und Ablageorte lassen sich ebenfalls in `leno.yaml` überschreiben: `../leno-guide/references/file-tools.md`. Die Einführung am SessionStart wird unabhängig von der Einrichtung der Commit-Prüfung übergeben.
