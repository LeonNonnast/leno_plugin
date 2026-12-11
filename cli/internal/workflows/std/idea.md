---
title: Idee → Konzept, Feature oder Intent
description: Aus einer Idee ein Konzept, ein Feature oder einen Intent machen, ohne umzusetzen.
order: 3
implements: false
fields:
  - name: idea
    label: Idee
    kind: text
    required: true
  - name: target
    label: Daraus wird
    kind: choice
    step: kind
    options: [Konzept, Feature, Intent]
    default: Feature
skills: [leno-problem-value, leno-core-function, leno-intent, leno-discover, leno-cli]
objects: [CONCEPT.md]
---
Ich habe eine Idee und möchte daraus ein {{target}} machen:

{{idea}}

1. Frage zuerst nach Nutzen, Kern und kleinstem ersten Stand, bevor du etwas schreibst.
2. Prüfe mit `leno objects`, ob es schon ein passendes Konzept, Feature oder einen Intent gibt; ergänze dann dort, statt doppelt anzulegen.
3. Lege Neues nur mit `leno new` an und prüfe danach mit `leno validate`.
4. Setze nichts um; offene Fragen stehen als „(Vorschlag, offen)“ in der Datei.

Das ist der schnelle Weg für ein kleines Vorhaben; ist es größer oder noch unscharf, passen die Phasen ab Discover (Skill leno-discover).
