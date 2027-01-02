---
id: I-0058
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Skill-Set für Apples Designrichtlinien'
status: done            # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Vier Skills für native Apple-Apps mit Award-Auswertung, Learnings-Log und Checkliste im Leno Guide, Abgrenzung in mobile-pwa
    duties: [test, changelog, 'file:leno-guide/skills/apple-design/references/learnings.md']  # Nur tatsächlich nötige Nachweise: adr:<ID>, trd:<ID>, docs:<Pfad>, file:<Pfad>, test, changelog, concept
    covers: []          # optional: Akzeptanzkriterien, die der Task erfüllt, z. B. [AC-01, AC-02]; eines anderen Features: F-0005/AC-01
    status: done        # open | in_progress | done | cancelled
---

## Bezug und Änderung
Auftrag: ein Leitfaden zu Apples Richtlinien, aufgebaut wie das PWA-Set, mit Auswertung der Apple Design Awards, nativen Funktionen, Deep Links, Navigation, Einfachheit und Dieter Rams. Auch PWAs sollen sich daran ausrichten. Einstieg: [apple-design](../../leno-guide/skills/apple-design/SKILL.md); was für Web-Apps gilt und wo sie abweichen, steht in [mobile-pwa](../../leno-guide/skills/mobile-pwa/SKILL.md).

Abgrenzung: Regeln und Entscheidungen, kein Ersatz für Apples Dokumentation; nichts aus konkreten Projekten. Prüfung: Form der Logs, Verweise und Checkliste per Test. Die Swift-Skizze ist nicht kompiliert, kein Gerät geprüft.
