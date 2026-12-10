# ADR-0003 – Erkennung eines Konzepts

Entscheidungsstatus: vorgeschlagen · Datum: 2026-12-10

Änderung im Vorschlag: Der Dateiname wird exakt geprüft (`CONCEPT.md`, Groß- und Kleinschreibung zählen), und das Zusammenwirken der drei Quellen ist klargestellt.

## Entscheidungsfrage und Kontext

Woran erkennt smr, dass eine Datei ein Konzept ist?

smr soll Konzepte erkennen und als „Projektübersicht“ darstellen. Ein Konzept beschreibt ein Vorhaben: Idee und Lösung hinsichtlich Ansatz, Mission und Strategie (Beispiel: [CONCEPT.md](../../../CONCEPT.md), Regeln: [leno-problem-value](../../../leno-guide/skills/leno-problem-value/SKILL.md)). Ein Repo kann mehrere Vorhaben und damit mehrere Konzepte enthalten. Maßgeblich ist der Grundsatz „Ableiten vor Erfassen“ aus der Strategie in CONCEPT.md.

## Erwogene Alternativen

- **A – nur Dateiname `CONCEPT.md`:** Ohne Pflege nutzbar. Ein anders benanntes Konzept wird aber nicht erkannt, und eine Datei lässt sich nicht ausdrücklich ausschließen.
- **B – nur Typangabe im YAML-Kopf:** Eindeutig. Dafür braucht jede Konzeptdatei einen Kopf, also eine zusätzliche Angabe, die man pflegen muss.
- **C – Rangfolge aus Kopf, `leno.yaml` und Dateiname:** Im Normalfall ohne Pflege nutzbar, Abweichungen lassen sich ausdrücklich festlegen. Nachteil: Es gibt drei Quellen, deren Zusammenspiel klar geregelt sein muss.

## Entscheidung und Gründe

Gewählt ist **C**. Für jede Datei gilt diese Rangfolge:

1. **Typangabe im YAML-Kopf:** Sie entscheidet für diese Datei. Damit lässt sich eine anders benannte Datei als Konzept einschließen oder eine `CONCEPT.md` ausdrücklich ausschließen.
2. **Pfad aus `leno.yaml` (`concept:`):** Diese Angabe gibt es bereits, sie wird nur ausgelesen. Sie benennt zusätzlich eine Datei als Konzept und ersetzt die Konvention nicht.
3. **Dateiname exakt `CONCEPT.md`:** Konvention. Groß- und Kleinschreibung zählen; `concept.md` oder `Concept.md` sind kein Konzept. Damit gilt etwa die Leno-Vorlage `templates/concept.md` nicht als Konzept.

Ohne Kopf ist eine Datei also ein Konzept, wenn `leno.yaml` sie nennt oder sie `CONCEPT.md` heißt. Ein Repo darf mehrere Konzepte enthalten.

Gründe: Der Normalfall kommt ohne zusätzliche Angaben aus, wie es „Ableiten vor Erfassen“ verlangt. Für Abweichungen gibt es trotzdem einen eindeutigen Weg.

## Folgen und Neubewertung

- Ein Kopf ist nur bei Abweichungen nötig.
- Die Prüfung muss die Rangfolge deterministisch anwenden und Widersprüche melden.
- (Vorschlag, offen) Ein Konzept gilt für seinen Ordner und dessen Unterordner, bis ein näheres Konzept folgt. Zwei Konzepte im selben Ordner meldet die Prüfung als Widerspruch.
- Offene Folgeentscheidungen in späteren ADRs:
  - die genauen Namen der Kopf-Felder und das Schema der Abschnitte (Auslesen über Überschriften),
  - die Umsetzung in der Marketplace-CLI `leno` (siehe [cli/CONCEPT.md](../../CONCEPT.md)).
- Neu zu bewerten ist die Entscheidung, wenn sich die Rangfolge in der Praxis als schwer nachvollziehbar erweist oder weitere Quellen hinzukommen.
