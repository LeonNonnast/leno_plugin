---
id: I-0017
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Nacharbeiten an der Commit-Prüfung und am Eingang'
status: done            # planned | in_progress | review | done | cancelled
feature: F-0005
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Planung – Intent I-0017, Kriterien in F-0005 (AC-12 bis AC-14), F-0013 (AC-12, AC-13) und F-0016 (AC-15)
    duties:
      - "file:docs/features/F-0005-intent-workflow.md"
      - "file:docs/features/F-0013-inbox.md"
      - "file:docs/features/F-0016-feature-tree.md"
    status: done
  - id: T2
    title: leno note add nennt nach dem Erfassen den nächsten Schritt nach der Regel von adr accept (gemeinsamer Code); leno note next --json für alle noch nicht committeten Einträge
    duties: [test, "file:smr/contract/README.md"]
    covers: [F-0013/AC-12]
    status: done
  - id: T3
    title: Reiter „Eingang“ zeigt den nächsten Schritt aus leno note next und den Knopf [Commit-Anweisung in den Chat]
    duties: [test]
    covers: [F-0013/AC-13]
    status: done
  - id: T4
    title: Nacharbeit an erledigten Intents – Ablehnung nennt den Folge-Intent, leno intent new --followup, Regel im Skill leno-intent
    duties: [test, "docs:leno-guide/skills/leno-intent/SKILL.md"]
    covers: [AC-12, AC-13]
    status: done
  - id: T5
    title: L3 prüft bei git commit --amend den ganzen Commit (N-0003), Eingangseintrag erledigt
    duties: [test, "file:docs/inbox/N-0003-*.md"]
    covers: [AC-14]
    status: done
  - id: T6
    title: Testdaten des Mods aus leno show ohne Branch-Liste, unabhängig von lokalen Branches
    duties: [test]
    covers: [F-0016/AC-15]
    status: done
  - id: T7
    title: Befehle und Verhalten in leno-cli, cli/README, smr/README beschrieben; Changelog; Eingang gesichtet
    duties:
      - "docs:leno-guide/skills/leno-cli/SKILL.md"
      - changelog
    status: done
  - id: T8
    title: Review-Befunde – Links im Plugin, Version, Amend ohne /proc (Vorschlag A), letzte Amend-Angabe, Regel nur im Skill, Ablauf- und Stub-Tests, Commit-Anweisung mit Repo im Arbeitsordner
    duties: [test]
    covers: [AC-14, F-0013/AC-12, F-0013/AC-13]
    status: done
---

## Bezug und Änderung
Nacharbeiten aus der Arbeit an [I-0014](I-0014-inbox.md) und [I-0015](I-0015-feature-tree.md). Maßgeblich sind:

- Eingang auf der Basis: [inbox, „Nach dem Erfassen“](../features/F-0013-inbox.md#nach-dem-erfassen), AC-12 und AC-13; dieselbe Regel wie „Nach dem Annehmen“ in [feature-tree](../features/F-0016-feature-tree.md#nach-dem-annehmen) (Variante A: leno committet nie, der Mod legt die Anweisung in den Chat).
- Nacharbeit an erledigten Intents: [intent-workflow, „Nacharbeit an erledigten Intents“](../features/F-0005-intent-workflow.md#nacharbeit-an-erledigten-intents), AC-12 und AC-13 (Vorschlag, offen). Anlass: Commit `88d3386` brauchte `Leno-Exempt: all`, weil der Hook die Task-Zeile zu I-0015 nach dessen Abschluss ablehnte.
- Amend: intent-workflow AC-14, Eintrag [N-0003](../inbox/N-0003-beim-ergaenzen-einer-task-zeile-mit-git.md).
- Testdaten: feature-tree AC-15. Anlass: `self-show.golden.ts` musste in `88d3386` ohne den lokalen Branch von I-0015 neu erzeugt werden.

Branch: `feature/I-0017-followups`.

## Offene Arbeitsfragen
- Woran erkennt `leno` im commit-msg-Hook ein Amend? Git sagt es dem Hook nicht. Umgesetzt (Vorschlag, offen): am Aufruf `git … commit --amend` unter den Vorfahren im Prozessbaum (Linux, `/proc`); die letzte Angabe von `--amend`/`--no-amend` gilt. Git-Aliase wie `ca = commit --amend` werden erkannt, weil git sie als eigenen Aufruf `git commit --amend …` ausführt; Shell-Aliase mit `!` ggf. nicht. Wo sich das nicht feststellen lässt (macOS, Windows), nennt die Meldung zu L3 den Ausweg nur, wenn die Pflicht mit den Dateien von HEAD erfüllt wäre (Vorschlag A).
- Vorschlag B (Vorschlag, offen): ein `prepare-commit-msg`-Hook, den `leno setup` mit einrichtet; Git übergibt ihm bei `--amend` die Quelle `commit` und `HEAD`, und er hinterlegt eine Markierung für den commit-msg-Hook. Das ist portabel (auch macOS und Windows), verlangt aber erneutes `leno setup` in jedem Repo – Leon entscheidet.
