---
title: Phase Test – gegen die Kriterien prüfen
description: Den gebauten Stand gegen die Akzeptanzkriterien und mit Menschen prüfen, ohne nachzubessern.
order: 15
implements: false
fields:
  - name: intent
    label: Intent
    kind: intent
  - name: feature
    label: Feature
    kind: feature
skills: [leno-test, leno-cli]
objects: [AGENTS.md]
---
Arbeite in der Phase Test nach dem Skill leno-test. Intent: {{intent}}. Feature: {{feature}} („–“ bei beiden heißt: frag mich, welches Vorhaben).
