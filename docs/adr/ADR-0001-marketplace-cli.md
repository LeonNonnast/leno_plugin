# ADR-0001 – Eine CLI für den ganzen Marketplace

Entscheidungsstatus: angenommen · Datum: 2026-12-10

## Entscheidungsfrage und Kontext

Über welches Werkzeug werden die deterministischen Funktionen der Plugins und die Einrichtung des Marketplace bereitgestellt?

Kontext: [Konzept der CLI](../../cli/CONCEPT.md). Die Plugins bleiben getrennt (Leno Guide, smr), brauchen aber feste Regeln, die Agenten und Oberflächen gleich nutzen. Die Einrichtung für Claude Code und Codex soll ein Schritt sein ([Feature Installation](../features/F-0004-installation.md)).

## Erwogene Alternativen

- **A – CLI nur für smr:** passt zum bisherigen Stand von show_me_repo. Der Leno Guide und die Einrichtung brauchen dann eigene Werkzeuge.
- **B – je Plugin eigene Skripte:** kein gemeinsamer Unterbau nötig. Dafür viele Einstiege, uneinheitliche Aufrufe und keine Stelle für die Einrichtung.
- **C – eine CLI für den ganzen Marketplace:** ein Einstieg für Einrichtung und alle Plugin-Funktionen. Dafür muss die CLI die Trennung der Plugins selbst wahren.

## Entscheidung und Gründe

Gewählt ist **C**, entschieden von Leon. Der Befehl heißt `leno`.

Gründe: eine Installation und ein Werkzeug, wie es die Strategie verlangt; die Einrichtung (Feature Installation) bekommt einen natürlichen Ort; Agenten und Oberflächen kennen genau einen Aufruf.

## Folgen und Neubewertung

- Die Funktionen der Plugins werden als Unterbefehle von `leno` bereitgestellt; die Inhalte der Plugins bleiben in deren Ordnern.
- Die Sprache der CLI regelt [ADR-0002](ADR-0002-go-language.md).
- Neu bewerten, wenn ein Plugin unabhängig vom Marketplace verteilt werden soll oder die CLI Plugin-Inhalte vermischen müsste.
