---
title: Eingang abarbeiten
description: Ideen und Feedback aus dem Eingang übernehmen, direkt korrigieren oder verwerfen; Status und Ergebnis stehen danach im Eintrag.
order: 4
implements: true
fields:
  - name: notes
    label: Einträge
    kind: note
    multiple: true
  - name: feedback
    label: Weiteres Feedback (optional)
    kind: text
skills: [leno-guide, leno-core-function, leno-intent, leno-cli]
objects: [CONCEPT.md]
---
Arbeite den Eingang für Ideen und Feedback ab.

Einträge: {{notes}} („–“ heißt: alle neuen Einträge, siehe `leno objects --type note`)
Weiteres Feedback: {{feedback}} („–“ heißt: keins; sonst halte es zuerst als Eintrag im Eingang fest)

1. Gleiche die Einträge ab: Doppelte oder schon erledigte nennst du mir, bevor du weitermachst. Liegen Einträge unter `~/.leno/inbox/` und ist dies das Marketplace-Repo, biete an, sie in den Eingang zu übernehmen: Die Kennungen dort sind unabhängig vergeben und kollidieren hier, also lege jeden Eintrag mit `leno note add` (gleiche Art, Herkunft, Bezug und Text) neu an und lösche danach die Datei unter `~/.leno/inbox/`; nie einfach kopieren.
2. Kläre je Eintrag mit mir genau einen Weg und warte auf meine Zustimmung:
   - **Feature oder Intent anlegen:** anlegen (Skills leno-core-function bzw. leno-intent), dann im Eintrag `status: übernommen` und `result:` mit der Kennung (z. B. `F-0016`).
   - **Direkt korrigieren:** Die Korrektur wird jetzt umgesetzt, nicht nur geplant (das ist der Unterschied zu „Intent anlegen“). In einem Repo mit Leno-Prüfung bekommt auch sie einen kleinen Intent (`type: patch` bzw. `bugfix`) auf eigenem Branch, weil die Prüfung eine Intent-ID im Branch verlangt (Vorschlag, offen). Dann mit dem Abschluss unten (eigener Branch, Tests, Review, Pull Request bzw. `merge --no-ff`); im Eintrag `status: erledigt` und `result:` mit der Betreffzeile des Commits, und zwar im selben Commit wie die Korrektur (den Hash kennt der Commit selbst noch nicht).
   - **Verwerfen:** im Eintrag `status: verworfen` und als `result:` der Grund.
3. Ändere nur Einträge, denen ich zugestimmt habe; ohne Zustimmung bleibt ein Eintrag `neu`. Prüfe danach mit `leno validate`.
4. Gepusht wird nur, wenn es einen Remote gibt und ich ausdrücklich zustimme. Sonst bleibt es beim lokalen Commit bzw. `merge --no-ff`, und deine Abschlussmeldung sagt, was noch nicht gepusht ist.
5. Berichte je Eintrag, welchen Weg er genommen hat (mit Kennung oder Commit), und was noch eine Entscheidung von mir braucht.
