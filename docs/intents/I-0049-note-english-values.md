---
id: I-0049
type: refactoring           # feature | bugfix | refactoring | docs | patch
title: 'leno note: Art und Herkunft englisch; Codex-Abmeldung dokumentiert'
status: in_progress         # planned | in_progress | review | done | cancelled
feature: F-0013          # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: leno note nimmt Art und Herkunft englisch, frühere deutsche Werte gelten weiter
    duties: [test, "docs:leno-guide/skills/leno-cli/SKILL.md", changelog]
    covers: [AC-01, AC-02]
    status: done
  - id: T2
    title: Im README von leno-office steht, wann sich eine Codex-Sitzung abmeldet
    duties: ["docs:leno-office/README.md", changelog]
    status: open
---

## Bezug und Änderung
[F-0013](../features/F-0013-inbox.md) AC-01, AC-02: `--kind idea|feedback|bug`, `--from human|agent`; `idee`, `fehler`, `mensch` bleiben gültig. Ein älteres `leno` meldet neue Werte als unbekannt.

## Weitere deutsche Wörter in der CLI (geprüft, nicht umgestellt)
- Status im Eingang (`neu`, `übernommen`, `erledigt`, `verworfen`): steht in Dateien, wird von Hand und vom Ablauf „Eingang abarbeiten“ gesetzt.
- Status von ADR (`vorgeschlagen`, `angenommen` …) und Überschriften der Vorlagen: Inhalte der Dateien, deutsch gewollt.
- Auswahlwerte der Abläufe für `--set` (`planen`, `umsetzen`, `prüfen`; `Konzept`, `Feature`, `Intent`): zugleich Text der Oberfläche und des Prompts; eigene Abläufe in Repos können sie nutzen.
- Platzhalter der Hilfe (`<typ>`, `<kennung>`, `<ordner>`, `<datei>`, `<feld=wert>`): Anzeige, keine Eingabe.
- `ja`/`nein` in Abläufen gelten nur als Zweitschreibweise neben `true`/`yes` und `false`/`no`.
- Befehle und Flags selbst sind englisch.

## Codex und SessionEnd (codex-cli 0.179.0, Linux)
Isoliertes `HOME`/`CODEX_HOME`, nachgebautes Büro und Modell. `codex exec` und `codex --no-daemon` (`/quit`, Strg+C, Strg+D): SessionEnd sofort, `DELETE /me`. Oberfläche mit Hintergrunddienst (`/quit`, Strg+C, Terminal zu): SessionEnd und `DELETE /me` rund 60 s nach dem Trennen. Kein Fehler im Plugin, daher nur dokumentiert.

## Offen
Prüfung durch einen an der Umsetzung unbeteiligten Agenten.
