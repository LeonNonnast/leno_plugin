---
id: {{id}}
type: {{type}}           # feature | bugfix | refactoring | docs | patch
title: {{title_yaml}}
status: planned         # planned | in_progress | review | done | cancelled
feature: {{feature}}          # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Beobachtbares Arbeitsergebnis
    duties: []          # Nur tatsächlich nötige Nachweise: adr:<ID>, trd:<ID>, docs:<Pfad>, file:<Pfad>, test, changelog, concept
    covers: []          # optional: Akzeptanzkriterien, die der Task erfüllt, z. B. [AC-01, AC-02]; eines anderen Features: F-0005/AC-01
    status: open        # open | in_progress | done | cancelled
---

## Bezug und Änderung
[Maßgebliche Spezifikation oder konkreten Abschnitt verlinken. Nur die dort nicht beschriebene Änderung bzw. Abgrenzung benennen. Ohne eigene Spezifikation: kleines Änderungsziel und passende Prüfung hier einmalig beschreiben.]

## Offene Arbeitsfragen
[Nur für die Umsetzung noch ungeklärte Punkte. Entschiedene Sachverhalte an ihrem zuständigen Ort pflegen und hier verlinken; Abschnitt sonst weglassen.]
