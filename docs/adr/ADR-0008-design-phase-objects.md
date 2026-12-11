# ADR-0008 – Objekttypen Erkundung und Architektur, Befehl leno phase

Entscheidungsstatus: vorgeschlagen · Datum: 2026-12-11

<!-- Ein ADR hält eine wesentliche Entscheidung fest: Frage, Alternativen, Entscheidung, Folgen.
Die ##-Überschriften sind das Schema; nicht umbenennen. Status: vorgeschlagen, angenommen,
abgelehnt oder ersetzt (mit Verweis auf das neue ADR). Wer entschieden hat, in Klammern. -->

## Entscheidungsfrage und Kontext
Die [Design-Phasen](../features/F-0017-design-phases.md) brauchen einen Ort für die Ergebnisse von Discover, eine `ARCHITECTURE.md`, die nichts Abgeleitetes doppelt, und eine deterministische Antwort auf „In welcher Phase steht dieses Vorhaben?“ ([I-0019](../intents/I-0019-design-phases.md), T2). Leon hat entschieden: Erkundungen bekommen einen eigenen Objekttyp unter `docs/discovery/`; `ARCHITECTURE.md` hält nur Leitideen und Qualitätsziele, Entscheidungen stehen in ADRs. Offen waren Kennung, Schema, Erkennung und der Name des Befehls.

## Erwogene Alternativen
Kennung der Erkundung:

- **A – Kennung `D-0001` vorn im Dateinamen und `id:` im Kopf,** wie beim Feature ([feature-ids](../features/F-0012-feature-ids.md)). Konzept und Feature können sie nennen; `leno phase` kann von ihr ausgehen.
- **B – ohne Kennung, nur Dateiname.** Nachteil: Bezüge hängen am Dateinamen und brechen beim Umbenennen.

Erkennung von `ARCHITECTURE.md`:

- **C – nach Konvention:** `ARCHITECTURE.md` im Stamm oder in einem Ordner mit `CONCEPT.md` bzw. Manifest, ohne Kopf; der Pfad im Stamm ist über `architecture:` in `leno.yaml` änderbar wie `concept:`.
- **D – nur mit Kopf `type: architecture`.** Nachteil: Pflegeaufwand ohne Mehrwert, der Name ist eindeutig.

Schema von `ARCHITECTURE.md`:

- **E – genau die Abschnitte „Leitideen“, „Qualitätsziele“ und optional „Entscheidungen“ (nur Verweise auf ADRs);** jeder andere `##`-Abschnitt ergibt eine Meldung, ein Abschnitt wie „Komponenten“, „Bausteine“ oder „Module“ eine eigene, die auf die abgeleitete Architektur verweist.
- **F – freier Inhalt.** Nachteil: doppelt sich mit der abgeleiteten Architektur, sobald jemand Komponenten aufzählt.

Phase eines Vorhabens:

- **G – `leno phase [kennung]`,** abgeleitet aus Erkundung, Feature, ADR und Intent, ohne gespeicherten Stand; ohne Kennung je offenes Vorhaben eine Zeile.
- **H – Feld `phase:` im Kopf von Feature bzw. Intent.** Nachteil: getrennt gepflegter Stand, der veraltet (Konzept, Problem „Getrennt gepflegte Information veraltet“).

Ablauf „Idee“:

- **I – bleibt als schneller Weg und nennt `leno-discover` in der Vorauswahl;** die fünf Phasen kommen als eigene Abläufe dazu.
- **J – entfällt zugunsten von „Discover“.** Nachteil: Der kurze Weg Idee → Feature für kleine Vorhaben geht verloren.

## Entscheidung und Gründe
Vorgeschlagen sind **A, C, E, G und I** (Vorschlag, offen; noch nicht von Leon angenommen). Gründe: A und C folgen den vorhandenen Mustern (Feature-Kennungen, Erkennung nach [ADR-0003](ADR-0003-concept-detection.md)); E macht „Eine Information, ein Ort“ prüfbar; G folgt „Ableiten vor Erfassen“; I lässt kleine Vorhaben klein.

Regeln für `leno phase` (Reihenfolge, erste passende gilt), je Feature:

1. Feature ohne Akzeptanzkriterien → **define**. Ein Kriterium, dessen Text nur ein Platzhalter der Vorlage ist (`[…]`), zählt nicht; ein frisches Feature aus `leno new feature` steht also in define.
2. Kein Intent zum Feature und kein ADR, das das Feature nennt (Link oder Kennung im Text des ADR) → **ideate**. Abgelehnte und ersetzte ADRs zählen hier und in Regel 3 nicht.
3. Ein ADR nennt das Feature, aber es gibt noch keinen Intent → **prototype**.
4. Ein Intent zum Feature ist offen (planned, in_progress; unbekannter Status gilt als offen) → **prototype**.
5. Ein Intent ist in review, oder ein Kriterium ist von keinem Task abgedeckt (abgebrochene Tasks und Intents zählen nicht) → **test**.
6. Sonst → **done**.

Je Erkundung: Kein Konzept und kein Feature nennt sie → **discover**; nennt sie nur ein Konzept → **define**; sonst die Phase der Features, die sie nennen. Ohne Kennung listet `leno phase` nur Vorhaben, die nicht **done** sind. Die Ausgabe nennt immer den Grund.

Weitere Kennungen, damit die Phasen-Skills `leno phase` mit der Kennung aufrufen können, mit der sie aufgerufen werden:

- **Intent** (`I-0019`): die Phase des Features aus `feature:`. Ohne Feature aus dem Status des Intents allein: offen (planned, in_progress, unbekannt) → **prototype**, review → **test**, done oder abgebrochen → **done**. Dasselbe gilt, wenn `feature:` ein Feature nennt, das es nicht gibt; der Grund sagt das.
- **ADR** (`ADR-0008`): die Phasen der Features, die das ADR nennt (wie in Regel 2). Nennt es keins, gibt es keine Zeile, nur eine Meldung mit Grund; das ist kein Fehler (Exit 0), denn die Kennung gibt es, nur hat ein ADR allein keine Phase.

## Folgen und Neubewertung
- Neue Adapter `discovery` und `architecture` unter `cli/internal/objects/`, Vorlagen eingebettet nach [ADR-0005](ADR-0005-templates-in-cli.md); Pfad `discovery_dir` in `leno.yaml` (Standard `docs/discovery`).
- `leno phase` in `cli/cmd/leno/cmd_phase.go`; Vertrag der Ausgabe in `smr/contract/`.
- Darstellung im Mod folgt später; `leno objects` liefert die Typen bereits.
- „Ergebnis je Kriterium“ (Phase Test) wertet `leno phase` nicht aus: Ein Intent, der alle Kriterien abdeckt und done ist, gilt als **done**; die Test-Phase entfällt dann in der Ableitung, der Abgleich bleibt Aufgabe des Skills `leno-test`.
- Neu bewerten, wenn die Regeln für `leno phase` in der Nutzung falsch liegen oder Vorhaben ohne Feature (nur Intent) eine Phase brauchen.
