# ADR-0004 – Prüflogik für Intents in der CLI

Entscheidungsstatus: angenommen (von Leon entschieden) · Datum: 2026-12-10

## Entscheidungsfrage und Kontext
Wo lebt die Logik, die Intents prüft, ihren Stand ermittelt und Änderungen ohne Intent abfängt, wenn `leno` diese Aufgaben übernimmt ([Feature intent-workflow](../features/F-0005-intent-workflow.md))?

Heute liegt die Prüfung in Python: [leno_check.py](../../leno-guide/skills/leno-setup/scripts/leno_check.py) mit [leno_common.py](../../leno-guide/skills/leno-guide/scripts/leno_common.py); `leno-setup` kopiert beide versioniert nach `.leno/` ins Zielprojekt. `leno` ist eine Go-Binärdatei ([ADR-0001](ADR-0001-marketplace-cli.md), Sprache nach [ADR-0002](ADR-0002-go-language.md), angenommen).

## Erwogene Alternativen
- **A – nach Go portieren:** `leno` ist die einzige Quelle; die Python-Prüfung entfällt. Nachteile: Zielprojekte und CI brauchen die Binärdatei; Portierung samt Tests kostet Aufwand; das Plugin leno-guide prüft dann nicht mehr ohne `leno`.
- **B – `leno` ruft die Python-Prüfung auf:** keine Portierung, Plugin bleibt eigenständig. Nachteile: zwei Sprachen für eine Funktion, Python bleibt Voraussetzung, langsamerer Start bei jedem Hook-Aufruf.
- **C – beide parallel:** Go und Python prüfen dasselbe. Verworfen als Dauerzustand: doppelte Logik läuft auseinander und widerspricht „eine Information, ein Ort“.

## Entscheidung und Gründe
Entschieden ist **A** (von Leon entschieden). Gründe: eine Quelle für Regeln und Meldungen, deterministisch für jeden Aufrufer; eine Installation statt Binärdatei plus Python; Sperre, Stand und Prüfung teilen dieselbe Logik; schneller Start, was für einen Hook vor jeder Dateiänderung zählt.

## Folgen und Neubewertung
- **Portierung:** Die Regeln werden samt Tests nach Go übertragen; die Python-Tests sind die Referenz für gleiches Verhalten. Ein Vergleichstest in `cli/cmd/leno` lässt dieselben Fälle durch beide Prüfungen laufen, solange es die Python-Prüfung gibt.
- **Übergang ist faktisch C:** Bis `leno` die Python-Prüfung ablöst, existieren beide. Regeländerungen werden in dieser Zeit eingefroren oder an beiden Stellen gemacht; danach wird die Python-Prüfung entfernt.
- **Ende des Übergangs (Vorschlag, offen):** Seit [I-0001](../intents/I-0001-intent-workflow.md) beschreiben die Skills nur noch `leno`. Neue Regeln entstehen nur dort, zuerst L7 (Verweise auf Features und Akzeptanzkriterien, auch Formfehler in `feature:` und `covers:`; L1 bleibt wie in Python). Die Abgleichtests in `cli/cmd/leno/flow_test.go` führen diese Fälle als bewusste Abweichung; die Python-Prüfung ist eingefroren und wird entfernt, sobald kein Repo mehr `.leno/leno_check.py` nutzt.
- **Sperre und Sitzungshinweis nutzen dieselbe Logik:** Der Agenten-Hook des Plugins leno-guide fragt `leno`. Was geschieht, wenn `leno` fehlt oder abbricht, ist eine offene Frage im [Feature intent-workflow](../features/F-0005-intent-workflow.md). Commit- und CI-Prüfung bleiben das Sicherheitsnetz.
- **Versionsdrift:** Heute liegt die Prüfung versioniert im Repo (`.leno/`). Eine global installierte Binärdatei kann je Rechner und CI eine andere Version haben. Nötig ist eine Versionsbindung je Repo, z. B. eine geforderte `leno`-Version in `leno.yaml`, die die CLI prüft.
- **Plugins nicht mehr eigenständig:** Die Prüfung des Plugins leno-guide hängt an `leno`. Das steht in Spannung zu „Plugins bleiben getrennt“ in [cli/CONCEPT.md](../../cli/CONCEPT.md); dort ist zu klären, ob die CLI Funktionen nur bündelt oder auch besitzt.
- **CI-Verteilung:** Wie `leno` in die CI kommt, hängt am Feature [Installation](../features/F-0004-installation.md).
- **Folgefrage:** Gehört auch das Erzeugen von Dateien (`create.py`) in die CLI? Entschieden in [ADR-0005](ADR-0005-templates-in-cli.md).
- **Abhängigkeit:** Fällt die Sprache in ADR-0002 nicht auf Go, ist diese Entscheidung neu zu bewerten.
- **Neu bewerten,** wenn die Binärdatei in Zielprojekten oder der CI nicht verlässlich und in der geforderten Version verfügbar ist.
