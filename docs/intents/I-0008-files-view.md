---
id: I-0008
type: feature           # feature | bugfix | refactoring | docs | patch
title: "Geänderte Dateien live"
status: done            # planned | in_progress | review | done | cancelled
feature: F-0003
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: leno files --json liefert die geänderten Dateien aus git status
    duties: [test]
    covers: [AC-01, AC-05]
    status: done
  - id: T2
    title: Reiter „Dateien“ im Mod mit Zeichen, Aufleuchten und Klick
    duties: [test]
    covers: [AC-01, AC-04, AC-06]
    status: done
  - id: T3
    title: Liste lädt nach Datei-Schreiben und nach jeder Antwort neu
    duties: [test, "file:smr/claude-mod/hooks/register.tsx"]
    covers: [AC-02, AC-03]
    status: done
  - id: T4
    title: Reiter „Dateien“ in der Beschreibung von smr erklärt
    duties: ["docs:smr/README.md"]
    status: done
---

## Bezug und Änderung
Setzt das Feature [Geänderte Dateien live](../features/F-0003-files-view.md) um. Branch: `feature/I-0008-files-view`.

Abhängigkeit: beginnt nach [I-0004](I-0004-object-model.md). Abgeschlossen nach dem Review (Commit `4f205f1`); alle Tasks erledigt.

## Offene Arbeitsfragen
- Geklärt: Neu laden nach Datei-Schreiben über das Ereignis PostToolUse (Edit, Write, NotebookEdit), das das Hooks-Modul des Mods selbst hört (`classic.PostToolUse` in `register.tsx`); ein Eintrag in `hooks/hooks.json` ist dafür nicht nötig, deshalb nennt T3 `register.tsx` statt `hooks.json` als Pflicht. Mehrere Schreibvorgänge innerhalb von 250 ms ergeben einen Lauf. Nach jeder Antwort über das Ende der Antwort im Mod.
- Vorschlag, offen: Zeichen `+`, `M`, `−`, `R`, Aufleuchten etwa zwei Sekunden, neue Ordner als einzelne Dateien, höchstens 50 Zeilen im Reiter, gelöschte Dateien ohne Klickziel.
