# ADR-0002 – Go als Sprache der CLI

Entscheidungsstatus: angenommen (von Leon entschieden) · Datum: 2026-12-10

## Entscheidungsfrage und Kontext

In welcher Sprache wird die Marketplace-CLI `leno` ([ADR-0001](ADR-0001-marketplace-cli.md)) geschrieben?

Kontext: Die CLI wird von Claude Code, Codex, dem Mod und VS Code aufgerufen und soll auf Linux, macOS und Windows laufen. Die Leno-Skripte sind bisher Python ohne Zusatzpakete; die bisherige smr-CLI aus show_me_repo ist in Go geschrieben.

## Erwogene Alternativen

- **Go:** eine Binärdatei ohne Laufzeitumgebung je System; bestehende smr-CLI als Basis. Nachteil: Bauen und Veröffentlichen von Releases ist nötig.
- **Python wie die Leno-Skripte:** sofort lauffähig, eine Sprache im Repo. Nachteil: Python muss auf jedem Rechner in passender Version vorhanden sein.
- **TypeScript:** Code ließe sich mit Mod und VS-Code-Erweiterung teilen. Nachteil: braucht Node.js; für Agenten und Codex schwerer direkt aufzurufen.

## Entscheidung und Gründe

Entschieden ist **Go** (von Leon entschieden). Gründe: eine Binärdatei läuft für jeden Aufrufer gleich, ohne Laufzeitumgebung; sie startet schnell, was für Hooks zählt; die smr-CLI liefert erprobte Teile als Basis; nur Standardbibliothek hält die Abhängigkeiten klein. Auf dieser Entscheidung baut [ADR-0004](ADR-0004-intent-logic-in-cli.md) auf.

## Folgen und Neubewertung

- Builds und Releases für Linux, macOS und Windows werden nötig; wie `leno` auf den Rechner kommt, klärt das [Feature Installation](../features/F-0004-installation.md).
- Die Prüfung der Leno-Skripte wandert nach [ADR-0004](ADR-0004-intent-logic-in-cli.md) in `leno`; die übrigen Skripte (z. B. `create.py`) bleiben vorerst Python, ihre Ablösung ist eine eigene Entscheidung ([ADR-0005](ADR-0005-templates-in-cli.md) für `create.py`).
- Neu bewerten, wenn Releases zu aufwendig werden oder Logik zwingend mit den Oberflächen geteilt werden muss.
