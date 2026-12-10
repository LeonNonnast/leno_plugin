---
title: Review
description: Einen Intent prüfen lassen, ohne selbst zu korrigieren.
order: 6
implements: false
fields:
  - name: intent
    label: Intent
    kind: intent
    required: true
  - name: execution
    label: Ausführung
    kind: execution
    default: subagents
skills: [leno-intent, leno-cli]
objects: [AGENTS.md]
---
Prüfe {{intent}} als Reviewer, der nicht an der Umsetzung beteiligt war.

1. Vergleiche den Stand seines Branches mit dem Intent, dem Feature und dessen Akzeptanzkriterien.
2. Führe die Prüfbefehle aus AGENTS.md aus.
3. Melde Befunde nach Schwere geordnet mit Datei und Zeile; korrigiere nichts selbst.

{{execution}}
