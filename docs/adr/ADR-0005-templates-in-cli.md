# ADR-0005 – Vorlagen und Erzeugen in der CLI

Entscheidungsstatus: angenommen (von Leon entschieden) · Datum: 2026-12-10

## Entscheidungsfrage und Kontext

Wo leben die Vorlagen für Leno-Dateien, und welches Werkzeug legt neue Dateien an?

Heute legt `create.py` (damals unter `leno-guide/skills/leno-guide/scripts/`, mit [I-0004](../intents/I-0004-object-model.md) entfernt) Konzept, Feature und Intent aus den Vorlagen der Skills an (`templates/` je Skill, [Aufrufe](../../leno-guide/skills/leno-guide/references/file-tools.md)). Die Prüfung ist nach [ADR-0004](ADR-0004-intent-logic-in-cli.md) bereits in `leno`; offen blieb dort die Folgefrage, ob auch das Erzeugen in die CLI gehört. Das Feature [object-model](../features/F-0007-object-model.md) gibt jedem Objekttyp die Funktion „Erzeugen“ und sieht dafür `leno new <typ>` vor.

## Erwogene Alternativen

- **A – Vorlagen bleiben bei den Skills, `create.py` bleibt:** kein Umbau, Skills bleiben eigenständig. Nachteil: Erzeugen braucht Python, Prüfen braucht `leno`; zwei Werkzeuge, zwei Sprachen für eine Funktion.
- **B – `leno new` liest die Vorlagen aus den Skill-Ordnern:** eine Quelle der Vorlagen, ein Werkzeug. Nachteil: Die Binärdatei hängt davon ab, wo die Skills auf dem Rechner liegen; das ist je Client und Installation verschieden.
- **C – Vorlagen ziehen in die CLI, `leno new` ersetzt `create.py`:** Die Vorlagen werden per `go:embed` in die Binärdatei eingebettet und liegen deshalb innerhalb des Go-Moduls `cli/`. Eine Quelle, ein Werkzeug, für jeden Aufrufer gleich. Nachteil: Die Vorlagen liegen nicht mehr neben den Skills, die sie fachlich erklären.

## Entscheidung und Gründe

Entschieden ist **C** (von Leon entschieden). Gründe: eine Installation statt Binärdatei plus Python, wie schon bei der Prüfung ([ADR-0004](ADR-0004-intent-logic-in-cli.md)); Erzeugen, Auslesen und Prüfen eines Objekttyps nutzen dasselbe Schema an einem Ort; eingebettete Vorlagen funktionieren unabhängig davon, wo die Skills installiert sind.

Projektvorlagen über `files.<typ>.template` in `leno.yaml` bleiben möglich und gehen vor.

## Folgen und Neubewertung

- **Übergang:** `create.py` und die Vorlagen der Skills bleiben bestehen, bis `leno new` umgesetzt ist ([I-0004](../intents/I-0004-object-model.md)). Danach wird `create.py` entfernt.
- **Drift während des Übergangs:** Solange es beide Vorlagen gibt, können sie auseinanderlaufen. Änderungen an Vorlagen werden in dieser Zeit an beiden Stellen gemacht; ein Test vergleicht die eingebetteten Vorlagen mit denen der Skills, bis `create.py` entfällt.
- **Skills verweisen auf `leno new`:** Die Skills beschreiben weiter, wann und warum eine Datei entsteht und was hineingehört. Den Aufruf nennen sie nicht selbst, sondern verlinken den Skill `leno-cli`, den einzigen Ort der Befehlsreferenz ([object-model](../features/F-0007-object-model.md)).
- **Plugins weniger eigenständig:** Wie bei der Prüfung hängt nun auch das Anlegen am Plugin leno-guide an `leno`. Die Spannung zu „Plugins bleiben getrennt“ in [cli/CONCEPT.md](../../cli/CONCEPT.md) wächst; die Klärung dort steht weiter aus.
- **Neu bewerten,** wenn die Skills ohne `leno` nutzbar sein müssen oder eingebettete Vorlagen Projektanpassungen erschweren.
