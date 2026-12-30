---
id: I-0051
type: bugfix           # feature | bugfix | refactoring | docs | patch
title: 'leno office behält den Freigabe-Hinweis, während Helfer arbeiten'
status: in_progress     # planned | in_progress | review | done | cancelled
feature: F-0019          # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Der Freigabe-Hinweis bleibt stehen, bis die Abfrage beantwortet ist, auch wenn Helfer arbeiten
    duties: [test, changelog]  # Nur tatsächlich nötige Nachweise: adr:<ID>, trd:<ID>, docs:<Pfad>, file:<Pfad>, test, changelog, concept
    covers: [AC-03]     # optional: Akzeptanzkriterien, die der Task erfüllt, z. B. [AC-01, AC-02]; eines anderen Features: F-0005/AC-01
    status: in_progress # open | in_progress | done | cancelled
---

## Bezug und Änderung
[F-0019](../features/F-0019-buero-sitzungen-anmelden-fragen-und-post-ueber-leno-office.md), Nacharbeit zu [I-0050](I-0050-leno-office-meldet-freigabe-hinweis.md). Das Büro löscht den Hinweis mit jedem Ereignis ohne `waitingFor`; deshalb schickt der Hook ihn bei Lebenszeichen mit, solange die Abfrage offen ist. Wer gefragt hat, merkt sich nur der Rechner (Claude Code nennt das beim Hook `PermissionRequest`, nicht sicher bei `Notification`): Werkzeuge anderer Helfer oder der Hauptsitzung beenden die Abfrage nicht.
