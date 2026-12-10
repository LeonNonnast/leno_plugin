# ADR-0007 – Format und Ort der Ablauf-Vorlagen

Entscheidungsstatus: vorgeschlagen · Datum: 2026-12-10

<!-- Ein ADR hält eine wesentliche Entscheidung fest: Frage, Alternativen, Entscheidung, Folgen.
Die ##-Überschriften sind das Schema; nicht umbenennen. Status: vorgeschlagen, angenommen,
abgelehnt oder ersetzt (mit Verweis auf das neue ADR). Wer entschieden hat, in Klammern. -->

## Entscheidungsfrage und Kontext
Der [Workflow-Builder](../features/F-0015-workflow-builder.md) baut Prompts aus Abläufen. Ein Ablauf ist eine Vorlage mit Feldern, Vorauswahl und Text; Standard-Abläufe gehören zum Leno Guide, repo-eigene liegen unter `docs/workflows/`. Zu entscheiden ist, in welchem Format eine Vorlage steht und wo die Standard-Abläufe liegen, sodass `leno workflows` und `leno workflow render` sie auf jedem Rechner gleich finden ([I-0013](../intents/I-0013-workflow-builder.md), T1).

## Erwogene Alternativen
Format:

- **A – Markdown mit YAML-Kopf:** Kopf mit Name, Beschreibung, Feldern, Vorauswahl und der Angabe, ob der Ablauf etwas umsetzt; darunter der Text des Prompts mit `{{feld}}`. Wie alle übrigen Leno-Dateien, lesbar mit dem vorhandenen Leser (`yamlsubset`), der Prompt bleibt gut lesbarer Fließtext. Nachteil: Die Teilmenge von YAML kennt keine mehrzeiligen Werte; der Text muss deshalb unter dem Kopf stehen.
- **B – reines YAML:** alles in einer Struktur. Nachteil: Der Prompt wird ein mehrzeiliger YAML-Wert, den die Teilmenge nicht liest und der beim Bearbeiten schlecht lesbar ist.

Ort der Standard-Abläufe:

- **C – nur in der CLI** (`cli/internal/…`, eingebettet wie die Vorlagen nach [ADR-0005](ADR-0005-templates-in-cli.md)): eine Datei, ein Ort. Nachteil: Die Abläufe beschreiben Vorgehen und gehören fachlich zum Leno Guide; dort sucht sie niemand in der CLI.
- **D – im Leno Guide, zur Laufzeit gelesen:** eine Datei, nahe an den Skills. Nachteil: Die Binärdatei hängt davon ab, wo das Plugin auf dem Rechner liegt; das ist je Client und Installation verschieden (derselbe Grund, aus dem ADR-0005 B verworfen hat).
- **E – im Leno Guide, in `leno` eingebettet:** Quelle ist `leno-guide/workflows/`; `go generate` legt eine Kopie unter `cli/internal/workflows/std/` ab, weil `go:embed` nur Dateien innerhalb des Go-Moduls liest. Ein Test vergleicht beide Ordner Zeichen für Zeichen. Nachteil: eine erzeugte Kopie im Repo; wer nur die Quelle ändert, bekommt einen roten Test statt eines stillen Unterschieds.

## Entscheidung und Gründe
Vorgeschlagen sind **A** und **E** (Vorschlag, offen; noch nicht von Leon entschieden). Gründe: A folgt dem Format aller Leno-Dateien und hält den Prompt lesbar; E hält die Abläufe dort, wo das Vorgehen beschrieben ist, und `leno` liefert sie trotzdem ohne Abhängigkeit vom Installationsort. Die Kopie ist erzeugt, nie von Hand gepflegt; der Vergleichstest macht jede Abweichung sichtbar.

Die Leitplanken, die `leno` an jeden Prompt hängt, stehen ebenso im Leno Guide (`leno-guide/workflows/guardrails.md`) und werden mit eingebettet. Ein Repo ergänzt eigene in `docs/workflows/guardrails.md`, kann aber keine abschalten (Vorschlag, offen).

## Folgen und Neubewertung
- **Aufbau einer Vorlage:** beschrieben im [Leno Guide](../../leno-guide/workflows/README.md); geprüft beim Lesen, Fehler eines repo-eigenen Ablaufs erscheinen mit Datei und Zeile, der Standard gleichen Namens bleibt nutzbar.
- **Änderungen an Standard-Abläufen:** in `leno-guide/workflows/` schreiben, danach im Ordner `cli` `go generate ./...` ausführen; der Vergleichstest in `cli/internal/workflows` erinnert daran.
- **Repo-eigene Abläufe** liegen unter `docs/workflows/` oder dem Ordner aus `workflows_dir` in `leno.yaml` und ersetzen einen Standard gleichen Namens.
- **Neu bewerten,** wenn der Leno Guide ein eigenes Manifest und einen festen Installationsort bekommt (dann wäre D ohne Kopie möglich) oder wenn Abläufe mehrzeilige Werte im Kopf brauchen.
