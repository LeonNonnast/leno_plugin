---
title: Ausliefern und aufräumen
description: Einen fertigen Intent zusammenführen und danach Worktrees und Branches aufräumen.
order: 7
implements: true
fields:
  - name: intent
    label: Intent (einer oder mehrere)
    kind: intent
    required: true
    multiple: true
  - name: branch
    label: Gemeinsamer Branch für mehrere Intents (optional)
    kind: branch
skills: [leno-intent, leno-cli]
objects: [AGENTS.md]
---
Liefere {{intent}} aus und räume danach auf.

1. Stelle sicher, dass alle Tasks erledigt sind und der Intent auf `review` steht.
2. Führe den Abschluss unten aus.
3. Räume danach auf: erledigte Worktrees und Branches (`leno worktrees`) entfernst du erst nach Rückfrage.
