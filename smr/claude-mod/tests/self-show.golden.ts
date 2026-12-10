// Echte Ausgabe von `leno show <kennung> --json` für dieses Repo (Feature feature-tree, AC-14).
// Erzeugt mit: (cd cli && go test ./internal/show -run TestModSelfShow -self); nicht von Hand ändern.
export const SELF_SHOW: Record<string, unknown> = {
  "ADR-0003": {
    "format": "leno.show/1",
    "found": true,
    "message": "",
    "type": "adr",
    "id": "ADR-0003",
    "title": "Erkennung eines Konzepts",
    "path": "docs/adr/ADR-0003-concept-detection.md",
    "line": 1,
    "status": "vorgeschlagen",
    "sections": [
      {
        "name": "Entscheidungsfrage und Kontext",
        "line": 7,
        "text": "Woran erkennt smr, dass eine Datei ein Konzept ist?\n\nsmr soll Konzepte erkennen und als „Projektübersicht“ darstellen. Ein Konzept beschreibt ein Vorhaben: Idee und Lösung hinsichtlich Ansatz, Mission und Strategie (Beispiel: CONCEPT.md, Regeln: leno-problem-value). Ein Repo kann mehrere Vorhaben und damit mehrere Konzepte enthalten. Maßgeblich ist der Grundsatz „Ableiten vor Erfassen“ aus der Strategie in CONCEPT.md."
      },
      {
        "name": "Erwogene Alternativen",
        "line": 13,
        "text": "- A – nur Dateiname CONCEPT.md: Ohne Pflege nutzbar. Ein anders benanntes Konzept wird aber nicht erkannt, und eine Datei lässt sich nicht ausdrücklich ausschließen.\n- B – nur Typangabe im YAML-Kopf: Eindeutig. Dafür braucht jede Konzeptdatei einen Kopf, also eine zusätzliche Angabe, die man pflegen muss.\n- C – Rangfolge aus Kopf, leno.yaml und Dateiname: Im Normalfall ohne Pflege nutzbar, Abweichungen lassen sich ausdrücklich festlegen. Nachteil: Es gibt drei Quellen, deren Zusammenspiel klar geregelt sein muss."
      },
      {
        "name": "Entscheidung und Gründe",
        "line": 19,
        "text": "Gewählt ist C. Für jede Datei gilt diese Rangfolge:\n\n1. Typangabe im YAML-Kopf: Sie entscheidet für diese Datei. Damit lässt sich eine anders benannte Datei als Konzept einschließen oder eine CONCEPT.md ausdrücklich ausschließen.\n2. Pfad aus leno.yaml (concept:): Diese Angabe gibt es bereits, sie wird nur ausgelesen. Sie benennt zusätzlich eine Datei als Konzept und ersetzt die Konvention nicht.\n3. Dateiname exakt CONCEPT.md: Konvention. Groß- und Kleinschreibung zählen; concept.md oder Concept.md sind kein Konzept. Damit gilt etwa die Leno-Vorlage templates/concept.md nicht als Konzept.\n\nOhne Kopf ist eine Datei also ein Konzept, wenn leno.yaml sie nennt oder sie CONCEPT.md heißt. Ein Repo darf mehrere Konzepte enthalten.\n\nGründe: Der Normalfall kommt ohne zusätzliche Angaben aus, wie es „Ableiten vor Erfassen“ verlangt. Für Abweichungen gibt es trotzdem einen eindeutigen Weg."
      },
      {
        "name": "Folgen und Neubewertung",
        "line": 31,
        "text": "- Ein Kopf ist nur bei Abweichungen nötig.\n- Die Prüfung muss die Rangfolge deterministisch anwenden und Widersprüche melden.\n- (Vorschlag, offen) Ein Konzept gilt für seinen Ordner und dessen Unterordner, bis ein näheres Konzept folgt. Zwei Konzepte im selben Ordner meldet die Prüfung als Widerspruch.\n- Offene Folgeentscheidungen in späteren ADRs:\n  - die genauen Namen der Kopf-Felder und das Schema der Abschnitte (Auslesen über Überschriften),\n  - die Umsetzung in der Marketplace-CLI leno (siehe cli/CONCEPT.md).\n- Neu zu bewerten ist die Entscheidung, wenn sich die Rangfolge in der Praxis als schwer nachvollziehbar erweist oder weitere Quellen hinzukommen."
      }
    ],
    "intent": null
  },
  "I-0015": {
    "format": "leno.show/1",
    "found": true,
    "message": "",
    "type": "intent",
    "id": "I-0015",
    "title": "Arbeit als Baum je Feature",
    "path": "docs/intents/I-0015-feature-tree.md",
    "line": 1,
    "status": "in_progress",
    "sections": [
      {
        "name": "Bezug und Änderung",
        "line": 55,
        "text": "Setzt das Feature Arbeit als Baum je Feature um. Branch: feature/I-0015-feature-tree. Die Ideen stammen aus Leons Sammlung vom 2026-12-10 (bisher docs/ideas.md); T1 hat sie ins Feature überführt und die Lücke vom selben Tag aufgenommen: „annehmen“ im Mod änderte ADR-0003 und ADR-0006 auf main ohne Commit, und die Leno-Prüfung ließ dort keinen Commit zu (von Hand nachgeholt mit Commit d9ea44b auf einem eigenen Branch mit Leno-Exempt).\n\nBaut auf I-0011 (Baum, Kennungen) und I-0006 (Fortschritt, Annehmen) auf. Die dort offene Frage, ob die Liste „Zu erledigen“ unter dem Baum bleibt, beantwortet das Feature: Sie geht im Baum auf.\n\nReihenfolge: T2 vor T6; T3 vor T7; T4 vor T5 und T6."
      },
      {
        "name": "Offene Arbeitsfragen",
        "line": 62,
        "text": "- Form von leno show: entschieden im Vertrag leno.show/1.\n- Ob der Mod leno show beim Aufklappen einzeln aufruft oder die Details beim Laden für alle sichtbaren Entscheidungen und Intents holt (Vorschlag, offen: einzeln beim Aufklappen, Ergebnis bis zum nächsten Neuladen behalten)."
      }
    ],
    "intent": {
      "kind": "feature",
      "feature": "F-0016",
      "branches": [
        "feature/I-0015-feature-tree"
      ],
      "done": 5,
      "total": 8,
      "tasks": [
        {
          "id": "T1",
          "title": "Planung angelegt – Feature F-0016 und Intent I-0015 aus Leons Ideen (docs/ideas.md), Lücke „annehmen auf main“ als Kriterium, Verweise in work-progress und nested-overview",
          "status": "done",
          "line": 9,
          "covers": [],
          "duties": [
            "file:docs/features/F-0016-feature-tree.md",
            "file:docs/features/F-0009-work-progress.md",
            "file:docs/features/F-0014-nested-overview.md"
          ]
        },
        {
          "id": "T2",
          "title": "leno show <kennung> [--json] liefert Details zu Entscheidung, Intent und Feature; Vertrag leno.show/1 in smr/contract/README.md",
          "status": "done",
          "line": 16,
          "covers": [
            "AC-11"
          ],
          "duties": [
            "test",
            "file:smr/contract/README.md"
          ]
        },
        {
          "id": "T3",
          "title": "leno adr accept nennt nach dem Annehmen den nächsten Schritt (Branch mit aktivem Intent oder Basis), im Text und mit --json im Feld next; committet nie selbst",
          "status": "done",
          "line": 21,
          "covers": [
            "AC-12"
          ],
          "duties": [
            "test"
          ]
        },
        {
          "id": "T4",
          "title": "Reiter „Arbeit“ als Baum je Feature mit den Gruppen Kriterien, Fragen und Entscheidungen, Tasks; „ohne Feature“, Gruppe Prüfmeldungen, Liste „Zu erledigen“ entfällt, Erledigtes ausgegraut; Tests aus der echten Ausgabe von leno",
          "status": "done",
          "line": 26,
          "covers": [
            "AC-01",
            "AC-02",
            "AC-03",
            "AC-04",
            "AC-05",
            "AC-06",
            "AC-14"
          ],
          "duties": [
            "test"
          ]
        },
        {
          "id": "T5",
          "title": "Filter „Offen“/„Alle“ mit der Taste f, Anzeige des geltenden Filters",
          "status": "done",
          "line": 31,
          "covers": [
            "AC-07"
          ],
          "duties": [
            "test"
          ]
        },
        {
          "id": "T6",
          "title": "Details per Klick aus leno show mit den Knöpfen [annehmen], [bearbeiten] und [@ in den Chat]; der Verweis kommt nur noch über den Knopf",
          "status": "open",
          "line": 36,
          "covers": [
            "AC-08",
            "AC-09",
            "AC-10"
          ],
          "duties": [
            "test"
          ]
        },
        {
          "id": "T7",
          "title": "Mod zeigt nach dem Annehmen den nächsten Schritt aus leno und den Knopf [Commit-Anweisung in den Chat]",
          "status": "open",
          "line": 41,
          "covers": [
            "AC-13"
          ],
          "duties": [
            "test"
          ]
        },
        {
          "id": "T8",
          "title": "leno show, nächster Schritt nach dem Annehmen und der neue Reiter „Arbeit“ in den Beschreibungen erklärt",
          "status": "open",
          "line": 46,
          "covers": [],
          "duties": [
            "docs:leno-guide/skills/leno-cli/SKILL.md",
            "docs:smr/README.md",
            "docs:cli/README.md"
          ]
        }
      ]
    }
  }
}
