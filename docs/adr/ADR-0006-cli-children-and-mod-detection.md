# ADR-0006 – Kinder einer CLI und Erkennen eines Mods

Entscheidungsstatus: vorgeschlagen · Datum: 2026-12-10

<!-- Ein ADR hält eine wesentliche Entscheidung fest: Frage, Alternativen, Entscheidung, Folgen.
Die ##-Überschriften sind das Schema; nicht umbenennen. Status: vorgeschlagen, angenommen,
abgelehnt oder ersetzt (mit Verweis auf das neue ADR). Wer entschieden hat, in Klammern. -->

## Entscheidungsfrage und Kontext
Der Reiter „Architektur“ zeigt unter einer CLI ihre Befehle, und ein Mod gilt als Client ([architecture-view](../features/F-0001-architecture-view.md), offene Fachfragen; [I-0007](../intents/I-0007-architecture-view.md) T1). Beides soll nach „Verlässlich statt interpretiert“ ([CONCEPT.md](../../CONCEPT.md)) aus vorhandenen Dateien folgen, ohne etwas zu starten.

Zwei Fragen: Woher kommen die Befehle einer CLI? Woran ist ein Plugin als Mod (Oberfläche) erkennbar?

## Erwogene Alternativen
Befehle einer CLI:

- **A – `<programm> help` aufrufen und die Ausgabe lesen:** zeigt genau, was die CLI anbietet. Nachteil: startet fremde Programme beim Auslesen, braucht einen Build und hängt vom Format der Hilfe ab.
- **B – Go-Code nach Registrierungen durchsuchen (z. B. `register(command{name: …})`):** genau für `leno`. Nachteil: passt nur zu diesem einen Muster und bricht beim Umbau des Codes.
- **C – Dateinamen nach Konvention: je Befehl eine Datei `cmd/<programm>/cmd_<name>.go`:** steht schon so in [AGENTS.md](../../AGENTS.md); deterministisch, ohne Programmstart. Nachteil: Eine CLI, die der Konvention nicht folgt, zeigt nur ihr Programm statt der Befehle.

Mod erkennen:

- **D – Schlüssel `modules` in der Hooks-Datei des Plugins** (`hooks/hooks.json` oder der Pfad aus `hooks` in `plugin.json`): Module zeichnen Oberflächen. Nachteil: Ein Mod, der nur Hooks ohne Oberfläche lädt, zählt ebenfalls als Client.
- **E – Feld `types` in `plugin.json`:** heute nur beim Mod gesetzt. Nachteil: kein fester Bestandteil des Formats, Bedeutung nicht gesichert.

## Entscheidung und Gründe
Vorgeschlagen sind **C** und **D** (Vorschlag, offen; noch nicht von Leon entschieden). Gründe: Beide lesen nur Dateien, die es ohnehin gibt, und liefern auf jedem Rechner dasselbe. C folgt einer Konvention, die dieses Repo schon festgelegt hat; folgt eine CLI ihr nicht, erscheint ihr Programm als Kind. D trifft den Mod dieses Repos und jedes Plugin, das Module für Oberflächen lädt.

## Folgen und Neubewertung
- Umgesetzt im Adapter `cli/internal/objects/component/`; die Form der Ausgabe steht im [Vertrag](../../smr/contract/README.md).
- Eine CLI ohne `cmd_<name>.go` zeigt ihr Programm statt der Befehle; ein Go-Modul ohne `cmd/` zeigt seine Pakete.
- Neu bewerten, wenn eine CLI dazukommt, die der Konvention nicht folgt, oder Claude Code ein festes Merkmal für Mods einführt.
