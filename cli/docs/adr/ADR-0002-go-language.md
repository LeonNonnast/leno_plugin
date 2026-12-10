# ADR-0002 – Go als Sprache der CLI

Entscheidungsstatus: vorgeschlagen · Datum: 2026-12-10

## Entscheidungsfrage und Kontext

In welcher Sprache wird die Marketplace-CLI `leno` ([ADR-0001](ADR-0001-marketplace-cli.md)) geschrieben?

Kontext: Die CLI wird von Claude Code, Codex, dem Mod und VS Code aufgerufen und soll auf Linux, macOS und Windows laufen. Die Leno-Skripte sind bisher Python ohne Zusatzpakete; die bisherige smr-CLI aus show_me_repo ist in Go geschrieben.

## Erwogene Alternativen

- **Go:** eine Binärdatei ohne Laufzeitumgebung je System; bestehende smr-CLI als Basis. Nachteil: Bauen und Veröffentlichen von Releases ist nötig.
- **Python wie die Leno-Skripte:** sofort lauffähig, eine Sprache im Repo. Nachteil: Python muss auf jedem Rechner in passender Version vorhanden sein.
- **TypeScript:** Code ließe sich mit Mod und VS-Code-Erweiterung teilen. Nachteil: braucht Node.js; für Agenten und Codex schwerer direkt aufzurufen.

## Entscheidung und Gründe

Vorgeschlagen ist **Go** (Leons Tendenz). Gründe: eine Binärdatei läuft für jeden Aufrufer gleich und ohne Voraussetzungen; die smr-CLI liefert erprobte Teile; nur Standardbibliothek hält die Abhängigkeiten klein.

## Folgen und Neubewertung

- Builds und Releases für Linux, macOS und Windows werden nötig; wie `leno` auf den Rechner kommt, klärt das [Feature Installation](../features/installation.md).
- Die Leno-Skripte bleiben vorerst Python; eine Ablösung durch `leno`-Unterbefehle ist eine eigene Entscheidung.
- Neu bewerten, wenn Releases zu aufwendig werden oder Logik zwingend mit den Oberflächen geteilt werden muss.
