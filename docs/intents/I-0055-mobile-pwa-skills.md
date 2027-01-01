---
id: I-0055
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Skill-Set für mobile PWAs mit Lernfunktion'
status: done            # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Fünf Skills für mobile PWAs mit Learnings-Log, Codebeispielen und Checkliste im Leno Guide
    duties: [test, changelog, 'file:leno-guide/skills/mobile-pwa/references/learnings.md']  # Nur tatsächlich nötige Nachweise: adr:<ID>, trd:<ID>, docs:<Pfad>, file:<Pfad>, test, changelog, concept
    covers: []          # optional: Akzeptanzkriterien, die der Task erfüllt, z. B. [AC-01, AC-02]; eines anderen Features: F-0005/AC-01
    status: done        # open | in_progress | done | cancelled
---

## Bezug und Änderung
Auftrag: ein Skill-Set für mobile PWAs mit Lernfunktion, zu Wischen, langem Drücken, ungewollter Textauswahl, Ebenen und Bildschirmtastatur. Ergänzt um Navigation, Installation und Push, weil dieselbe App sie braucht. Aufteilung in fünf Skills, damit nur der passende geladen wird; Einstieg und Lernschleife: [mobile-pwa](../../leno-guide/skills/mobile-pwa/SKILL.md).

Abgrenzung: nur verallgemeinertes Wissen ohne Namen der Herkunfts-App. Die Lernschleife ist eine Anweisung an den Agenten, kein Automatismus; was ins Plugin kommt, entscheidet ein Mensch. Prüfung: Form des Logs und Verweise per Test, Codebeispiele in Chromium mit Touch-Emulation, kein echtes Gerät.
