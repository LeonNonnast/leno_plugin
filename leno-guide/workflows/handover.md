---
title: Übergabe und Wiedereinstieg
description: Den Stand so festhalten, dass eine neue Sitzung ohne Suchen weitermacht.
order: 8
implements: false
fields:
  - name: intent
    label: Intent (optional)
    kind: intent
skills: [leno-intent, leno-cli]
objects: [AGENTS.md]
---
Bereite eine Übergabe vor, damit eine neue Sitzung ohne Suchen weitermachen kann. Schwerpunkt: {{intent}} („–“ heißt: alles, was in Arbeit ist).

1. Halte den Stand dort fest, wo er hingehört: Task-Status im Intent, offene Fragen als „(Vorschlag, offen)“ im Feature oder ADR.
2. Nenne in deiner Antwort, was erledigt ist, was als Nächstes kommt und welche Entscheidungen offen sind.
3. Committe nur diese Statusänderungen; setze nichts Neues um.
