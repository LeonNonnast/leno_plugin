---
title: Release
description: Den Entwicklungsstand als Release auf den Basis-Branch bringen. Der einzige Ablauf, der dorthin führt.
order: 10
implements: true
fields:
  - name: version
    label: Version (optional)
    kind: line
skills: [leno-intent, leno-cli]
objects: [AGENTS.md]
---
Bereite ein Release vor und führe es aus. Version: {{version}} („–“ heißt: schlage eine Version vor und frag nach).

1. Prüfe, dass alle Intents des Releases auf `done` oder `review` stehen und die Tests grün sind.
2. Fasse die Änderungen für Menschen verständlich zusammen.
3. Führe den Abschluss unten aus und nenne Version, Tag und was neu installiert werden muss.
