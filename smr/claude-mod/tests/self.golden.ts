// Echte Ausgabe von `leno overview --json` für dieses Repo (Feature nested-overview, AC-08).
// Erzeugt mit: (cd cli && go test ./internal/overview -run TestModSelf -self); nicht von Hand ändern.
export const SELF = {
  "format": "leno.overview/1",
  "kpis": [
    {
      "key": "concepts",
      "label": "Vorhaben",
      "labelOne": "Vorhaben",
      "value": 5
    },
    {
      "key": "features",
      "label": "Features",
      "labelOne": "Feature",
      "value": 16
    },
    {
      "key": "criteria_done",
      "label": "erledigte Akzeptanzkriterien",
      "labelOne": "erledigtes Akzeptanzkriterium",
      "value": 147
    },
    {
      "key": "criteria",
      "label": "Akzeptanzkriterien",
      "labelOne": "Akzeptanzkriterium",
      "value": 148
    },
    {
      "key": "decisions",
      "label": "offene Entscheidungen",
      "labelOne": "offene Entscheidung",
      "value": 1
    },
    {
      "key": "intents",
      "label": "Intents in Arbeit",
      "labelOne": "Intent in Arbeit",
      "value": 2
    },
    {
      "key": "tasks",
      "label": "offene Tasks",
      "labelOne": "offener Task",
      "value": 1
    },
    {
      "key": "findings",
      "label": "Prüfmeldungen",
      "labelOne": "Prüfmeldung",
      "value": 0
    },
    {
      "key": "inbox",
      "label": "neue Einträge im Eingang",
      "labelOne": "neuer Eintrag im Eingang",
      "value": 4
    }
  ],
  "concepts": [
    {
      "type": "concept",
      "id": ".",
      "title": "private.nonnast.dev.my_plugins",
      "path": "CONCEPT.md",
      "line": 1,
      "folder": ".",
      "depth": 0,
      "kind": null,
      "uses": [],
      "idea": {
        "text": "Verständnis ist nicht greifbar. → Ein Projekt erklärt sich selbst – Menschen und Agenten gleichermaßen.",
        "problem": "Verständnis ist nicht greifbar.",
        "goal": "Ein Projekt erklärt sich selbst – Menschen und Agenten gleichermaßen.",
        "line": 19
      },
      "sections": [
        {
          "name": "Vision",
          "line": 3,
          "text": "Mensch und KI-Agent arbeiten an einem Projekt mit demselben Verständnis. Beide sehen jederzeit, was das Projekt ist, was darin geschieht und warum. Agenten handeln dabei so, wie der Mensch selbst vorgehen würde."
        },
        {
          "name": "Mission",
          "line": 7,
          "text": "Wir machen das Verständnis eines Projekts und die Arbeitsweise der Menschen dahinter für Menschen und Agenten zugänglich: aus dem, was bereits vorhanden ist, und ohne zusätzlichen Pflegeaufwand."
        },
        {
          "name": "Problem",
          "line": 11,
          "text": "- Verständnis ist nicht greifbar. Was ein Teil des Projekts ist, warum es ihn gibt, was dort getan wurde, was gerade läuft und was entschieden ist, steckt in Köpfen, ist verstreut oder wird getrennt vom eigentlichen Inhalt gepflegt. Wer einsteigt – ein Mensch, ein Agent, eine neue Sitzung – muss es mühsam rekonstruieren.\n- Getrennt gepflegte Information veraltet. Was an zwei Orten steht, läuft auseinander. Deshalb wird es nicht gepflegt, und man kann sich nicht darauf verlassen.\n- Agenten arbeiten ohne die Perspektive des Menschen. Sie springen in die Umsetzung, ohne nach Nutzen, Kern und kleinstem ersten Stand zu fragen, und legen Informationen doppelt oder am falschen Ort ab. Beleg: Dieses Vorhaben selbst begann so.\n\nBetroffen sind zuerst ich selbst bei der Arbeit mit KI-Agenten in der Kommandozeile, später weitere Menschen, die so arbeiten (Annahme)."
        },
        {
          "name": "Ziel",
          "line": 19,
          "text": "Ein Projekt erklärt sich selbst – Menschen und Agenten gleichermaßen. Ich verstehe jedes meiner Projekte jederzeit ohne Suchen, und Agenten arbeiten darin nach meinem Vorgehen."
        },
        {
          "name": "Lösungsansatz",
          "line": 23,
          "text": "Vier Funktionen, die zusammenwirken:\n\n1. Verstehen. Ein Projekt wird verlässlich ausgelesen: Jeder Teil wird als Objekt erkannt (Was ist das?), nach einem festen Schema beschrieben (Was gehört dazu?) und mit anderen in Beziehung gesetzt (Wovon hängt es ab?). Quelle ist, was es schon gibt. Nur was sich nicht ableiten lässt, wird ergänzt – direkt am Objekt selbst.\n2. Prüfen. Jeder darf die Angaben ändern, Mensch wie Agent. Eine Prüfung stellt sicher, dass sie eindeutig auslesbar bleiben und nichts doppelt steht.\n3. Zeigen. Das Bild des Projekts erscheint dort, wo gearbeitet wird, und beantwortet zwei Fragen: Was läuft gerade? Was ist dieser Teil, und was wurde dort getan?\n4. Leiten. Haltung und Vorgehen werden so bereitgestellt, dass Agenten die richtigen Fragen zur richtigen Zeit stellen und jede Information an genau einem Ort ablegen."
        },
        {
          "name": "Nutzen und Mehrwert",
          "line": 32,
          "text": "- Für Menschen: Überblick ohne Suchen, schneller Wiedereinstieg, nachvollziehbar, was Agenten getan haben.\n- Für Agenten: verlässlicher Kontext statt Vermutungen, weniger Rückfragen und Fehlannahmen.\n- Für das Projekt: eine Information, ein Ort. Keine Pflegeschuld, nachvollziehbare Entscheidungen."
        },
        {
          "name": "Strategie",
          "line": 38,
          "text": "- Ableiten vor Erfassen. Vorhandenes nutzen, nichts doppelt aufschreiben.\n- Am Objekt statt daneben. Ergänzungen stehen dort, wo sie gelten.\n- Verlässlich statt interpretiert. Feste Regeln liefern das Bild; KI nutzt es, statt es jedes Mal neu zu erraten.\n- Haltung und Sichtbarkeit getrennt, aber abgestimmt. Das Vorgehen und das Bild des Projekts werden unabhängig voneinander bereitgestellt.\n- Offen für mehrere Assistenten und Oberflächen, zuerst dort, wo ich arbeite: beim Agenten in der Kommandozeile.\n- Klein am eigenen Projekt beginnen und aus der Nutzung lernen."
        }
      ],
      "message": ""
    },
    {
      "type": "concept",
      "id": "cli",
      "title": "leno – Marketplace-CLI",
      "path": "cli/CONCEPT.md",
      "line": 1,
      "folder": "cli",
      "depth": 1,
      "kind": null,
      "uses": [],
      "idea": {
        "text": "Einrichten ist mühsam. → Ein Befehl richtet den Marketplace ein, und ein Werkzeug beantwortet alle Fragen der Plugins über ein Projekt – für jeden Aufrufer gleich.",
        "problem": "Einrichten ist mühsam.",
        "goal": "Ein Befehl richtet den Marketplace ein, und ein Werkzeug beantwortet alle Fragen der Plugins über ein Projekt – für jeden Aufrufer gleich.",
        "line": 21
      },
      "sections": [
        {
          "name": "Vision",
          "line": 5,
          "text": "Wer mit dem Marketplace arbeitet, braucht genau ein Werkzeug: Es richtet alles ein und liefert Menschen, Agenten und Oberflächen dieselben verlässlichen Antworten über ein Projekt."
        },
        {
          "name": "Mission",
          "line": 9,
          "text": "Wir bündeln die Funktionen der Plugins an einer Stelle und machen sie für Menschen und Agenten gleichermaßen aufrufbar – mit festen Regeln statt Interpretation."
        },
        {
          "name": "Problem",
          "line": 13,
          "text": "- Einrichten ist mühsam. Die Plugins müssen je Assistent einzeln eingerichtet und aktuell gehalten werden. Beleg: Der Leno Guide war in Claude Code nicht installiert und hat deshalb nicht gewirkt.\n- Funktionen sind verstreut. Jedes Plugin bringt eigene Skripte mit. Wer sie nutzen will – Mensch, Agent oder Oberfläche –, muss wissen, wo welche liegt und wie sie aufgerufen wird.\n- Ohne feste Regeln entstehen unterschiedliche Ergebnisse. Liest jeder Agent und jede Oberfläche ein Projekt selbst aus, kommen verschiedene Bilder heraus.\n\nBetroffen bin zuerst ich selbst bei der Arbeit mit KI-Agenten in der Kommandozeile, später weitere Nutzer des Marketplace (Annahme)."
        },
        {
          "name": "Ziel",
          "line": 21,
          "text": "Ein Befehl richtet den Marketplace ein, und ein Werkzeug beantwortet alle Fragen der Plugins über ein Projekt – für jeden Aufrufer gleich."
        },
        {
          "name": "Lösungsansatz",
          "line": 25,
          "text": "1. Einrichten. Den Marketplace mit seinen Plugins für Claude Code und Codex in einem Schritt installieren, aktualisieren und entfernen.\n2. Objekte erkennen und auslesen. Die Objekte eines Projekts nach festen Regeln finden und als strukturiertes Ergebnis liefern.\n3. Prüfen. Feststellen, ob Angaben eindeutig auslesbar sind und nichts doppelt steht.\n4. Erzeugen. Neue Objekte nach den Vorlagen der Plugins anlegen.\n5. Bereitstellen. Agenten und Oberflächen wie Mod und VS Code nutzen dieselben Funktionen, statt eigene Regeln zu haben."
        },
        {
          "name": "Nutzen und Mehrwert",
          "line": 33,
          "text": "- Für Menschen: ein Einstieg, ein Befehl zum Einrichten, eine Stelle für Hilfe.\n- Für Agenten: verlässliche, maschinenlesbare Antworten statt eigener Auslegung.\n- Für Oberflächen: dieselben Ergebnisse wie im Chat, ohne eigene Auswertung."
        },
        {
          "name": "Strategie",
          "line": 39,
          "text": "- Eine Installation, ein Werkzeug.\n- Verlässlich statt interpretiert. Feste Regeln liefern das Ergebnis; Agenten nutzen es.\n- Plugins bleiben getrennt. Die CLI bündelt nur deren Funktionen und vermischt ihre Inhalte nicht.\n- Für Agenten gemacht. Jede Funktion ist aufrufbar und liefert ihre Ausgabe auch maschinenlesbar.\n- Klein anfangen. Zuerst Einrichten und die ersten Objekttypen, dann erweitern."
        }
      ],
      "message": ""
    },
    {
      "type": "concept",
      "id": "smr",
      "title": "smr",
      "path": "smr/CONCEPT.md",
      "line": 1,
      "folder": "smr",
      "depth": 1,
      "kind": null,
      "uses": [],
      "idea": {
        "text": "Das Bild des Projekts liegt verstreut. → Ein Blick in die Übersicht genügt, um zu wissen, worum es im Projekt geht und was ansteht, in jeder Oberfläche gleich.",
        "problem": "Das Bild des Projekts liegt verstreut.",
        "goal": "Ein Blick in die Übersicht genügt, um zu wissen, worum es im Projekt geht und was ansteht, in jeder Oberfläche gleich.",
        "line": 18
      },
      "sections": [
        {
          "name": "Vision",
          "line": 5,
          "text": "Wer an einem Projekt arbeitet, sieht dort, wo er arbeitet, jederzeit, was das Projekt ist und was darin gerade geschieht."
        },
        {
          "name": "Mission",
          "line": 9,
          "text": "Wir machen das Bild eines Projekts sichtbar, das leno nach festen Regeln ausliest, für Menschen in den Oberflächen, in denen sie arbeiten."
        },
        {
          "name": "Problem",
          "line": 13,
          "text": "- Das Bild des Projekts liegt verstreut. Vorhaben, Features, Entscheidungen und laufende Arbeit stehen in vielen Dateien; wer einsteigt, muss sie einzeln öffnen.\n- Jede Oberfläche deutet selbst. Liest jede Ansicht die Dateien auf eigene Weise, zeigen zwei Ansichten zwei verschiedene Bilder."
        },
        {
          "name": "Ziel",
          "line": 18,
          "text": "Ein Blick in die Übersicht genügt, um zu wissen, worum es im Projekt geht und was ansteht, in jeder Oberfläche gleich."
        },
        {
          "name": "Lösungsansatz",
          "line": 22,
          "text": "1. Zusammenfassen. Das Bild des Projekts auf einer Startseite bündeln: Kennzahlen und die Vorhaben mit ihrer Idee.\n2. Vertiefen. Arbeit, Dateien, Worktrees und Architektur je in einer eigenen Ansicht.\n3. Weiterfragen. Ein Klick bringt die Stelle in den Chat oder öffnet die Datei."
        },
        {
          "name": "Nutzen und Mehrwert",
          "line": 28,
          "text": "- Schneller Wiedereinstieg ohne Suchen.\n- Dasselbe Bild für Mensch und Agent, weil beide dieselbe Quelle nutzen."
        },
        {
          "name": "Strategie",
          "line": 33,
          "text": "- Zeigen statt deuten. Die Oberflächen lesen keine Dateien selbst, sondern nur, was leno liefert.\n- Dort, wo gearbeitet wird. Zuerst neben dem Chat, dann im Editor.\n- Wenig auf einmal. Eine Startseite mit dem Wichtigsten; Einzelheiten auf Klick."
        }
      ],
      "message": ""
    },
    {
      "type": "concept",
      "id": "smr/claude-mod",
      "title": "Mod",
      "path": "smr/claude-mod/CONCEPT.md",
      "line": 4,
      "folder": "smr/claude-mod",
      "depth": 2,
      "kind": null,
      "uses": [
        "cli"
      ],
      "idea": {
        "text": "Kontext wechseln kostet. → Überblick und Rückfrage ohne Wechsel: Die Übersicht steht neben dem Chat und bleibt nach jeder Antwort aktuell.",
        "problem": "Kontext wechseln kostet.",
        "goal": "Überblick und Rückfrage ohne Wechsel: Die Übersicht steht neben dem Chat und bleibt nach jeder Antwort aktuell.",
        "line": 21
      },
      "sections": [
        {
          "name": "Vision",
          "line": 8,
          "text": "Neben dem Chat steht immer das aktuelle Bild des Projekts, und jede Stelle daraus ist einen Klick vom Gespräch entfernt."
        },
        {
          "name": "Mission",
          "line": 12,
          "text": "Wir zeigen die Projektübersicht dort, wo mit dem Agenten in der Kommandozeile gearbeitet wird, und bringen ihre Stellen direkt in den Chat."
        },
        {
          "name": "Problem",
          "line": 16,
          "text": "- Kontext wechseln kostet. Wer im Chat arbeitet, muss für den Überblick in Dateien oder einen Editor wechseln.\n- Verweise tippen ist mühsam. Will man den Agenten nach einer Stelle fragen, sucht man Datei und Zeile selbst heraus."
        },
        {
          "name": "Ziel",
          "line": 21,
          "text": "Überblick und Rückfrage ohne Wechsel: Die Übersicht steht neben dem Chat und bleibt nach jeder Antwort aktuell."
        },
        {
          "name": "Lösungsansatz",
          "line": 25,
          "text": "1. Übersicht neben dem Chat mit Startseite und weiteren Reitern.\n2. Klick in den Chat: ein Verweis auf die Stelle landet im Eingabefeld.\n3. Statuszeile: was gerade in Arbeit ist."
        },
        {
          "name": "Nutzen und Mehrwert",
          "line": 31,
          "text": "- Wiedereinstieg in einer neuen Sitzung ohne Suchen.\n- Präzise Fragen an den Agenten mit einem Klick."
        },
        {
          "name": "Strategie",
          "line": 36,
          "text": "- Nur anzeigen, was leno liefert. Keine eigene Auswertung.\n- Nach jeder Antwort neu lesen, damit das Bild Schritt hält.\n- Verständliche Hinweise statt leerer Flächen, wenn etwas fehlt."
        }
      ],
      "message": ""
    },
    {
      "type": "concept",
      "id": "smr/vscode",
      "title": "VS-Code-Ansicht",
      "path": "smr/vscode/CONCEPT.md",
      "line": 4,
      "folder": "smr/vscode",
      "depth": 2,
      "kind": null,
      "uses": [
        "cli"
      ],
      "idea": {
        "text": "Im Editor fehlt der Überblick. → Im Editor genügt ein Blick in die Seitenleiste, um zu wissen, was ansteht, und ein Klick, um dorthin zu springen.",
        "problem": "Im Editor fehlt der Überblick.",
        "goal": "Im Editor genügt ein Blick in die Seitenleiste, um zu wissen, was ansteht, und ein Klick, um dorthin zu springen.",
        "line": 20
      },
      "sections": [
        {
          "name": "Vision",
          "line": 8,
          "text": "Wer im Editor arbeitet, sieht dasselbe Bild des Projekts wie neben dem Chat."
        },
        {
          "name": "Mission",
          "line": 12,
          "text": "Wir zeigen die Projektübersicht im Editor und öffnen jede Stelle mit einem Klick."
        },
        {
          "name": "Problem",
          "line": 16,
          "text": "- Im Editor fehlt der Überblick. Die Dateiliste zeigt Ordner, nicht Vorhaben, Entscheidungen und laufende Arbeit."
        },
        {
          "name": "Ziel",
          "line": 20,
          "text": "Im Editor genügt ein Blick in die Seitenleiste, um zu wissen, was ansteht, und ein Klick, um dorthin zu springen."
        },
        {
          "name": "Lösungsansatz",
          "line": 24,
          "text": "1. Übersicht in der Seitenleiste mit Kennzahlen und Gruppen.\n2. Klick öffnet die Datei an der passenden Zeile."
        },
        {
          "name": "Nutzen und Mehrwert",
          "line": 29,
          "text": "- Kein Suchen nach der richtigen Datei.\n- Dasselbe Bild wie im Chat, weil beide dieselbe Quelle nutzen."
        },
        {
          "name": "Strategie",
          "line": 34,
          "text": "- Nur anzeigen, was leno liefert. Keine eigene Auswertung.\n- Nur in vertrauenswürdigen Ordnern, weil Programme gestartet werden."
        }
      ],
      "message": ""
    }
  ],
  "objects": {
    "format": "leno.objects/2",
    "types": [
      "adr",
      "changelog",
      "component",
      "concept",
      "feature",
      "intent",
      "note"
    ],
    "counts": {
      "adr": 7,
      "changelog": 1,
      "component": 5,
      "concept": 5,
      "feature": 16,
      "intent": 18,
      "note": 6,
      "findings": 0
    },
    "objects": [
      {
        "type": "adr",
        "id": "ADR-0001",
        "title": "Eine CLI für den ganzen Marketplace",
        "path": "docs/adr/ADR-0001-marketplace-cli.md",
        "line": 1,
        "status": "angenommen",
        "open": []
      },
      {
        "type": "adr",
        "id": "ADR-0002",
        "title": "Go als Sprache der CLI",
        "path": "docs/adr/ADR-0002-go-language.md",
        "line": 1,
        "status": "angenommen",
        "open": []
      },
      {
        "type": "adr",
        "id": "ADR-0003",
        "title": "Erkennung eines Konzepts",
        "path": "docs/adr/ADR-0003-concept-detection.md",
        "line": 1,
        "status": "angenommen",
        "open": [
          {
            "line": 35,
            "text": "(Vorschlag, offen) Ein Konzept gilt für seinen Ordner und dessen Unterordner, bis ein näheres Konzept folgt. Zwei Konzepte im selben Ordner meldet die Prüfung als Widerspruch."
          }
        ]
      },
      {
        "type": "adr",
        "id": "ADR-0004",
        "title": "Prüflogik für Intents in der CLI",
        "path": "docs/adr/ADR-0004-intent-logic-in-cli.md",
        "line": 1,
        "status": "angenommen",
        "open": [
          {
            "line": 21,
            "text": "**Ende des Übergangs (Vorschlag, offen):** Seit [I-0001](../intents/I-0001-intent-workflow.md) beschreiben die Skills nur noch `leno`. Neue Regeln entstehen nur dort, zuerst L7 (Verweise auf Features und Akzeptanzkriterien, auch Formfehler in `feature:` und `covers:`; L1 bleibt wie in Python). Die Abgleichtests in `cli/cmd/leno/flow_test.go` führen diese Fälle als bewusste Abweichung; die Python-Prüfung ist eingefroren und wird entfernt, sobald kein Repo mehr `.leno/leno_check.py` nutzt."
          }
        ]
      },
      {
        "type": "adr",
        "id": "ADR-0005",
        "title": "Vorlagen und Erzeugen in der CLI",
        "path": "docs/adr/ADR-0005-templates-in-cli.md",
        "line": 1,
        "status": "angenommen",
        "open": []
      },
      {
        "type": "adr",
        "id": "ADR-0006",
        "title": "Kinder einer CLI und Erkennen eines Mods",
        "path": "docs/adr/ADR-0006-cli-children-and-mod-detection.md",
        "line": 1,
        "status": "angenommen",
        "open": []
      },
      {
        "type": "adr",
        "id": "ADR-0007",
        "title": "Format und Ort der Ablauf-Vorlagen",
        "path": "docs/adr/ADR-0007-workflow-templates.md",
        "line": 1,
        "status": "vorgeschlagen",
        "open": [
          {
            "line": 25,
            "text": "Vorgeschlagen sind **A** und **E** (Vorschlag, offen; noch nicht von Leon entschieden). Gründe: A folgt dem Format aller Leno-Dateien und hält den Prompt lesbar; E hält die Abläufe dort, wo das Vorgehen beschrieben ist, und `leno` liefert sie trotzdem ohne Abhängigkeit vom Installationsort. Die Kopie ist erzeugt, nie von Hand gepflegt; der Vergleichstest macht jede Abweichung sichtbar."
          },
          {
            "line": 27,
            "text": "Die Leitplanken, die `leno` an jeden Prompt hängt, stehen ebenso im Leno Guide (`leno-guide/workflows/guardrails.md`) und werden mit eingebettet. Ein Repo ergänzt eigene in `docs/workflows/guardrails.md`, kann aber keine abschalten (Vorschlag, offen)."
          }
        ]
      },
      {
        "type": "changelog",
        "id": "2026-12-10",
        "title": "2026-12-10",
        "path": "CHANGELOG.md",
        "line": 5,
        "version": null,
        "date": "2026-12-10",
        "items": [
          {
            "text": "Arbeiten mit Intents: `leno` prüft jeden Commit auf dem Weg Intent → Task → Commit (I-0001).",
            "line": 7,
            "section": "",
            "intents": [
              "I-0001"
            ]
          },
          {
            "text": "Plugin Leno Guide über den Marketplace installierbar, für Claude Code mit Sitzungshinweis und Sperre ohne aktiven Intent, für Codex mit den Skills (I-0001).",
            "line": 8,
            "section": "",
            "intents": [
              "I-0001"
            ]
          },
          {
            "text": "Projektübersicht als Mod für Claude Code und als Ansicht in VS Code (I-0002).",
            "line": 9,
            "section": "",
            "intents": [
              "I-0002"
            ]
          },
          {
            "text": "Eine Ablage für alle Dokumente unter `docs/` (I-0003).",
            "line": 10,
            "section": "",
            "intents": [
              "I-0003"
            ]
          },
          {
            "text": "Objektmodell der CLI: `leno objects`, `leno validate` und `leno new` für Konzepte, Features, Intents und Entscheidungen (I-0004).",
            "line": 11,
            "section": "",
            "intents": [
              "I-0004"
            ]
          },
          {
            "text": "Startseite mit Kennzahlen und allen Vorhaben (I-0005).",
            "line": 12,
            "section": "",
            "intents": [
              "I-0005"
            ]
          },
          {
            "text": "Reiter „Arbeit“ mit dem Fortschritt je Feature und der Liste „Zu erledigen“ (I-0006).",
            "line": 13,
            "section": "",
            "intents": [
              "I-0006"
            ]
          },
          {
            "text": "Reiter „Architektur“ zeigt die Teile des Repos in zwei Ebenen (I-0007).",
            "line": 14,
            "section": "",
            "intents": [
              "I-0007"
            ]
          },
          {
            "text": "Reiter „Dateien“ zeigt live, welche Dateien der Agent ändert (I-0008).",
            "line": 15,
            "section": "",
            "intents": [
              "I-0008"
            ]
          },
          {
            "text": "Reiter „Worktrees“ zeigt jeden Worktree mit Abstand zur Basis und Zustand (I-0009).",
            "line": 16,
            "section": "",
            "intents": [
              "I-0009"
            ]
          },
          {
            "text": "Mehrere Repos in einem Arbeitsordner, mit Auswahl oben rechts (I-0010).",
            "line": 17,
            "section": "",
            "intents": [
              "I-0010"
            ]
          },
          {
            "text": "Features mit Kennung (`F-0001`) und ein Baum Feature → Intent → Task im Reiter „Arbeit“ (I-0011).",
            "line": 18,
            "section": "",
            "intents": [
              "I-0011"
            ]
          },
          {
            "text": "Reiter „Changelog“ zeigt die Einträge aus `CHANGELOG.md` und was noch fehlt; `leno changelog` liefert dasselbe (I-0012).",
            "line": 19,
            "section": "",
            "intents": [
              "I-0012"
            ]
          },
          {
            "text": "Reiter „Abläufe“ setzt einen Auftrag an den Agenten Schritt für Schritt zusammen; `leno workflows`, `leno workflow render` und `leno skills` liefern dasselbe (I-0013).",
            "line": 20,
            "section": "",
            "intents": [
              "I-0013"
            ]
          },
          {
            "text": "Eingang für Ideen, Feedback und Fehler: `leno note add` hält sie fest, der Reiter „Eingang“ zeigt sie nach Status (I-0014).",
            "line": 21,
            "section": "",
            "intents": [
              "I-0014"
            ]
          },
          {
            "text": "Reiter „Arbeit“ als Baum je Feature mit Kriterien, Fragen und Entscheidungen und Tasks, Filter „Offen“/„Alle“ und Details per Klick aus `leno show`; nach „annehmen“ nennt `leno adr accept` den nächsten Schritt und committet nie selbst (I-0015).",
            "line": 22,
            "section": "",
            "intents": [
              "I-0015"
            ]
          },
          {
            "text": "Marketplace in Claude Code und Codex einrichten, anzeigen und entfernen: `leno install`, `leno doctor` und `leno uninstall`, ändern erst mit `--yes` (I-0016).",
            "line": 23,
            "section": "",
            "intents": [
              "I-0016"
            ]
          },
          {
            "text": "Einstieg für Fremde im `README.md`; hängt ein Client (z. B. `codex plugin list`), bricht `leno` nach 20 s ab und nennt die Befehle von Hand (I-0018).",
            "line": 24,
            "section": "",
            "intents": [
              "I-0018"
            ]
          },
          {
            "text": "Nach dem Erfassen nennt `leno note add` den nächsten Schritt wie `leno adr accept`; `leno note next` und der Reiter „Eingang“ zeigen ihn für noch nicht committete Einträge, ohne aktiven Intent mit Knopf für die Commit-Anweisung (I-0017).",
            "line": 25,
            "section": "",
            "intents": [
              "I-0017"
            ]
          },
          {
            "text": "Nacharbeit an erledigten Intents über einen Folge-Intent (`leno intent new --followup`); die Commit-Prüfung nennt diesen Weg und prüft bei `git commit --amend` den ganzen Commit (I-0017).",
            "line": 26,
            "section": "",
            "intents": [
              "I-0017"
            ]
          }
        ],
        "intents": [
          "I-0001",
          "I-0002",
          "I-0003",
          "I-0004",
          "I-0005",
          "I-0006",
          "I-0007",
          "I-0008",
          "I-0009",
          "I-0010",
          "I-0011",
          "I-0012",
          "I-0013",
          "I-0014",
          "I-0015",
          "I-0016",
          "I-0018",
          "I-0017"
        ]
      },
      {
        "type": "component",
        "id": "cli",
        "title": "leno – Marketplace-CLI",
        "path": "cli/CONCEPT.md",
        "line": 1,
        "kind": "cli",
        "kindFrom": "manifest",
        "dir": "cli",
        "concept": "cli/CONCEPT.md",
        "manifest": "cli/go.mod",
        "parent": null,
        "children": [
          {
            "name": "adr",
            "part": "command",
            "path": "cli/cmd/leno/cmd_adr.go",
            "component": null
          },
          {
            "name": "changelog",
            "part": "command",
            "path": "cli/cmd/leno/cmd_changelog.go",
            "component": null
          },
          {
            "name": "check",
            "part": "command",
            "path": "cli/cmd/leno/cmd_check.go",
            "component": null
          },
          {
            "name": "doctor",
            "part": "command",
            "path": "cli/cmd/leno/cmd_doctor.go",
            "component": null
          },
          {
            "name": "files",
            "part": "command",
            "path": "cli/cmd/leno/cmd_files.go",
            "component": null
          },
          {
            "name": "install",
            "part": "command",
            "path": "cli/cmd/leno/cmd_install.go",
            "component": null
          },
          {
            "name": "intent",
            "part": "command",
            "path": "cli/cmd/leno/cmd_intent.go",
            "component": null
          },
          {
            "name": "migrate",
            "part": "command",
            "path": "cli/cmd/leno/cmd_migrate.go",
            "component": null
          },
          {
            "name": "new",
            "part": "command",
            "path": "cli/cmd/leno/cmd_new.go",
            "component": null
          },
          {
            "name": "note",
            "part": "command",
            "path": "cli/cmd/leno/cmd_note.go",
            "component": null
          },
          {
            "name": "objects",
            "part": "command",
            "path": "cli/cmd/leno/cmd_objects.go",
            "component": null
          },
          {
            "name": "overview",
            "part": "command",
            "path": "cli/cmd/leno/cmd_overview.go",
            "component": null
          },
          {
            "name": "setup",
            "part": "command",
            "path": "cli/cmd/leno/cmd_setup.go",
            "component": null
          },
          {
            "name": "show",
            "part": "command",
            "path": "cli/cmd/leno/cmd_show.go",
            "component": null
          },
          {
            "name": "template",
            "part": "command",
            "path": "cli/cmd/leno/cmd_template.go",
            "component": null
          },
          {
            "name": "uninstall",
            "part": "command",
            "path": "cli/cmd/leno/cmd_uninstall.go",
            "component": null
          },
          {
            "name": "validate",
            "part": "command",
            "path": "cli/cmd/leno/cmd_validate.go",
            "component": null
          },
          {
            "name": "workflows",
            "part": "command",
            "path": "cli/cmd/leno/cmd_workflows.go",
            "component": null
          },
          {
            "name": "worktrees",
            "part": "command",
            "path": "cli/cmd/leno/cmd_worktrees.go",
            "component": null
          }
        ]
      },
      {
        "type": "component",
        "id": "leno-guide",
        "title": "leno-guide",
        "path": "leno-guide/.claude-plugin/plugin.json",
        "line": 1,
        "kind": "plugin",
        "kindFrom": "manifest",
        "dir": "leno-guide",
        "concept": null,
        "manifest": "leno-guide/.claude-plugin/plugin.json",
        "parent": null,
        "children": []
      },
      {
        "type": "component",
        "id": "smr",
        "title": "smr",
        "path": "smr/CONCEPT.md",
        "line": 1,
        "kind": "other",
        "kindFrom": "none",
        "dir": "smr",
        "concept": "smr/CONCEPT.md",
        "manifest": null,
        "parent": null,
        "children": [
          {
            "name": "Mod",
            "part": "component",
            "path": "smr/claude-mod/CONCEPT.md",
            "component": "smr/claude-mod"
          },
          {
            "name": "VS-Code-Ansicht",
            "part": "component",
            "path": "smr/vscode/CONCEPT.md",
            "component": "smr/vscode"
          }
        ]
      },
      {
        "type": "component",
        "id": "smr/claude-mod",
        "title": "Mod",
        "path": "smr/claude-mod/CONCEPT.md",
        "line": 4,
        "kind": "client",
        "kindFrom": "manifest",
        "dir": "smr/claude-mod",
        "concept": "smr/claude-mod/CONCEPT.md",
        "manifest": "smr/claude-mod/.claude-plugin/plugin.json",
        "parent": "smr",
        "children": []
      },
      {
        "type": "component",
        "id": "smr/vscode",
        "title": "VS-Code-Ansicht",
        "path": "smr/vscode/CONCEPT.md",
        "line": 4,
        "kind": "client",
        "kindFrom": "manifest",
        "dir": "smr/vscode",
        "concept": "smr/vscode/CONCEPT.md",
        "manifest": "smr/vscode/package.json",
        "parent": "smr",
        "children": []
      },
      {
        "type": "concept",
        "id": ".",
        "title": "private.nonnast.dev.my_plugins",
        "path": "CONCEPT.md",
        "line": 1,
        "folder": ".",
        "depth": 0,
        "kind": null,
        "uses": [],
        "idea": {
          "text": "Verständnis ist nicht greifbar. → Ein Projekt erklärt sich selbst – Menschen und Agenten gleichermaßen.",
          "problem": "Verständnis ist nicht greifbar.",
          "goal": "Ein Projekt erklärt sich selbst – Menschen und Agenten gleichermaßen.",
          "line": 19
        },
        "sections": [
          {
            "name": "Vision",
            "line": 3,
            "text": "Mensch und KI-Agent arbeiten an einem Projekt mit demselben Verständnis. Beide sehen jederzeit, was das Projekt ist, was darin geschieht und warum. Agenten handeln dabei so, wie der Mensch selbst vorgehen würde."
          },
          {
            "name": "Mission",
            "line": 7,
            "text": "Wir machen das Verständnis eines Projekts und die Arbeitsweise der Menschen dahinter für Menschen und Agenten zugänglich: aus dem, was bereits vorhanden ist, und ohne zusätzlichen Pflegeaufwand."
          },
          {
            "name": "Problem",
            "line": 11,
            "text": "- Verständnis ist nicht greifbar. Was ein Teil des Projekts ist, warum es ihn gibt, was dort getan wurde, was gerade läuft und was entschieden ist, steckt in Köpfen, ist verstreut oder wird getrennt vom eigentlichen Inhalt gepflegt. Wer einsteigt – ein Mensch, ein Agent, eine neue Sitzung – muss es mühsam rekonstruieren.\n- Getrennt gepflegte Information veraltet. Was an zwei Orten steht, läuft auseinander. Deshalb wird es nicht gepflegt, und man kann sich nicht darauf verlassen.\n- Agenten arbeiten ohne die Perspektive des Menschen. Sie springen in die Umsetzung, ohne nach Nutzen, Kern und kleinstem ersten Stand zu fragen, und legen Informationen doppelt oder am falschen Ort ab. Beleg: Dieses Vorhaben selbst begann so.\n\nBetroffen sind zuerst ich selbst bei der Arbeit mit KI-Agenten in der Kommandozeile, später weitere Menschen, die so arbeiten (Annahme)."
          },
          {
            "name": "Ziel",
            "line": 19,
            "text": "Ein Projekt erklärt sich selbst – Menschen und Agenten gleichermaßen. Ich verstehe jedes meiner Projekte jederzeit ohne Suchen, und Agenten arbeiten darin nach meinem Vorgehen."
          },
          {
            "name": "Lösungsansatz",
            "line": 23,
            "text": "Vier Funktionen, die zusammenwirken:\n\n1. Verstehen. Ein Projekt wird verlässlich ausgelesen: Jeder Teil wird als Objekt erkannt (Was ist das?), nach einem festen Schema beschrieben (Was gehört dazu?) und mit anderen in Beziehung gesetzt (Wovon hängt es ab?). Quelle ist, was es schon gibt. Nur was sich nicht ableiten lässt, wird ergänzt – direkt am Objekt selbst.\n2. Prüfen. Jeder darf die Angaben ändern, Mensch wie Agent. Eine Prüfung stellt sicher, dass sie eindeutig auslesbar bleiben und nichts doppelt steht.\n3. Zeigen. Das Bild des Projekts erscheint dort, wo gearbeitet wird, und beantwortet zwei Fragen: Was läuft gerade? Was ist dieser Teil, und was wurde dort getan?\n4. Leiten. Haltung und Vorgehen werden so bereitgestellt, dass Agenten die richtigen Fragen zur richtigen Zeit stellen und jede Information an genau einem Ort ablegen."
          },
          {
            "name": "Nutzen und Mehrwert",
            "line": 32,
            "text": "- Für Menschen: Überblick ohne Suchen, schneller Wiedereinstieg, nachvollziehbar, was Agenten getan haben.\n- Für Agenten: verlässlicher Kontext statt Vermutungen, weniger Rückfragen und Fehlannahmen.\n- Für das Projekt: eine Information, ein Ort. Keine Pflegeschuld, nachvollziehbare Entscheidungen."
          },
          {
            "name": "Strategie",
            "line": 38,
            "text": "- Ableiten vor Erfassen. Vorhandenes nutzen, nichts doppelt aufschreiben.\n- Am Objekt statt daneben. Ergänzungen stehen dort, wo sie gelten.\n- Verlässlich statt interpretiert. Feste Regeln liefern das Bild; KI nutzt es, statt es jedes Mal neu zu erraten.\n- Haltung und Sichtbarkeit getrennt, aber abgestimmt. Das Vorgehen und das Bild des Projekts werden unabhängig voneinander bereitgestellt.\n- Offen für mehrere Assistenten und Oberflächen, zuerst dort, wo ich arbeite: beim Agenten in der Kommandozeile.\n- Klein am eigenen Projekt beginnen und aus der Nutzung lernen."
          }
        ],
        "message": ""
      },
      {
        "type": "concept",
        "id": "cli",
        "title": "leno – Marketplace-CLI",
        "path": "cli/CONCEPT.md",
        "line": 1,
        "folder": "cli",
        "depth": 1,
        "kind": null,
        "uses": [],
        "idea": {
          "text": "Einrichten ist mühsam. → Ein Befehl richtet den Marketplace ein, und ein Werkzeug beantwortet alle Fragen der Plugins über ein Projekt – für jeden Aufrufer gleich.",
          "problem": "Einrichten ist mühsam.",
          "goal": "Ein Befehl richtet den Marketplace ein, und ein Werkzeug beantwortet alle Fragen der Plugins über ein Projekt – für jeden Aufrufer gleich.",
          "line": 21
        },
        "sections": [
          {
            "name": "Vision",
            "line": 5,
            "text": "Wer mit dem Marketplace arbeitet, braucht genau ein Werkzeug: Es richtet alles ein und liefert Menschen, Agenten und Oberflächen dieselben verlässlichen Antworten über ein Projekt."
          },
          {
            "name": "Mission",
            "line": 9,
            "text": "Wir bündeln die Funktionen der Plugins an einer Stelle und machen sie für Menschen und Agenten gleichermaßen aufrufbar – mit festen Regeln statt Interpretation."
          },
          {
            "name": "Problem",
            "line": 13,
            "text": "- Einrichten ist mühsam. Die Plugins müssen je Assistent einzeln eingerichtet und aktuell gehalten werden. Beleg: Der Leno Guide war in Claude Code nicht installiert und hat deshalb nicht gewirkt.\n- Funktionen sind verstreut. Jedes Plugin bringt eigene Skripte mit. Wer sie nutzen will – Mensch, Agent oder Oberfläche –, muss wissen, wo welche liegt und wie sie aufgerufen wird.\n- Ohne feste Regeln entstehen unterschiedliche Ergebnisse. Liest jeder Agent und jede Oberfläche ein Projekt selbst aus, kommen verschiedene Bilder heraus.\n\nBetroffen bin zuerst ich selbst bei der Arbeit mit KI-Agenten in der Kommandozeile, später weitere Nutzer des Marketplace (Annahme)."
          },
          {
            "name": "Ziel",
            "line": 21,
            "text": "Ein Befehl richtet den Marketplace ein, und ein Werkzeug beantwortet alle Fragen der Plugins über ein Projekt – für jeden Aufrufer gleich."
          },
          {
            "name": "Lösungsansatz",
            "line": 25,
            "text": "1. Einrichten. Den Marketplace mit seinen Plugins für Claude Code und Codex in einem Schritt installieren, aktualisieren und entfernen.\n2. Objekte erkennen und auslesen. Die Objekte eines Projekts nach festen Regeln finden und als strukturiertes Ergebnis liefern.\n3. Prüfen. Feststellen, ob Angaben eindeutig auslesbar sind und nichts doppelt steht.\n4. Erzeugen. Neue Objekte nach den Vorlagen der Plugins anlegen.\n5. Bereitstellen. Agenten und Oberflächen wie Mod und VS Code nutzen dieselben Funktionen, statt eigene Regeln zu haben."
          },
          {
            "name": "Nutzen und Mehrwert",
            "line": 33,
            "text": "- Für Menschen: ein Einstieg, ein Befehl zum Einrichten, eine Stelle für Hilfe.\n- Für Agenten: verlässliche, maschinenlesbare Antworten statt eigener Auslegung.\n- Für Oberflächen: dieselben Ergebnisse wie im Chat, ohne eigene Auswertung."
          },
          {
            "name": "Strategie",
            "line": 39,
            "text": "- Eine Installation, ein Werkzeug.\n- Verlässlich statt interpretiert. Feste Regeln liefern das Ergebnis; Agenten nutzen es.\n- Plugins bleiben getrennt. Die CLI bündelt nur deren Funktionen und vermischt ihre Inhalte nicht.\n- Für Agenten gemacht. Jede Funktion ist aufrufbar und liefert ihre Ausgabe auch maschinenlesbar.\n- Klein anfangen. Zuerst Einrichten und die ersten Objekttypen, dann erweitern."
          }
        ],
        "message": ""
      },
      {
        "type": "concept",
        "id": "smr",
        "title": "smr",
        "path": "smr/CONCEPT.md",
        "line": 1,
        "folder": "smr",
        "depth": 1,
        "kind": null,
        "uses": [],
        "idea": {
          "text": "Das Bild des Projekts liegt verstreut. → Ein Blick in die Übersicht genügt, um zu wissen, worum es im Projekt geht und was ansteht, in jeder Oberfläche gleich.",
          "problem": "Das Bild des Projekts liegt verstreut.",
          "goal": "Ein Blick in die Übersicht genügt, um zu wissen, worum es im Projekt geht und was ansteht, in jeder Oberfläche gleich.",
          "line": 18
        },
        "sections": [
          {
            "name": "Vision",
            "line": 5,
            "text": "Wer an einem Projekt arbeitet, sieht dort, wo er arbeitet, jederzeit, was das Projekt ist und was darin gerade geschieht."
          },
          {
            "name": "Mission",
            "line": 9,
            "text": "Wir machen das Bild eines Projekts sichtbar, das leno nach festen Regeln ausliest, für Menschen in den Oberflächen, in denen sie arbeiten."
          },
          {
            "name": "Problem",
            "line": 13,
            "text": "- Das Bild des Projekts liegt verstreut. Vorhaben, Features, Entscheidungen und laufende Arbeit stehen in vielen Dateien; wer einsteigt, muss sie einzeln öffnen.\n- Jede Oberfläche deutet selbst. Liest jede Ansicht die Dateien auf eigene Weise, zeigen zwei Ansichten zwei verschiedene Bilder."
          },
          {
            "name": "Ziel",
            "line": 18,
            "text": "Ein Blick in die Übersicht genügt, um zu wissen, worum es im Projekt geht und was ansteht, in jeder Oberfläche gleich."
          },
          {
            "name": "Lösungsansatz",
            "line": 22,
            "text": "1. Zusammenfassen. Das Bild des Projekts auf einer Startseite bündeln: Kennzahlen und die Vorhaben mit ihrer Idee.\n2. Vertiefen. Arbeit, Dateien, Worktrees und Architektur je in einer eigenen Ansicht.\n3. Weiterfragen. Ein Klick bringt die Stelle in den Chat oder öffnet die Datei."
          },
          {
            "name": "Nutzen und Mehrwert",
            "line": 28,
            "text": "- Schneller Wiedereinstieg ohne Suchen.\n- Dasselbe Bild für Mensch und Agent, weil beide dieselbe Quelle nutzen."
          },
          {
            "name": "Strategie",
            "line": 33,
            "text": "- Zeigen statt deuten. Die Oberflächen lesen keine Dateien selbst, sondern nur, was leno liefert.\n- Dort, wo gearbeitet wird. Zuerst neben dem Chat, dann im Editor.\n- Wenig auf einmal. Eine Startseite mit dem Wichtigsten; Einzelheiten auf Klick."
          }
        ],
        "message": ""
      },
      {
        "type": "concept",
        "id": "smr/claude-mod",
        "title": "Mod",
        "path": "smr/claude-mod/CONCEPT.md",
        "line": 4,
        "folder": "smr/claude-mod",
        "depth": 2,
        "kind": null,
        "uses": [
          "cli"
        ],
        "idea": {
          "text": "Kontext wechseln kostet. → Überblick und Rückfrage ohne Wechsel: Die Übersicht steht neben dem Chat und bleibt nach jeder Antwort aktuell.",
          "problem": "Kontext wechseln kostet.",
          "goal": "Überblick und Rückfrage ohne Wechsel: Die Übersicht steht neben dem Chat und bleibt nach jeder Antwort aktuell.",
          "line": 21
        },
        "sections": [
          {
            "name": "Vision",
            "line": 8,
            "text": "Neben dem Chat steht immer das aktuelle Bild des Projekts, und jede Stelle daraus ist einen Klick vom Gespräch entfernt."
          },
          {
            "name": "Mission",
            "line": 12,
            "text": "Wir zeigen die Projektübersicht dort, wo mit dem Agenten in der Kommandozeile gearbeitet wird, und bringen ihre Stellen direkt in den Chat."
          },
          {
            "name": "Problem",
            "line": 16,
            "text": "- Kontext wechseln kostet. Wer im Chat arbeitet, muss für den Überblick in Dateien oder einen Editor wechseln.\n- Verweise tippen ist mühsam. Will man den Agenten nach einer Stelle fragen, sucht man Datei und Zeile selbst heraus."
          },
          {
            "name": "Ziel",
            "line": 21,
            "text": "Überblick und Rückfrage ohne Wechsel: Die Übersicht steht neben dem Chat und bleibt nach jeder Antwort aktuell."
          },
          {
            "name": "Lösungsansatz",
            "line": 25,
            "text": "1. Übersicht neben dem Chat mit Startseite und weiteren Reitern.\n2. Klick in den Chat: ein Verweis auf die Stelle landet im Eingabefeld.\n3. Statuszeile: was gerade in Arbeit ist."
          },
          {
            "name": "Nutzen und Mehrwert",
            "line": 31,
            "text": "- Wiedereinstieg in einer neuen Sitzung ohne Suchen.\n- Präzise Fragen an den Agenten mit einem Klick."
          },
          {
            "name": "Strategie",
            "line": 36,
            "text": "- Nur anzeigen, was leno liefert. Keine eigene Auswertung.\n- Nach jeder Antwort neu lesen, damit das Bild Schritt hält.\n- Verständliche Hinweise statt leerer Flächen, wenn etwas fehlt."
          }
        ],
        "message": ""
      },
      {
        "type": "concept",
        "id": "smr/vscode",
        "title": "VS-Code-Ansicht",
        "path": "smr/vscode/CONCEPT.md",
        "line": 4,
        "folder": "smr/vscode",
        "depth": 2,
        "kind": null,
        "uses": [
          "cli"
        ],
        "idea": {
          "text": "Im Editor fehlt der Überblick. → Im Editor genügt ein Blick in die Seitenleiste, um zu wissen, was ansteht, und ein Klick, um dorthin zu springen.",
          "problem": "Im Editor fehlt der Überblick.",
          "goal": "Im Editor genügt ein Blick in die Seitenleiste, um zu wissen, was ansteht, und ein Klick, um dorthin zu springen.",
          "line": 20
        },
        "sections": [
          {
            "name": "Vision",
            "line": 8,
            "text": "Wer im Editor arbeitet, sieht dasselbe Bild des Projekts wie neben dem Chat."
          },
          {
            "name": "Mission",
            "line": 12,
            "text": "Wir zeigen die Projektübersicht im Editor und öffnen jede Stelle mit einem Klick."
          },
          {
            "name": "Problem",
            "line": 16,
            "text": "- Im Editor fehlt der Überblick. Die Dateiliste zeigt Ordner, nicht Vorhaben, Entscheidungen und laufende Arbeit."
          },
          {
            "name": "Ziel",
            "line": 20,
            "text": "Im Editor genügt ein Blick in die Seitenleiste, um zu wissen, was ansteht, und ein Klick, um dorthin zu springen."
          },
          {
            "name": "Lösungsansatz",
            "line": 24,
            "text": "1. Übersicht in der Seitenleiste mit Kennzahlen und Gruppen.\n2. Klick öffnet die Datei an der passenden Zeile."
          },
          {
            "name": "Nutzen und Mehrwert",
            "line": 29,
            "text": "- Kein Suchen nach der richtigen Datei.\n- Dasselbe Bild wie im Chat, weil beide dieselbe Quelle nutzen."
          },
          {
            "name": "Strategie",
            "line": 34,
            "text": "- Nur anzeigen, was leno liefert. Keine eigene Auswertung.\n- Nur in vertrauenswürdigen Ordnern, weil Programme gestartet werden."
          }
        ],
        "message": ""
      },
      {
        "type": "feature",
        "id": "F-0001",
        "title": "Architektur in zwei Ebenen",
        "path": "docs/features/F-0001-architecture-view.md",
        "line": 4,
        "slug": "architecture-view",
        "story": "Als jemand, der ein Repo verstehen will, sehe ich seine Architektur immer in genau zwei Ebenen, z. B. „Clients (Mod, VS-Code-Ansicht) → CLI (Befehle)“, und kann eine Ebene tiefer oder zurück gehen. So bleibt das Bild überschaubar, egal wie groß das Repo ist. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktionen „Verstehen“ und „Zeigen“; abgeleitet wird nach „Ableiten vor Erfassen“.",
        "concept": "CONCEPT.md",
        "sections": [
          {
            "name": "Verhalten und Nutzen",
            "line": 6
          },
          {
            "name": "Umfang und Grenzen",
            "line": 9
          },
          {
            "name": "Akzeptanzkriterien",
            "line": 37
          },
          {
            "name": "Grenzfälle und Fehlerfälle",
            "line": 47
          },
          {
            "name": "Verweise und offene Fachfragen",
            "line": 60
          }
        ],
        "criteria": [
          {
            "id": "AC-01",
            "line": 38,
            "text": "Der Reiter „Architektur“ zeigt immer genau zwei Ebenen.",
            "isProposal": false
          },
          {
            "id": "AC-02",
            "line": 39,
            "text": "Wird eine Komponente geöffnet, steht sie oben und ihre Kinder darunter; zurück führt zur vorigen Ansicht.",
            "isProposal": false
          },
          {
            "id": "AC-03",
            "line": 40,
            "text": "Jeder Ordner mit `CONCEPT.md` oder einem der Manifeste erscheint als Komponente, ohne dass etwas zusätzlich gepflegt wird.",
            "isProposal": false
          },
          {
            "id": "AC-04",
            "line": 41,
            "text": "Jede Komponente trägt eine Art; abgeleitet nach den Regeln oben, sonst aus `kind:` im Konzeptkopf. Die oberste Ebene ist nach Art gruppiert.",
            "isProposal": false
          },
          {
            "id": "AC-05",
            "line": 42,
            "text": "Beziehungen aus Manifesten erscheinen ohne zusätzliche Angabe; `uses:` im Konzeptkopf ergänzt nur, was sich nicht ableiten lässt.",
            "isProposal": false
          },
          {
            "id": "AC-06",
            "line": 43,
            "text": "Eine `uses:`-Angabe auf eine unbekannte Komponente erscheint als Prüfmeldung mit Datei und Zeile.",
            "isProposal": false
          },
          {
            "id": "AC-07",
            "line": 44,
            "text": "`leno objects --type component --json` liefert Komponenten mit Art, Kindern und Beziehungen.",
            "isProposal": false
          },
          {
            "id": "AC-08",
            "line": 45,
            "text": "In diesem Repo zeigt die oberste Ebene „Clients (Mod, VS-Code-Ansicht) → CLI (Befehle)“.",
            "isProposal": false
          }
        ],
        "cases": [
          {
            "situation": "Repo ohne Konzept und ohne Manifest",
            "expected": "Hinweis „keine Komponenten erkannt“",
            "line": 50
          },
          {
            "situation": "Komponente ohne Kinder",
            "expected": "Öffnen bleibt wirkungslos, Hinweis „keine Teile“",
            "line": 51
          },
          {
            "situation": "Oberste Ebene, zurück",
            "expected": "bleibt, nichts passiert",
            "line": 52
          },
          {
            "situation": "Ordner mit mehreren Manifesten",
            "expected": "eine Komponente, Art aus dem ersten Manifest in fester Reihenfolge (`plugin.json`, `package.json`, `go.mod`)",
            "line": 53
          },
          {
            "situation": "Art nicht ableitbar, kein `kind:`",
            "expected": "Gruppe „Sonstiges“",
            "line": 54
          },
          {
            "situation": "Client ohne Konzept",
            "expected": "erscheint ohne `uses:`-Beziehung; Hinweis, dass ein Konzept fehlt",
            "line": 55
          },
          {
            "situation": "Kreis in den Beziehungen",
            "expected": "wird gezeigt, nicht aufgelöst; kein Absturz",
            "line": 56
          },
          {
            "situation": "Manifest nicht lesbar",
            "expected": "Komponente erscheint ohne Beziehungen, Prüfmeldung",
            "line": 57
          },
          {
            "situation": "`node_modules`, `.git` und Build-Ordner",
            "expected": "werden nicht durchsucht",
            "line": 58
          }
        ],
        "progress": {
          "covered": [
            "AC-01",
            "AC-02",
            "AC-03",
            "AC-04",
            "AC-05",
            "AC-06",
            "AC-07",
            "AC-08"
          ],
          "total": 8
        },
        "open": [
          {
            "line": 14,
            "text": "Ein Ordner ohne eigene Art und ohne Manifest, der nur andere Komponenten umfasst (z. B. `smr/` um Mod und VS-Code-Ansicht), ist Rahmen und bildet oben keine eigene Gruppe; seine Komponenten stehen oben, und eine Beziehung auf ihn gilt für sie. Eine Komponente, die in einer anderen sichtbaren Komponente liegt, erscheint erst, wenn diese geöffnet wird (Vorschlag, offen)."
          },
          {
            "line": 16,
            "text": "Eine Komponente lässt sich auswählen und öffnen; sie steht dann oben, ihre Kinder darunter. Zurück geht es zur vorigen Ansicht. Tasten (Vorschlag, offen): Enter öffnet, Backspace geht zurück."
          },
          {
            "line": 63,
            "text": "Offen: genaue Form von `uses:` und `kind:` im Konzeptkopf. Vorschlag, offen: `kind:` ist eine von `client`, `cli`, `plugin`, `other`; `uses:` ist eine Liste von Ordnern relativ zum Repo (z. B. `uses: [cli]`), ersatzweise relativ zum Ordner des Konzepts oder der eindeutige Name einer Komponente."
          }
        ]
      },
      {
        "type": "feature",
        "id": "F-0002",
        "title": "Eine Ablage für Dokumente",
        "path": "docs/features/F-0002-docs-layout.md",
        "line": 4,
        "slug": "docs-layout",
        "story": "Als jemand, der mit Agenten an diesem Repo arbeitet, finde ich alle Entscheidungen, Features und Intents an einem Ort, und jeder Commit wird gegen seinen Intent geprüft. So müssen Mensch und Agent nicht wissen, zu welchem Teil des Repos eine Datei gehört, um sie zu finden, und `leno` braucht je Art nur eine Ablage. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Strategie „Eine Information, ein Ort“.",
        "concept": "CONCEPT.md",
        "sections": [
          {
            "name": "Verhalten und Nutzen",
            "line": 6
          },
          {
            "name": "Umfang und Grenzen",
            "line": 9
          },
          {
            "name": "Akzeptanzkriterien",
            "line": 18
          },
          {
            "name": "Grenzfälle und Fehlerfälle",
            "line": 26
          },
          {
            "name": "Verweise und offene Fachfragen",
            "line": 36
          }
        ],
        "criteria": [
          {
            "id": "AC-01",
            "line": 19,
            "text": "Alle ADRs, Features und Intents des Repos liegen unter `docs/adr/`, `docs/features/` und `docs/intents/`; außerhalb davon gibt es keine weitere Ablage dieser Arten.",
            "isProposal": false
          },
          {
            "id": "AC-02",
            "line": 20,
            "text": "Jedes Konzept liegt als `CONCEPT.md` in dem Ordner, den es beschreibt.",
            "isProposal": false
          },
          {
            "id": "AC-03",
            "line": 21,
            "text": "`leno.yaml` im Repo-Stamm nennt die Ablagen und `base_branch: main`.",
            "isProposal": false
          },
          {
            "id": "AC-04",
            "line": 22,
            "text": "Alle Verweise auf verschobene Dateien führen zum neuen Ort; ein Link auf einen alten Ort bleibt nur, wo er bewusst Geschichte beschreibt.",
            "isProposal": false
          },
          {
            "id": "AC-05",
            "line": 23,
            "text": "Ein Commit ohne passenden Task-Trailer wird bei eingerichtetem Hook abgelehnt; die Meldung nennt den nächsten Schritt.",
            "isProposal": false
          },
          {
            "id": "AC-06",
            "line": 24,
            "text": "Ein Pull Request mit einem Commit ohne passenden Task-Trailer schlägt im CI-Workflow fehl, auch wenn der Commit lokal mit `--no-verify` entstand.",
            "isProposal": false
          }
        ],
        "cases": [
          {
            "situation": "`leno` fehlt auf einem Rechner",
            "expected": "Der Hook lehnt jeden Commit mit dem Hinweis ab, `leno` zu installieren oder einmalig `git commit --no-verify` zu nutzen",
            "line": 29
          },
          {
            "situation": "Commit mit `--no-verify`",
            "expected": "Lokal ungeprüft; im Pull Request prüft ihn der CI-Workflow mit `leno check range`. Von Hand nachprüfen lässt er sich mit `leno check range main..HEAD`",
            "line": 30
          },
          {
            "situation": "Das Repo liegt noch nicht auf GitHub",
            "expected": "Der CI-Workflow [ci.yml](../../.github/workflows/ci.yml) läuft erst mit GitHub-Remote; bis dahin prüft nur der lokale Hook",
            "line": 31
          },
          {
            "situation": "Push direkt auf `main` ohne Pull Request",
            "expected": "Der Workflow führt die Prüfbefehle aus, aber kein `leno check range`; die Commit-Prüfung bleibt beim lokalen Hook",
            "line": 32
          },
          {
            "situation": "Ein Teil des Repos braucht eigene Entscheidungen",
            "expected": "Sie liegen trotzdem in `docs/adr/`; der Bezug steht im ADR",
            "line": 33
          },
          {
            "situation": "Neuer Repo-Teil mit Konzept",
            "expected": "`CONCEPT.md` in seinem Ordner, ADRs, Features und Intents in `docs/`",
            "line": 34
          }
        ],
        "progress": {
          "covered": [
            "AC-01",
            "AC-02",
            "AC-03",
            "AC-04",
            "AC-05"
          ],
          "total": 6
        },
        "open": []
      },
      {
        "type": "feature",
        "id": "F-0003",
        "title": "Geänderte Dateien live",
        "path": "docs/features/F-0003-files-view.md",
        "line": 4,
        "slug": "files-view",
        "story": "Als jemand, der einem Agenten bei der Arbeit zusieht, sehe ich im Reiter „Dateien“ sofort, welche Dateien er gerade anlegt, ändert, löscht oder umbenennt. So bleibt nachvollziehbar, was der Agent tut, ohne den Editor zu öffnen. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktion „Zeigen“, Frage „Was läuft gerade?“.",
        "concept": "CONCEPT.md",
        "sections": [
          {
            "name": "Verhalten und Nutzen",
            "line": 6
          },
          {
            "name": "Umfang und Grenzen",
            "line": 9
          },
          {
            "name": "Akzeptanzkriterien",
            "line": 18
          },
          {
            "name": "Grenzfälle und Fehlerfälle",
            "line": 26
          },
          {
            "name": "Verweise und offene Fachfragen",
            "line": 37
          }
        ],
        "criteria": [
          {
            "id": "AC-01",
            "line": 19,
            "text": "Der Reiter „Dateien“ zeigt alle geänderten Dateien des Repos mit einem Zeichen für neu, geändert, gelöscht oder umbenannt.",
            "isProposal": false
          },
          {
            "id": "AC-02",
            "line": 20,
            "text": "Nachdem der Agent eine Datei geschrieben hat, erscheint sie in der Liste, ohne dass ich etwas tue.",
            "isProposal": false
          },
          {
            "id": "AC-03",
            "line": 21,
            "text": "Nach jeder Antwort des Agenten ist die Liste auf dem Stand von `git status`.",
            "isProposal": false
          },
          {
            "id": "AC-04",
            "line": 22,
            "text": "Eine neu hinzugekommene oder geänderte Zeile leuchtet kurz auf.",
            "isProposal": false
          },
          {
            "id": "AC-05",
            "line": 23,
            "text": "`leno files --json` liefert dieselbe Liste maschinenlesbar.",
            "isProposal": false
          },
          {
            "id": "AC-06",
            "line": 24,
            "text": "Ein Klick auf eine Zeile legt einen Verweis auf die Datei ins Eingabefeld.",
            "isProposal": false
          }
        ],
        "cases": [
          {
            "situation": "Keine Änderungen",
            "expected": "Hinweis „keine Änderungen“",
            "line": 29
          },
          {
            "situation": "Sehr viele Dateien",
            "expected": "Liste gekürzt mit Anzahl der übrigen; Kennzahl zeigt die Gesamtzahl",
            "line": 30
          },
          {
            "situation": "Datei durch `.gitignore` ausgeschlossen",
            "expected": "erscheint nicht",
            "line": 31
          },
          {
            "situation": "Kein Git-Repo",
            "expected": "Hinweis statt Fehler",
            "line": 32
          },
          {
            "situation": "Datei gestaged und danach weiter geändert",
            "expected": "erscheint einmal als geändert",
            "line": 33
          },
          {
            "situation": "Mehrere Schreibvorgänge kurz hintereinander",
            "expected": "eine Aktualisierung, jede betroffene Zeile leuchtet",
            "line": 34
          },
          {
            "situation": "`git` fehlt oder hängt",
            "expected": "Meldung, letzte Liste bleibt sichtbar und als veraltet markiert",
            "line": 35
          }
        ],
        "progress": {
          "covered": [
            "AC-01",
            "AC-02",
            "AC-03",
            "AC-04",
            "AC-05",
            "AC-06"
          ],
          "total": 6
        },
        "open": [
          {
            "line": 39,
            "text": "Offen: Gehören untracked Ordner als ein Eintrag oder als einzelne Dateien in die Liste? Umgesetzt sind einzelne Dateien (Vorschlag, offen)."
          }
        ]
      },
      {
        "type": "feature",
        "id": "F-0004",
        "title": "Installation",
        "path": "docs/features/F-0004-installation.md",
        "line": 4,
        "slug": "installation",
        "story": "Als Nutzer installiere ich den Marketplace mit seinen Plugins für Claude Code und Codex mit einem Befehl, damit alle Plugins wirken, ohne dass ich sie je Assistent einzeln einrichte. Problem und Richtung: [Konzept der CLI](../../cli/CONCEPT.md).",
        "concept": "cli/CONCEPT.md",
        "sections": [
          {
            "name": "Verhalten und Nutzen",
            "line": 6
          },
          {
            "name": "Umfang und Grenzen",
            "line": 10
          },
          {
            "name": "Akzeptanzkriterien",
            "line": 18
          },
          {
            "name": "Grenzfälle und Fehlerfälle",
            "line": 30
          },
          {
            "name": "Verweise und offene Fachfragen",
            "line": 47
          }
        ],
        "criteria": [
          {
            "id": "AC-01",
            "line": 20,
            "text": "Ein Befehl installiert den Marketplace mit allen Plugins für jeden vorhandenen Client (Claude Code, Codex); danach sind die Plugins im jeweiligen Client verfügbar.",
            "isProposal": false
          },
          {
            "id": "AC-02",
            "line": 21,
            "text": "Derselbe Befehl bringt eine bestehende Installation auf den aktuellen Stand.",
            "isProposal": false
          },
          {
            "id": "AC-03",
            "line": 22,
            "text": "Ein mehrfacher Aufruf ändert nichts, wenn schon alles aktuell ist, und richtet keinen Schaden an.",
            "isProposal": false
          },
          {
            "id": "AC-04",
            "line": 23,
            "text": "Ein Befehl zeigt je Client, welche Plugins in welcher Version installiert sind.",
            "isProposal": false
          },
          {
            "id": "AC-05",
            "line": 24,
            "text": "Fehlt ein Client, meldet die Installation das verständlich und richtet die übrigen trotzdem ein.",
            "isProposal": false
          },
          {
            "id": "AC-06",
            "line": 25,
            "text": "Ein Befehl entfernt Marketplace und Plugins wieder aus allen Clients.",
            "isProposal": false
          },
          {
            "id": "AC-07",
            "line": 26,
            "text": "Jeder Befehl meldet am Ende in Alltagssprache, was er getan hat; auf Wunsch auch maschinenlesbar.",
            "isProposal": false
          },
          {
            "id": "AC-08",
            "line": 27,
            "text": "Wer das Repo zum ersten Mal sieht, findet im README im Stamm, was er braucht und welche Schritte `leno` und die Plugins einrichten, prüfen, aktualisieren und entfernen, ohne weitere Dateien lesen zu müssen.",
            "isProposal": false
          },
          {
            "id": "AC-09",
            "line": 28,
            "text": "Antwortet ein Client nicht innerhalb einer kurzen Zeitgrenze, bricht `leno` den Aufruf ab, nennt den Aufruf, der hängt, und die Befehle zum Einrichten bzw. Entfernen von Hand; die übrigen Clients werden trotzdem bearbeitet.",
            "isProposal": false
          }
        ],
        "cases": [
          {
            "situation": "Kein Client installiert",
            "expected": "Verständliche Meldung, nichts wird verändert",
            "line": 34
          },
          {
            "situation": "Plugin im Client schon von Hand installiert",
            "expected": "Wird erkannt und übernommen, nicht doppelt installiert",
            "line": 35
          },
          {
            "situation": "Installation bricht mittendrin ab",
            "expected": "Erneuter Aufruf setzt sauber fort",
            "line": 36
          },
          {
            "situation": "Ein Plugin gibt es für einen Client nicht (z. B. Mod nur Claude Code)",
            "expected": "Wird für diesen Client übersprungen und so gemeldet; ein Mod ist erkennbar wie in [ADR-0006](../adr/ADR-0006-cli-children-and-mod-detection.md)",
            "line": 37
          },
          {
            "situation": "Marketplace gleichen Namens ist im Client aus einem anderen Ordner eingetragen",
            "expected": "Bleibt beim Einrichten und Entfernen unverändert; Meldung mit beiden Orten und dem nächsten Schritt, der Client wird übersprungen. Entfernen ohne Blick auf den Ort nur, wenn der Name ausdrücklich genannt ist (Vorschlag, offen)",
            "line": 38
          },
          {
            "situation": "Ordner des Marketplace gibt es nicht mehr",
            "expected": "Entfernen geht über den Namen des Marketplace; fehlt er, nennt die Meldung die eingetragenen Namen",
            "line": 39
          },
          {
            "situation": "Plugin ohne Versionsangabe",
            "expected": "Wird installiert; ob es eine neuere Fassung gibt, ist nicht erkennbar, das wird gemeldet. Aktualisiert wird nur, wenn sich die Version ändert (Vorschlag, offen)",
            "line": 40
          },
          {
            "situation": "Name eines Plugins oder des Marketplace mit unzulässigen Zeichen",
            "expected": "Wird übersprungen bzw. abgelehnt und so gemeldet; zulässig sind Buchstaben, Ziffern, Punkt, Unterstrich und Bindestrich, vorne Buchstabe oder Ziffer (Vorschlag, offen)",
            "line": 41
          },
          {
            "situation": "Client antwortet nicht (z. B. hängt `codex plugin list`)",
            "expected": "Nach 20 s abgebrochen, Client gilt als gescheitert; Meldung mit dem hängenden Aufruf und den Befehlen von Hand, die übrigen Clients laufen weiter. Die Zeitgrenze ändert `LENO_CLIENT_TIMEOUT` (Vorschlag, offen)",
            "line": 42
          },
          {
            "situation": "Stand nach dem Ändern nicht lesbar",
            "expected": "Gilt nicht als erledigt; Meldung, dass der Stand nicht prüfbar ist",
            "line": 43
          },
          {
            "situation": "Aufruf ohne Bestätigung",
            "expected": "Zeigt nur, was geschehen würde; nichts wird verändert",
            "line": 44
          },
          {
            "situation": "Keine Schreibrechte im Konfigurationsordner eines Clients",
            "expected": "Meldung mit betroffenem Ordner, übrige Clients werden eingerichtet",
            "line": 45
          }
        ],
        "progress": {
          "covered": [
            "AC-01",
            "AC-02",
            "AC-03",
            "AC-04",
            "AC-05",
            "AC-06",
            "AC-07",
            "AC-08",
            "AC-09"
          ],
          "total": 9
        },
        "open": [
          {
            "line": 14,
            "text": "Was sich in den Einstellungen eines Clients ändern würde, zeigt `leno` zuerst nur; geändert wird erst mit ausdrücklicher Bestätigung (`--yes`), weil die Einstellungen dem Nutzer gehören (Vorschlag, offen)."
          },
          {
            "line": 38,
            "text": "| Marketplace gleichen Namens ist im Client aus einem anderen Ordner eingetragen | Bleibt beim Einrichten und Entfernen unverändert; Meldung mit beiden Orten und dem nächsten Schritt, der Client wird übersprungen. Entfernen ohne Blick auf den Ort nur, wenn der Name ausdrücklich genannt ist (Vorschlag, offen) |"
          },
          {
            "line": 40,
            "text": "| Plugin ohne Versionsangabe | Wird installiert; ob es eine neuere Fassung gibt, ist nicht erkennbar, das wird gemeldet. Aktualisiert wird nur, wenn sich die Version ändert (Vorschlag, offen) |"
          },
          {
            "line": 41,
            "text": "| Name eines Plugins oder des Marketplace mit unzulässigen Zeichen | Wird übersprungen bzw. abgelehnt und so gemeldet; zulässig sind Buchstaben, Ziffern, Punkt, Unterstrich und Bindestrich, vorne Buchstabe oder Ziffer (Vorschlag, offen) |"
          },
          {
            "line": 42,
            "text": "| Client antwortet nicht (z. B. hängt `codex plugin list`) | Nach 20 s abgebrochen, Client gilt als gescheitert; Meldung mit dem hängenden Aufruf und den Befehlen von Hand, die übrigen Clients laufen weiter. Die Zeitgrenze ändert `LENO_CLIENT_TIMEOUT` (Vorschlag, offen) |"
          },
          {
            "line": 50,
            "text": "Offen: Wie kommt `leno` selbst auf den Rechner (Download, Paketverwaltung, Skript)? Bis dahin baut man es aus dem Klon ([README](../../README.md))."
          },
          {
            "line": 52,
            "text": "Offen: Ob Codex Hooks aus Plugins lädt, ist ungeprüft."
          },
          {
            "line": 53,
            "text": "Woher kommt der Marketplace: zunächst nur ein lokaler Ordner – `--from <ordner>`, sonst `marketplace:` aus der Nutzereinstellung `~/.leno/config.yaml`, sonst das Repo, in dem `leno` aufgerufen wird, wenn es ein Marketplace ist (Vorschlag, offen). Git-Repo oder Release bleiben offen."
          }
        ]
      },
      {
        "type": "feature",
        "id": "F-0005",
        "title": "Arbeiten mit Intents über leno",
        "path": "docs/features/F-0005-intent-workflow.md",
        "line": 4,
        "slug": "intent-workflow",
        "story": "Damit jede Änderung verlässlich einen Intent hat, legt `leno` Intents an, zeigt ihren Stand und verhindert Änderungen ohne Intent – für Menschen und Agenten gleich. Heute hängt das davon ab, dass ein Agent den Skill [leno-intent](../../leno-guide/skills/leno-intent/SKILL.md) rechtzeitig befolgt; das geschieht nicht zuverlässig. Richtung und Grenzen der CLI: [cli/CONCEPT.md](../../cli/CONCEPT.md).",
        "concept": "cli/CONCEPT.md",
        "sections": [
          {
            "name": "Verhalten und Nutzen",
            "line": 6
          },
          {
            "name": "Umfang und Grenzen",
            "line": 9
          },
          {
            "name": "Akzeptanzkriterien",
            "line": 39
          },
          {
            "name": "Grenzfälle und Fehlerfälle",
            "line": 55
          },
          {
            "name": "Verweise und offene Fachfragen",
            "line": 82
          }
        ],
        "criteria": [
          {
            "id": "AC-01",
            "line": 40,
            "text": "Ein Befehl legt einen Intent mit der nächsten freien ID, passendem Branch und Intent-Datei aus der Leno-Vorlage an; der neue Intent erscheint danach im Stand des Branches.",
            "isProposal": false
          },
          {
            "id": "AC-02",
            "line": 41,
            "text": "Wird ein Feature angegeben, nennt der neue Intent es; ein nicht existierendes oder mehrdeutiges Feature wird abgelehnt, ohne dass etwas angelegt wird.",
            "isProposal": false
          },
          {
            "id": "AC-03",
            "line": 42,
            "text": "Die Prüfung meldet jeden Verweis auf ein nicht existierendes Feature oder Akzeptanzkriterium mit Datei und Zeile.",
            "isProposal": false
          },
          {
            "id": "AC-04",
            "line": 43,
            "text": "Ein Befehl zeigt für den aktuellen Branch den aktiven Intent und seine offenen Tasks.",
            "isProposal": false
          },
          {
            "id": "AC-05",
            "line": 44,
            "text": "Für jedes Feature ist abrufbar, welche seiner Akzeptanzkriterien durch erledigte Tasks abgedeckt sind (z. B. „2 von 7“).",
            "isProposal": false
          },
          {
            "id": "AC-06",
            "line": 45,
            "text": "Ist kein Intent aktiv, wird eine Änderung an einer Datei, die keine Planungsdatei ist, vor dem Schreiben abgefangen; die Meldung nennt den Befehl zum Anlegen.",
            "isProposal": true
          },
          {
            "id": "AC-07",
            "line": 46,
            "text": "Änderungen an Planungsdateien sind ohne aktiven Intent möglich.",
            "isProposal": false
          },
          {
            "id": "AC-08",
            "line": 47,
            "text": "Die bestehenden Regeln L1–L4 und L6 gelten bei Commit und in der CI unverändert, ergänzt um AC-03.",
            "isProposal": false
          },
          {
            "id": "AC-09",
            "line": 48,
            "text": "Beim Sitzungsstart erscheint der Stand des Branches als Hinweis.",
            "isProposal": false
          },
          {
            "id": "AC-10",
            "line": 49,
            "text": "Jede genutzte Ausnahme (`Leno-Exempt`) ist im Stand sichtbar.",
            "isProposal": false
          },
          {
            "id": "AC-11",
            "line": 50,
            "text": "Jede Meldung nennt in Alltagssprache den nächsten Schritt; auf Wunsch liefert jeder Befehl dieselbe Auskunft maschinenlesbar.",
            "isProposal": false
          },
          {
            "id": "AC-12",
            "line": 51,
            "text": "Arbeitet ein Commit auf dem Branch eines erledigten oder abgebrochenen Intents oder trägt er eine Task-Zeile zu einem solchen Intent, nennt die Ablehnung als nächsten Schritt einen Folge-Intent mit `leno intent new --followup <kennung>` und die begründete Ausnahme als Notausgang.",
            "isProposal": true
          },
          {
            "id": "AC-13",
            "line": 52,
            "text": "`leno intent new --followup <kennung>` legt einen Intent an, der im Abschnitt „Bezug und Änderung“ auf den erledigten Intent verweist und ohne `--feature` dessen Feature übernimmt; einen unbekannten oder noch nicht erledigten Intent lehnt es ab, ohne etwas anzulegen.",
            "isProposal": false
          },
          {
            "id": "AC-14",
            "line": 53,
            "text": "Wird ein Commit mit `git commit --amend` ergänzt, zählt die Commit-Prüfung für die Pflichten eines Tasks alle Dateien des ganzen Commits, nicht nur die neu hinzugefügten; kann `leno` ein Amend nicht erkennen, nennt die Meldung zu L3 diesen Fall und den Ausweg.",
            "isProposal": false
          }
        ],
        "cases": [
          {
            "situation": "`main` ohne Intent",
            "expected": "Stand meldet „kein Intent aktiv“; Änderungen außer Planungsdateien werden abgefangen (siehe AC-06)",
            "line": 58
          },
          {
            "situation": "`mode: warn` in `leno.yaml`",
            "expected": "Sperre meldet nur und lässt die Änderung durch, wie die Commit-Prüfung (Vorschlag, offen)",
            "line": 59
          },
          {
            "situation": "Intent ist `planned`",
            "expected": "gilt nicht als aktiv (Vorschlag, offen); nur Planungsdateien sind frei",
            "line": 60
          },
          {
            "situation": "Branch ohne Intent-ID, detached HEAD",
            "expected": "gilt als „kein Intent aktiv“; Meldung nennt den Befehl zum Anlegen",
            "line": 61
          },
          {
            "situation": "Branch fällt unter `exempt_branches`",
            "expected": "keine Sperre, keine Prüfung; im Stand als Ausnahme sichtbar",
            "line": 62
          },
          {
            "situation": "Branch nennt einen Intent, den es nicht gibt",
            "expected": "Prüfung und Sperre melden den fehlenden Intent und den Befehl zum Anlegen",
            "line": 63
          },
          {
            "situation": "Intent ist `done` oder `cancelled`",
            "expected": "gilt nicht als aktiv; neue Änderungen brauchen einen neuen Intent, Nacharbeit einen Folge-Intent (`--followup`, Vorschlag, offen)",
            "line": 64
          },
          {
            "situation": "Folge-Intent zu einem Intent, der noch `in_progress` oder `review` ist",
            "expected": "wird abgelehnt; die Meldung nennt den Branch des Intents, auf dem weitergearbeitet wird",
            "line": 65
          },
          {
            "situation": "`git commit --amend` ergänzt die Task-Zeile oder eine Datei",
            "expected": "geprüft wird der ganze Commit gegen seinen Vorgänger, wie später in der CI",
            "line": 66
          },
          {
            "situation": "Ausnahme per `Leno-Exempt`",
            "expected": "wird angenommen, aber im Stand sichtbar gemacht",
            "line": 67
          },
          {
            "situation": "Änderung über die Shell statt über Datei-Werkzeuge",
            "expected": "der Hook greift nicht; Commit- und CI-Prüfung bleiben das Sicherheitsnetz",
            "line": 68
          },
          {
            "situation": "`leno` fehlt oder bricht ab",
            "expected": "Hook meldet das verständlich und lässt die Änderung durch (Vorschlag, offen); Commit- und CI-Prüfung bleiben das Sicherheitsnetz",
            "line": 69
          },
          {
            "situation": "Client ohne Hooks (z. B. Codex, ungeprüft)",
            "expected": "keine Sperre, kein Sitzungshinweis; Commit- und CI-Prüfung greifen",
            "line": 70
          },
          {
            "situation": "Task nennt Akzeptanzkriterien, Intent nennt kein Feature",
            "expected": "Prüfung meldet den fehlenden Feature-Bezug",
            "line": 71
          },
          {
            "situation": "Feature-Name passt zu mehreren Features (z. B. in mehreren Ablagen)",
            "expected": "wird abgelehnt mit Liste der Treffer",
            "line": 72
          },
          {
            "situation": "Akzeptanzkriterium wird nach Abschluss entfernt oder umbenannt",
            "expected": "Prüfung meldet den verwaisten Verweis; der Fortschritt zählt es nicht mehr",
            "line": 73
          },
          {
            "situation": "Tasks auf ungemergten Branches oder `cancelled`",
            "expected": "zählen nicht zum Fortschritt (Vorschlag, offen)",
            "line": 74
          },
          {
            "situation": "Ein Akzeptanzkriterium durch mehrere Tasks abgedeckt",
            "expected": "zählt einmal, sobald einer davon erledigt ist (Vorschlag, offen)",
            "line": 75
          },
          {
            "situation": "Anlegen, wenn der Branch schon existiert",
            "expected": "wird abgelehnt, nichts wird angelegt",
            "line": 76
          },
          {
            "situation": "Anlegen mit ungesicherten Änderungen",
            "expected": "wird abgelehnt oder fragt nach; nichts geht verloren",
            "line": 77
          },
          {
            "situation": "Anlegen ohne `leno.yaml`",
            "expected": "Standardablage gilt; Meldung nennt, wo der Intent liegt",
            "line": 78
          },
          {
            "situation": "ID ist auf einem entfernten Branch schon vergeben",
            "expected": "nächste freie ID berücksichtigt alle bekannten Branches; Konflikt wird gemeldet",
            "line": 79
          },
          {
            "situation": "Mehrere Ablagen im Repo (z. B. `docs/features/` im Stamm und in einem Unterordner)",
            "expected": "Features und Intents werden in allen Ablagen gefunden; doppelte IDs werden gemeldet",
            "line": 80
          }
        ],
        "progress": {
          "covered": [
            "AC-01",
            "AC-02",
            "AC-03",
            "AC-04",
            "AC-05",
            "AC-06",
            "AC-07",
            "AC-08",
            "AC-09",
            "AC-10",
            "AC-11",
            "AC-12",
            "AC-13",
            "AC-14"
          ],
          "total": 14
        },
        "open": [
          {
            "line": 13,
            "text": "**Aktiver Intent** (Vorschlag, offen): Der aktuelle Branch nennt die ID eines Intents, dessen Status `in_progress` oder `review` ist. Ein Intent mit `planned` erlaubt nur Planungsdateien, wie die bisherige Regel L1."
          },
          {
            "line": 32,
            "text": "Nacharbeit an einem erledigten oder abgebrochenen Intent bekommt einen Folge-Intent (Vorschlag, offen). Die Regel steht nur im Skill leno-intent (`leno-guide/skills/leno-intent/SKILL.md`, Abschnitt „Nacharbeit an erledigten Intents“); hier stehen die Kriterien AC-12 und AC-13."
          },
          {
            "line": 45,
            "text": "AC-06 (Vorschlag, offen – Sperren statt Warnen, mit `mode: warn` nur melden): Ist kein Intent aktiv, wird eine Änderung an einer Datei, die keine Planungsdatei ist, vor dem Schreiben abgefangen; die Meldung nennt den Befehl zum Anlegen."
          },
          {
            "line": 51,
            "text": "AC-12 (Vorschlag, offen): Arbeitet ein Commit auf dem Branch eines erledigten oder abgebrochenen Intents oder trägt er eine Task-Zeile zu einem solchen Intent, nennt die Ablehnung als nächsten Schritt einen Folge-Intent mit `leno intent new --followup <kennung>` und die begründete Ausnahme als Notausgang."
          },
          {
            "line": 59,
            "text": "| `mode: warn` in `leno.yaml` | Sperre meldet nur und lässt die Änderung durch, wie die Commit-Prüfung (Vorschlag, offen) |"
          },
          {
            "line": 60,
            "text": "| Intent ist `planned` | gilt nicht als aktiv (Vorschlag, offen); nur Planungsdateien sind frei |"
          },
          {
            "line": 69,
            "text": "| `leno` fehlt oder bricht ab | Hook meldet das verständlich und lässt die Änderung durch (Vorschlag, offen); Commit- und CI-Prüfung bleiben das Sicherheitsnetz |"
          },
          {
            "line": 74,
            "text": "| Tasks auf ungemergten Branches oder `cancelled` | zählen nicht zum Fortschritt (Vorschlag, offen) |"
          },
          {
            "line": 75,
            "text": "| Ein Akzeptanzkriterium durch mehrere Tasks abgedeckt | zählt einmal, sobald einer davon erledigt ist (Vorschlag, offen) |"
          },
          {
            "line": 84,
            "text": "Offen: Sperrt der Hook oder warnt er nur? Vorschlag, umgesetzt: Ohne aktiven Intent sperrt er (auf `main` wie auf jedem Branch), mit `mode: warn` meldet er nur; auf einem Branch mit aktivem Intent ist alles frei – Leon entscheidet."
          },
          {
            "line": 85,
            "text": "Offen: Definition „aktiver Intent“ (Vorschlag oben, so umgesetzt: `in_progress` oder `review`)."
          },
          {
            "line": 86,
            "text": "Offen: Welche Befehle meint AC-11 mit „jeder Befehl“? Vorschlag, umgesetzt: alle Befehle, die Auskunft geben (`intent new`, `current`, `guard`, `status`, `next-id`, `validate`, `check`), haben `--json`; die Hooks antworten ohnehin als JSON."
          },
          {
            "line": 87,
            "text": "Offen: Verhalten, wenn `leno` fehlt oder abbricht – Vorschlag, umgesetzt: warnen und durchlassen, weil Commit- und CI-Prüfung ohnehin greifen und ein kaputtes Werkzeug die Arbeit nicht anhalten soll – Leon entscheidet."
          },
          {
            "line": 88,
            "text": "Offen: Die Commit-Prüfung (L7) sucht Features nur in `features_dir`, `leno validate` auch über Kopf und Ablage-Konvention. Damit `leno intent new` keinen Intent anlegt, den die Commit-Prüfung ablehnt, nimmt es mit `--feature` nur Features aus `features_dir` an (Vorschlag, offen; betrifft AC-03 bei mehreren Ablagen)."
          },
          {
            "line": 89,
            "text": "Offen: Nacharbeit an erledigten Intents über einen Folge-Intent statt Wiederöffnen oder Ausnahme (Vorschlag, offen; Regel und Gründe im Skill leno-intent, `leno-guide/skills/leno-intent/SKILL.md`). Ob der Verweis ein eigenes Feld im Kopf bekommt (z. B. `followup:`), ist offen; vorerst steht er als Link im Text – Leon entscheidet."
          },
          {
            "line": 90,
            "text": "Offen: Mehrere Ablagen in einem Repo – wie werden sie benannt, und gilt eine ID-Folge für alle?"
          },
          {
            "line": 91,
            "text": "Offen: Wem gehört die Einrichtung im Zielprojekt (Hooks, CI, `leno.yaml`)? Vorschlag: Feature [Installation](F-0004-installation.md) oder eigenes Feature „Projekt einrichten“."
          },
          {
            "line": 92,
            "text": "Offen: endgültige Befehlsnamen; lädt Codex Hooks aus Plugins (ungeprüft, betrifft AC-06 und AC-09)?"
          }
        ]
      },
      {
        "type": "feature",
        "id": "F-0006",
        "title": "Mehrere Repos in einem Arbeitsordner",
        "path": "docs/features/F-0006-multi-repo.md",
        "line": 4,
        "slug": "multi-repo",
        "story": "Als jemand, der in einem Arbeitsordner mit mehreren Repos arbeitet, sehe ich die Projektübersicht für jedes Repo und für alle zusammen und schalte zwischen ihnen um. So muss ich die Sitzung nicht wechseln, um ein anderes Repo zu verstehen. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktion „Zeigen“.",
        "concept": "CONCEPT.md",
        "sections": [
          {
            "name": "Verhalten und Nutzen",
            "line": 6
          },
          {
            "name": "Umfang und Grenzen",
            "line": 9
          },
          {
            "name": "Akzeptanzkriterien",
            "line": 17
          },
          {
            "name": "Grenzfälle und Fehlerfälle",
            "line": 23
          },
          {
            "name": "Verweise und offene Fachfragen",
            "line": 34
          }
        ],
        "criteria": [
          {
            "id": "AC-01",
            "line": 18,
            "text": "In einem Workspace liefert `leno overview --workspace` die Übersicht je Repo und die Summe der Kennzahlen in einem Aufruf.",
            "isProposal": false
          },
          {
            "id": "AC-02",
            "line": 19,
            "text": "Der Mod zeigt oben rechts eine Auswahl aller Repos und „alle“; nach dem Umschalten zeigen alle Reiter das gewählte Repo.",
            "isProposal": false
          },
          {
            "id": "AC-03",
            "line": 20,
            "text": "Bei „alle“ sind die Kennzahlen die Summe der Repos; ausgenommen ist „aktive Worktrees“, weil `leno worktrees` je Repo läuft (Ausnahme: Vorschlag, offen).",
            "isProposal": false
          },
          {
            "id": "AC-04",
            "line": 21,
            "text": "Ist der Arbeitsordner selbst ein Repo, erscheint keine Auswahl, und die Übersicht verhält sich wie bisher.",
            "isProposal": false
          }
        ],
        "cases": [
          {
            "situation": "Workspace ohne Repo",
            "expected": "Hinweis, keine Auswahl",
            "line": 26
          },
          {
            "situation": "Ein Repo liefert keine lesbare Übersicht",
            "expected": "Repo erscheint mit Meldung; Summe nennt, dass es fehlt",
            "line": 27
          },
          {
            "situation": "Repo ohne `leno.yaml`",
            "expected": "Standardablage gilt, wie in einem einzelnen Repo",
            "line": 28
          },
          {
            "situation": "Sehr viele Repos",
            "expected": "Auswahl bleibt bedienbar (z. B. Liste mit Suche)",
            "line": 29
          },
          {
            "situation": "Verschachtelte Repos (Submodule)",
            "expected": "nur die oberste Ebene zählt",
            "line": 30
          },
          {
            "situation": "Weitere Worktrees eines Repos im selben Arbeitsordner",
            "expected": "erscheinen in der Liste mit „Worktree von …“, zählen aber nicht in der Summe, damit kein Projekt doppelt zählt (Vorschlag, offen)",
            "line": 31
          },
          {
            "situation": "Ein späteres Lesen der Repos schlägt fehl (z. B. Zeitüberschreitung)",
            "expected": "die zuletzt gelesene Liste und die Auswahl bleiben, der Fehler erscheint als Hinweis",
            "line": 32
          }
        ],
        "progress": {
          "covered": [
            "AC-01",
            "AC-02",
            "AC-03",
            "AC-04"
          ],
          "total": 4
        },
        "open": [
          {
            "line": 31,
            "text": "| Weitere Worktrees eines Repos im selben Arbeitsordner | erscheinen in der Liste mit „Worktree von …“, zählen aber nicht in der Summe, damit kein Projekt doppelt zählt (Vorschlag, offen) |"
          },
          {
            "line": 36,
            "text": "Offen: Soll die Auswahl je Sitzung gemerkt werden? Umgesetzt: Sie gilt für die ganze Sitzung, eine neue Sitzung beginnt bei „alle“ (Vorschlag, offen)."
          },
          {
            "line": 37,
            "text": "Offen: Gibt es Kennzahlen, deren Summe nichts aussagt (z. B. Fortschritt)? Vorschlag: Fortschritt bei „alle“ als Summe der Kriterien, nicht als Mittelwert. Umgesetzt: Summiert werden die Kennzahlen der Startseite; „aktive Worktrees“ fehlt bei „alle“, weil `leno worktrees` je Repo läuft (Vorschlag, offen)."
          },
          {
            "line": 38,
            "text": "Offen: Was zeigen Architektur, Arbeit, Dateien und Worktrees bei „alle“? Umgesetzt: einen Hinweis, ein Repo zu wählen; nur Start zeigt die Summe und jedes Repo (Vorschlag, offen)."
          },
          {
            "line": 39,
            "text": "Offen: Je Repo liefert `leno overview --workspace` nur die Kennzahlen, weder Konzepte noch Objekte; die holt der Mod nach der Wahl mit `leno overview --json` im Ordner des Repos ([Vertrag](../../smr/contract/README.md#vertrag-lenoworkspace1); Vorschlag, offen)."
          },
          {
            "line": 40,
            "text": "Offen: Versteckte Ordner, Verweise (Symlinks) und Ordnernamen mit Leerzeichen zählen nicht bzw. sind nicht wählbar (Vorschlag, offen)."
          }
        ]
      },
      {
        "type": "feature",
        "id": "F-0007",
        "title": "Objektmodell und Befehle der CLI",
        "path": "docs/features/F-0007-object-model.md",
        "line": 4,
        "slug": "object-model",
        "story": "Als jemand, der mit KI-Agenten arbeitet, will ich, dass `leno` die Objekte eines Repos – Konzepte, Features, Entscheidungen, Intents – nach festen Regeln erkennt, ausliest, prüft und anlegt und mit ihren Beziehungen in einer festen Form liefert. So zeigen Mod, Agenten und Mensch dasselbe Bild, und neue Objekttypen kommen nach einem Muster dazu, ohne Umbau. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktionen „Verstehen“, „Prüfen“ und „Zeigen“; Rolle der CLI: [cli/CONCEPT.md](../../cli/CONCEPT.md).",
        "concept": "CONCEPT.md",
        "sections": [
          {
            "name": "Verhalten und Nutzen",
            "line": 6
          },
          {
            "name": "Umfang und Grenzen",
            "line": 11
          },
          {
            "name": "Akzeptanzkriterien",
            "line": 56
          },
          {
            "name": "Grenzfälle und Fehlerfälle",
            "line": 70
          },
          {
            "name": "Verweise und offene Fachfragen",
            "line": 86
          }
        ],
        "criteria": [
          {
            "id": "AC-01",
            "line": 57,
            "text": "Kommt ein neuer Objekttyp hinzu, erscheinen seine Objekte in `leno objects`, seine Meldungen in `leno validate` und, falls er eine Vorlage hat, `leno new <typ>`; die Ausgabe für die bestehenden Typen bleibt dabei unverändert.",
            "isProposal": false
          },
          {
            "id": "AC-02",
            "line": 58,
            "text": "`leno objects --json` liefert alle Objekte des Repos mit Typ, Ort, Titel und Beziehungen (Feature ↔ Intent, Task → Akzeptanzkriterium, ADR-Verweise) im Vertrag `leno.objects/1` mit Versionsfeld.",
            "isProposal": false
          },
          {
            "id": "AC-03",
            "line": 59,
            "text": "`leno objects --type feature` liefert nur Objekte dieses Typs; ohne `--json` eine lesbare Liste.",
            "isProposal": false
          },
          {
            "id": "AC-04",
            "line": 60,
            "text": "Auf unveränderten Dateien liefert `leno objects --json` bei jedem Aufruf und auf jedem Rechner dieselbe Ausgabe, Zeichen für Zeichen.",
            "isProposal": false
          },
          {
            "id": "AC-05",
            "line": 61,
            "text": "`leno validate` meldet jeden Fehler als `Datei:Zeile: Meldung`; ohne Fehler endet es mit Exit-Code 0.",
            "isProposal": false
          },
          {
            "id": "AC-06",
            "line": 62,
            "text": "`leno new <typ> --title \"…\"` legt für Feature, Intent, Konzept und ADR eine Datei aus der Vorlage an und nennt ihren Pfad; eine vorhandene Datei wird nicht überschrieben.",
            "isProposal": false
          },
          {
            "id": "AC-07",
            "line": 63,
            "text": "Features werden mit Story, Konzept-Verweis, Akzeptanzkriterien und Grenzfällen ausgelesen.",
            "isProposal": false
          },
          {
            "id": "AC-08",
            "line": 64,
            "text": "ADRs und Intents erscheinen mit Ort, Titel, Status und ihren Beziehungen.",
            "isProposal": false
          },
          {
            "id": "AC-09",
            "line": 65,
            "text": "Im Normalfall muss für Erkennen und Auslesen keine Angabe zusätzlich gepflegt werden; ein Kopf ist nur bei Abweichungen nötig.",
            "isProposal": false
          },
          {
            "id": "AC-10",
            "line": 66,
            "text": "Der Mod liest die Objekte aus `leno objects --json` statt aus der Vorschau und zeigt je Typ eine Kennzahl – für Konzepte, Features und ADRs die Anzahl, für Intents die offene Arbeit (geplant, in Arbeit, in Prüfung) – und die Anzahl der Prüfmeldungen; ein Klick führt im Chat weiter.",
            "isProposal": false
          },
          {
            "id": "AC-11",
            "line": 67,
            "text": "Der Skill `leno-cli` beschreibt jeden Befehl mit Anlass und Grund; andere Skills nennen keine Befehle selbst, sondern verweisen darauf.",
            "isProposal": false
          },
          {
            "id": "AC-12",
            "line": 68,
            "text": "Die VS-Code-Ansicht öffnet beim Klick die Datei an der Stelle.",
            "isProposal": false
          }
        ],
        "cases": [
          {
            "situation": "Kein Objekt eines Typs im Repo, auch wenn sein Ordner noch fehlt (frisch mit `leno setup` eingerichtet)",
            "expected": "Leere Liste, Kennzahl 0, kein Fehler; ein in `leno.yaml` genannter, fehlender Ordner ist nur ein Hinweis",
            "line": 73
          },
          {
            "situation": "Unbekannter Abschnitt",
            "expected": "Wird mit Name und Zeile ausgelesen und als „nicht im Schema“ gemeldet",
            "line": 74
          },
          {
            "situation": "Fehlender Pflichtabschnitt („Verhalten und Nutzen“, „Akzeptanzkriterien“)",
            "expected": "Fehler mit Datei; andere fehlende Abschnitte werden nicht gemeldet",
            "line": 75
          },
          {
            "situation": "Leerer Abschnitt",
            "expected": "Wird als leer gemeldet, nicht als fehlend",
            "line": 76
          },
          {
            "situation": "Listen und Tabellen in einem Abschnitt",
            "expected": "Abschnitte erscheinen nur mit Name und Zeile, nicht mit Text. Akzeptanzkriterien kommen aus den Listenpunkten, Fortsetzungszeilen werden mit Leerzeichen angehängt; vom Zusatz in Klammern bleibt nur das Kennzeichen „Vorschlag, offen“. Grenzfälle kommen aus den Tabellenzeilen. Den vollständigen Text zeigt die Datei an der Fundstelle",
            "line": 77
          },
          {
            "situation": "Datei passt zu zwei Typen",
            "expected": "Die Prüfung meldet den Widerspruch, die Datei wird keinem Typ stillschweigend zugeordnet",
            "line": 78
          },
          {
            "situation": "Datei oder Kopf nicht lesbar",
            "expected": "Meldung mit Datei und, wo möglich, Zeile; die übrigen Objekte werden weiter ausgelesen",
            "line": 79
          },
          {
            "situation": "`leno.yaml` verweist auf eine fehlende Datei",
            "expected": "Fehler mit dem Eintrag in `leno.yaml`",
            "line": 80
          },
          {
            "situation": "Intent nennt ein Feature oder Akzeptanzkriterium, das es nicht gibt",
            "expected": "Prüfmeldung mit Datei und Zeile; der Bezug fehlt im Index",
            "line": 81
          },
          {
            "situation": "Client kennt eine neuere Vertragsversion nicht",
            "expected": "Er zeigt einen Hinweis statt falscher Daten",
            "line": 82
          },
          {
            "situation": "`leno new` für einen Typ ohne Vorlage",
            "expected": "Abbruch mit Meldung, keine Datei",
            "line": 83
          },
          {
            "situation": "Typ hat noch keinen Adapter (z. B. Konzept vor [I-0005](../intents/I-0005-overview-start.md))",
            "expected": "fehlt in der Ausgabe; der Mod zeigt dafür keine Kennzahl statt 0",
            "line": 84
          }
        ],
        "progress": {
          "covered": [
            "AC-01",
            "AC-02",
            "AC-03",
            "AC-04",
            "AC-05",
            "AC-06",
            "AC-07",
            "AC-08",
            "AC-09",
            "AC-10",
            "AC-11",
            "AC-12"
          ],
          "total": 12
        },
        "open": [
          {
            "line": 89,
            "text": "Offen: Referenz beim Klick in den Chat; vorerst `@file:<pfad>:<zeile>`."
          },
          {
            "line": 91,
            "text": "Offen: Name des Kopf-Feldes für die Typangabe; vorerst `object: <typ>` (Vorschlag, offen)."
          }
        ]
      },
      {
        "type": "feature",
        "id": "F-0008",
        "title": "Startseite der Projektübersicht",
        "path": "docs/features/F-0008-overview-start.md",
        "line": 4,
        "slug": "overview-start",
        "story": "Als jemand, der in Claude Code an einem Repo arbeitet, sehe ich beim Öffnen der Projektübersicht auf einen Blick, wie es um das Projekt steht und worum es in jedem seiner Vorhaben geht. So steige ich ohne Suchen wieder ein. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktion „Zeigen“.",
        "concept": "CONCEPT.md",
        "sections": [
          {
            "name": "Verhalten und Nutzen",
            "line": 6
          },
          {
            "name": "Umfang und Grenzen",
            "line": 9
          },
          {
            "name": "Akzeptanzkriterien",
            "line": 39
          },
          {
            "name": "Grenzfälle und Fehlerfälle",
            "line": 50
          },
          {
            "name": "Verweise und offene Fachfragen",
            "line": 63
          }
        ],
        "criteria": [
          {
            "id": "AC-01",
            "line": 40,
            "text": "Beim Öffnen der Projektübersicht steht oben eine Reihe Kennzahlen mit den oben genannten Werten; eine noch nicht verfügbare Kennzahl fehlt, statt 0 zu zeigen.",
            "isProposal": false
          },
          {
            "id": "AC-02",
            "line": 41,
            "text": "Darunter erscheinen alle Konzepte des Repos mit Titel, sortiert nach Ordnertiefe und bei gleicher Tiefe alphabetisch.",
            "isProposal": false
          },
          {
            "id": "AC-03",
            "line": 42,
            "text": "Jedes Konzept zeigt Idee (Problem und Ziel in einem Satz), Vision, Mission und Strategie.",
            "isProposal": false
          },
          {
            "id": "AC-04",
            "line": 43,
            "text": "Jedes Konzept lässt sich auf- und zuklappen; beim Öffnen ist nur das oberste aufgeklappt.",
            "isProposal": false
          },
          {
            "id": "AC-05",
            "line": 44,
            "text": "`leno overview --json` liefert Kennzahlen und Konzepte in einem Aufruf.",
            "isProposal": false
          },
          {
            "id": "AC-06",
            "line": 45,
            "text": "Fehlt einem Konzept ein Abschnitt, steht dort ein kurzer Hinweis statt leerer Fläche, und die Prüfmeldung zählt in der Kennzahl.",
            "isProposal": false
          },
          {
            "id": "AC-07",
            "line": 46,
            "text": "Ein Klick auf einen Abschnitt legt einen Verweis darauf ins Eingabefeld des Chats.",
            "isProposal": false
          },
          {
            "id": "AC-08",
            "line": 47,
            "text": "Der Titel eines Konzepts ist seine erste `#`-Überschrift ohne „– Konzept“; lautet sie nur „Konzept“, erscheint der Ordner- bzw. Repo-Name.",
            "isProposal": false
          },
          {
            "id": "AC-09",
            "line": 48,
            "text": "In diesem Repo erscheinen auf der Startseite auch die Konzepte von smr, Mod und VS-Code-Ansicht.",
            "isProposal": false
          }
        ],
        "cases": [
          {
            "situation": "Repo ohne Konzept",
            "expected": "Kennzahl Vorhaben 0, Hinweis, wie man eines anlegt",
            "line": 53
          },
          {
            "situation": "Konzept ohne Problem oder Ziel",
            "expected": "Idee nennt, was vorhanden ist; fehlender Teil als Hinweis",
            "line": 54
          },
          {
            "situation": "Problem oder Ziel sehr lang",
            "expected": "Idee wird auf einen Satz gekürzt; voller Text auf Klick",
            "line": 55
          },
          {
            "situation": "Vorlage heißt wie ein Konzept (z. B. `templates/concept.md`)",
            "expected": "Kein Objekt; nur exakt `CONCEPT.md` gilt als Konzept",
            "line": 56
          },
          {
            "situation": "Mehrere Konzepte, auch verschachtelt",
            "expected": "Alle werden einzeln gefunden, jeweils mit Ort",
            "line": 57
          },
          {
            "situation": "Zwei Konzepte in derselben Tiefe",
            "expected": "alphabetisch nach Ordner",
            "line": 58
          },
          {
            "situation": "Titel lautet nur „Konzept“ (z. B. `# Konzept` im Stamm)",
            "expected": "Ordnername, im Stamm der Name des Repos; wer „Gesamtvorhaben“ sehen will, schreibt `# Gesamtvorhaben – Konzept`",
            "line": 59
          },
          {
            "situation": "Konzept nicht lesbar",
            "expected": "Eintrag mit Meldung, übrige Konzepte erscheinen",
            "line": 60
          },
          {
            "situation": "`leno` fehlt oder liefert keine lesbare Ausgabe",
            "expected": "verständliche Meldung statt leerer Seite",
            "line": 61
          }
        ],
        "progress": {
          "covered": [
            "AC-01",
            "AC-02",
            "AC-03",
            "AC-04",
            "AC-05",
            "AC-06",
            "AC-07",
            "AC-08",
            "AC-09"
          ],
          "total": 9
        },
        "open": [
          {
            "line": 65,
            "text": "Offen: Pflicht- und Kann-Abschnitte im Konzept. Vorschlag: Pflicht sind Problem, Ziel und Lösungsansatz."
          },
          {
            "line": 66,
            "text": "Offen: Wie entsteht der eine Satz „Idee“ deterministisch aus Problem und Ziel? Vorschlag: erster Satz von „Ziel“, ergänzt um den ersten Punkt von „Problem“; ein eigener Satz im Konzept nur, wenn das nicht trägt."
          }
        ]
      },
      {
        "type": "feature",
        "id": "F-0009",
        "title": "Arbeit und Fortschritt",
        "path": "docs/features/F-0009-work-progress.md",
        "line": 4,
        "slug": "work-progress",
        "story": "Als jemand, der Agenten arbeiten lässt, sehe ich im Reiter „Arbeit“, wie weit jedes Feature ist und was als Nächstes zu tun ist, und kann es mit einem Klick an den Agenten geben oder eine Entscheidung annehmen. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktionen „Zeigen“ und „Leiten“.",
        "concept": "CONCEPT.md",
        "sections": [
          {
            "name": "Verhalten und Nutzen",
            "line": 6
          },
          {
            "name": "Umfang und Grenzen",
            "line": 11
          },
          {
            "name": "Akzeptanzkriterien",
            "line": 31
          },
          {
            "name": "Grenzfälle und Fehlerfälle",
            "line": 39
          },
          {
            "name": "Verweise und offene Fachfragen",
            "line": 53
          }
        ],
        "criteria": [
          {
            "id": "AC-01",
            "line": 32,
            "text": "Der Reiter „Arbeit“ zeigt je Feature einen Balken „abgedeckt von gesamt“ nach intent-workflow AC-05.",
            "isProposal": false
          },
          {
            "id": "AC-02",
            "line": 33,
            "text": "Die Liste „Zu erledigen“ enthält vorgeschlagene Entscheidungen, offene Tasks, ungeklärte Vorschläge und Prüfmeldungen, je mit Ort.",
            "isProposal": false
          },
          {
            "id": "AC-03",
            "line": 34,
            "text": "Ein Klick auf einen Eintrag legt einen Verweis darauf ins Eingabefeld, ohne etwas abzuschicken.",
            "isProposal": false
          },
          {
            "id": "AC-04",
            "line": 35,
            "text": "„annehmen“ bei einer Entscheidung setzt deren Status auf „angenommen“, ändert sonst nichts an der Datei und zeigt danach das Ergebnis der Prüfung.",
            "isProposal": false
          },
          {
            "id": "AC-05",
            "line": 36,
            "text": "„bearbeiten“ legt „Bearbeite @…“ mit dem Verweis des Eintrags ins Eingabefeld.",
            "isProposal": false
          },
          {
            "id": "AC-06",
            "line": 37,
            "text": "`leno adr accept <id>` ist auch ohne Mod aufrufbar und meldet, was es geändert hat.",
            "isProposal": false
          }
        ],
        "cases": [
          {
            "situation": "Feature ohne Akzeptanzkriterien",
            "expected": "kein Balken, Hinweis „keine Kriterien“",
            "line": 42
          },
          {
            "situation": "Intents nennen noch keine `covers:`",
            "expected": "Balken als „unbekannt“ statt 0 von n",
            "line": 43
          },
          {
            "situation": "Kriterium durch mehrere Tasks abgedeckt",
            "expected": "zählt einmal",
            "line": 44
          },
          {
            "situation": "Task nennt ein Kriterium, das es nicht gibt",
            "expected": "zählt nicht; Prüfmeldung erscheint in der Liste",
            "line": 45
          },
          {
            "situation": "ADR ist schon angenommen",
            "expected": "erscheint nicht in der Liste",
            "line": 46
          },
          {
            "situation": "ADR ist abgelehnt oder ersetzt",
            "expected": "erscheint nicht in der Liste, kein Knopf",
            "line": 47
          },
          {
            "situation": "ADR hat keine lesbare Statuszeile",
            "expected": "„annehmen“ bricht ab, Datei bleibt unverändert, Meldung nennt die Zeile",
            "line": 48
          },
          {
            "situation": "Eingabefeld enthält schon Text",
            "expected": "Verweis wird angehängt, nichts wird überschrieben",
            "line": 49
          },
          {
            "situation": "Liste ist leer",
            "expected": "Hinweis „nichts zu erledigen“",
            "line": 50
          },
          {
            "situation": "Eintrag ohne Datei, z. B. Prüfmeldung zum ganzen Repo",
            "expected": "Klick legt den Text des Eintrags in „…“ ins Eingabefeld, „bearbeiten“ „Bearbeite „…““ (Vorschlag, offen)",
            "line": 51
          }
        ],
        "progress": {
          "covered": [
            "AC-01",
            "AC-02",
            "AC-03",
            "AC-04",
            "AC-05",
            "AC-06"
          ],
          "total": 6
        },
        "open": [
          {
            "line": 51,
            "text": "| Eintrag ohne Datei, z. B. Prüfmeldung zum ganzen Repo | Klick legt den Text des Eintrags in „…“ ins Eingabefeld, „bearbeiten“ „Bearbeite „…““ (Vorschlag, offen) |"
          },
          {
            "line": 56,
            "text": "Offen: Woran ist ein ungeklärter Vorschlag erkennbar? Vorschlag: das Kennzeichen „(Vorschlag, offen)“ und der Abschnitt „Verweise und offene Fachfragen“ mit „Offen:“."
          },
          {
            "line": 57,
            "text": "Offen: Zählen Tasks auf ungemergten Branches zum Fortschritt (in intent-workflow als Vorschlag offen)?"
          },
          {
            "line": 58,
            "text": "Offen: Braucht `leno adr accept` die Zustimmung im Chat, oder reicht der Klick?"
          }
        ]
      },
      {
        "type": "feature",
        "id": "F-0010",
        "title": "Worktrees im Blick",
        "path": "docs/features/F-0010-worktrees-view.md",
        "line": 4,
        "slug": "worktrees-view",
        "story": "Als jemand, der mehrere Agenten parallel in eigenen Worktrees arbeiten lässt, sehe ich im Reiter „Worktrees“, was in jedem davon läuft, wie weit er von der Basis entfernt ist und ob er noch gebraucht wird. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktion „Zeigen“, Frage „Was läuft gerade?“.",
        "concept": "CONCEPT.md",
        "sections": [
          {
            "name": "Verhalten und Nutzen",
            "line": 6
          },
          {
            "name": "Umfang und Grenzen",
            "line": 9
          },
          {
            "name": "Akzeptanzkriterien",
            "line": 22
          },
          {
            "name": "Grenzfälle und Fehlerfälle",
            "line": 30
          },
          {
            "name": "Verweise und offene Fachfragen",
            "line": 40
          }
        ],
        "criteria": [
          {
            "id": "AC-01",
            "line": 23,
            "text": "Der Reiter „Worktrees“ zeigt jeden Worktree des Repos mit Branch, Vorsprung und Rückstand zur Basis, offenen Dateien und letztem Commit.",
            "isProposal": false
          },
          {
            "id": "AC-02",
            "line": 24,
            "text": "Die Basis ist `base_branch` aus `leno.yaml`; ohne Angabe gilt `main`.",
            "isProposal": false
          },
          {
            "id": "AC-03",
            "line": 25,
            "text": "Jeder Worktree trägt genau einen Zustand: erledigt vor aktiv vor ruhend.",
            "isProposal": false
          },
          {
            "id": "AC-04",
            "line": 26,
            "text": "Ein Worktree, dessen Branch gemergt ist oder dessen Intent auf `done` steht, gilt als erledigt.",
            "isProposal": false
          },
          {
            "id": "AC-05",
            "line": 27,
            "text": "`leno worktrees --json` liefert dieselbe Liste maschinenlesbar.",
            "isProposal": false
          },
          {
            "id": "AC-06",
            "line": 28,
            "text": "Die Kennzahl „aktive Worktrees“ der Startseite ([overview-start](F-0008-overview-start.md)) zählt die aktiven.",
            "isProposal": false
          }
        ],
        "cases": [
          {
            "situation": "Nur der Haupt-Worktree",
            "expected": "eine Zeile, kein Fehler",
            "line": 33
          },
          {
            "situation": "Detached HEAD",
            "expected": "Zeile mit „kein Branch“, Vorsprung und Rückstand zum Commit der Basis",
            "line": 34
          },
          {
            "situation": "Basis-Branch existiert nicht",
            "expected": "Vorsprung und Rückstand „unbekannt“, Meldung nennt `base_branch`",
            "line": 35
          },
          {
            "situation": "Worktree-Ordner gelöscht, aber noch eingetragen",
            "expected": "Zeile als „fehlt“ markiert",
            "line": 36
          },
          {
            "situation": "Branch nennt keinen Intent",
            "expected": "Zustand nur aus Commits und Änderungen",
            "line": 37
          },
          {
            "situation": "Intent `done`, aber offene Änderungen",
            "expected": "erledigt, mit Hinweis auf offene Dateien",
            "line": 38
          }
        ],
        "progress": {
          "covered": [
            "AC-01",
            "AC-02",
            "AC-03",
            "AC-04",
            "AC-05",
            "AC-06"
          ],
          "total": 6
        },
        "open": [
          {
            "line": 42,
            "text": "Offen: Zählt ein Squash-Merge als gemergt, obwohl die Commits nicht in der Basis liegen? Vorschlag: zusätzlich „Intent `done`“ als Kriterium, wie oben."
          },
          {
            "line": 43,
            "text": "Offen: Wann gilt ein Branch ohne Intent als gemergt? Vorschlag: Seine Spitze ist in der Basis enthalten, liegt aber nicht auf deren Hauptlinie; so gilt ein frisch abgezweigter Branch nicht als erledigt, ein Fast-Forward-Merge allerdings auch nicht."
          },
          {
            "line": 44,
            "text": "Offen: Woher kommt der Intent-Status? Vorschlag: aus dem Worktree selbst, weil er dort fortgeschrieben wird; fehlt die Datei dort, aus dem Haupt-Worktree, gleich aus welchem Worktree `leno worktrees` aufgerufen wird."
          },
          {
            "line": 45,
            "text": "Offen: Form des Verweises im Eingabefeld. Vorschlag: `@worktree:<ordner>`, vorläufig wie `@file:` im [object-model](F-0007-object-model.md). Diese Form endet am ersten Leerzeichen; ein Worktree, dessen Ordnerpfad Leerraum enthält (häufig unter Windows und macOS), ist deshalb vorerst nicht klickbar und zeigt das an. Offen ist, ob der Verweis Leerzeichen tragen soll, etwa in Anführungszeichen (Vorschlag, offen)."
          }
        ]
      },
      {
        "type": "feature",
        "id": "F-0011",
        "title": "Changelog im Mod",
        "path": "docs/features/F-0011-changelog-view.md",
        "line": 4,
        "slug": "changelog-view",
        "story": "Als jemand, der wissen will, was sich im Projekt zuletzt getan hat, sehe ich im Mod einen Reiter „Changelog“: die Einträge aus `CHANGELOG.md` und darüber, was seit dem letzten Eintrag passiert ist, aber noch nicht im Changelog steht – je Intent zusammengefasst. Mit einem Klick bitte ich den Agenten, den fehlenden Eintrag zu ergänzen. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktion „Zeigen“ („Was wurde dort getan?“).",
        "concept": "CONCEPT.md",
        "sections": [
          {
            "name": "Verhalten und Nutzen",
            "line": 6
          },
          {
            "name": "Umfang und Grenzen",
            "line": 9
          },
          {
            "name": "Akzeptanzkriterien",
            "line": 35
          },
          {
            "name": "Grenzfälle und Fehlerfälle",
            "line": 45
          },
          {
            "name": "Verweise und offene Fachfragen",
            "line": 62
          }
        ],
        "criteria": [
          {
            "id": "AC-01",
            "line": 36,
            "text": "Der Reiter „Changelog“ zeigt die Einträge aus `CHANGELOG.md`, neueste zuerst, je mit Überschrift und Punkten.",
            "isProposal": false
          },
          {
            "id": "AC-02",
            "line": 37,
            "text": "Über den Einträgen steht „Noch nicht im Changelog“: die Commits in `c..HEAD` ohne Merge-Commits, wobei `c` der jüngste Commit ist, der das Changelog geändert hat, je Intent mit Titel und Anzahl zusammengefasst; Commits ohne Task-Zeile `Task: I-xxxx/Tn` nach der Regel der Commit-Prüfung unter „ohne Intent“.",
            "isProposal": false
          },
          {
            "id": "AC-03",
            "line": 38,
            "text": "Ein Klick auf eine Gruppe legt einen Prompt zum Ergänzen des Changelogs mit Verweis auf den Intent ins Eingabefeld, ohne abzuschicken.",
            "isProposal": false
          },
          {
            "id": "AC-04",
            "line": 39,
            "text": "`leno changelog --json` liefert Einträge und Gruppen in einem Aufruf nach dem Vertrag `leno.changelog/1`; ohne `--json` dasselbe lesbar.",
            "isProposal": false
          },
          {
            "id": "AC-05",
            "line": 40,
            "text": "Gibt es kein `CHANGELOG.md`, sagt der Reiter das; unter „Noch nicht im Changelog“ stehen die Commits seit Beginn (höchstens die letzten 200, Vorschlag, offen), und der Klick schlägt vor, `CHANGELOG.md` anzulegen.",
            "isProposal": false
          },
          {
            "id": "AC-06",
            "line": 41,
            "text": "Ein Klick auf einen Eintrag legt einen Verweis auf seine Zeile ins Eingabefeld.",
            "isProposal": false
          },
          {
            "id": "AC-07",
            "line": 42,
            "text": "Die Tests des Mods zeigen den Reiter aus der echten Ausgabe von `leno` für dieses Repo.",
            "isProposal": false
          },
          {
            "id": "AC-08",
            "line": 43,
            "text": "Die Pflicht `changelog` ist erfüllt, wenn die Datei am Ort aus `changelog:` in `leno.yaml` geändert wurde, Standard `CHANGELOG.md` (bestehendes Verhalten, belegt durch einen Test; der Skill leno-intent beschreibt es).",
            "isProposal": false
          }
        ],
        "cases": [
          {
            "situation": "Commit mit Trailern zu mehreren Intents",
            "expected": "erscheint in jeder dieser Gruppen",
            "line": 48
          },
          {
            "situation": "Trailer nennt einen Intent, den es nicht mehr gibt",
            "expected": "Gruppe mit der Kennung und dem Hinweis „Intent nicht gefunden“",
            "line": 49
          },
          {
            "situation": "`CHANGELOG.md` ohne `##`-Abschnitte",
            "expected": "der ganze Text ist ein Eintrag, dazu ein Hinweis",
            "line": 50
          },
          {
            "situation": "`CHANGELOG.md` nur in der Arbeitskopie geändert, nicht committet",
            "expected": "maßgeblich ist der letzte Commit, der sie geändert hat (Vorschlag, offen)",
            "line": 51
          },
          {
            "situation": "Changelog auf einem Seiten-Branch geändert, auf der Hauptlinie parallel weitere Commits, dann gemergt",
            "expected": "`c` ist der Commit auf dem Seiten-Branch; die parallelen Commits der Hauptlinie sind von `c` nicht erreichbar und stehen unter „Noch nicht im Changelog“ (Vorschlag, offen)",
            "line": 52
          },
          {
            "situation": "Intent-Titel oder Trailer enthält Steuerzeichen oder einen Zeilenumbruch",
            "expected": "Titel im Prompt bereinigt (Leerzeichen statt Steuerzeichen); eine Zeile, die die Regel der Commit-Prüfung nicht erfüllt, zählt nicht",
            "line": 53
          },
          {
            "situation": "Task-Zeile mitten im Text, durch eine Leerzeile von weiteren Trailern getrennt oder klein geschrieben (`task: I-0011/T1`)",
            "expected": "zählt wie in der Commit-Prüfung zum Intent",
            "line": 54
          },
          {
            "situation": "Task-Zeile mit Text davor oder danach in derselben Zeile",
            "expected": "Commit steht unter „ohne Intent“, wie ihn auch die Prüfung nicht als Task-Commit nimmt",
            "line": 55
          },
          {
            "situation": "Task-Zeile mit Kennung in anderer Form (`Task: I-11/T1`)",
            "expected": "Gruppe „I-11“ mit dem Hinweis „Intent nicht gefunden“",
            "line": 56
          },
          {
            "situation": "Flacher Klon ohne vollständige Historie",
            "expected": "Hinweis, dass ältere Commits fehlen; Gruppen aus dem, was da ist",
            "line": 57
          },
          {
            "situation": "Repo ohne Commits",
            "expected": "leere Liste mit Hinweis",
            "line": 58
          },
          {
            "situation": "Arbeitsordner mit mehreren Repos, Auswahl „alle“",
            "expected": "Hinweis, dass ein Repo gewählt werden muss ([multi-repo](F-0006-multi-repo.md))",
            "line": 59
          },
          {
            "situation": "`leno` kennt `changelog` noch nicht",
            "expected": "Hinweis „leno ist zu alt“ wie bei den anderen Reitern",
            "line": 60
          }
        ],
        "progress": {
          "covered": [
            "AC-01",
            "AC-02",
            "AC-03",
            "AC-04",
            "AC-05",
            "AC-06",
            "AC-07",
            "AC-08"
          ],
          "total": 8
        },
        "open": [
          {
            "line": 13,
            "text": "Ein Eintrag ist ein `##`-Abschnitt, z. B. `## 0.3.0 – 2026-12-10` oder `## 2026-12-10`, mit seinen Punkten. Neueste oben, wie in der Datei. Form nach „Keep a Changelog“ wird gelesen, ist aber nicht Pflicht (Vorschlag, offen)."
          },
          {
            "line": 17,
            "text": "Die Commits, die von `HEAD` erreichbar sind, aber nicht von dem jüngsten Commit `c`, der das Changelog geändert hat (`git log -1 --format=%H -- <Changelog-Datei>`), also `c..HEAD` ohne Merge-Commits (Vorschlag, offen). Merge-Commits zählen nicht selbst, nur die Commits, die sie zusammenführen."
          },
          {
            "line": 18,
            "text": "Je Intent eine Gruppe aus den Zeilen `Task: I-xxxx/Tn`, mit Titel des Intents und Anzahl der Commits. Erkannt wird eine Task-Zeile nach derselben Regel wie in der Commit-Prüfung von `leno check` (`tasksIn` in [check.go](../../cli/internal/check/check.go)): eine eigene Zeile an beliebiger Stelle der Nachricht, nicht nur im Trailer-Block. Was die Prüfung als Task-Commit annimmt, zeigt der Reiter also auch bei dessen Intent (Vorschlag, offen). Jeder andere Commit steht unter „ohne Intent“."
          },
          {
            "line": 51,
            "text": "| `CHANGELOG.md` nur in der Arbeitskopie geändert, nicht committet | maßgeblich ist der letzte Commit, der sie geändert hat (Vorschlag, offen) |"
          },
          {
            "line": 52,
            "text": "| Changelog auf einem Seiten-Branch geändert, auf der Hauptlinie parallel weitere Commits, dann gemergt | `c` ist der Commit auf dem Seiten-Branch; die parallelen Commits der Hauptlinie sind von `c` nicht erreichbar und stehen unter „Noch nicht im Changelog“ (Vorschlag, offen) |"
          },
          {
            "line": 64,
            "text": "Offen: Format des Changelogs festlegen („Keep a Changelog“ oder freie `##`-Abschnitte)? Vorschlag: frei lesen, im Leno Guide „Keep a Changelog“ empfehlen."
          },
          {
            "line": 65,
            "text": "Offen: Platz des Reiters. Vorschlag: nach „Arbeit“."
          }
        ]
      },
      {
        "type": "feature",
        "id": "F-0012",
        "title": "Feature-IDs",
        "path": "docs/features/F-0012-feature-ids.md",
        "line": 4,
        "slug": "feature-ids",
        "story": "Als jemand, der mit Agenten an einem Repo arbeitet, erkenne ich jedes Feature an einer festen, kurzen Kennung wie `F-0003`, so wie Intents (`I-0011`) und Entscheidungen (`ADR-0006`). Intents, Tasks, Commits und Gespräche nennen ein Feature damit eindeutig, auch wenn sich sein Name ändert. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktionen „Verstehen“ und „Prüfen“.",
        "concept": "CONCEPT.md",
        "sections": [
          {
            "name": "Verhalten und Nutzen",
            "line": 6
          },
          {
            "name": "Umfang und Grenzen",
            "line": 9
          },
          {
            "name": "Akzeptanzkriterien",
            "line": 43
          },
          {
            "name": "Grenzfälle und Fehlerfälle",
            "line": 56
          },
          {
            "name": "Verweise und offene Fachfragen",
            "line": 69
          }
        ],
        "criteria": [
          {
            "id": "AC-01",
            "line": 44,
            "text": "`leno new feature --title \"…\" --slug <slug>` legt `F-xxxx-<slug>.md` mit der nächsten freien Kennung und `id: F-xxxx` im Kopf an; die Kennung ist auch auf keinem anderen Branch vergeben.",
            "isProposal": false
          },
          {
            "id": "AC-02",
            "line": 45,
            "text": "`leno validate` meldet ein Feature ohne Kennung, eine doppelt vergebene Kennung, eine Kennung in falscher Form sowie Dateiname und Kopf, die nicht zusammenpassen, jeweils mit Datei und Zeile.",
            "isProposal": false
          },
          {
            "id": "AC-03",
            "line": 46,
            "text": "Ein Intent nennt sein Feature mit `feature: F-xxxx`. Nennt er eine Kennung, die es nicht gibt, oder noch den alten Namen, meldet `leno validate` das mit Datei und Zeile; beim alten Namen nennt die Meldung die passende Kennung. Solange noch kein Feature des Repos eine Kennung hat, ist der alte Name gültig (siehe „Übergang“).",
            "isProposal": false
          },
          {
            "id": "AC-04",
            "line": 47,
            "text": "`leno objects --json` liefert je Feature die Kennung als `id` und den Namen ohne Kennung als `slug`; Beziehungen nennen die Kennung; die Ausgabe hat das Format `leno.objects/2` (Vorschlag, offen).",
            "isProposal": false
          },
          {
            "id": "AC-05",
            "line": 48,
            "text": "`leno migrate feature-ids` zeigt in einem Repo ohne Kennungen zuerst, welche Dateien es umbenennt und welche Verweise es ändert, und ändert dabei nichts.",
            "isProposal": false
          },
          {
            "id": "AC-06",
            "line": 49,
            "text": "Bestätigt, vergibt `leno migrate feature-ids` die Kennungen, benennt die Dateien um, setzt den Kopf und passt `feature:` in Intents und alle Links an; danach meldet `leno validate` keinen Fehler, und ein zweiter Aufruf ändert nichts.",
            "isProposal": false
          },
          {
            "id": "AC-07",
            "line": 50,
            "text": "Dieses Repo ist mit `leno migrate feature-ids` umgestellt.",
            "isProposal": false
          },
          {
            "id": "AC-08",
            "line": 51,
            "text": "Die Skills leno-core-function, leno-intent, leno-cli und add-object-type beschreiben die Kennung, jeder nur seinen Teil.",
            "isProposal": false
          },
          {
            "id": "AC-09",
            "line": 52,
            "text": "Der Mod zeigt Features mit der Kennung vor dem Titel.",
            "isProposal": false
          },
          {
            "id": "AC-10",
            "line": 53,
            "text": "Ein Task kann mit `covers: [F-xxxx/AC-yy]` ein Kriterium eines anderen Features nennen; es zählt im Fortschritt jenes Features.",
            "isProposal": true
          },
          {
            "id": "AC-11",
            "line": 54,
            "text": "`leno new feature` vergibt die Kennung eines gelöschten Features nicht neu, auch wenn sie die höchste war.",
            "isProposal": false
          }
        ],
        "cases": [
          {
            "situation": "Datei heißt schon `F-0003-…`, hat aber keinen Kopf",
            "expected": "Die Umstellung übernimmt die Nummer aus dem Dateinamen und ergänzt den Kopf",
            "line": 59
          },
          {
            "situation": "Zwei Branches legen gleichzeitig ein Feature an",
            "expected": "Die nächste freie Kennung zählt über alle Branches; ist sie trotzdem doppelt (z. B. Branch nicht abgerufen), meldet `leno validate` es spätestens nach dem Zusammenführen",
            "line": 60
          },
          {
            "situation": "Ein Feature wird gelöscht",
            "expected": "Seine Kennung wird nicht neu vergeben (AC-11); Lücken bleiben. Wie: nächste = höchste je vergebene + 1, gelöschte zählen über die Git-Historie (Vorschlag, offen)",
            "line": 61
          },
          {
            "situation": "Umstellung bei offenen Änderungen im Repo",
            "expected": "bricht ab und bittet, erst zu committen (Vorschlag, offen)",
            "line": 62
          },
          {
            "situation": "Link mit Anker (`feature.md#abschnitt`)",
            "expected": "Der Anker bleibt beim Umbenennen erhalten",
            "line": 63
          },
          {
            "situation": "Link in einer Datei außerhalb der Ablage (README, Skills)",
            "expected": "wird ebenfalls angepasst; Links in Code-Blöcken bleiben unverändert",
            "line": 64
          },
          {
            "situation": "Eigene Feature-Vorlage in `leno.yaml` ohne Kopf",
            "expected": "`leno new feature` setzt `id:` trotzdem (Vorschlag, offen)",
            "line": 65
          },
          {
            "situation": "Repo noch nicht umgestellt, neues `leno`",
            "expected": "fehlende Kennungen sind Hinweise, keine Fehler (siehe „Übergang“)",
            "line": 66
          },
          {
            "situation": "Intent nennt sein Feature mit dem Namen, Repo noch nicht umgestellt",
            "expected": "gültig, keine Meldung; nach der Umstellung ein Fehler mit der passenden Kennung (siehe „Übergang“)",
            "line": 67
          }
        ],
        "progress": {
          "covered": [
            "AC-01",
            "AC-02",
            "AC-03",
            "AC-04",
            "AC-05",
            "AC-06",
            "AC-07",
            "AC-08",
            "AC-09",
            "AC-10",
            "AC-11"
          ],
          "total": 11
        },
        "open": [
          {
            "line": 13,
            "text": "Sie steht im Dateinamen (`F-0003-<slug>.md`) und als `id: F-0003` im Kopf der Datei; beides muss übereinstimmen. Features bekommen dafür einen YAML-Kopf, der vorerst nur `id:` enthält (Vorschlag, offen)."
          },
          {
            "line": 25,
            "text": "**Vertrag:** Weil sich die Bedeutung von `id` und damit die Beziehungen (`feature:<id>`) ändern, wird daraus die neue Fassung `leno.objects/2`, nicht nur ein zusätzliches Feld; ein Client, der nur `/1` kennt, zeigt dann wie vorgesehen einen Hinweis statt falsch verstandener Daten ([smr/contract](../../smr/contract/README.md)) (Vorschlag, offen). Mod und VS-Code-Ansicht lesen über ihr gemeinsames Modell beide Fassungen (Vertrag)."
          },
          {
            "line": 31,
            "text": "`leno migrate feature-ids` stellt ein Repo um: Es vergibt Kennungen, benennt die Dateien um, setzt den Kopf und passt `feature:` in Intents und alle Links auf die Dateien an. Ohne Bestätigung zeigt es nur, was es ändern würde. Reihenfolge der Kennungen: nach dem ersten Commit der Datei, bei gleichem Zeitpunkt alphabetisch (Vorschlag, offen)."
          },
          {
            "line": 33,
            "text": "Übergang: Solange kein Feature eines Repos eine Kennung hat, meldet `leno validate` fehlende Kennungen nur als Hinweis, und ein Intent darf sein Feature noch mit dem Namen nennen (`feature: <slug>`). Sobald ein Feature eine Kennung hat, ist beides ein Fehler; beim alten Namen nennt die Meldung die passende Kennung (Vorschlag, offen). So bricht ein neues `leno` keine Repos, die noch nicht umgestellt sind."
          },
          {
            "line": 36,
            "text": "Mit Kennungen kann ein Task ein Kriterium eines anderen Features eindeutig nennen: `covers: [F-0005/AC-01]`. Ohne Präfix gilt weiterhin das Feature des Intents (Vorschlag, offen)."
          },
          {
            "line": 47,
            "text": "AC-04: `leno objects --json` liefert je Feature die Kennung als `id` und den Namen ohne Kennung als `slug`; Beziehungen nennen die Kennung; die Ausgabe hat das Format `leno.objects/2` (Vorschlag, offen)."
          },
          {
            "line": 53,
            "text": "AC-10 (Vorschlag, offen): Ein Task kann mit `covers: [F-xxxx/AC-yy]` ein Kriterium eines anderen Features nennen; es zählt im Fortschritt jenes Features."
          },
          {
            "line": 61,
            "text": "| Ein Feature wird gelöscht | Seine Kennung wird nicht neu vergeben (AC-11); Lücken bleiben. Wie: nächste = höchste je vergebene + 1, gelöschte zählen über die Git-Historie (Vorschlag, offen) |"
          },
          {
            "line": 62,
            "text": "| Umstellung bei offenen Änderungen im Repo | bricht ab und bittet, erst zu committen (Vorschlag, offen) |"
          },
          {
            "line": 65,
            "text": "| Eigene Feature-Vorlage in `leno.yaml` ohne Kopf | `leno new feature` setzt `id:` trotzdem (Vorschlag, offen) |"
          },
          {
            "line": 71,
            "text": "Offen: Braucht die Kennung ein ADR? Vorschlag: nein, sie folgt dem Muster der Intents und ADRs."
          },
          {
            "line": 72,
            "text": "Offen: Was steht außer `id:` im Kopf eines Features? Vorschlag: vorerst nichts."
          }
        ]
      },
      {
        "type": "feature",
        "id": "F-0013",
        "title": "Eingang für Ideen und Feedback",
        "path": "docs/features/F-0013-inbox.md",
        "line": 4,
        "slug": "inbox",
        "story": "Als jemand, der beim Arbeiten eine Idee hat oder merkt, dass etwas hakt, halte ich das mit einem Befehl fest, ohne die Arbeit zu unterbrechen – und der Agent tut dasselbe, wenn ihn ein Skill oder `leno` behindert. Später arbeite ich den Eingang ab: Aus einem Eintrag wird ein Feature, ein Intent oder eine direkte Korrektur, und der Eintrag ist danach erledigt. So geht nichts verloren, und die Plugins werden aus ihrer Nutzung besser. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Strategie „Klein am eigenen Projekt beginnen und aus der Nutzung lernen“.",
        "concept": "CONCEPT.md",
        "sections": [
          {
            "name": "Verhalten und Nutzen",
            "line": 6
          },
          {
            "name": "Umfang und Grenzen",
            "line": 9
          },
          {
            "name": "Akzeptanzkriterien",
            "line": 66
          },
          {
            "name": "Grenzfälle und Fehlerfälle",
            "line": 81
          },
          {
            "name": "Verweise und offene Fachfragen",
            "line": 100
          }
        ],
        "criteria": [
          {
            "id": "AC-01",
            "line": 67,
            "text": "`leno note add --kind idee|feedback|fehler --about <ziel> \"Text\"` legt `docs/inbox/N-xxxx-<slug>.md` mit Kennung, Art, Herkunft Mensch, Bezug, Status „neu“, Datum und Text an und nennt den Pfad.",
            "isProposal": false
          },
          {
            "id": "AC-02",
            "line": 68,
            "text": "Mit `--from agent` steht als Herkunft der Agent.",
            "isProposal": false
          },
          {
            "id": "AC-03",
            "line": 69,
            "text": "`leno validate` meldet unbekannte Art oder Status, fehlenden Bezug, einen übernommenen oder erledigten Eintrag ohne Ergebnis, einen verworfenen Eintrag ohne Grund und ein `inbox_dir` außerhalb des Repos, jeweils mit Datei und Zeile; der Slug im Dateinamen besteht nur aus `a-z`, Ziffern und Bindestrichen.",
            "isProposal": false
          },
          {
            "id": "AC-04",
            "line": 70,
            "text": "Bezieht sich ein Eintrag auf einen Skill, `leno` oder den Mod, schreibt `leno` ihn in den Eingang des Marketplace-Repos (Ort aus `marketplace:` in `~/.leno/config.yaml`, Vorschlag, offen), ohne lokalen Klon nach `~/.leno/inbox/`; die Meldung nennt den Ort.",
            "isProposal": false
          },
          {
            "id": "AC-05",
            "line": 71,
            "text": "Der Skill leno-guide weist den Agenten an, Behinderungen durch einen Skill oder `leno` selbst mit `--from agent` zu erfassen und in seiner Abschlussmeldung zu nennen.",
            "isProposal": false
          },
          {
            "id": "AC-06",
            "line": 72,
            "text": "Die Startseite zeigt die Kennzahl „Eingang: n neu“; ein Klick darauf öffnet den Reiter „Eingang“.",
            "isProposal": false
          },
          {
            "id": "AC-07",
            "line": 73,
            "text": "Der Reiter „Eingang“ zeigt alle Einträge nach Status, neue zuerst, je mit Art, Herkunft, Bezug und Text; ein Klick legt einen Verweis ins Eingabefeld.",
            "isProposal": false
          },
          {
            "id": "AC-08",
            "line": 74,
            "text": "Im Workflow-Builder gibt es den Ablauf „Eingang abarbeiten“: je Eintrag Feature oder Intent anlegen, direkt korrigieren mit dem Standard-Abschluss oder verwerfen; danach steht der Status mit Ergebnis im Eintrag, bei einer Korrektur im selben Commit.",
            "isProposal": false
          },
          {
            "id": "AC-09",
            "line": 75,
            "text": "Gepusht wird nur, wenn es einen Remote gibt und der Mensch zugestimmt hat; sonst bleibt es beim lokalen Commit, und die Abschlussmeldung sagt das.",
            "isProposal": false
          },
          {
            "id": "AC-10",
            "line": 76,
            "text": "`leno objects --json` liefert Eingangseinträge als Typ `note`; die Tests des Mods zeigen Kennzahl und Reiter aus der echten Ausgabe von `leno` für dieses Repo.",
            "isProposal": false
          },
          {
            "id": "AC-11",
            "line": 77,
            "text": "Feedback zum Plugin aus einem anderen Repo: `leno note add` schreibt im Marketplace-Repo bzw. unter `~/.leno/inbox/` nur die Datei und committet dort nicht; als Bezug nimmt es nur einen Skill, einen `leno`-Befehl oder den Mod an, und einen Text mit Pfad, Ordnernamen, Remote (Adresse, Eigentümer, Name) oder einem Pfad bzw. Dateinamen des Ausgangsrepos lehnt es mit Hinweis auf die Stelle ab, auch in anderer Schreibweise (Vorschlag, offen).",
            "isProposal": false
          },
          {
            "id": "AC-12",
            "line": 78,
            "text": "Legt `leno note add` den Eintrag im aktuellen Repo an, nennt es danach den nächsten Schritt wie `leno adr accept`: auf einem Branch mit aktivem Intent die Zeile `Task: I-xxxx/Tn`, auf der Basis oder ohne aktiven Intent einen kurzen Branch `docs/<kennung>-inbox` mit begründetem `Leno-Exempt`; `leno note next --json` liefert diesen Schritt für alle noch nicht committeten Einträge. Es committet nie selbst.",
            "isProposal": false
          },
          {
            "id": "AC-13",
            "line": 79,
            "text": "Liegen im Eingang noch nicht committete Einträge, zeigt der Reiter „Eingang“ den nächsten Schritt aus `leno` und ohne aktiven Intent den Knopf [Commit-Anweisung in den Chat], der die Anweisung ins Eingabefeld legt, ohne abzuschicken.",
            "isProposal": false
          }
        ],
        "cases": [
          {
            "situation": "Ablage `docs/inbox/` fehlt",
            "expected": "wird beim ersten Eintrag angelegt",
            "line": 84
          },
          {
            "situation": "Klon des Marketplace-Repos hat offene Änderungen oder steht auf einem anderen Branch",
            "expected": "Eintrag wird geschrieben; committet wird ohnehin nicht (siehe „Feedback zum Plugin“)",
            "line": 85
          },
          {
            "situation": "Eintrag auf `main` erfasst, weitere offene Änderungen im Ordner",
            "expected": "die Anweisung nennt nur die Eingangsdateien; andere Änderungen bleiben, wo sie sind",
            "line": 86
          },
          {
            "situation": "Mehrere Einträge erfasst, keiner committet",
            "expected": "ein Schritt für alle: kurzer Branch nach dem ersten und letzten Eintrag, z. B. `docs/N-0004-N-0006-inbox`",
            "line": 87
          },
          {
            "situation": "Derselbe Text wird zweimal erfasst",
            "expected": "zwei Einträge; abgeglichen wird beim Abarbeiten",
            "line": 88
          },
          {
            "situation": "Bezug nennt etwas, das es nicht gibt",
            "expected": "Eintrag entsteht; `leno validate` gibt einen Hinweis",
            "line": 89
          },
          {
            "situation": "Eintrag aus einem geschäftlichen Repo zum Plugin",
            "expected": "landet im Marketplace-Repo als Datei ohne Commit; enthält nur das Verhalten des Plugins, keine Projektinhalte",
            "line": 90
          },
          {
            "situation": "Eintrag zum Plugin aus einem geschäftlichen Repo nennt im Bezug oder Text einen Pfad, den Ordnernamen oder den Kundennamen, soweit er im Ordner oder Remote steht",
            "expected": "`leno note add` legt nichts an und nennt die Stelle (Vorschlag, offen); ein Kundenname, der nirgends im Repo steht, wird nicht erkannt",
            "line": 91
          },
          {
            "situation": "`inbox_dir` oder `docs/inbox` ist ein Link aus dem Repo hinaus",
            "expected": "`leno note add` legt nichts an",
            "line": 92
          },
          {
            "situation": "Zwei `leno note add` gleichzeitig (z. B. parallele Agenten)",
            "expected": "verschiedene Kennungen",
            "line": 93
          },
          {
            "situation": "Text ergibt keinen Slug (nur Sonderzeichen) oder ist sehr lang",
            "expected": "Slug `eintrag` bzw. auf 40 Zeichen gekürzt; die Kennung hält den Namen eindeutig",
            "line": 94
          },
          {
            "situation": "`inbox_dir` ist absolut oder enthält `..`",
            "expected": "`leno validate` meldet einen Fehler; `leno note add` legt nichts an",
            "line": 95
          },
          {
            "situation": "Kein Remote",
            "expected": "Abarbeiten endet mit lokalem Commit bzw. `merge --no-ff`; kein Push",
            "line": 96
          },
          {
            "situation": "Mensch lehnt Push ab",
            "expected": "lokaler Stand bleibt; Abschlussmeldung nennt, was noch nicht gepusht ist",
            "line": 97
          },
          {
            "situation": "Arbeitsordner mit mehreren Repos, Auswahl „alle“",
            "expected": "Kennzahl als Summe; Reiter braucht ein gewähltes Repo ([multi-repo](F-0006-multi-repo.md))",
            "line": 98
          }
        ],
        "progress": {
          "covered": [
            "AC-01",
            "AC-02",
            "AC-03",
            "AC-04",
            "AC-05",
            "AC-06",
            "AC-07",
            "AC-08",
            "AC-09",
            "AC-10",
            "AC-11",
            "AC-12",
            "AC-13"
          ],
          "total": 13
        },
        "open": [
          {
            "line": 21,
            "text": "Der Slug im Dateinamen entsteht aus dem Text: Kleinbuchstaben `a-z`, Ziffern und Bindestriche, Umlaute umschrieben (`ä` → `ae`), alles andere wird zum Bindestrich, höchstens 40 Zeichen (Vorschlag, offen); bleibt nichts übrig, heißt er `eintrag`. `inbox_dir` muss ein Pfad relativ zum Stamm des Repos sein und darf ihn nicht verlassen (kein absoluter Pfad, kein `..`); sonst meldet `leno validate` einen Fehler, und `leno note add` legt nichts an. Zeigt der Eingang über einen Link aus dem Repo hinaus, legt `leno note add` ebenfalls nichts an."
          },
          {
            "line": 32,
            "text": "Eingangseinträge zählen für die Leno-Prüfung wie Intents als Planungsdateien, damit man sie auch auf einem Branch mit Intent `planned` committen kann (Vorschlag, offen)."
          },
          {
            "line": 38,
            "text": "Bezieht sich ein Eintrag auf Leno selbst – einen Skill des Leno Guide, `leno` oder den Mod –, schreibt `leno` ihn nicht ins aktuelle Repo, sondern in den Eingang des Marketplace-Repos. Den Ort kennt `leno` aus `marketplace:` in der Nutzereinstellung `~/.leno/config.yaml` (Vorschlag, offen; später aus der [Installation](F-0004-installation.md), siehe offene Fachfragen). Gibt es keinen lokalen Klon, landet der Eintrag unter `~/.leno/inbox/`. Die Meldung nennt immer, wohin geschrieben wurde."
          },
          {
            "line": 45,
            "text": "**Text und Bezug:** Nennen sie den Pfad oder Ordnernamen des Ausgangsrepos, aus einem Remote die Adresse, einen eigenen Host, Eigentümer bzw. Organisation, Projekt oder Namen des Repos, einen Pfad, den es im Ausgangsrepo gibt, oder den Namen einer Datei, die Git dort verfolgt, legt `leno note add` nichts an und nennt die Stelle; der Text wird dann neu und allgemein formuliert. Verglichen wird ohne Rücksicht auf Groß- und Kleinschreibung, Umlaute und Trennzeichen (`Geheim_Repo` = `geheim-repo`). Pfade, die Leno selbst anlegt (`docs/inbox`, `leno.yaml` …), und bekannte Git-Hosts (`github.com` …) zählen nicht. Das ist eine Annäherung, keine vollständige Erkennung: Ein Kundenname, der weder im Ordner noch im Remote steht, oder ein umschriebener Inhalt kommt durch; dafür gilt die Anweisung im Skill (Vorschlag, offen)."
          },
          {
            "line": 49,
            "text": "Der Skill [leno-guide](../../leno-guide/skills/leno-guide/) weist den Agenten an: Behindert ihn ein Skill oder `leno` (unklare oder widersprüchliche Anweisung, fehlender Befehl, falsche oder unverständliche Meldung), erfasst er das selbst als `feedback` oder `fehler` mit `--from agent` und nennt es in seiner Abschlussmeldung. Höchstens ein Eintrag je Ursache und Sitzung (Vorschlag, offen). Fehler im Projekt des Nutzers gehören nicht hierher."
          },
          {
            "line": 77,
            "text": "AC-11: Feedback zum Plugin aus einem anderen Repo: `leno note add` schreibt im Marketplace-Repo bzw. unter `~/.leno/inbox/` nur die Datei und committet dort nicht; als Bezug nimmt es nur einen Skill, einen `leno`-Befehl oder den Mod an, und einen Text mit Pfad, Ordnernamen, Remote (Adresse, Eigentümer, Name) oder einem Pfad bzw. Dateinamen des Ausgangsrepos lehnt es mit Hinweis auf die Stelle ab, auch in anderer Schreibweise (Vorschlag, offen)."
          },
          {
            "line": 91,
            "text": "| Eintrag zum Plugin aus einem geschäftlichen Repo nennt im Bezug oder Text einen Pfad, den Ordnernamen oder den Kundennamen, soweit er im Ordner oder Remote steht | `leno note add` legt nichts an und nennt die Stelle (Vorschlag, offen); ein Kundenname, der nirgends im Repo steht, wird nicht erkannt |"
          },
          {
            "line": 102,
            "text": "Offen: Den Ort des Marketplace-Repos aus der [Installation](F-0004-installation.md) lesen statt aus `~/.leno/config.yaml`: Eintrag [N-0001](../inbox/N-0001-den-ort-des-marketplace-repos-fuer.md) im Eingang."
          },
          {
            "line": 103,
            "text": "Beantwortet: Einträge aus `~/.leno/inbox/` übernimmt der Ablauf [Eingang abarbeiten](../../leno-guide/workflows/inbox.md) (Schritt 1) mit neuer Kennung ins Marketplace-Repo (Vorschlag, offen)."
          },
          {
            "line": 104,
            "text": "Offen: Heißen Art und Status im Kopf deutsch (`idee`, `neu`) wie in der Befehlszeile? Vorschlag: ja, wie im Befehl."
          }
        ]
      },
      {
        "type": "feature",
        "id": "F-0014",
        "title": "Verschachtelte Übersicht",
        "path": "docs/features/F-0014-nested-overview.md",
        "line": 4,
        "slug": "nested-overview",
        "story": "Als jemand, der in ein Projekt zurückkehrt, sehe ich die Arbeit als Baum: Feature → Intent → Task, Entscheidungen beim Feature, das auf sie verweist, alles Übrige unter „ohne Feature“. So erkenne ich auf einen Blick, was zu welchem Feature gehört und wo gerade gearbeitet wird, statt flache Listen im Kopf zusammenzusetzen. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktion „Zeigen“.",
        "concept": "CONCEPT.md",
        "sections": [
          {
            "name": "Verhalten und Nutzen",
            "line": 6
          },
          {
            "name": "Umfang und Grenzen",
            "line": 9
          },
          {
            "name": "Akzeptanzkriterien",
            "line": 37
          },
          {
            "name": "Grenzfälle und Fehlerfälle",
            "line": 47
          },
          {
            "name": "Verweise und offene Fachfragen",
            "line": 58
          }
        ],
        "criteria": [
          {
            "id": "AC-01",
            "line": 38,
            "text": "Der Reiter „Arbeit“ zeigt die Features als oberste Ebene, darunter ihre Intents mit Status und darunter deren Tasks mit Status.",
            "isProposal": false
          },
          {
            "id": "AC-02",
            "line": 39,
            "text": "Entscheidungen stehen bei jedem Feature, das auf sie verweist; Intents und Entscheidungen ohne Feature stehen in der Gruppe „ohne Feature“.",
            "isProposal": false
          },
          {
            "id": "AC-03",
            "line": 40,
            "text": "Jede aufklappbare Zeile hat links ▸ (zu) oder ▾ (offen); ein Klick auf das Zeichen klappt, ein Klick auf den Text legt einen Verweis ins Eingabefeld.",
            "isProposal": false
          },
          {
            "id": "AC-04",
            "line": 41,
            "text": "Beim Öffnen sind genau die Features aufgeklappt, zu denen ein Intent in Arbeit oder in Prüfung gehört.",
            "isProposal": false
          },
          {
            "id": "AC-05",
            "line": 42,
            "text": "Bricht eine Zeile mit Fortschritt um, steht die Fortsetzung eingerückt unter dem Text, und Balken und Zahl bleiben zusammen.",
            "isProposal": false
          },
          {
            "id": "AC-06",
            "line": 43,
            "text": "Liegt `leno` nicht im `PATH`, aber in `~/go/bin`, funktioniert der Mod und zeigt den Hinweis „leno liegt nicht im PATH“ mit dem Weg zur Abhilfe.",
            "isProposal": false
          },
          {
            "id": "AC-07",
            "line": 44,
            "text": "Fehlt `leno`, sagt der Mod „nicht installiert“; ist es zu alt, sagt er „zu alt“ – nie beides in einem Hinweis.",
            "isProposal": false
          },
          {
            "id": "AC-08",
            "line": 45,
            "text": "Die Tests des Mods zeigen den Baum aus der echten Ausgabe von `leno` für dieses Repo.",
            "isProposal": false
          }
        ],
        "cases": [
          {
            "situation": "Feature ohne Intent",
            "expected": "steht zugeklappt mit Fortschritt „unbekannt“ und seinen Entscheidungen",
            "line": 50
          },
          {
            "situation": "Intent nennt ein Feature, das es nicht gibt",
            "expected": "steht unter „ohne Feature“; die Prüfmeldung erscheint wie bisher",
            "line": 51
          },
          {
            "situation": "Intent mit sehr vielen Tasks",
            "expected": "alle Tasks erscheinen; erledigte und abgebrochene stehen zusammengefasst als „n erledigt, m abgebrochen“ und lassen sich aufklappen (Vorschlag, offen)",
            "line": 52
          },
          {
            "situation": "Repo noch ohne Feature-Kennungen",
            "expected": "Features erscheinen mit ihrem Namen statt der Kennung",
            "line": 53
          },
          {
            "situation": "`~/go/bin/leno` ist nicht ausführbar",
            "expected": "gilt wie „nicht installiert“",
            "line": 54
          },
          {
            "situation": "`leno` im `PATH` ist älter als das in `~/go/bin`",
            "expected": "das im `PATH` gilt; ist es zu alt, nennt der Hinweis zusätzlich das neuere in `~/go/bin` (Vorschlag, offen)",
            "line": 55
          },
          {
            "situation": "Arbeitsordner mit mehreren Repos, Auswahl „alle“",
            "expected": "wie bei den anderen Reitern: Hinweis, dass ein Repo gewählt werden muss ([multi-repo](F-0006-multi-repo.md))",
            "line": 56
          }
        ],
        "progress": {
          "covered": [
            "AC-01",
            "AC-02",
            "AC-03",
            "AC-04",
            "AC-05",
            "AC-06",
            "AC-07",
            "AC-08"
          ],
          "total": 8
        },
        "open": [
          {
            "line": 12,
            "text": "Der Baum steht im Reiter „Arbeit“ oberhalb der Liste „Zu erledigen“ ([work-progress](F-0009-work-progress.md)) und ersetzt dort die flache Liste der Features mit ihren Balken (Vorschlag, offen). Die Gruppen, die auf der Startseite „vorerst“ unter den Vorhaben stehen ([I-0005](../intents/I-0005-overview-start.md)), entfallen dann dort (Vorschlag, offen)."
          },
          {
            "line": 31,
            "text": "Der Mod sucht `leno` zuerst im `PATH`, dann in `~/go/bin`, wo `go install` es ablegt (Vorschlag, offen: auch `$GOBIN` und `$GOPATH/bin`)."
          },
          {
            "line": 52,
            "text": "| Intent mit sehr vielen Tasks | alle Tasks erscheinen; erledigte und abgebrochene stehen zusammengefasst als „n erledigt, m abgebrochen“ und lassen sich aufklappen (Vorschlag, offen) |"
          },
          {
            "line": 55,
            "text": "| `leno` im `PATH` ist älter als das in `~/go/bin` | das im `PATH` gilt; ist es zu alt, nennt der Hinweis zusätzlich das neuere in `~/go/bin` (Vorschlag, offen) |"
          },
          {
            "line": 61,
            "text": "Offen: Steht der Baum im Reiter „Arbeit“ oder auf der Startseite? Vorschlag: „Arbeit“, weil Start den Überblick über die Vorhaben gibt."
          },
          {
            "line": 62,
            "text": "Offen: Ein Intent kann mit `covers: [F-xxxx/AC-yy]` Kriterien eines anderen Features abdecken ([feature-ids](F-0012-feature-ids.md) AC-10). Steht er dann auch unter diesem Feature und klappt es auf (AC-04)? Bisher hängt der Baum Intents nur über `feature:` an; so steht dieses Feature ohne Intent und zu da, obwohl daran gearbeitet wird. Vorschlag: Ja, mit dem Hinweis, dass der Intent hier nur Kriterien abdeckt (Vorschlag, offen)."
          }
        ]
      },
      {
        "type": "feature",
        "id": "F-0015",
        "title": "Workflow-Builder",
        "path": "docs/features/F-0015-workflow-builder.md",
        "line": 4,
        "slug": "workflow-builder",
        "story": "Als jemand, der Agenten immer wieder dieselben Arten von Aufträgen gibt, baue ich im Reiter „Abläufe“ den Auftrag per Klick zusammen: Ablauf wählen, Felder füllen, Vorschau prüfen, ins Eingabefeld legen. So bekommt der Agent jedes Mal denselben Kontext, dieselben Leitplanken und denselben Abschluss, ohne dass ich sie neu tippe oder vergesse. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktion „Leiten“.",
        "concept": "CONCEPT.md",
        "sections": [
          {
            "name": "Verhalten und Nutzen",
            "line": 6
          },
          {
            "name": "Umfang und Grenzen",
            "line": 9
          },
          {
            "name": "Akzeptanzkriterien",
            "line": 55
          },
          {
            "name": "Grenzfälle und Fehlerfälle",
            "line": 70
          },
          {
            "name": "Verweise und offene Fachfragen",
            "line": 92
          }
        ],
        "criteria": [
          {
            "id": "AC-01",
            "line": 56,
            "text": "Ein Ablauf ist eine Vorlage mit Feldern; Standard-Abläufe kommen aus dem Leno Guide, repo-eigene aus `docs/workflows/`, und ein repo-eigener mit gleichem Namen ersetzt den Standard.",
            "isProposal": false
          },
          {
            "id": "AC-02",
            "line": 57,
            "text": "`leno workflows --json` listet alle Abläufe mit Name, Beschreibung, Herkunft, Feldern und Vorauswahl.",
            "isProposal": false
          },
          {
            "id": "AC-03",
            "line": 58,
            "text": "`leno workflow render <name>` mit Feldwerten liefert den fertigen Prompt; gleiche Eingaben ergeben denselben Text. Ersetzt wird in einem Durchgang, Steuerzeichen in Werten werden zu Leerzeichen, und ein fehlendes Pflichtfeld, ein unbekannter oder doppelter Schlüssel ergibt eine Meldung mit dem Namen statt eines Prompts.",
            "isProposal": false
          },
          {
            "id": "AC-04",
            "line": 59,
            "text": "`leno skills --json` listet die Skills aus den Plugins und aus `.agents/skills` mit Name, Beschreibung und Ort.",
            "isProposal": false
          },
          {
            "id": "AC-05",
            "line": 60,
            "text": "Der Reiter „Abläufe“ führt Schritt für Schritt durch Ablauf, Auswahl, Art, Ausführung, Kontext, Abschluss und Vorschau; Schritte ohne Felder entfallen.",
            "isProposal": false
          },
          {
            "id": "AC-06",
            "line": 61,
            "text": "Der Kontext nennt Skills mit Namen und Objekte als `@`-Verweis, ohne ihren Inhalt zu kopieren; je Ablauf sind passende Skills und Objekte vorausgewählt und abwählbar.",
            "isProposal": false
          },
          {
            "id": "AC-07",
            "line": 62,
            "text": "Bei Umsetzungs-Abläufen enthält der Prompt den Abschluss-Standard: eigener Branch, Tests grün, Review durch einen separaten Subagenten, Pull Request auf den Entwicklungs-Branch.",
            "isProposal": false
          },
          {
            "id": "AC-08",
            "line": 63,
            "text": "Der Entwicklungs-Branch ist `develop:` aus `leno.yaml`, sonst `dev`, falls es ihn gibt, sonst der Basis-Branch; ohne Remote steht statt Pull Request „merge --no-ff“ in den Entwicklungs-Branch; ein gemeinsamer Branch für mehrere Intents ist wählbar.",
            "isProposal": false
          },
          {
            "id": "AC-09",
            "line": 64,
            "text": "Nur der Ablauf „Release“ führt auf `main` bzw. den Basis-Branch; jeder andere Prompt sagt ausdrücklich, dass dort nicht committet wird.",
            "isProposal": false
          },
          {
            "id": "AC-10",
            "line": 65,
            "text": "Jeder Prompt endet mit den Leitplanken, die `leno` selbst nach dem Text des Ablaufs anhängt: privat oder geschäftlich aus dem Pfad, Ziel-Branch, genauer Umfang, Abschlussmeldung mit Branch und Worktrees, Alltagssprache; bei Abläufen, die etwas umsetzen, zusätzlich „fertig“ = Tests grün + installiert/gestartet + URL. Ein repo-eigener Ablauf kann keine davon ersetzen oder weglassen.",
            "isProposal": false
          },
          {
            "id": "AC-11",
            "line": 66,
            "text": "Die Start-Abläufe aus „Umfang und Grenzen“ stehen als Standard im Leno Guide bereit.",
            "isProposal": false
          },
          {
            "id": "AC-12",
            "line": 67,
            "text": "„Ins Eingabefeld“ legt den Prompt ins Eingabefeld; abgeschickt wird nur mit Enter.",
            "isProposal": false
          },
          {
            "id": "AC-13",
            "line": 68,
            "text": "Die Tests des Mods zeigen den Reiter aus der echten Ausgabe von `leno` für dieses Repo.",
            "isProposal": false
          }
        ],
        "cases": [
          {
            "situation": "Repo-eigener Ablauf ist fehlerhaft (Kopf unlesbar, unbekanntes Feld)",
            "expected": "Prüfmeldung mit Datei und Zeile; der Standard gleichen Namens bleibt nutzbar",
            "line": 73
          },
          {
            "situation": "Auswahlfeld ohne Möglichkeiten (z. B. keine offenen Tasks)",
            "expected": "Hinweis im Schritt statt leerer Liste",
            "line": 74
          },
          {
            "situation": "`develop:` nennt einen Branch, den es nicht gibt",
            "expected": "Hinweis in der Vorschau; der Prompt nennt den Basis-Branch",
            "line": 75
          },
          {
            "situation": "Es gibt `dev` und `develop:` in `leno.yaml`",
            "expected": "`leno.yaml` gilt",
            "line": 76
          },
          {
            "situation": "Pfad weder privat noch geschäftlich erkennbar",
            "expected": "Leitplanke „Privat oder geschäftlich unklar: vor dem ersten Commit fragen“",
            "line": 77
          },
          {
            "situation": "Ein vorgewählter Skill ist nicht installiert",
            "expected": "Hinweis in der Vorschau; der Skill bleibt genannt, wenn man ihn nicht abwählt",
            "line": 78
          },
          {
            "situation": "Sehr langer Prompt",
            "expected": "Vorschau zeigt alles; gekürzt wird nicht von selbst",
            "line": 79
          },
          {
            "situation": "Arbeitsordner mit mehreren Repos, Auswahl „alle“",
            "expected": "Hinweis, dass ein Repo gewählt werden muss ([multi-repo](F-0006-multi-repo.md))",
            "line": 80
          },
          {
            "situation": "Wert enthält `{{anderes_feld}}`",
            "expected": "bleibt wörtlich stehen; es wird nicht erneut ersetzt",
            "line": 81
          },
          {
            "situation": "Wert oder Objekttitel enthält Steuer- oder Richtungszeichen bzw. einen Zeilenumbruch in einem einzeiligen Feld",
            "expected": "werden zu Leerzeichen",
            "line": 82
          },
          {
            "situation": "`--set` mit unbekanntem oder doppeltem Schlüssel",
            "expected": "Meldung mit dem Namen des Schlüssels; kein Prompt",
            "line": 83
          },
          {
            "situation": "Gemeinsamer Branch ist der Basis- oder Entwicklungs-Branch oder kein gültiger Branchname",
            "expected": "Meldung mit dem Namen des Felds; kein Prompt",
            "line": 84
          },
          {
            "situation": "Gewählter Task gehört zu keinem gewählten Intent, oder Task bzw. Intent ist nicht mehr offen",
            "expected": "Meldung mit dem Namen des Felds; kein Prompt. Der Reiter bietet nur Tasks der gewählten Intents an",
            "line": 85
          },
          {
            "situation": "Optionales Feld mit Vorgabe (z. B. Art, Ausführung)",
            "expected": "Der Reiter bietet „keine Angabe“ nicht an; ein ausdrücklich leerer Wert (`--set feld=`) wird zu „–“",
            "line": 86
          },
          {
            "situation": "`base_branch` aus `leno.yaml` gibt es nicht oder taugt nicht als Branchname",
            "expected": "Hinweis in der Vorschau",
            "line": 87
          },
          {
            "situation": "Repo-eigener Ablauf enthält eigenen Text gegen die Leitplanken oder einen Platzhalter `{{leitplanken}}`",
            "expected": "Leitplanken stehen trotzdem vollständig am Ende und gehen vor; der Platzhalter gilt als unbekanntes Feld",
            "line": 88
          },
          {
            "situation": "Ablauf ohne Umsetzung (z. B. „Stand und Offenes“, „Review“, „Übergabe“)",
            "expected": "keine Leitplanke „fertig = installiert + URL“ und kein Abschluss-Standard; die übrigen Leitplanken gelten",
            "line": 89
          },
          {
            "situation": "`leno` kennt `workflows` noch nicht",
            "expected": "Hinweis „leno ist zu alt“ wie bei den anderen Reitern",
            "line": 90
          }
        ],
        "progress": {
          "covered": [
            "AC-01",
            "AC-02",
            "AC-03",
            "AC-04",
            "AC-05",
            "AC-06",
            "AC-07",
            "AC-08",
            "AC-09",
            "AC-10",
            "AC-11",
            "AC-12",
            "AC-13"
          ],
          "total": 13
        },
        "open": [
          {
            "line": 24,
            "text": "Steuer-, Zeilentrenn- und Richtungszeichen in Werten und Objekttiteln werden zu Leerzeichen, dieselbe Zeichenklasse wie in [textsafe](../../cli/internal/textsafe/textsafe.go). Zeilenumbrüche bleiben nur in Feldern der Art „Text“ erhalten, sonst werden auch sie zu Leerzeichen (Vorschlag, offen)."
          },
          {
            "line": 44,
            "text": "Nur bei Abläufen, die etwas umsetzen: „Fertig“ heißt Tests grün, installiert bzw. gestartet, Adresse (URL) oder Aufruf genannt. Ob ein Ablauf etwas umsetzt, steht in seiner Vorlage (Vorschlag, offen); dieselbe Angabe entscheidet über den Abschluss-Standard. Bei einer Auswahl wie „Art“ kann die Vorlage das auf bestimmte Werte beschränken, z. B. nur „umsetzen“, nicht „planen“ oder „prüfen“ ([Aufbau](../../leno-guide/workflows/README.md); Vorschlag, offen)."
          },
          {
            "line": 48,
            "text": "Die Leitplanken stehen einmal im Leno Guide; ein Repo kann eigene ergänzen, aber keine abschalten (Vorschlag, offen)."
          },
          {
            "line": 94,
            "text": "Offen: Format der Vorlage (Markdown mit YAML-Kopf wie die übrigen Leno-Dateien oder reines YAML) und Ort der Standard-Abläufe im Leno Guide; wesentliche Entscheidung, daher ADR. Vorschlag: Markdown mit Kopf unter `leno-guide/workflows/`, eingebettet in `leno` wie die Vorlagen ([ADR-0005](../adr/ADR-0005-templates-in-cli.md)); so umgesetzt, Entscheidung in [ADR-0007](../adr/ADR-0007-workflow-templates.md) (vorgeschlagen)."
          },
          {
            "line": 95,
            "text": "Offen: Woher kennt `leno` die Skills installierter Plugins? Vorschlag: aus dem Ort des Marketplace ([installation](F-0004-installation.md)) und `.agents/skills` des Repos. Umgesetzt (Vorschlag, offen): `.agents/skills`, Ordner `skills/` im Repo und `installed_plugins.json` von Claude Code ([Vertrag](../../smr/contract/workflows.md#lenoskills1))."
          },
          {
            "line": 96,
            "text": "Offen: Wo steht die Regel „privat oder geschäftlich aus dem Pfad“? Vorschlag: Nutzereinstellung außerhalb des Repos (z. B. `~/.leno/config.yaml`), weil sie für alle Repos gilt. Umgesetzt (Vorschlag, offen): `~/.leno/config.yaml` bzw. `LENO_CONFIG` mit `private_paths` und `business_paths` ([Aufbau](../../leno-guide/workflows/README.md))."
          },
          {
            "line": 97,
            "text": "Offen: Welche Werte hat „Ausführung“? Vorschlag: „selbst“ und „über Subagenten (Umsetzung, Test, Review, Doku getrennt)“; so umgesetzt (Vorschlag, offen)."
          }
        ]
      },
      {
        "type": "feature",
        "id": "F-0016",
        "title": "Arbeit als Baum je Feature",
        "path": "docs/features/F-0016-feature-tree.md",
        "line": 4,
        "slug": "feature-tree",
        "story": "Als jemand, der Agenten arbeiten lässt, sehe ich im Reiter „Arbeit“ je Feature an einem Ort, was erfüllt ist, was noch zu klären ist und welche Tasks dazu laufen, und kann eine Entscheidung oder einen Intent erst genau lesen, bevor ich sie annehme, bearbeiten lasse oder in den Chat gebe. So muss ich Kriterien, Fragen, Entscheidungen und Tasks nicht mehr aus getrennten Listen zusammensetzen. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktionen „Zeigen“ und „Leiten“.",
        "concept": "CONCEPT.md",
        "sections": [
          {
            "name": "Verhalten und Nutzen",
            "line": 6
          },
          {
            "name": "Umfang und Grenzen",
            "line": 11
          },
          {
            "name": "Akzeptanzkriterien",
            "line": 62
          },
          {
            "name": "Grenzfälle und Fehlerfälle",
            "line": 79
          },
          {
            "name": "Verweise und offene Fachfragen",
            "line": 94
          }
        ],
        "criteria": [
          {
            "id": "AC-01",
            "line": 63,
            "text": "Der Reiter „Arbeit“ zeigt je Feature eine Zeile mit Aufklapp-Zeichen links, Fortschrittsbalken und Kennung mit Name; darunter die Gruppen „Kriterien“, „Fragen und Entscheidungen“ und „Tasks“, Gruppen ohne Einträge entfallen.",
            "isProposal": false
          },
          {
            "id": "AC-02",
            "line": 64,
            "text": "„Kriterien“ zeigt alle Akzeptanzkriterien des Features, abgedeckte als erledigt.",
            "isProposal": false
          },
          {
            "id": "AC-03",
            "line": 65,
            "text": "„Fragen und Entscheidungen“ zeigt die offenen Fachfragen und „(Vorschlag, offen)“-Stellen des Features und die Entscheidungen, auf die es verweist, mit Status.",
            "isProposal": false
          },
          {
            "id": "AC-04",
            "line": 66,
            "text": "„Tasks“ zeigt die Intents zum Feature mit Status und darunter ihre Tasks mit Status.",
            "isProposal": false
          },
          {
            "id": "AC-05",
            "line": 67,
            "text": "Was zu keinem Feature gehört, steht unter „ohne Feature“; die eigene Liste „Zu erledigen“ gibt es nicht mehr, Prüfmeldungen stehen in einer eigenen Gruppe unter dem Baum.",
            "isProposal": false
          },
          {
            "id": "AC-06",
            "line": 68,
            "text": "Erledigtes steht ausgegraut da.",
            "isProposal": false
          },
          {
            "id": "AC-07",
            "line": 69,
            "text": "Die Taste `f` schaltet zwischen „Offen“ und „Alle“; „Offen“ blendet Erledigtes und Features ohne Offenes aus, der Reiter zeigt, welcher Filter gilt.",
            "isProposal": false
          },
          {
            "id": "AC-08",
            "line": 70,
            "text": "Ein Klick auf eine Entscheidung, einen Intent oder eine offene Frage klappt ihre Details auf und wieder zu, ohne etwas ins Eingabefeld zu legen.",
            "isProposal": false
          },
          {
            "id": "AC-09",
            "line": 71,
            "text": "Die Details einer Entscheidung zeigen Status, Kontext, Optionen, Entscheidung und Folgen; die eines Intents Ziel, Tasks, Pflichten, Branch und Stand.",
            "isProposal": false
          },
          {
            "id": "AC-10",
            "line": 72,
            "text": "In den Details stehen [annehmen] (nur bei vorgeschlagener Entscheidung), [bearbeiten] und [@ in den Chat]; nur [@ in den Chat] legt den Verweis ins Eingabefeld, abgeschickt wird nie.",
            "isProposal": false
          },
          {
            "id": "AC-11",
            "line": 73,
            "text": "`leno show <kennung> --json` liefert die Details einer Entscheidung, eines Intents oder eines Features nach dem Vertrag `leno.show/1`; gleiche Dateien und Branches ergeben dieselbe Ausgabe. Der Mod zeigt Details nur aus dieser Ausgabe.",
            "isProposal": false
          },
          {
            "id": "AC-12",
            "line": 74,
            "text": "Nach dem Annehmen nennt `leno adr accept` den nächsten Schritt: auf einem Branch mit aktivem Intent „committen mit `Task: I-xxxx/Tn`“, auf der Basis oder ohne aktiven Intent die Anweisung für einen kurzen Branch mit begründeter Ausnahme; mit `--json` im Feld `next`. Es committet nie selbst.",
            "isProposal": false
          },
          {
            "id": "AC-13",
            "line": 75,
            "text": "Hat das Annehmen im Mod eine Änderung ohne aktiven Intent hinterlassen, zeigt der Mod den nächsten Schritt aus `leno` und den Knopf [Commit-Anweisung in den Chat], der die Anweisung ins Eingabefeld legt, ohne abzuschicken.",
            "isProposal": false
          },
          {
            "id": "AC-14",
            "line": 76,
            "text": "Die Tests des Mods zeigen den Baum mit Gruppen, Filter und Details aus der echten Ausgabe von `leno` für dieses Repo.",
            "isProposal": false
          },
          {
            "id": "AC-15",
            "line": 77,
            "text": "Die Testdaten des Mods aus `leno show` für dieses Repo hängen nicht von den gerade vorhandenen lokalen Branches ab: Sie entstehen ohne Branch-Liste, und dieselben Dateien ergeben dieselben Testdaten.",
            "isProposal": false
          }
        ],
        "cases": [
          {
            "situation": "Feature ohne Kriterien",
            "expected": "Zeile ohne Balken mit Hinweis „keine Kriterien“ (work-progress), Gruppe „Kriterien“ entfällt; ohne Fragen und Intents gilt es nicht als erledigt und steht auch unter „Offen“",
            "line": 82
          },
          {
            "situation": "Entscheidung, auf die mehrere Features verweisen",
            "expected": "steht bei jedem von ihnen; Annehmen wirkt überall",
            "line": 83
          },
          {
            "situation": "Intent deckt Kriterien zweier Features ab",
            "expected": "steht unter beiden; beim fremden Feature mit dem Hinweis „deckt hier nur Kriterien ab“ (Vorschlag, offen)",
            "line": 84
          },
          {
            "situation": "Filter „Offen“, aber nichts mehr offen",
            "expected": "Hinweis „nichts offen“ und wie man auf „Alle“ umschaltet",
            "line": 85
          },
          {
            "situation": "`leno show` kennt die Kennung nicht",
            "expected": "Details zeigen „nicht gefunden“, Knöpfe außer [@ in den Chat] entfallen",
            "line": 86
          },
          {
            "situation": "`leno` ist zu alt für `show`",
            "expected": "Details zeigen „leno ist zu alt“, der Baum selbst bleibt nutzbar",
            "line": 87
          },
          {
            "situation": "Abschnitt einer Entscheidung fehlt oder ist leer",
            "expected": "steht als „nicht beschrieben“ da, statt zu fehlen",
            "line": 88
          },
          {
            "situation": "Intent ohne Branch",
            "expected": "Details zeigen „kein Branch“",
            "line": 89
          },
          {
            "situation": "Annehmen auf der Basis mit weiteren offenen Änderungen im Ordner",
            "expected": "die Anweisung nennt nur die ADR-Datei; andere Änderungen bleiben, wo sie sind",
            "line": 90
          },
          {
            "situation": "Entscheidung ist schon angenommen",
            "expected": "kein [annehmen]; `leno adr accept` meldet „nichts geändert“ und keinen nächsten Schritt",
            "line": 91
          },
          {
            "situation": "Arbeitsordner mit mehreren Repos, Auswahl „alle“",
            "expected": "Hinweis, dass ein Repo gewählt werden muss ([multi-repo](F-0006-multi-repo.md))",
            "line": 92
          }
        ],
        "progress": {
          "covered": [
            "AC-01",
            "AC-02",
            "AC-03",
            "AC-04",
            "AC-05",
            "AC-06",
            "AC-07",
            "AC-08",
            "AC-09",
            "AC-10",
            "AC-11",
            "AC-12",
            "AC-13",
            "AC-14",
            "AC-15"
          ],
          "total": 15
        },
        "open": [
          {
            "line": 18,
            "text": "**Tasks:** die Intents zum Feature mit Status und darunter ihre Tasks. Zum Feature gehört ein Intent, der es mit `feature:` nennt oder mit `covers:` eines seiner Kriterien abdeckt (Vorschlag, offen; klärt die offene Frage aus nested-overview). Erledigte und abgebrochene Tasks und Intents gelten als erledigt."
          },
          {
            "line": 29,
            "text": "Beim Öffnen gilt „Offen“ (Vorschlag, offen). Die Wahl bleibt, solange der Bereich offen ist."
          },
          {
            "line": 32,
            "text": "Die eigene Liste unter dem Baum entfällt: Entscheidungen, offene Tasks und ungeklärte Vorschläge stehen im Baum bei ihrem Feature oder unter „ohne Feature“. Prüfmeldungen gehören zu keiner der drei Gruppen; sie stehen als eigene kurze Gruppe „Prüfmeldungen“ unter dem Baum (Vorschlag, offen)."
          },
          {
            "line": 39,
            "text": "Kriterien und Tasks haben keine eigenen Details; ein Klick auf sie legt wie bisher einen Verweis ins Eingabefeld (Vorschlag, offen)."
          },
          {
            "line": 47,
            "text": "`leno show <kennung> [--json]` liefert die Details einer Entscheidung (`ADR-…`), eines Intents (`I-…`) oder eines Features (`F-…`) nach festen Regeln: die Abschnitte nach ihren `##`-Überschriften aus der Vorlage des Typs, ohne Kommentare und Platzhalter, und die Angaben aus dem Kopf. Den Branch eines Intents ermittelt `leno` wie `leno intent current` aus den Branches, deren Name die Kennung nennt; gibt es keinen, steht „kein Branch“ da. Der Mod parst kein Markdown, er zeigt nur die Ausgabe. Er holt die Details einer Kennung beim ersten Aufklappen und behält sie; beim Neuladen holt er die schon gelesenen neu und zeigt bis dahin die alten (Vorschlag, offen). Die Form steht als eigener Vertrag `leno.show/1` in [smr/contract](../../smr/contract/README.md)."
          },
          {
            "line": 84,
            "text": "| Intent deckt Kriterien zweier Features ab | steht unter beiden; beim fremden Feature mit dem Hinweis „deckt hier nur Kriterien ab“ (Vorschlag, offen) |"
          },
          {
            "line": 96,
            "text": "Offen: Soll die Leno-Prüfung einen Commit, der nur die Statuszeile eines ADRs ändert, ohne Intent zulassen, wie heute einen Commit, der nur die Intent-Datei ändert? Dann entfiele die Ausnahme beim Annehmen auf der Basis. Vorschlag: vorerst nein, erst wenn sich solche Ausnahmen häufen ([leno-intent](../../leno-guide/skills/leno-intent/SKILL.md), „Ausnahmen häufen sich“)."
          },
          {
            "line": 98,
            "text": "Offen: Bleibt die Gruppe „Prüfmeldungen“ unter dem Baum, oder hängen Meldungen an dem Feature, dessen Datei sie nennen? Vorschlag: eigene Gruppe, weil viele Meldungen keine Feature-Datei nennen."
          }
        ]
      },
      {
        "type": "intent",
        "id": "I-0001",
        "title": "Arbeiten mit Intents über leno",
        "path": "docs/intents/I-0001-intent-workflow.md",
        "line": 1,
        "status": "review",
        "kind": "feature",
        "feature": "F-0005",
        "tasks": [
          {
            "id": "T1",
            "title": "Offene Entscheidungen geklärt (Ort der Prüflogik, Sperre oder Warnung, aktiver Intent)",
            "status": "done",
            "line": 9
          },
          {
            "id": "T2",
            "title": "Intent-Vorlage und Schema kennen Feature-Bezug und abgedeckte Akzeptanzkriterien",
            "status": "done",
            "line": 13
          },
          {
            "id": "T3",
            "title": "Intent in einem Schritt anlegen, Verweise auf Features und Akzeptanzkriterien geprüft",
            "status": "done",
            "line": 17
          },
          {
            "id": "T4",
            "title": "Stand des Branches, Fortschritt je Feature und genutzte Ausnahmen anzeigen",
            "status": "done",
            "line": 22
          },
          {
            "id": "T5",
            "title": "Sperre und Sitzungshinweis in leno (leno intent guard, leno intent hook) und Hook-Datei des Plugins leno-guide",
            "status": "done",
            "line": 27
          },
          {
            "id": "T6",
            "title": "Commit- und CI-Prüfung laufen über leno",
            "status": "done",
            "line": 32
          },
          {
            "id": "T7",
            "title": "Nutzung in README und Skills beschrieben; leno-setup beschreibt die Einrichtung über leno statt über leno_check.py (zusammen mit I-0004 T11)",
            "status": "done",
            "line": 37
          },
          {
            "id": "T8",
            "title": "Plugin leno-guide bekommt Manifest und Eintrag im Marketplace, damit Sperre und Sitzungshinweis in Claude Code wirken",
            "status": "done",
            "line": 41
          }
        ]
      },
      {
        "type": "intent",
        "id": "I-0002",
        "title": "Projektübersicht sichtbar machen",
        "path": "docs/intents/I-0002-project-overview.md",
        "line": 1,
        "status": "done",
        "kind": "feature",
        "feature": "F-0007",
        "tasks": [
          {
            "id": "T1",
            "title": "Datenvertrag der Objektausgabe als Entwurf mit Vorschau-Daten aus diesem Repo – abgelöst durch I-0004 T8 (Vertrag leno.objects/1, Vorschau entfallen)",
            "status": "cancelled",
            "line": 9
          },
          {
            "id": "T2",
            "title": "Claude-Code-Mod zeigt die Projektübersicht mit Kennzahlen und Klick in den Chat",
            "status": "done",
            "line": 13
          },
          {
            "id": "T3",
            "title": "VS-Code-Ansicht unter dem Explorer zeigt die Projektübersicht, Klick öffnet die Datei",
            "status": "done",
            "line": 17
          },
          {
            "id": "T4",
            "title": "leno liefert die Objekte als strukturierte Ausgabe statt der Vorschau – übernommen von I-0004",
            "status": "cancelled",
            "line": 22
          },
          {
            "id": "T5",
            "title": "Nutzung von Mod und VS-Code-Ansicht beschrieben",
            "status": "done",
            "line": 26
          }
        ]
      },
      {
        "type": "intent",
        "id": "I-0003",
        "title": "Eine Ablage für Dokumente",
        "path": "docs/intents/I-0003-docs-layout.md",
        "line": 1,
        "status": "in_progress",
        "kind": "feature",
        "feature": "F-0002",
        "tasks": [
          {
            "id": "T1",
            "title": "ADRs, Features und Intents liegen unter docs/, alle Verweise zeigen dorthin",
            "status": "done",
            "line": 9
          },
          {
            "id": "T2",
            "title": "Entscheidung Vorlagen und Erzeugen in der CLI festgehalten",
            "status": "done",
            "line": 14
          },
          {
            "id": "T3",
            "title": "Features und Intents für Ablage, Objektmodell und Ansichten angelegt; object-adapters geht in object-model auf",
            "status": "done",
            "line": 18
          },
          {
            "id": "T4",
            "title": "Skill add-object-type nennt das feste Paket je Objekttyp als Checkliste",
            "status": "done",
            "line": 37
          },
          {
            "id": "T5",
            "title": "leno.yaml im Repo, Commit-Prüfung über den lokalen Hook (leno setup), Hook-Meldung ohne CI-Versprechen",
            "status": "done",
            "line": 41
          },
          {
            "id": "T6",
            "title": "Vorschau aus den neuen Pfaden erzeugt, alle Prüfungen grün",
            "status": "done",
            "line": 46
          },
          {
            "id": "T7",
            "title": "CI-Workflow mit leno check range angelegt, seine Befehle lokal grün",
            "status": "done",
            "line": 50
          },
          {
            "id": "T8",
            "title": "CI-Workflow auf GitHub einmal grün gelaufen, ein Pull Request mit Commit ohne Task-Trailer schlägt fehl; Links zu beiden Läufen stehen unter „Offene Arbeitsfragen“",
            "status": "open",
            "line": 54
          }
        ]
      },
      {
        "type": "intent",
        "id": "I-0004",
        "title": "Objektmodell und Befehle der CLI",
        "path": "docs/intents/I-0004-object-model.md",
        "line": 1,
        "status": "done",
        "kind": "feature",
        "feature": "F-0007",
        "tasks": [
          {
            "id": "T1",
            "title": "Registry der Adapter, ein Scan baut den Index mit Beziehungen",
            "status": "done",
            "line": 9
          },
          {
            "id": "T2",
            "title": "Objekttyp Feature vollständig (Erkennen, Auslesen, Prüfen, Erzeugen)",
            "status": "done",
            "line": 14
          },
          {
            "id": "T3",
            "title": "ADR und Intent erscheinen mit Ort, Titel, Status und Beziehungen",
            "status": "done",
            "line": 19
          },
          {
            "id": "T4",
            "title": "leno objects und leno validate mit lesbarer und maschinenlesbarer Ausgabe",
            "status": "done",
            "line": 24
          },
          {
            "id": "T5",
            "title": "Vorlagen in der CLI eingebettet, leno new für Feature, Intent und Konzept",
            "status": "done",
            "line": 29
          },
          {
            "id": "T6",
            "title": "Vorlage für ADRs angelegt, leno new adr",
            "status": "done",
            "line": 34
          },
          {
            "id": "T7",
            "title": "create.py entfernt, Skills verweisen auf leno new – erst wenn alle Typen über leno new angelegt werden (T5, T6)",
            "status": "done",
            "line": 39
          },
          {
            "id": "T8",
            "title": "Vertrag leno.objects/1 beschrieben und mit Golden-Tests gesichert",
            "status": "done",
            "line": 43
          },
          {
            "id": "T9",
            "title": "Mod liest leno objects statt der Vorschau; Vorschau und gen_preview.py entfernt",
            "status": "done",
            "line": 48
          },
          {
            "id": "T10",
            "title": "Skill leno-cli als einziger Ort der Befehlsreferenz für leno; die Skills, die leno aufrufen, verweisen darauf",
            "status": "done",
            "line": 53
          },
          {
            "id": "T11",
            "title": "leno-setup nennt keine eigenen Aufrufe mehr (leno_check.py) und verweist auf leno-cli – zusammen mit I-0001 T7",
            "status": "done",
            "line": 57
          }
        ]
      },
      {
        "type": "intent",
        "id": "I-0005",
        "title": "Startseite der Projektübersicht",
        "path": "docs/intents/I-0005-overview-start.md",
        "line": 1,
        "status": "done",
        "kind": "feature",
        "feature": "F-0008",
        "tasks": [
          {
            "id": "T1",
            "title": "Konzepte für smr, Mod und VS-Code-Ansicht angelegt (Vision, Mission, Problem, Ziel, Strategie knapp)",
            "status": "done",
            "line": 9
          },
          {
            "id": "T2",
            "title": "Objekttyp Konzept vollständig, mit Titelregel, Ordnertiefe und Idee",
            "status": "done",
            "line": 14
          },
          {
            "id": "T3",
            "title": "leno overview --json liefert Kennzahlen und Konzepte in einem Aufruf",
            "status": "done",
            "line": 19
          },
          {
            "id": "T4",
            "title": "Startseite im Mod mit Kennzahlen und auf- und zuklappbaren Konzepten",
            "status": "done",
            "line": 24
          },
          {
            "id": "T5",
            "title": "Startseite in der Beschreibung von smr erklärt",
            "status": "done",
            "line": 29
          }
        ]
      },
      {
        "type": "intent",
        "id": "I-0006",
        "title": "Arbeit und Fortschritt",
        "path": "docs/intents/I-0006-work-progress.md",
        "line": 1,
        "status": "done",
        "kind": "feature",
        "feature": "F-0009",
        "tasks": [
          {
            "id": "T1",
            "title": "Fortschritt je Feature aus den abgedeckten Akzeptanzkriterien",
            "status": "done",
            "line": 9
          },
          {
            "id": "T2",
            "title": "Liste „Zu erledigen“ aus Entscheidungen, Tasks, Vorschlägen und Prüfmeldungen",
            "status": "done",
            "line": 14
          },
          {
            "id": "T3",
            "title": "leno adr accept ändert nur die Statuszeile und prüft danach",
            "status": "done",
            "line": 19
          },
          {
            "id": "T4",
            "title": "Reiter „Arbeit“ im Mod mit Kette, Klick, annehmen und bearbeiten",
            "status": "done",
            "line": 24
          },
          {
            "id": "T5",
            "title": "Reiter „Arbeit“ in der Beschreibung von smr erklärt",
            "status": "done",
            "line": 29
          }
        ]
      },
      {
        "type": "intent",
        "id": "I-0007",
        "title": "Architektur in zwei Ebenen",
        "path": "docs/intents/I-0007-architecture-view.md",
        "line": 1,
        "status": "done",
        "kind": "feature",
        "feature": "F-0001",
        "tasks": [
          {
            "id": "T1",
            "title": "Objekttyp Komponente mit Art, Kindern und Beziehungen aus Manifesten und uses",
            "status": "done",
            "line": 9
          },
          {
            "id": "T2",
            "title": "Reiter „Architektur“ im Mod mit zwei Ebenen, nach Art gruppiert, öffnen und zurück",
            "status": "done",
            "line": 14
          },
          {
            "id": "T3",
            "title": "kind und uses im Konzeptkopf und der Reiter beschrieben",
            "status": "done",
            "line": 19
          },
          {
            "id": "T4",
            "title": "In diesem Repo „Clients (Mod, VS-Code-Ansicht) → CLI (Befehle)“; braucht die Client-Konzepte mit uses aus I-0005 T1",
            "status": "done",
            "line": 23
          }
        ]
      },
      {
        "type": "intent",
        "id": "I-0008",
        "title": "Geänderte Dateien live",
        "path": "docs/intents/I-0008-files-view.md",
        "line": 1,
        "status": "done",
        "kind": "feature",
        "feature": "F-0003",
        "tasks": [
          {
            "id": "T1",
            "title": "leno files --json liefert die geänderten Dateien aus git status",
            "status": "done",
            "line": 9
          },
          {
            "id": "T2",
            "title": "Reiter „Dateien“ im Mod mit Zeichen, Aufleuchten und Klick",
            "status": "done",
            "line": 14
          },
          {
            "id": "T3",
            "title": "Liste lädt nach Datei-Schreiben und nach jeder Antwort neu",
            "status": "done",
            "line": 19
          },
          {
            "id": "T4",
            "title": "Reiter „Dateien“ in der Beschreibung von smr erklärt",
            "status": "done",
            "line": 24
          }
        ]
      },
      {
        "type": "intent",
        "id": "I-0009",
        "title": "Worktrees im Blick",
        "path": "docs/intents/I-0009-worktrees-view.md",
        "line": 1,
        "status": "done",
        "kind": "feature",
        "feature": "F-0010",
        "tasks": [
          {
            "id": "T1",
            "title": "leno worktrees --json mit Branch, Abstand zur Basis, offenen Dateien, letztem Commit und Zustand",
            "status": "done",
            "line": 9
          },
          {
            "id": "T2",
            "title": "Reiter „Worktrees“ im Mod und Kennzahl aktiver Worktrees",
            "status": "done",
            "line": 14
          },
          {
            "id": "T3",
            "title": "Reiter „Worktrees“ in der Beschreibung von smr erklärt",
            "status": "done",
            "line": 19
          }
        ]
      },
      {
        "type": "intent",
        "id": "I-0010",
        "title": "Mehrere Repos in einem Arbeitsordner",
        "path": "docs/intents/I-0010-multi-repo.md",
        "line": 1,
        "status": "done",
        "kind": "feature",
        "feature": "F-0006",
        "tasks": [
          {
            "id": "T1",
            "title": "leno overview --workspace liefert die Übersicht je Repo und als Summe",
            "status": "done",
            "line": 9
          },
          {
            "id": "T2",
            "title": "Auswahl der Repos oben rechts im Mod, gilt für alle Reiter",
            "status": "done",
            "line": 14
          },
          {
            "id": "T3",
            "title": "Arbeit mit mehreren Repos in der Beschreibung von smr erklärt",
            "status": "done",
            "line": 19
          }
        ]
      },
      {
        "type": "intent",
        "id": "I-0011",
        "title": "Feature-IDs und verschachtelte Übersicht",
        "path": "docs/intents/I-0011-feature-ids.md",
        "line": 1,
        "status": "done",
        "kind": "feature",
        "feature": "F-0012",
        "tasks": [
          {
            "id": "T1",
            "title": "Planung angelegt – Features und Intents I-0011 bis I-0014 aus den gesammelten Ideen, Lücken der Abschlussprüfung als Tasks, Status der Intents I-0002 bis I-0010 aufgeräumt",
            "status": "done",
            "line": 9
          },
          {
            "id": "T2",
            "title": "Objekttyp Feature liest und prüft die Kennung (fehlend, doppelt, falsche Form, Datei und Kopf ungleich); Intents nennen ihr Feature mit Kennung; Vertrag leno.objects/2 mit id = Kennung und neuem Feld slug in smr/contract/README.md",
            "status": "done",
            "line": 21
          },
          {
            "id": "T3",
            "title": "leno new feature vergibt die nächste freie Kennung über alle Branches, gelöschte Kennungen nicht neu; Vorlage mit Kopf per go:embed",
            "status": "done",
            "line": 26
          },
          {
            "id": "T4",
            "title": "leno migrate feature-ids zeigt zuerst, was es ändert, und stellt nach Bestätigung um",
            "status": "done",
            "line": 31
          },
          {
            "id": "T5",
            "title": "covers nennt Kriterien anderer Features mit Kennung (F-xxxx/AC-yy)",
            "status": "done",
            "line": 36
          },
          {
            "id": "T6",
            "title": "Dieses Repo mit leno migrate feature-ids umgestellt; Golden-Ausgaben und Kopien im Mod neu, Mod liest leno.objects/2 und zeigt die Kennung vor dem Titel",
            "status": "done",
            "line": 41
          },
          {
            "id": "T7",
            "title": "Skills leno-core-function, leno-intent, leno-cli und add-object-type beschreiben die Kennung, je nur ihren Teil",
            "status": "done",
            "line": 46
          },
          {
            "id": "T8",
            "title": "Reiter „Arbeit“ als Baum Feature → Intent → Task mit Entscheidungen, „ohne Feature“, Zeichen links und sauberem Umbruch (nested-overview AC-01 bis AC-05, AC-08)",
            "status": "done",
            "line": 55
          },
          {
            "id": "T9",
            "title": "Mod findet leno auch in ~/go/bin und trennt die Hinweise „nicht im PATH“, „nicht installiert“ und „zu alt“ (nested-overview AC-06, AC-07)",
            "status": "done",
            "line": 60
          },
          {
            "id": "T10",
            "title": "Startseite zeigt die Kennzahlen erledigte Akzeptanzkriterien und geänderte Dateien (Lücke zu overview-start AC-01; nach T5 mit covers F-xxxx/AC-01 von overview-start)",
            "status": "done",
            "line": 65
          },
          {
            "id": "T11",
            "title": "AGENTS.md nennt in der Zeile zu smr alle Verträge, auch leno.workspace/1 und leno.worktrees/1",
            "status": "done",
            "line": 70
          },
          {
            "id": "T12",
            "title": "Kennung, Baum und Suche nach leno in der Beschreibung von smr und der CLI erklärt",
            "status": "done",
            "line": 74
          }
        ]
      },
      {
        "type": "intent",
        "id": "I-0012",
        "title": "Changelog im Mod",
        "path": "docs/intents/I-0012-changelog-view.md",
        "line": 1,
        "status": "done",
        "kind": "feature",
        "feature": "F-0011",
        "tasks": [
          {
            "id": "T1",
            "title": "Objekttyp Changelog-Eintrag aus CHANGELOG.md und die Commits seit dem letzten Eintrag je Intent",
            "status": "done",
            "line": 9
          },
          {
            "id": "T2",
            "title": "leno changelog mit lesbarer Ausgabe und --json nach Vertrag leno.changelog/1",
            "status": "done",
            "line": 14
          },
          {
            "id": "T3",
            "title": "Reiter „Changelog“ im Mod mit Einträgen, offenen Gruppen und Klick ins Eingabefeld",
            "status": "done",
            "line": 19
          },
          {
            "id": "T4",
            "title": "Reiter und Befehl in der Beschreibung von smr und im Skill leno-cli erklärt",
            "status": "done",
            "line": 24
          },
          {
            "id": "T5",
            "title": "Test belegt, dass die Pflicht changelog dem Ort aus changelog in leno.yaml folgt (schon umgesetzt); leno-intent beschreibt die Datei aus changelog, Standard CHANGELOG.md",
            "status": "done",
            "line": 28
          }
        ]
      },
      {
        "type": "intent",
        "id": "I-0013",
        "title": "Workflow-Builder",
        "path": "docs/intents/I-0013-workflow-builder.md",
        "line": 1,
        "status": "done",
        "kind": "feature",
        "feature": "F-0015",
        "tasks": [
          {
            "id": "T1",
            "title": "Entscheidung zu Format und Ort der Ablauf-Vorlagen festgehalten",
            "status": "done",
            "line": 9
          },
          {
            "id": "T2",
            "title": "Abläufe aus dem Leno Guide und docs/workflows laden, repo-eigene ersetzen den Standard; leno workflows --json",
            "status": "done",
            "line": 13
          },
          {
            "id": "T3",
            "title": "leno workflow render mit Feldern, Abschluss-Standard, Regel für den Entwicklungs-Branch und Leitplanken",
            "status": "done",
            "line": 18
          },
          {
            "id": "T4",
            "title": "leno skills --json listet die Skills aus Plugins und .agents/skills",
            "status": "done",
            "line": 23
          },
          {
            "id": "T5",
            "title": "Start-Abläufe als Standard im Leno Guide geschrieben",
            "status": "done",
            "line": 28
          },
          {
            "id": "T6",
            "title": "Reiter „Abläufe“ im Mod mit Schritten, Kontext mit Vorauswahl, Vorschau und „ins Eingabefeld“",
            "status": "done",
            "line": 33
          },
          {
            "id": "T7",
            "title": "Befehle im Skill leno-cli und der Reiter in der Beschreibung von smr erklärt",
            "status": "done",
            "line": 38
          }
        ]
      },
      {
        "type": "intent",
        "id": "I-0014",
        "title": "Eingang für Ideen und Feedback",
        "path": "docs/intents/I-0014-inbox.md",
        "line": 1,
        "status": "done",
        "kind": "feature",
        "feature": "F-0013",
        "tasks": [
          {
            "id": "T1",
            "title": "Objekttyp Eingangseintrag mit Kennung N-xxxx, leno note add und Prüfung",
            "status": "done",
            "line": 9
          },
          {
            "id": "T2",
            "title": "Feedback zum Plugin landet ohne Commit im Eingang des Marketplace-Repos, ohne lokalen Klon unter ~/.leno/inbox; Bezug und Text ohne Inhalte des Ausgangsrepos",
            "status": "done",
            "line": 14
          },
          {
            "id": "T3",
            "title": "Skill leno-guide weist den Agenten an, Behinderungen durch Skill oder leno selbst zu erfassen, Feedback zum Plugin ohne Projektinhalte",
            "status": "done",
            "line": 19
          },
          {
            "id": "T4",
            "title": "Kennzahl „Eingang n neu“ auf der Startseite und Reiter „Eingang“ im Mod",
            "status": "done",
            "line": 24
          },
          {
            "id": "T5",
            "title": "Ablauf „Eingang abarbeiten“ im Workflow-Builder mit Statuswechsel im selben Commit und Push nur mit Remote und Zustimmung",
            "status": "done",
            "line": 29
          },
          {
            "id": "T6",
            "title": "Befehl im Skill leno-cli und Reiter in der Beschreibung von smr erklärt",
            "status": "done",
            "line": 34
          }
        ]
      },
      {
        "type": "intent",
        "id": "I-0015",
        "title": "Arbeit als Baum je Feature",
        "path": "docs/intents/I-0015-feature-tree.md",
        "line": 1,
        "status": "done",
        "kind": "feature",
        "feature": "F-0016",
        "tasks": [
          {
            "id": "T1",
            "title": "Planung angelegt – Feature F-0016 und Intent I-0015 aus Leons Ideen (docs/ideas.md), Lücke „annehmen auf main“ als Kriterium, Verweise in work-progress und nested-overview",
            "status": "done",
            "line": 9
          },
          {
            "id": "T2",
            "title": "leno show <kennung> [--json] liefert Details zu Entscheidung, Intent und Feature; Vertrag leno.show/1 in smr/contract/README.md",
            "status": "done",
            "line": 16
          },
          {
            "id": "T3",
            "title": "leno adr accept nennt nach dem Annehmen den nächsten Schritt (Branch mit aktivem Intent oder Basis), im Text und mit --json im Feld next; committet nie selbst",
            "status": "done",
            "line": 21
          },
          {
            "id": "T4",
            "title": "Reiter „Arbeit“ als Baum je Feature mit den Gruppen Kriterien, Fragen und Entscheidungen, Tasks; „ohne Feature“, Gruppe Prüfmeldungen, Liste „Zu erledigen“ entfällt, Erledigtes ausgegraut; Tests aus der echten Ausgabe von leno",
            "status": "done",
            "line": 26
          },
          {
            "id": "T5",
            "title": "Filter „Offen“/„Alle“ mit der Taste f, Anzeige des geltenden Filters",
            "status": "done",
            "line": 31
          },
          {
            "id": "T6",
            "title": "Details per Klick aus leno show mit den Knöpfen [annehmen], [bearbeiten] und [@ in den Chat]; der Verweis kommt nur noch über den Knopf",
            "status": "done",
            "line": 36
          },
          {
            "id": "T7",
            "title": "Mod zeigt nach dem Annehmen den nächsten Schritt aus leno und den Knopf [Commit-Anweisung in den Chat]",
            "status": "done",
            "line": 41
          },
          {
            "id": "T8",
            "title": "leno show, nächster Schritt nach dem Annehmen und der neue Reiter „Arbeit“ in den Beschreibungen erklärt",
            "status": "done",
            "line": 46
          }
        ]
      },
      {
        "type": "intent",
        "id": "I-0016",
        "title": "Installation über leno",
        "path": "docs/intents/I-0016-installation.md",
        "line": 1,
        "status": "done",
        "kind": "feature",
        "feature": "F-0004",
        "tasks": [
          {
            "id": "T1",
            "title": "Planung – Intent mit Tasks, offene Fachfragen im Feature F-0004 nach Erprobung von claude und codex beantwortet bzw. als Vorschlag festgehalten",
            "status": "done",
            "line": 9
          },
          {
            "id": "T2",
            "title": "leno doctor zeigt je Client, ob er da ist, woher der Marketplace kommt und welche Plugins in welcher Version installiert bzw. verfügbar sind; mit --json",
            "status": "done",
            "line": 13
          },
          {
            "id": "T3",
            "title": "leno install zeigt ohne --yes nur, was es tun würde; mit --yes richtet es Marketplace und Plugins in Claude Code und Codex ein, bringt sie auf den aktuellen Stand, ändert bei aktuellem Stand nichts und überspringt fehlende Clients, Mods bei Codex und Clients ohne Schreibrechte mit Meldung",
            "status": "done",
            "line": 18
          },
          {
            "id": "T4",
            "title": "leno uninstall entfernt Plugins und Marketplace aus allen Clients, ebenfalls erst mit --yes",
            "status": "done",
            "line": 23
          },
          {
            "id": "T5",
            "title": "Befehle im Skill leno-cli und in cli/README beschrieben",
            "status": "done",
            "line": 28
          }
        ]
      },
      {
        "type": "intent",
        "id": "I-0017",
        "title": "Nacharbeiten an der Commit-Prüfung und am Eingang",
        "path": "docs/intents/I-0017-followups.md",
        "line": 1,
        "status": "done",
        "kind": "feature",
        "feature": "F-0005",
        "tasks": [
          {
            "id": "T1",
            "title": "Planung – Intent I-0017, Kriterien in F-0005 (AC-12 bis AC-14), F-0013 (AC-12, AC-13) und F-0016 (AC-15)",
            "status": "done",
            "line": 9
          },
          {
            "id": "T2",
            "title": "leno note add nennt nach dem Erfassen den nächsten Schritt nach der Regel von adr accept (gemeinsamer Code); leno note next --json für alle noch nicht committeten Einträge",
            "status": "done",
            "line": 16
          },
          {
            "id": "T3",
            "title": "Reiter „Eingang“ zeigt den nächsten Schritt aus leno note next und den Knopf [Commit-Anweisung in den Chat]",
            "status": "done",
            "line": 21
          },
          {
            "id": "T4",
            "title": "Nacharbeit an erledigten Intents – Ablehnung nennt den Folge-Intent, leno intent new --followup, Regel im Skill leno-intent",
            "status": "done",
            "line": 26
          },
          {
            "id": "T5",
            "title": "L3 prüft bei git commit --amend den ganzen Commit (N-0003), Eingangseintrag erledigt",
            "status": "done",
            "line": 31
          },
          {
            "id": "T6",
            "title": "Testdaten des Mods aus leno show ohne Branch-Liste, unabhängig von lokalen Branches",
            "status": "done",
            "line": 36
          },
          {
            "id": "T7",
            "title": "Befehle und Verhalten in leno-cli, cli/README, smr/README beschrieben; Changelog; Eingang gesichtet",
            "status": "done",
            "line": 41
          },
          {
            "id": "T8",
            "title": "Review-Befunde – Links im Plugin, Version, Amend ohne /proc (Vorschlag A), letzte Amend-Angabe, Regel nur im Skill, Ablauf- und Stub-Tests, Commit-Anweisung mit Repo im Arbeitsordner",
            "status": "done",
            "line": 47
          }
        ]
      },
      {
        "type": "intent",
        "id": "I-0018",
        "title": "Einstieg für Fremde und Zeitgrenze für hängende Clients",
        "path": "docs/intents/I-0018-onboarding.md",
        "line": 1,
        "status": "done",
        "kind": "feature",
        "feature": "F-0004",
        "tasks": [
          {
            "id": "T1",
            "title": "Planung – Intent I-0018, Kriterien AC-08 (Einstieg für Fremde) und AC-09 (hängender Client) mit Grenzfall in F-0004",
            "status": "done",
            "line": 9
          },
          {
            "id": "T2",
            "title": "Jeder Aufruf eines Clients hat eine Zeitgrenze (20 s, LENO_CLIENT_TIMEOUT) und leere Eingabe; antwortet der Client nicht, meldet leno den Aufruf und die Befehle von Hand (manual in leno.install/1), die übrigen Clients laufen weiter",
            "status": "done",
            "line": 13
          },
          {
            "id": "T3",
            "title": "README im Stamm für jemanden, der das Repo zum ersten Mal sieht; AGENTS.md nennt es, leno-guide/README und cli/README verweisen dorthin statt die Installation zu wiederholen",
            "status": "done",
            "line": 18
          }
        ]
      },
      {
        "type": "note",
        "id": "N-0001",
        "title": "Den Ort des Marketplace-Repos für Feedback zum Plugin aus der Installation lese…",
        "path": "docs/inbox/N-0001-den-ort-des-marketplace-repos-fuer.md",
        "line": 10,
        "status": "neu",
        "kind": "idee",
        "from": "mensch",
        "about": "F-0004",
        "date": "2026-12-10",
        "text": "Den Ort des Marketplace-Repos für Feedback zum Plugin aus der Installation lesen, statt ihn mit marketplace: in ~/.leno/config.yaml einzutragen.",
        "result": ""
      },
      {
        "type": "note",
        "id": "N-0002",
        "title": "Einträge, die ohne lokalen Klon unter ~/.leno/inbox/ gelandet sind, beim Abarbe…",
        "path": "docs/inbox/N-0002-eintraege-die-ohne-lokalen-klon-unter.md",
        "line": 10,
        "status": "erledigt",
        "kind": "idee",
        "from": "mensch",
        "about": "F-0013",
        "date": "2026-12-10",
        "text": "Einträge, die ohne lokalen Klon unter ~/.leno/inbox/ gelandet sind, beim Abarbeiten ins Marketplace-Repo übernehmen.",
        "result": "fix: Review zu I-0014 – Eingang abgesichert, Kennzahl einheitlich, Ablauf präzisiert"
      },
      {
        "type": "note",
        "id": "N-0003",
        "title": "Beim Ergänzen einer Task-Zeile mit git commit --amend meldet L3 „keine Testdate…",
        "path": "docs/inbox/N-0003-beim-ergaenzen-einer-task-zeile-mit-git.md",
        "line": 10,
        "status": "erledigt",
        "kind": "feedback",
        "from": "agent",
        "about": "leno check commit-msg",
        "date": "2026-12-10",
        "text": "Beim Ergänzen einer Task-Zeile mit git commit --amend meldet L3 „keine Testdatei geändert“, obwohl der geänderte Commit Tests enthält; geprüft wird offenbar nur, was gerade neu gestaged ist. Ausweg war ein eigener Commit.",
        "result": "fix: L3 prüft bei git commit --amend den ganzen Commit (N-0003), I-0017/T5"
      },
      {
        "type": "note",
        "id": "N-0004",
        "title": "Prüfen, ob Codex die Hooks des Plugins leno-guide lädt: Laut Doku liest Codex d…",
        "path": "docs/inbox/N-0004-pruefen-ob-codex-die-hooks-des-plugins.md",
        "line": 10,
        "status": "neu",
        "kind": "idee",
        "from": "mensch",
        "about": "I-0001",
        "date": "2026-12-10",
        "text": "Prüfen, ob Codex die Hooks des Plugins leno-guide lädt: Laut Doku liest Codex dieselbe hooks/hooks.json, nachdem sie unter /hooks bestätigt wurde. Erwartet: Sitzungshinweis läuft; die Sperre vor dem Schreiben bleibt vermutlich stumm, weil apply_patch keinen file_path liefert und der Matcher nur Edit, Write, MultiEdit und NotebookEdit kennt. Ergebnis in F-0005 (offene Fachfragen) und im README des Plugins festhalten.",
        "result": ""
      },
      {
        "type": "note",
        "id": "N-0005",
        "title": "leno intent new --followup … in einem Worktree zählt die eigene Branch-ID als v…",
        "path": "docs/inbox/N-0005-leno-intent-new-followup-in-einem.md",
        "line": 10,
        "status": "neu",
        "kind": "fehler",
        "from": "agent",
        "about": "F-0005",
        "date": "2026-12-10",
        "text": "leno intent new --followup … in einem Worktree zählt die eigene Branch-ID als vergeben und vergibt die nächste: Der Branch des Worktrees, in dem der Befehl läuft, sollte nicht als fremde Vergabe gelten.",
        "result": ""
      },
      {
        "type": "note",
        "id": "N-0006",
        "title": "leno check range ohne --branch überspringt alle Commits, obwohl ein Branch ausg…",
        "path": "docs/inbox/N-0006-leno-check-range-ohne-branch.md",
        "line": 10,
        "status": "neu",
        "kind": "fehler",
        "from": "agent",
        "about": "F-0005",
        "date": "2026-12-10",
        "text": "leno check range ohne --branch überspringt alle Commits, obwohl ein Branch ausgecheckt ist: Ohne CI-Umgebung sollte es den ausgecheckten Branch nehmen statt nichts zu prüfen.",
        "result": ""
      }
    ],
    "relations": [
      {
        "kind": "references",
        "from": "adr:ADR-0001",
        "to": "adr:ADR-0002"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0001",
        "to": "concept:cli"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0001",
        "to": "feature:F-0004"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0002",
        "to": "adr:ADR-0001"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0002",
        "to": "adr:ADR-0004"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0002",
        "to": "adr:ADR-0005"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0002",
        "to": "feature:F-0004"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0003",
        "to": "concept:."
      },
      {
        "kind": "references",
        "from": "adr:ADR-0003",
        "to": "concept:cli"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0004",
        "to": "adr:ADR-0001"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0004",
        "to": "adr:ADR-0002"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0004",
        "to": "adr:ADR-0005"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0004",
        "to": "concept:cli"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0004",
        "to": "feature:F-0004"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0004",
        "to": "feature:F-0005"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0004",
        "to": "intent:I-0001"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0005",
        "to": "adr:ADR-0004"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0005",
        "to": "concept:cli"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0005",
        "to": "feature:F-0007"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0005",
        "to": "intent:I-0004"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0006",
        "to": "concept:."
      },
      {
        "kind": "references",
        "from": "adr:ADR-0006",
        "to": "feature:F-0001"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0006",
        "to": "intent:I-0007"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0007",
        "to": "adr:ADR-0005"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0007",
        "to": "feature:F-0015"
      },
      {
        "kind": "references",
        "from": "adr:ADR-0007",
        "to": "intent:I-0013"
      },
      {
        "kind": "references",
        "from": "changelog:2026-12-10",
        "to": "intent:I-0001"
      },
      {
        "kind": "references",
        "from": "changelog:2026-12-10",
        "to": "intent:I-0002"
      },
      {
        "kind": "references",
        "from": "changelog:2026-12-10",
        "to": "intent:I-0003"
      },
      {
        "kind": "references",
        "from": "changelog:2026-12-10",
        "to": "intent:I-0004"
      },
      {
        "kind": "references",
        "from": "changelog:2026-12-10",
        "to": "intent:I-0005"
      },
      {
        "kind": "references",
        "from": "changelog:2026-12-10",
        "to": "intent:I-0006"
      },
      {
        "kind": "references",
        "from": "changelog:2026-12-10",
        "to": "intent:I-0007"
      },
      {
        "kind": "references",
        "from": "changelog:2026-12-10",
        "to": "intent:I-0008"
      },
      {
        "kind": "references",
        "from": "changelog:2026-12-10",
        "to": "intent:I-0009"
      },
      {
        "kind": "references",
        "from": "changelog:2026-12-10",
        "to": "intent:I-0010"
      },
      {
        "kind": "references",
        "from": "changelog:2026-12-10",
        "to": "intent:I-0011"
      },
      {
        "kind": "references",
        "from": "changelog:2026-12-10",
        "to": "intent:I-0012"
      },
      {
        "kind": "references",
        "from": "changelog:2026-12-10",
        "to": "intent:I-0013"
      },
      {
        "kind": "references",
        "from": "changelog:2026-12-10",
        "to": "intent:I-0014"
      },
      {
        "kind": "references",
        "from": "changelog:2026-12-10",
        "to": "intent:I-0015"
      },
      {
        "kind": "references",
        "from": "changelog:2026-12-10",
        "to": "intent:I-0016"
      },
      {
        "kind": "references",
        "from": "changelog:2026-12-10",
        "to": "intent:I-0017"
      },
      {
        "kind": "references",
        "from": "changelog:2026-12-10",
        "to": "intent:I-0018"
      },
      {
        "kind": "uses",
        "from": "component:smr/claude-mod",
        "to": "component:cli"
      },
      {
        "kind": "uses",
        "from": "component:smr/vscode",
        "to": "component:cli"
      },
      {
        "kind": "references",
        "from": "concept:cli",
        "to": "concept:."
      },
      {
        "kind": "references",
        "from": "concept:smr",
        "to": "concept:."
      },
      {
        "kind": "references",
        "from": "concept:smr/claude-mod",
        "to": "concept:smr"
      },
      {
        "kind": "references",
        "from": "concept:smr/vscode",
        "to": "concept:smr"
      },
      {
        "kind": "references",
        "from": "feature:F-0001",
        "to": "adr:ADR-0006"
      },
      {
        "kind": "references",
        "from": "feature:F-0001",
        "to": "concept:."
      },
      {
        "kind": "references",
        "from": "feature:F-0001",
        "to": "feature:F-0007"
      },
      {
        "kind": "references",
        "from": "feature:F-0001",
        "to": "feature:F-0008"
      },
      {
        "kind": "references",
        "from": "feature:F-0001",
        "to": "intent:I-0005"
      },
      {
        "kind": "references",
        "from": "feature:F-0001",
        "to": "intent:I-0007"
      },
      {
        "kind": "references",
        "from": "feature:F-0002",
        "to": "concept:."
      },
      {
        "kind": "references",
        "from": "feature:F-0002",
        "to": "concept:cli"
      },
      {
        "kind": "references",
        "from": "feature:F-0002",
        "to": "feature:F-0005"
      },
      {
        "kind": "references",
        "from": "feature:F-0002",
        "to": "intent:I-0003"
      },
      {
        "kind": "references",
        "from": "feature:F-0003",
        "to": "concept:."
      },
      {
        "kind": "references",
        "from": "feature:F-0003",
        "to": "feature:F-0007"
      },
      {
        "kind": "references",
        "from": "feature:F-0003",
        "to": "intent:I-0008"
      },
      {
        "kind": "references",
        "from": "feature:F-0004",
        "to": "adr:ADR-0001"
      },
      {
        "kind": "references",
        "from": "feature:F-0004",
        "to": "adr:ADR-0002"
      },
      {
        "kind": "references",
        "from": "feature:F-0004",
        "to": "adr:ADR-0006"
      },
      {
        "kind": "references",
        "from": "feature:F-0004",
        "to": "concept:cli"
      },
      {
        "kind": "references",
        "from": "feature:F-0005",
        "to": "adr:ADR-0001"
      },
      {
        "kind": "references",
        "from": "feature:F-0005",
        "to": "adr:ADR-0004"
      },
      {
        "kind": "references",
        "from": "feature:F-0005",
        "to": "concept:cli"
      },
      {
        "kind": "references",
        "from": "feature:F-0005",
        "to": "feature:F-0004"
      },
      {
        "kind": "references",
        "from": "feature:F-0005",
        "to": "feature:F-0007"
      },
      {
        "kind": "references",
        "from": "feature:F-0005",
        "to": "feature:F-0009"
      },
      {
        "kind": "references",
        "from": "feature:F-0005",
        "to": "intent:I-0001"
      },
      {
        "kind": "references",
        "from": "feature:F-0006",
        "to": "concept:."
      },
      {
        "kind": "references",
        "from": "feature:F-0006",
        "to": "feature:F-0001"
      },
      {
        "kind": "references",
        "from": "feature:F-0006",
        "to": "feature:F-0003"
      },
      {
        "kind": "references",
        "from": "feature:F-0006",
        "to": "feature:F-0008"
      },
      {
        "kind": "references",
        "from": "feature:F-0006",
        "to": "feature:F-0009"
      },
      {
        "kind": "references",
        "from": "feature:F-0006",
        "to": "feature:F-0010"
      },
      {
        "kind": "references",
        "from": "feature:F-0006",
        "to": "intent:I-0010"
      },
      {
        "kind": "references",
        "from": "feature:F-0007",
        "to": "adr:ADR-0003"
      },
      {
        "kind": "references",
        "from": "feature:F-0007",
        "to": "adr:ADR-0004"
      },
      {
        "kind": "references",
        "from": "feature:F-0007",
        "to": "adr:ADR-0005"
      },
      {
        "kind": "references",
        "from": "feature:F-0007",
        "to": "concept:."
      },
      {
        "kind": "references",
        "from": "feature:F-0007",
        "to": "concept:cli"
      },
      {
        "kind": "references",
        "from": "feature:F-0007",
        "to": "feature:F-0001"
      },
      {
        "kind": "references",
        "from": "feature:F-0007",
        "to": "feature:F-0003"
      },
      {
        "kind": "references",
        "from": "feature:F-0007",
        "to": "feature:F-0004"
      },
      {
        "kind": "references",
        "from": "feature:F-0007",
        "to": "feature:F-0005"
      },
      {
        "kind": "references",
        "from": "feature:F-0007",
        "to": "feature:F-0006"
      },
      {
        "kind": "references",
        "from": "feature:F-0007",
        "to": "feature:F-0008"
      },
      {
        "kind": "references",
        "from": "feature:F-0007",
        "to": "feature:F-0009"
      },
      {
        "kind": "references",
        "from": "feature:F-0007",
        "to": "feature:F-0010"
      },
      {
        "kind": "references",
        "from": "feature:F-0007",
        "to": "intent:I-0001"
      },
      {
        "kind": "references",
        "from": "feature:F-0007",
        "to": "intent:I-0002"
      },
      {
        "kind": "references",
        "from": "feature:F-0007",
        "to": "intent:I-0004"
      },
      {
        "kind": "references",
        "from": "feature:F-0007",
        "to": "intent:I-0005"
      },
      {
        "kind": "references",
        "from": "feature:F-0008",
        "to": "adr:ADR-0003"
      },
      {
        "kind": "references",
        "from": "feature:F-0008",
        "to": "concept:."
      },
      {
        "kind": "references",
        "from": "feature:F-0008",
        "to": "feature:F-0001"
      },
      {
        "kind": "references",
        "from": "feature:F-0008",
        "to": "feature:F-0003"
      },
      {
        "kind": "references",
        "from": "feature:F-0008",
        "to": "feature:F-0007"
      },
      {
        "kind": "references",
        "from": "feature:F-0008",
        "to": "feature:F-0009"
      },
      {
        "kind": "references",
        "from": "feature:F-0008",
        "to": "feature:F-0010"
      },
      {
        "kind": "references",
        "from": "feature:F-0008",
        "to": "intent:I-0005"
      },
      {
        "kind": "references",
        "from": "feature:F-0009",
        "to": "concept:."
      },
      {
        "kind": "references",
        "from": "feature:F-0009",
        "to": "feature:F-0005"
      },
      {
        "kind": "references",
        "from": "feature:F-0009",
        "to": "feature:F-0007"
      },
      {
        "kind": "references",
        "from": "feature:F-0009",
        "to": "feature:F-0016"
      },
      {
        "kind": "references",
        "from": "feature:F-0009",
        "to": "intent:I-0001"
      },
      {
        "kind": "references",
        "from": "feature:F-0009",
        "to": "intent:I-0006"
      },
      {
        "kind": "references",
        "from": "feature:F-0010",
        "to": "concept:."
      },
      {
        "kind": "references",
        "from": "feature:F-0010",
        "to": "feature:F-0007"
      },
      {
        "kind": "references",
        "from": "feature:F-0010",
        "to": "feature:F-0008"
      },
      {
        "kind": "references",
        "from": "feature:F-0010",
        "to": "intent:I-0009"
      },
      {
        "kind": "references",
        "from": "feature:F-0011",
        "to": "concept:."
      },
      {
        "kind": "references",
        "from": "feature:F-0011",
        "to": "feature:F-0006"
      },
      {
        "kind": "references",
        "from": "feature:F-0011",
        "to": "feature:F-0007"
      },
      {
        "kind": "references",
        "from": "feature:F-0011",
        "to": "feature:F-0015"
      },
      {
        "kind": "references",
        "from": "feature:F-0011",
        "to": "intent:I-0012"
      },
      {
        "kind": "references",
        "from": "feature:F-0012",
        "to": "adr:ADR-0005"
      },
      {
        "kind": "references",
        "from": "feature:F-0012",
        "to": "concept:."
      },
      {
        "kind": "references",
        "from": "feature:F-0012",
        "to": "feature:F-0005"
      },
      {
        "kind": "references",
        "from": "feature:F-0012",
        "to": "feature:F-0007"
      },
      {
        "kind": "references",
        "from": "feature:F-0012",
        "to": "feature:F-0013"
      },
      {
        "kind": "references",
        "from": "feature:F-0012",
        "to": "feature:F-0014"
      },
      {
        "kind": "references",
        "from": "feature:F-0012",
        "to": "intent:I-0011"
      },
      {
        "kind": "references",
        "from": "feature:F-0013",
        "to": "concept:."
      },
      {
        "kind": "references",
        "from": "feature:F-0013",
        "to": "feature:F-0004"
      },
      {
        "kind": "references",
        "from": "feature:F-0013",
        "to": "feature:F-0006"
      },
      {
        "kind": "references",
        "from": "feature:F-0013",
        "to": "feature:F-0007"
      },
      {
        "kind": "references",
        "from": "feature:F-0013",
        "to": "feature:F-0012"
      },
      {
        "kind": "references",
        "from": "feature:F-0013",
        "to": "feature:F-0015"
      },
      {
        "kind": "references",
        "from": "feature:F-0013",
        "to": "feature:F-0016"
      },
      {
        "kind": "references",
        "from": "feature:F-0013",
        "to": "intent:I-0014"
      },
      {
        "kind": "references",
        "from": "feature:F-0013",
        "to": "note:N-0001"
      },
      {
        "kind": "references",
        "from": "feature:F-0014",
        "to": "concept:."
      },
      {
        "kind": "references",
        "from": "feature:F-0014",
        "to": "feature:F-0006"
      },
      {
        "kind": "references",
        "from": "feature:F-0014",
        "to": "feature:F-0009"
      },
      {
        "kind": "references",
        "from": "feature:F-0014",
        "to": "feature:F-0012"
      },
      {
        "kind": "references",
        "from": "feature:F-0014",
        "to": "feature:F-0016"
      },
      {
        "kind": "references",
        "from": "feature:F-0014",
        "to": "intent:I-0005"
      },
      {
        "kind": "references",
        "from": "feature:F-0014",
        "to": "intent:I-0011"
      },
      {
        "kind": "references",
        "from": "feature:F-0015",
        "to": "adr:ADR-0005"
      },
      {
        "kind": "references",
        "from": "feature:F-0015",
        "to": "adr:ADR-0007"
      },
      {
        "kind": "references",
        "from": "feature:F-0015",
        "to": "concept:."
      },
      {
        "kind": "references",
        "from": "feature:F-0015",
        "to": "feature:F-0004"
      },
      {
        "kind": "references",
        "from": "feature:F-0015",
        "to": "feature:F-0006"
      },
      {
        "kind": "references",
        "from": "feature:F-0015",
        "to": "feature:F-0013"
      },
      {
        "kind": "references",
        "from": "feature:F-0015",
        "to": "intent:I-0013"
      },
      {
        "kind": "references",
        "from": "feature:F-0016",
        "to": "concept:."
      },
      {
        "kind": "references",
        "from": "feature:F-0016",
        "to": "feature:F-0006"
      },
      {
        "kind": "references",
        "from": "feature:F-0016",
        "to": "feature:F-0009"
      },
      {
        "kind": "references",
        "from": "feature:F-0016",
        "to": "feature:F-0014"
      },
      {
        "kind": "references",
        "from": "feature:F-0016",
        "to": "intent:I-0015"
      },
      {
        "kind": "implements",
        "from": "intent:I-0001",
        "to": "feature:F-0005"
      },
      {
        "kind": "references",
        "from": "intent:I-0001",
        "to": "adr:ADR-0004"
      },
      {
        "kind": "references",
        "from": "intent:I-0001",
        "to": "intent:I-0003"
      },
      {
        "kind": "references",
        "from": "intent:I-0001",
        "to": "intent:I-0004"
      },
      {
        "kind": "references",
        "from": "intent:I-0001",
        "to": "intent:I-0006"
      },
      {
        "kind": "references",
        "from": "intent:I-0001",
        "to": "note:N-0004"
      },
      {
        "kind": "covers",
        "from": "intent:I-0001#T3",
        "to": "feature:F-0005#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0001#T3",
        "to": "feature:F-0005#AC-02"
      },
      {
        "kind": "covers",
        "from": "intent:I-0001#T3",
        "to": "feature:F-0005#AC-03"
      },
      {
        "kind": "covers",
        "from": "intent:I-0001#T3",
        "to": "feature:F-0005#AC-11"
      },
      {
        "kind": "covers",
        "from": "intent:I-0001#T4",
        "to": "feature:F-0005#AC-04"
      },
      {
        "kind": "covers",
        "from": "intent:I-0001#T4",
        "to": "feature:F-0005#AC-05"
      },
      {
        "kind": "covers",
        "from": "intent:I-0001#T4",
        "to": "feature:F-0005#AC-10"
      },
      {
        "kind": "covers",
        "from": "intent:I-0001#T4",
        "to": "feature:F-0005#AC-11"
      },
      {
        "kind": "covers",
        "from": "intent:I-0001#T5",
        "to": "feature:F-0005#AC-07"
      },
      {
        "kind": "covers",
        "from": "intent:I-0001#T5",
        "to": "feature:F-0005#AC-11"
      },
      {
        "kind": "covers",
        "from": "intent:I-0001#T6",
        "to": "feature:F-0005#AC-08"
      },
      {
        "kind": "covers",
        "from": "intent:I-0001#T6",
        "to": "feature:F-0005#AC-11"
      },
      {
        "kind": "covers",
        "from": "intent:I-0001#T8",
        "to": "feature:F-0005#AC-06"
      },
      {
        "kind": "covers",
        "from": "intent:I-0001#T8",
        "to": "feature:F-0005#AC-09"
      },
      {
        "kind": "implements",
        "from": "intent:I-0002",
        "to": "feature:F-0007"
      },
      {
        "kind": "references",
        "from": "intent:I-0002",
        "to": "feature:F-0005"
      },
      {
        "kind": "references",
        "from": "intent:I-0002",
        "to": "intent:I-0004"
      },
      {
        "kind": "references",
        "from": "intent:I-0002",
        "to": "intent:I-0005"
      },
      {
        "kind": "references",
        "from": "intent:I-0002",
        "to": "intent:I-0011"
      },
      {
        "kind": "covers",
        "from": "intent:I-0002#T3",
        "to": "feature:F-0007#AC-12"
      },
      {
        "kind": "implements",
        "from": "intent:I-0003",
        "to": "feature:F-0002"
      },
      {
        "kind": "references",
        "from": "intent:I-0003",
        "to": "feature:F-0001"
      },
      {
        "kind": "references",
        "from": "intent:I-0003",
        "to": "feature:F-0003"
      },
      {
        "kind": "references",
        "from": "intent:I-0003",
        "to": "feature:F-0004"
      },
      {
        "kind": "references",
        "from": "intent:I-0003",
        "to": "feature:F-0006"
      },
      {
        "kind": "references",
        "from": "intent:I-0003",
        "to": "feature:F-0007"
      },
      {
        "kind": "references",
        "from": "intent:I-0003",
        "to": "feature:F-0008"
      },
      {
        "kind": "references",
        "from": "intent:I-0003",
        "to": "feature:F-0009"
      },
      {
        "kind": "references",
        "from": "intent:I-0003",
        "to": "feature:F-0010"
      },
      {
        "kind": "references",
        "from": "intent:I-0003",
        "to": "intent:I-0001"
      },
      {
        "kind": "references",
        "from": "intent:I-0003",
        "to": "intent:I-0004"
      },
      {
        "kind": "references",
        "from": "intent:I-0003",
        "to": "intent:I-0005"
      },
      {
        "kind": "references",
        "from": "intent:I-0003",
        "to": "intent:I-0006"
      },
      {
        "kind": "references",
        "from": "intent:I-0003",
        "to": "intent:I-0007"
      },
      {
        "kind": "references",
        "from": "intent:I-0003",
        "to": "intent:I-0008"
      },
      {
        "kind": "references",
        "from": "intent:I-0003",
        "to": "intent:I-0009"
      },
      {
        "kind": "references",
        "from": "intent:I-0003",
        "to": "intent:I-0010"
      },
      {
        "kind": "covers",
        "from": "intent:I-0003#T1",
        "to": "feature:F-0002#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0003#T1",
        "to": "feature:F-0002#AC-02"
      },
      {
        "kind": "covers",
        "from": "intent:I-0003#T1",
        "to": "feature:F-0002#AC-04"
      },
      {
        "kind": "covers",
        "from": "intent:I-0003#T5",
        "to": "feature:F-0002#AC-03"
      },
      {
        "kind": "covers",
        "from": "intent:I-0003#T5",
        "to": "feature:F-0002#AC-05"
      },
      {
        "kind": "covers",
        "from": "intent:I-0003#T8",
        "to": "feature:F-0002#AC-06"
      },
      {
        "kind": "implements",
        "from": "intent:I-0004",
        "to": "feature:F-0007"
      },
      {
        "kind": "references",
        "from": "intent:I-0004",
        "to": "adr:ADR-0005"
      },
      {
        "kind": "references",
        "from": "intent:I-0004",
        "to": "intent:I-0001"
      },
      {
        "kind": "references",
        "from": "intent:I-0004",
        "to": "intent:I-0002"
      },
      {
        "kind": "references",
        "from": "intent:I-0004",
        "to": "intent:I-0003"
      },
      {
        "kind": "references",
        "from": "intent:I-0004",
        "to": "intent:I-0005"
      },
      {
        "kind": "references",
        "from": "intent:I-0004",
        "to": "intent:I-0007"
      },
      {
        "kind": "covers",
        "from": "intent:I-0004#T1",
        "to": "feature:F-0007#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0004#T1",
        "to": "feature:F-0007#AC-04"
      },
      {
        "kind": "covers",
        "from": "intent:I-0004#T11",
        "to": "feature:F-0007#AC-11"
      },
      {
        "kind": "covers",
        "from": "intent:I-0004#T2",
        "to": "feature:F-0007#AC-07"
      },
      {
        "kind": "covers",
        "from": "intent:I-0004#T2",
        "to": "feature:F-0007#AC-09"
      },
      {
        "kind": "covers",
        "from": "intent:I-0004#T3",
        "to": "feature:F-0007#AC-08"
      },
      {
        "kind": "covers",
        "from": "intent:I-0004#T4",
        "to": "feature:F-0007#AC-02"
      },
      {
        "kind": "covers",
        "from": "intent:I-0004#T4",
        "to": "feature:F-0007#AC-03"
      },
      {
        "kind": "covers",
        "from": "intent:I-0004#T4",
        "to": "feature:F-0007#AC-05"
      },
      {
        "kind": "covers",
        "from": "intent:I-0004#T5",
        "to": "feature:F-0007#AC-06"
      },
      {
        "kind": "covers",
        "from": "intent:I-0004#T6",
        "to": "feature:F-0007#AC-06"
      },
      {
        "kind": "covers",
        "from": "intent:I-0004#T8",
        "to": "feature:F-0007#AC-02"
      },
      {
        "kind": "covers",
        "from": "intent:I-0004#T8",
        "to": "feature:F-0007#AC-04"
      },
      {
        "kind": "covers",
        "from": "intent:I-0004#T9",
        "to": "feature:F-0007#AC-10"
      },
      {
        "kind": "implements",
        "from": "intent:I-0005",
        "to": "feature:F-0008"
      },
      {
        "kind": "references",
        "from": "intent:I-0005",
        "to": "feature:F-0001"
      },
      {
        "kind": "references",
        "from": "intent:I-0005",
        "to": "intent:I-0004"
      },
      {
        "kind": "references",
        "from": "intent:I-0005",
        "to": "intent:I-0006"
      },
      {
        "kind": "references",
        "from": "intent:I-0005",
        "to": "intent:I-0008"
      },
      {
        "kind": "references",
        "from": "intent:I-0005",
        "to": "intent:I-0009"
      },
      {
        "kind": "references",
        "from": "intent:I-0005",
        "to": "intent:I-0011"
      },
      {
        "kind": "covers",
        "from": "intent:I-0005#T1",
        "to": "feature:F-0008#AC-09"
      },
      {
        "kind": "covers",
        "from": "intent:I-0005#T2",
        "to": "feature:F-0008#AC-03"
      },
      {
        "kind": "covers",
        "from": "intent:I-0005#T2",
        "to": "feature:F-0008#AC-06"
      },
      {
        "kind": "covers",
        "from": "intent:I-0005#T2",
        "to": "feature:F-0008#AC-08"
      },
      {
        "kind": "covers",
        "from": "intent:I-0005#T3",
        "to": "feature:F-0008#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0005#T3",
        "to": "feature:F-0008#AC-05"
      },
      {
        "kind": "covers",
        "from": "intent:I-0005#T4",
        "to": "feature:F-0008#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0005#T4",
        "to": "feature:F-0008#AC-02"
      },
      {
        "kind": "covers",
        "from": "intent:I-0005#T4",
        "to": "feature:F-0008#AC-03"
      },
      {
        "kind": "covers",
        "from": "intent:I-0005#T4",
        "to": "feature:F-0008#AC-04"
      },
      {
        "kind": "covers",
        "from": "intent:I-0005#T4",
        "to": "feature:F-0008#AC-07"
      },
      {
        "kind": "implements",
        "from": "intent:I-0006",
        "to": "feature:F-0009"
      },
      {
        "kind": "references",
        "from": "intent:I-0006",
        "to": "feature:F-0005"
      },
      {
        "kind": "references",
        "from": "intent:I-0006",
        "to": "intent:I-0001"
      },
      {
        "kind": "references",
        "from": "intent:I-0006",
        "to": "intent:I-0004"
      },
      {
        "kind": "covers",
        "from": "intent:I-0006#T1",
        "to": "feature:F-0009#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0006#T2",
        "to": "feature:F-0009#AC-02"
      },
      {
        "kind": "covers",
        "from": "intent:I-0006#T3",
        "to": "feature:F-0009#AC-04"
      },
      {
        "kind": "covers",
        "from": "intent:I-0006#T3",
        "to": "feature:F-0009#AC-06"
      },
      {
        "kind": "covers",
        "from": "intent:I-0006#T4",
        "to": "feature:F-0009#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0006#T4",
        "to": "feature:F-0009#AC-02"
      },
      {
        "kind": "covers",
        "from": "intent:I-0006#T4",
        "to": "feature:F-0009#AC-03"
      },
      {
        "kind": "covers",
        "from": "intent:I-0006#T4",
        "to": "feature:F-0009#AC-04"
      },
      {
        "kind": "covers",
        "from": "intent:I-0006#T4",
        "to": "feature:F-0009#AC-05"
      },
      {
        "kind": "implements",
        "from": "intent:I-0007",
        "to": "feature:F-0001"
      },
      {
        "kind": "references",
        "from": "intent:I-0007",
        "to": "adr:ADR-0006"
      },
      {
        "kind": "references",
        "from": "intent:I-0007",
        "to": "feature:F-0008"
      },
      {
        "kind": "references",
        "from": "intent:I-0007",
        "to": "intent:I-0004"
      },
      {
        "kind": "references",
        "from": "intent:I-0007",
        "to": "intent:I-0005"
      },
      {
        "kind": "covers",
        "from": "intent:I-0007#T1",
        "to": "feature:F-0001#AC-03"
      },
      {
        "kind": "covers",
        "from": "intent:I-0007#T1",
        "to": "feature:F-0001#AC-04"
      },
      {
        "kind": "covers",
        "from": "intent:I-0007#T1",
        "to": "feature:F-0001#AC-05"
      },
      {
        "kind": "covers",
        "from": "intent:I-0007#T1",
        "to": "feature:F-0001#AC-06"
      },
      {
        "kind": "covers",
        "from": "intent:I-0007#T1",
        "to": "feature:F-0001#AC-07"
      },
      {
        "kind": "covers",
        "from": "intent:I-0007#T2",
        "to": "feature:F-0001#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0007#T2",
        "to": "feature:F-0001#AC-02"
      },
      {
        "kind": "covers",
        "from": "intent:I-0007#T4",
        "to": "feature:F-0001#AC-08"
      },
      {
        "kind": "implements",
        "from": "intent:I-0008",
        "to": "feature:F-0003"
      },
      {
        "kind": "references",
        "from": "intent:I-0008",
        "to": "intent:I-0004"
      },
      {
        "kind": "covers",
        "from": "intent:I-0008#T1",
        "to": "feature:F-0003#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0008#T1",
        "to": "feature:F-0003#AC-05"
      },
      {
        "kind": "covers",
        "from": "intent:I-0008#T2",
        "to": "feature:F-0003#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0008#T2",
        "to": "feature:F-0003#AC-04"
      },
      {
        "kind": "covers",
        "from": "intent:I-0008#T2",
        "to": "feature:F-0003#AC-06"
      },
      {
        "kind": "covers",
        "from": "intent:I-0008#T3",
        "to": "feature:F-0003#AC-02"
      },
      {
        "kind": "covers",
        "from": "intent:I-0008#T3",
        "to": "feature:F-0003#AC-03"
      },
      {
        "kind": "implements",
        "from": "intent:I-0009",
        "to": "feature:F-0010"
      },
      {
        "kind": "references",
        "from": "intent:I-0009",
        "to": "intent:I-0004"
      },
      {
        "kind": "covers",
        "from": "intent:I-0009#T1",
        "to": "feature:F-0010#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0009#T1",
        "to": "feature:F-0010#AC-02"
      },
      {
        "kind": "covers",
        "from": "intent:I-0009#T1",
        "to": "feature:F-0010#AC-03"
      },
      {
        "kind": "covers",
        "from": "intent:I-0009#T1",
        "to": "feature:F-0010#AC-04"
      },
      {
        "kind": "covers",
        "from": "intent:I-0009#T1",
        "to": "feature:F-0010#AC-05"
      },
      {
        "kind": "covers",
        "from": "intent:I-0009#T2",
        "to": "feature:F-0010#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0009#T2",
        "to": "feature:F-0010#AC-06"
      },
      {
        "kind": "implements",
        "from": "intent:I-0010",
        "to": "feature:F-0006"
      },
      {
        "kind": "references",
        "from": "intent:I-0010",
        "to": "intent:I-0005"
      },
      {
        "kind": "references",
        "from": "intent:I-0010",
        "to": "intent:I-0006"
      },
      {
        "kind": "references",
        "from": "intent:I-0010",
        "to": "intent:I-0007"
      },
      {
        "kind": "references",
        "from": "intent:I-0010",
        "to": "intent:I-0008"
      },
      {
        "kind": "references",
        "from": "intent:I-0010",
        "to": "intent:I-0009"
      },
      {
        "kind": "covers",
        "from": "intent:I-0010#T1",
        "to": "feature:F-0006#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0010#T1",
        "to": "feature:F-0006#AC-03"
      },
      {
        "kind": "covers",
        "from": "intent:I-0010#T1",
        "to": "feature:F-0006#AC-04"
      },
      {
        "kind": "covers",
        "from": "intent:I-0010#T2",
        "to": "feature:F-0006#AC-02"
      },
      {
        "kind": "covers",
        "from": "intent:I-0010#T2",
        "to": "feature:F-0006#AC-03"
      },
      {
        "kind": "covers",
        "from": "intent:I-0010#T2",
        "to": "feature:F-0006#AC-04"
      },
      {
        "kind": "implements",
        "from": "intent:I-0011",
        "to": "feature:F-0012"
      },
      {
        "kind": "references",
        "from": "intent:I-0011",
        "to": "adr:ADR-0006"
      },
      {
        "kind": "references",
        "from": "intent:I-0011",
        "to": "feature:F-0006"
      },
      {
        "kind": "references",
        "from": "intent:I-0011",
        "to": "intent:I-0006"
      },
      {
        "kind": "references",
        "from": "intent:I-0011",
        "to": "intent:I-0007"
      },
      {
        "kind": "references",
        "from": "intent:I-0011",
        "to": "intent:I-0008"
      },
      {
        "kind": "references",
        "from": "intent:I-0011",
        "to": "intent:I-0012"
      },
      {
        "kind": "references",
        "from": "intent:I-0011",
        "to": "intent:I-0013"
      },
      {
        "kind": "references",
        "from": "intent:I-0011",
        "to": "intent:I-0015"
      },
      {
        "kind": "covers",
        "from": "intent:I-0011#T10",
        "to": "feature:F-0008#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0011#T2",
        "to": "feature:F-0012#AC-02"
      },
      {
        "kind": "covers",
        "from": "intent:I-0011#T2",
        "to": "feature:F-0012#AC-03"
      },
      {
        "kind": "covers",
        "from": "intent:I-0011#T2",
        "to": "feature:F-0012#AC-04"
      },
      {
        "kind": "covers",
        "from": "intent:I-0011#T3",
        "to": "feature:F-0012#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0011#T3",
        "to": "feature:F-0012#AC-11"
      },
      {
        "kind": "covers",
        "from": "intent:I-0011#T4",
        "to": "feature:F-0012#AC-05"
      },
      {
        "kind": "covers",
        "from": "intent:I-0011#T4",
        "to": "feature:F-0012#AC-06"
      },
      {
        "kind": "covers",
        "from": "intent:I-0011#T5",
        "to": "feature:F-0012#AC-10"
      },
      {
        "kind": "covers",
        "from": "intent:I-0011#T6",
        "to": "feature:F-0012#AC-07"
      },
      {
        "kind": "covers",
        "from": "intent:I-0011#T6",
        "to": "feature:F-0012#AC-09"
      },
      {
        "kind": "covers",
        "from": "intent:I-0011#T7",
        "to": "feature:F-0012#AC-08"
      },
      {
        "kind": "covers",
        "from": "intent:I-0011#T8",
        "to": "feature:F-0014#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0011#T8",
        "to": "feature:F-0014#AC-02"
      },
      {
        "kind": "covers",
        "from": "intent:I-0011#T8",
        "to": "feature:F-0014#AC-03"
      },
      {
        "kind": "covers",
        "from": "intent:I-0011#T8",
        "to": "feature:F-0014#AC-04"
      },
      {
        "kind": "covers",
        "from": "intent:I-0011#T8",
        "to": "feature:F-0014#AC-05"
      },
      {
        "kind": "covers",
        "from": "intent:I-0011#T8",
        "to": "feature:F-0014#AC-08"
      },
      {
        "kind": "covers",
        "from": "intent:I-0011#T9",
        "to": "feature:F-0014#AC-06"
      },
      {
        "kind": "covers",
        "from": "intent:I-0011#T9",
        "to": "feature:F-0014#AC-07"
      },
      {
        "kind": "implements",
        "from": "intent:I-0012",
        "to": "feature:F-0011"
      },
      {
        "kind": "references",
        "from": "intent:I-0012",
        "to": "intent:I-0011"
      },
      {
        "kind": "covers",
        "from": "intent:I-0012#T1",
        "to": "feature:F-0011#AC-02"
      },
      {
        "kind": "covers",
        "from": "intent:I-0012#T1",
        "to": "feature:F-0011#AC-05"
      },
      {
        "kind": "covers",
        "from": "intent:I-0012#T2",
        "to": "feature:F-0011#AC-04"
      },
      {
        "kind": "covers",
        "from": "intent:I-0012#T3",
        "to": "feature:F-0011#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0012#T3",
        "to": "feature:F-0011#AC-03"
      },
      {
        "kind": "covers",
        "from": "intent:I-0012#T3",
        "to": "feature:F-0011#AC-06"
      },
      {
        "kind": "covers",
        "from": "intent:I-0012#T3",
        "to": "feature:F-0011#AC-07"
      },
      {
        "kind": "covers",
        "from": "intent:I-0012#T5",
        "to": "feature:F-0011#AC-08"
      },
      {
        "kind": "implements",
        "from": "intent:I-0013",
        "to": "feature:F-0015"
      },
      {
        "kind": "references",
        "from": "intent:I-0013",
        "to": "adr:ADR-0007"
      },
      {
        "kind": "references",
        "from": "intent:I-0013",
        "to": "intent:I-0011"
      },
      {
        "kind": "references",
        "from": "intent:I-0013",
        "to": "intent:I-0014"
      },
      {
        "kind": "covers",
        "from": "intent:I-0013#T2",
        "to": "feature:F-0015#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0013#T2",
        "to": "feature:F-0015#AC-02"
      },
      {
        "kind": "covers",
        "from": "intent:I-0013#T3",
        "to": "feature:F-0015#AC-03"
      },
      {
        "kind": "covers",
        "from": "intent:I-0013#T3",
        "to": "feature:F-0015#AC-07"
      },
      {
        "kind": "covers",
        "from": "intent:I-0013#T3",
        "to": "feature:F-0015#AC-08"
      },
      {
        "kind": "covers",
        "from": "intent:I-0013#T3",
        "to": "feature:F-0015#AC-09"
      },
      {
        "kind": "covers",
        "from": "intent:I-0013#T3",
        "to": "feature:F-0015#AC-10"
      },
      {
        "kind": "covers",
        "from": "intent:I-0013#T4",
        "to": "feature:F-0015#AC-04"
      },
      {
        "kind": "covers",
        "from": "intent:I-0013#T5",
        "to": "feature:F-0015#AC-11"
      },
      {
        "kind": "covers",
        "from": "intent:I-0013#T6",
        "to": "feature:F-0015#AC-05"
      },
      {
        "kind": "covers",
        "from": "intent:I-0013#T6",
        "to": "feature:F-0015#AC-06"
      },
      {
        "kind": "covers",
        "from": "intent:I-0013#T6",
        "to": "feature:F-0015#AC-12"
      },
      {
        "kind": "covers",
        "from": "intent:I-0013#T6",
        "to": "feature:F-0015#AC-13"
      },
      {
        "kind": "implements",
        "from": "intent:I-0014",
        "to": "feature:F-0013"
      },
      {
        "kind": "references",
        "from": "intent:I-0014",
        "to": "feature:F-0004"
      },
      {
        "kind": "references",
        "from": "intent:I-0014",
        "to": "feature:F-0005"
      },
      {
        "kind": "references",
        "from": "intent:I-0014",
        "to": "intent:I-0011"
      },
      {
        "kind": "references",
        "from": "intent:I-0014",
        "to": "intent:I-0013"
      },
      {
        "kind": "covers",
        "from": "intent:I-0014#T1",
        "to": "feature:F-0013#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0014#T1",
        "to": "feature:F-0013#AC-02"
      },
      {
        "kind": "covers",
        "from": "intent:I-0014#T1",
        "to": "feature:F-0013#AC-03"
      },
      {
        "kind": "covers",
        "from": "intent:I-0014#T2",
        "to": "feature:F-0013#AC-04"
      },
      {
        "kind": "covers",
        "from": "intent:I-0014#T2",
        "to": "feature:F-0013#AC-11"
      },
      {
        "kind": "covers",
        "from": "intent:I-0014#T3",
        "to": "feature:F-0013#AC-05"
      },
      {
        "kind": "covers",
        "from": "intent:I-0014#T4",
        "to": "feature:F-0013#AC-06"
      },
      {
        "kind": "covers",
        "from": "intent:I-0014#T4",
        "to": "feature:F-0013#AC-07"
      },
      {
        "kind": "covers",
        "from": "intent:I-0014#T4",
        "to": "feature:F-0013#AC-10"
      },
      {
        "kind": "covers",
        "from": "intent:I-0014#T5",
        "to": "feature:F-0013#AC-08"
      },
      {
        "kind": "covers",
        "from": "intent:I-0014#T5",
        "to": "feature:F-0013#AC-09"
      },
      {
        "kind": "implements",
        "from": "intent:I-0015",
        "to": "feature:F-0016"
      },
      {
        "kind": "references",
        "from": "intent:I-0015",
        "to": "intent:I-0006"
      },
      {
        "kind": "references",
        "from": "intent:I-0015",
        "to": "intent:I-0011"
      },
      {
        "kind": "covers",
        "from": "intent:I-0015#T2",
        "to": "feature:F-0016#AC-11"
      },
      {
        "kind": "covers",
        "from": "intent:I-0015#T3",
        "to": "feature:F-0016#AC-12"
      },
      {
        "kind": "covers",
        "from": "intent:I-0015#T4",
        "to": "feature:F-0016#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0015#T4",
        "to": "feature:F-0016#AC-02"
      },
      {
        "kind": "covers",
        "from": "intent:I-0015#T4",
        "to": "feature:F-0016#AC-03"
      },
      {
        "kind": "covers",
        "from": "intent:I-0015#T4",
        "to": "feature:F-0016#AC-04"
      },
      {
        "kind": "covers",
        "from": "intent:I-0015#T4",
        "to": "feature:F-0016#AC-05"
      },
      {
        "kind": "covers",
        "from": "intent:I-0015#T4",
        "to": "feature:F-0016#AC-06"
      },
      {
        "kind": "covers",
        "from": "intent:I-0015#T4",
        "to": "feature:F-0016#AC-14"
      },
      {
        "kind": "covers",
        "from": "intent:I-0015#T5",
        "to": "feature:F-0016#AC-07"
      },
      {
        "kind": "covers",
        "from": "intent:I-0015#T6",
        "to": "feature:F-0016#AC-08"
      },
      {
        "kind": "covers",
        "from": "intent:I-0015#T6",
        "to": "feature:F-0016#AC-09"
      },
      {
        "kind": "covers",
        "from": "intent:I-0015#T6",
        "to": "feature:F-0016#AC-10"
      },
      {
        "kind": "covers",
        "from": "intent:I-0015#T7",
        "to": "feature:F-0016#AC-13"
      },
      {
        "kind": "implements",
        "from": "intent:I-0016",
        "to": "feature:F-0004"
      },
      {
        "kind": "references",
        "from": "intent:I-0016",
        "to": "adr:ADR-0001"
      },
      {
        "kind": "references",
        "from": "intent:I-0016",
        "to": "note:N-0001"
      },
      {
        "kind": "covers",
        "from": "intent:I-0016#T2",
        "to": "feature:F-0004#AC-04"
      },
      {
        "kind": "covers",
        "from": "intent:I-0016#T2",
        "to": "feature:F-0004#AC-07"
      },
      {
        "kind": "covers",
        "from": "intent:I-0016#T3",
        "to": "feature:F-0004#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0016#T3",
        "to": "feature:F-0004#AC-02"
      },
      {
        "kind": "covers",
        "from": "intent:I-0016#T3",
        "to": "feature:F-0004#AC-03"
      },
      {
        "kind": "covers",
        "from": "intent:I-0016#T3",
        "to": "feature:F-0004#AC-05"
      },
      {
        "kind": "covers",
        "from": "intent:I-0016#T3",
        "to": "feature:F-0004#AC-07"
      },
      {
        "kind": "covers",
        "from": "intent:I-0016#T4",
        "to": "feature:F-0004#AC-06"
      },
      {
        "kind": "covers",
        "from": "intent:I-0016#T4",
        "to": "feature:F-0004#AC-07"
      },
      {
        "kind": "implements",
        "from": "intent:I-0017",
        "to": "feature:F-0005"
      },
      {
        "kind": "references",
        "from": "intent:I-0017",
        "to": "intent:I-0014"
      },
      {
        "kind": "references",
        "from": "intent:I-0017",
        "to": "intent:I-0015"
      },
      {
        "kind": "references",
        "from": "intent:I-0017",
        "to": "note:N-0003"
      },
      {
        "kind": "covers",
        "from": "intent:I-0017#T2",
        "to": "feature:F-0013#AC-12"
      },
      {
        "kind": "covers",
        "from": "intent:I-0017#T3",
        "to": "feature:F-0013#AC-13"
      },
      {
        "kind": "covers",
        "from": "intent:I-0017#T4",
        "to": "feature:F-0005#AC-12"
      },
      {
        "kind": "covers",
        "from": "intent:I-0017#T4",
        "to": "feature:F-0005#AC-13"
      },
      {
        "kind": "covers",
        "from": "intent:I-0017#T5",
        "to": "feature:F-0005#AC-14"
      },
      {
        "kind": "covers",
        "from": "intent:I-0017#T6",
        "to": "feature:F-0016#AC-15"
      },
      {
        "kind": "covers",
        "from": "intent:I-0017#T8",
        "to": "feature:F-0005#AC-14"
      },
      {
        "kind": "covers",
        "from": "intent:I-0017#T8",
        "to": "feature:F-0013#AC-12"
      },
      {
        "kind": "covers",
        "from": "intent:I-0017#T8",
        "to": "feature:F-0013#AC-13"
      },
      {
        "kind": "implements",
        "from": "intent:I-0018",
        "to": "feature:F-0004"
      },
      {
        "kind": "references",
        "from": "intent:I-0018",
        "to": "intent:I-0016"
      },
      {
        "kind": "covers",
        "from": "intent:I-0018#T2",
        "to": "feature:F-0004#AC-09"
      },
      {
        "kind": "covers",
        "from": "intent:I-0018#T3",
        "to": "feature:F-0004#AC-08"
      },
      {
        "kind": "references",
        "from": "note:N-0001",
        "to": "feature:F-0004"
      },
      {
        "kind": "references",
        "from": "note:N-0002",
        "to": "feature:F-0013"
      },
      {
        "kind": "references",
        "from": "note:N-0004",
        "to": "intent:I-0001"
      },
      {
        "kind": "references",
        "from": "note:N-0005",
        "to": "feature:F-0005"
      },
      {
        "kind": "references",
        "from": "note:N-0006",
        "to": "feature:F-0005"
      }
    ],
    "findings": []
  }
}
