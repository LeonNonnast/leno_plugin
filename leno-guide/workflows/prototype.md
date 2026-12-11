---
title: Phase Prototype – kleinsten Stand bauen
description: Den kleinsten Stand eines Features in einem Intent mit Tasks umsetzen, an dem man den Nutzen sieht und lernt.
order: 14
implements: true
fields:
  - name: feature
    label: Feature (neuer Intent dazu)
    kind: feature
  - name: intent
    label: Offener Intent fortsetzen
    kind: intent
  - name: execution
    label: Ausführung
    kind: execution
    default: subagents
skills: [leno-prototype, leno-intent, leno-cli]
objects: [AGENTS.md]
---
Arbeite in der Phase Prototype nach dem Skill leno-prototype. Feature: {{feature}}. Intent: {{intent}} („–“ bei beiden heißt: frag mich, welches Vorhaben).

{{execution}}
