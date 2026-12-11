// Erzeugt aus cli/internal/overview/testdata/repo.golden.json (TestGolden); nicht von Hand ändern.
export const OVERVIEW = {
  "format": "leno.overview/1",
  "kpis": [
    {
      "key": "concepts",
      "label": "Vorhaben",
      "labelOne": "Vorhaben",
      "value": 4
    },
    {
      "key": "features",
      "label": "Features",
      "labelOne": "Feature",
      "value": 4
    },
    {
      "key": "criteria_done",
      "label": "erledigte Akzeptanzkriterien",
      "labelOne": "erledigtes Akzeptanzkriterium",
      "value": 2
    },
    {
      "key": "criteria",
      "label": "Akzeptanzkriterien",
      "labelOne": "Akzeptanzkriterium",
      "value": 6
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
      "value": 1
    },
    {
      "key": "tasks",
      "label": "offene Tasks",
      "labelOne": "offener Task",
      "value": 2
    },
    {
      "key": "findings",
      "label": "Prüfmeldungen",
      "labelOne": "Prüfmeldung",
      "value": 48
    },
    {
      "key": "inbox",
      "label": "neue Einträge im Eingang",
      "labelOne": "neuer Eintrag im Eingang",
      "value": 1
    }
  ],
  "concepts": [
    {
      "type": "concept",
      "id": ".",
      "title": "Beispiel",
      "path": "CONCEPT.md",
      "line": 1,
      "folder": ".",
      "depth": 0,
      "kind": null,
      "uses": [],
      "idea": {
        "text": "Ein Beispiel für die Tests.",
        "problem": "",
        "goal": "Ein Beispiel für die Tests.",
        "line": 3
      },
      "sections": [
        {
          "name": "Ziel",
          "line": 3,
          "text": "Ein Beispiel für die Tests. Der zweite Satz gehört nicht zur Idee."
        }
      ],
      "message": ""
    },
    {
      "type": "concept",
      "id": "app",
      "title": "app",
      "path": "app/CONCEPT.md",
      "line": 5,
      "folder": "app",
      "depth": 1,
      "kind": "cli",
      "uses": [
        "app/web"
      ],
      "idea": {
        "text": "Zu viel Handarbeit. → Die App erledigt die Arbeit, d. h. ohne Zutun.",
        "problem": "Zu viel Handarbeit.",
        "goal": "Die App erledigt die Arbeit, d. h. ohne Zutun.",
        "line": 18
      },
      "sections": [
        {
          "name": "Vision",
          "line": 7,
          "text": "Alles läuft von selbst."
        },
        {
          "name": "Mission",
          "line": 10,
          "text": "Wir bauen z. B. eine App für alle."
        },
        {
          "name": "Problem",
          "line": 14,
          "text": "- Zu viel Handarbeit. Heute wird alles von Hand erledigt.\n- Zweiter Punkt."
        },
        {
          "name": "Ziel",
          "line": 18,
          "text": "Die App erledigt die Arbeit, d. h. ohne Zutun. Danach nichts mehr."
        },
        {
          "name": "Lösungsansatz",
          "line": 21,
          "text": "Eine App."
        },
        {
          "name": "Nutzen und Mehrwert",
          "line": 24,
          "text": "Zeit."
        },
        {
          "name": "Strategie",
          "line": 27,
          "text": "- Klein anfangen.\n- Nachfragen."
        },
        {
          "name": "Notizen",
          "line": 34,
          "text": "Gehört nicht hierher."
        }
      ],
      "message": ""
    },
    {
      "type": "concept",
      "id": "notes",
      "title": "Notizen",
      "path": "notes/vision.md",
      "line": 4,
      "folder": "notes",
      "depth": 1,
      "kind": null,
      "uses": [],
      "idea": {
        "text": "Per Kopf als Konzept festgelegt.",
        "problem": "",
        "goal": "Per Kopf als Konzept festgelegt.",
        "line": 6
      },
      "sections": [
        {
          "name": "Ziel",
          "line": 6,
          "text": "Per Kopf als Konzept festgelegt."
        }
      ],
      "message": ""
    },
    {
      "type": "concept",
      "id": "app/web",
      "title": "Web-Oberfläche",
      "path": "app/web/CONCEPT.md",
      "line": 1,
      "folder": "app/web",
      "depth": 2,
      "kind": null,
      "uses": [],
      "idea": {
        "text": "Niemand sieht den Stand.",
        "problem": "Niemand sieht den Stand.",
        "goal": "",
        "line": 3
      },
      "sections": [
        {
          "name": "Problem",
          "line": 3,
          "text": "Niemand sieht den Stand."
        },
        {
          "name": "Vision",
          "line": 6,
          "text": ""
        }
      ],
      "message": ""
    }
  ],
  "objects": {
    "format": "leno.objects/2",
    "types": [
      "adr",
      "architecture",
      "changelog",
      "component",
      "concept",
      "discovery",
      "feature",
      "intent",
      "note"
    ],
    "counts": {
      "adr": 3,
      "architecture": 0,
      "changelog": 4,
      "component": 2,
      "concept": 4,
      "discovery": 0,
      "feature": 4,
      "intent": 3,
      "note": 5,
      "findings": 48
    },
    "objects": [
      {
        "type": "adr",
        "id": "ADR-0001",
        "title": "CSV als Exportformat",
        "path": "docs/adr/ADR-0001-format.md",
        "line": 1,
        "status": "angenommen",
        "open": []
      },
      {
        "type": "adr",
        "id": "ADR-0002",
        "title": "Offene Frage",
        "path": "docs/adr/ADR-0002-open.md",
        "line": 1,
        "open": []
      },
      {
        "type": "adr",
        "id": "ADR-0003",
        "title": "Vorgeschlagen",
        "path": "docs/adr/ADR-0003-proposed.md",
        "line": 1,
        "status": "vorgeschlagen",
        "open": [
          {
            "line": 11,
            "text": "(Vorschlag, offen) Erst CSV, später JSON."
          }
        ]
      },
      {
        "type": "changelog",
        "id": "[Unreleased]",
        "title": "[Unreleased]",
        "path": "CHANGELOG.md",
        "line": 3,
        "version": null,
        "date": null,
        "items": [],
        "intents": []
      },
      {
        "type": "changelog",
        "id": "0.2.0",
        "title": "0.2.0 – 2026-12-10",
        "path": "CHANGELOG.md",
        "line": 5,
        "version": "0.2.0",
        "date": "2026-12-10",
        "items": [
          {
            "text": "Export als CSV (I-0001), mit Fortsetzungszeile.",
            "line": 8,
            "section": "Added",
            "intents": [
              "I-0001"
            ]
          },
          {
            "text": "Import vorbereitet (I-0099)",
            "line": 10,
            "section": "Added",
            "intents": [
              "I-0099"
            ]
          },
          {
            "text": "Absturz behoben, siehe I-0001",
            "line": 13,
            "section": "Fixed",
            "intents": [
              "I-0001"
            ]
          }
        ],
        "intents": [
          "I-0001",
          "I-0099"
        ]
      },
      {
        "type": "changelog",
        "id": "2026-11-01",
        "title": "2026-11-01",
        "path": "CHANGELOG.md",
        "line": 19,
        "version": null,
        "date": "2026-11-01",
        "items": [
          {
            "text": "Freier Text ohne Listenzeichen, nennt I-0003.",
            "line": 20,
            "section": "",
            "intents": [
              "I-0003"
            ]
          }
        ],
        "intents": [
          "I-0003"
        ]
      },
      {
        "type": "changelog",
        "id": "2026-11-01 (2)",
        "title": "2026-11-01",
        "path": "CHANGELOG.md",
        "line": 22,
        "version": null,
        "date": "2026-11-01",
        "items": [
          {
            "text": "Zweiter Eintrag am selben Tag",
            "line": 23,
            "section": "",
            "intents": []
          }
        ],
        "intents": []
      },
      {
        "type": "component",
        "id": "app",
        "title": "app",
        "path": "app/CONCEPT.md",
        "line": 1,
        "kind": "cli",
        "kindFrom": "concept",
        "dir": "app",
        "concept": "app/CONCEPT.md",
        "manifest": null,
        "parent": null,
        "children": [
          {
            "name": "Web-Oberfläche",
            "part": "component",
            "path": "app/web/CONCEPT.md",
            "component": "app/web"
          }
        ]
      },
      {
        "type": "component",
        "id": "app/web",
        "title": "Web-Oberfläche",
        "path": "app/web/CONCEPT.md",
        "line": 1,
        "kind": "other",
        "kindFrom": "none",
        "dir": "app/web",
        "concept": "app/web/CONCEPT.md",
        "manifest": null,
        "parent": "app",
        "children": []
      },
      {
        "type": "concept",
        "id": ".",
        "title": "Beispiel",
        "path": "CONCEPT.md",
        "line": 1,
        "folder": ".",
        "depth": 0,
        "kind": null,
        "uses": [],
        "idea": {
          "text": "Ein Beispiel für die Tests.",
          "problem": "",
          "goal": "Ein Beispiel für die Tests.",
          "line": 3
        },
        "sections": [
          {
            "name": "Ziel",
            "line": 3,
            "text": "Ein Beispiel für die Tests. Der zweite Satz gehört nicht zur Idee."
          }
        ],
        "message": ""
      },
      {
        "type": "concept",
        "id": "app",
        "title": "app",
        "path": "app/CONCEPT.md",
        "line": 5,
        "folder": "app",
        "depth": 1,
        "kind": "cli",
        "uses": [
          "app/web"
        ],
        "idea": {
          "text": "Zu viel Handarbeit. → Die App erledigt die Arbeit, d. h. ohne Zutun.",
          "problem": "Zu viel Handarbeit.",
          "goal": "Die App erledigt die Arbeit, d. h. ohne Zutun.",
          "line": 18
        },
        "sections": [
          {
            "name": "Vision",
            "line": 7,
            "text": "Alles läuft von selbst."
          },
          {
            "name": "Mission",
            "line": 10,
            "text": "Wir bauen z. B. eine App für alle."
          },
          {
            "name": "Problem",
            "line": 14,
            "text": "- Zu viel Handarbeit. Heute wird alles von Hand erledigt.\n- Zweiter Punkt."
          },
          {
            "name": "Ziel",
            "line": 18,
            "text": "Die App erledigt die Arbeit, d. h. ohne Zutun. Danach nichts mehr."
          },
          {
            "name": "Lösungsansatz",
            "line": 21,
            "text": "Eine App."
          },
          {
            "name": "Nutzen und Mehrwert",
            "line": 24,
            "text": "Zeit."
          },
          {
            "name": "Strategie",
            "line": 27,
            "text": "- Klein anfangen.\n- Nachfragen."
          },
          {
            "name": "Notizen",
            "line": 34,
            "text": "Gehört nicht hierher."
          }
        ],
        "message": ""
      },
      {
        "type": "concept",
        "id": "app/web",
        "title": "Web-Oberfläche",
        "path": "app/web/CONCEPT.md",
        "line": 1,
        "folder": "app/web",
        "depth": 2,
        "kind": null,
        "uses": [],
        "idea": {
          "text": "Niemand sieht den Stand.",
          "problem": "Niemand sieht den Stand.",
          "goal": "",
          "line": 3
        },
        "sections": [
          {
            "name": "Problem",
            "line": 3,
            "text": "Niemand sieht den Stand."
          },
          {
            "name": "Vision",
            "line": 6,
            "text": ""
          }
        ],
        "message": ""
      },
      {
        "type": "concept",
        "id": "notes",
        "title": "Notizen",
        "path": "notes/vision.md",
        "line": 4,
        "folder": "notes",
        "depth": 1,
        "kind": null,
        "uses": [],
        "idea": {
          "text": "Per Kopf als Konzept festgelegt.",
          "problem": "",
          "goal": "Per Kopf als Konzept festgelegt.",
          "line": 6
        },
        "sections": [
          {
            "name": "Ziel",
            "line": 6,
            "text": "Per Kopf als Konzept festgelegt."
          }
        ],
        "message": ""
      },
      {
        "type": "feature",
        "id": "broken",
        "title": "Kaputt",
        "path": "docs/features/broken.md",
        "line": 1,
        "slug": "broken",
        "story": "Als Test will ich Fehler sehen.",
        "concept": null,
        "sections": [
          {
            "name": "Verhalten und Nutzen",
            "line": 3
          },
          {
            "name": "Kriterien",
            "line": 6
          }
        ],
        "criteria": [],
        "cases": [],
        "progress": null,
        "open": []
      },
      {
        "type": "feature",
        "id": "export",
        "title": "Export",
        "path": "docs/features/export.md",
        "line": 1,
        "slug": "export",
        "story": "Als Nutzerin will ich Daten exportieren, damit ich sie weitergeben kann. Problem: [Konzept](../../CONCEPT.md).",
        "concept": "CONCEPT.md",
        "sections": [
          {
            "name": "Verhalten und Nutzen",
            "line": 3
          },
          {
            "name": "Umfang und Grenzen",
            "line": 9
          },
          {
            "name": "Akzeptanzkriterien",
            "line": 16
          },
          {
            "name": "Grenzfälle und Fehlerfälle",
            "line": 22
          },
          {
            "name": "Notizen",
            "line": 28
          },
          {
            "name": "Verweise und offene Fachfragen",
            "line": 31
          }
        ],
        "criteria": [
          {
            "id": "AC-01",
            "line": 17,
            "text": "Ein Klick erzeugt eine CSV-Datei.",
            "isProposal": false
          },
          {
            "id": "AC-02",
            "line": 18,
            "text": "Auch JSON ist möglich, wenn gewünscht.",
            "isProposal": true
          },
          {
            "id": "AC-03",
            "line": 20,
            "text": "Alte Exporte bleiben.",
            "isProposal": false
          }
        ],
        "cases": [
          {
            "situation": "Keine Daten",
            "expected": "Leere Datei mit Kopfzeile",
            "line": 25
          },
          {
            "situation": "Wert mit `a|b`",
            "expected": "Wert bleibt | erhalten",
            "line": 26
          }
        ],
        "progress": {
          "covered": [
            "AC-01",
            "AC-03"
          ],
          "total": 3
        },
        "open": [
          {
            "line": 18,
            "text": "AC-02 (Vorschlag, offen – Format nicht entschieden): Auch JSON ist möglich,"
          }
        ]
      },
      {
        "type": "feature",
        "id": "twice",
        "title": "Doppelt",
        "path": "docs/features/twice.md",
        "line": 1,
        "slug": "twice",
        "story": "Als Test will ich doppelte Kennungen sehen.",
        "concept": null,
        "sections": [
          {
            "name": "Verhalten und Nutzen",
            "line": 3
          },
          {
            "name": "Akzeptanzkriterien",
            "line": 6
          },
          {
            "name": "Verweise und offene Fachfragen",
            "line": 11
          }
        ],
        "criteria": [
          {
            "id": "AC-01",
            "line": 7,
            "text": "erstes",
            "isProposal": false
          },
          {
            "id": "AC-01",
            "line": 8,
            "text": "zweites",
            "isProposal": false
          }
        ],
        "cases": [],
        "progress": null,
        "open": [
          {
            "line": 12,
            "text": "Offen: Sollen doppelte Kennungen zusammengeführt werden?"
          }
        ]
      },
      {
        "type": "feature",
        "id": "import",
        "title": "Import",
        "path": "notes/import.md",
        "line": 4,
        "slug": "import",
        "story": "Als Nutzerin will ich Daten importieren.",
        "concept": null,
        "sections": [
          {
            "name": "Verhalten und Nutzen",
            "line": 6
          },
          {
            "name": "Akzeptanzkriterien",
            "line": 9
          }
        ],
        "criteria": [
          {
            "id": "AC-01",
            "line": 10,
            "text": "Eine CSV-Datei wird gelesen.",
            "isProposal": false
          }
        ],
        "cases": [],
        "progress": null,
        "open": []
      },
      {
        "type": "intent",
        "id": "I-0001",
        "title": "Export umsetzen",
        "path": "docs/intents/I-0001-export.md",
        "line": 1,
        "status": "in_progress",
        "kind": "feature",
        "feature": "export",
        "tasks": [
          {
            "id": "T1",
            "title": "CSV-Export",
            "status": "done",
            "line": 8
          },
          {
            "id": "T2",
            "title": "JSON prüfen",
            "status": "open",
            "line": 13
          }
        ]
      },
      {
        "type": "intent",
        "id": "I-0002",
        "title": "Fehlendes Feature",
        "path": "docs/intents/I-0002-missing.md",
        "line": 1,
        "status": "planned",
        "kind": "bugfix",
        "feature": "gibtsnicht",
        "tasks": [
          {
            "id": "T1",
            "title": "Etwas",
            "status": "open",
            "line": 8
          }
        ]
      },
      {
        "type": "intent",
        "id": "I-0003",
        "title": "Ohne Feature",
        "path": "docs/intents/I-0003-nofeature.md",
        "line": 1,
        "status": "done",
        "kind": "docs",
        "feature": null,
        "tasks": [
          {
            "id": "T1",
            "title": "Doku",
            "status": "done",
            "line": 7
          }
        ]
      },
      {
        "type": "note",
        "id": "N-0001",
        "title": "Export schneller machen.",
        "path": "docs/inbox/N-0001-export-schneller.md",
        "line": 10,
        "status": "neu",
        "kind": "idee",
        "from": "mensch",
        "about": "docs/features/export.md",
        "date": "2026-12-01",
        "text": "Export schneller machen.",
        "result": ""
      },
      {
        "type": "note",
        "id": "N-0002",
        "title": "Meldung ohne Zeile.",
        "path": "docs/inbox/N-0002-ohne-ergebnis.md",
        "line": 10,
        "status": "erledigt",
        "kind": "fehler",
        "from": "agent",
        "about": "leno validate",
        "date": "2026-12-02",
        "text": "Meldung ohne Zeile.",
        "result": ""
      },
      {
        "type": "note",
        "id": "N-0003",
        "title": "Export dauert lange.",
        "path": "docs/inbox/N-0003-verworfen.md",
        "line": 10,
        "status": "verworfen",
        "kind": "feedback",
        "from": "mensch",
        "about": "I-0099",
        "date": "2026-12-03",
        "text": "Export dauert lange.",
        "result": "doppelt zu N-0001"
      },
      {
        "type": "note",
        "id": "N-0004",
        "title": "N-0004",
        "path": "docs/inbox/N-0004-falsch.md",
        "line": 1,
        "status": "offen",
        "kind": "wunsch",
        "from": "roboter",
        "about": "",
        "date": "",
        "text": "",
        "result": ""
      },
      {
        "type": "note",
        "id": "N-0006",
        "title": "Den Mod schöner machen.",
        "path": "docs/inbox/N-0006-Gross_Klein.md",
        "line": 10,
        "status": "übernommen",
        "kind": "idee",
        "from": "mensch",
        "about": "mod",
        "date": "2026-12-04",
        "text": "Den Mod schöner machen.",
        "result": "I-0001"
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
        "to": "feature:export"
      },
      {
        "kind": "references",
        "from": "changelog:0.2.0",
        "to": "intent:I-0001"
      },
      {
        "kind": "references",
        "from": "changelog:2026-11-01",
        "to": "intent:I-0003"
      },
      {
        "kind": "uses",
        "from": "component:app",
        "to": "component:app/web"
      },
      {
        "kind": "references",
        "from": "concept:app",
        "to": "concept:app/web"
      },
      {
        "kind": "references",
        "from": "feature:export",
        "to": "adr:ADR-0001"
      },
      {
        "kind": "references",
        "from": "feature:export",
        "to": "concept:."
      },
      {
        "kind": "references",
        "from": "feature:export",
        "to": "intent:I-0001"
      },
      {
        "kind": "implements",
        "from": "intent:I-0001",
        "to": "feature:export"
      },
      {
        "kind": "references",
        "from": "intent:I-0001",
        "to": "adr:ADR-0001"
      },
      {
        "kind": "covers",
        "from": "intent:I-0001#T1",
        "to": "feature:export#AC-01"
      },
      {
        "kind": "covers",
        "from": "intent:I-0001#T1",
        "to": "feature:export#AC-03"
      },
      {
        "kind": "references",
        "from": "note:N-0001",
        "to": "feature:export"
      }
    ],
    "findings": [
      {
        "path": "CHANGELOG.md",
        "line": 3,
        "kind": "hint",
        "message": "Eintrag „[Unreleased]“ hat keine Punkte."
      },
      {
        "path": "CHANGELOG.md",
        "line": 10,
        "kind": "hint",
        "message": "Intent I-0099 gibt es nicht."
      },
      {
        "path": "CONCEPT.md",
        "line": null,
        "kind": "hint",
        "message": "Abschnitt „Lösungsansatz“ fehlt."
      },
      {
        "path": "CONCEPT.md",
        "line": null,
        "kind": "hint",
        "message": "Abschnitt „Mission“ fehlt."
      },
      {
        "path": "CONCEPT.md",
        "line": null,
        "kind": "hint",
        "message": "Abschnitt „Nutzen und Mehrwert“ fehlt."
      },
      {
        "path": "CONCEPT.md",
        "line": null,
        "kind": "hint",
        "message": "Abschnitt „Problem“ fehlt."
      },
      {
        "path": "CONCEPT.md",
        "line": null,
        "kind": "hint",
        "message": "Abschnitt „Strategie“ fehlt."
      },
      {
        "path": "CONCEPT.md",
        "line": null,
        "kind": "hint",
        "message": "Abschnitt „Vision“ fehlt."
      },
      {
        "path": "app/CONCEPT.md",
        "line": 31,
        "kind": "error",
        "message": "Abschnitt „Strategie“ steht doppelt (zuerst in Zeile 27)."
      },
      {
        "path": "app/CONCEPT.md",
        "line": 34,
        "kind": "hint",
        "message": "Abschnitt „Notizen“ gehört nicht zum Schema der Vorlage."
      },
      {
        "path": "app/web/CONCEPT.md",
        "line": null,
        "kind": "hint",
        "message": "Abschnitt „Lösungsansatz“ fehlt."
      },
      {
        "path": "app/web/CONCEPT.md",
        "line": null,
        "kind": "hint",
        "message": "Abschnitt „Mission“ fehlt."
      },
      {
        "path": "app/web/CONCEPT.md",
        "line": null,
        "kind": "hint",
        "message": "Abschnitt „Nutzen und Mehrwert“ fehlt."
      },
      {
        "path": "app/web/CONCEPT.md",
        "line": null,
        "kind": "hint",
        "message": "Abschnitt „Strategie“ fehlt."
      },
      {
        "path": "app/web/CONCEPT.md",
        "line": null,
        "kind": "hint",
        "message": "Abschnitt „Ziel“ fehlt."
      },
      {
        "path": "app/web/CONCEPT.md",
        "line": 6,
        "kind": "hint",
        "message": "Abschnitt „Vision“ ist leer."
      },
      {
        "path": "docs/adr/ADR-0002-open.md",
        "line": null,
        "kind": "hint",
        "message": "Status fehlt (Zeile „Entscheidungsstatus: …“)."
      },
      {
        "path": "docs/features/broken.md",
        "line": null,
        "kind": "error",
        "message": "Abschnitt „Akzeptanzkriterien“ fehlt."
      },
      {
        "path": "docs/features/broken.md",
        "line": 1,
        "kind": "hint",
        "message": "Feature ohne Kennung (F-0001 …); alle Features umstellen: leno migrate feature-ids."
      },
      {
        "path": "docs/features/broken.md",
        "line": 6,
        "kind": "hint",
        "message": "Abschnitt „Kriterien“ gehört nicht zum Schema der Vorlage."
      },
      {
        "path": "docs/features/export.md",
        "line": 1,
        "kind": "hint",
        "message": "Feature ohne Kennung (F-0001 …); alle Features umstellen: leno migrate feature-ids."
      },
      {
        "path": "docs/features/export.md",
        "line": 28,
        "kind": "hint",
        "message": "Abschnitt „Notizen“ gehört nicht zum Schema der Vorlage."
      },
      {
        "path": "docs/features/export.md",
        "line": 31,
        "kind": "hint",
        "message": "Abschnitt „Verweise und offene Fachfragen“ ist leer."
      },
      {
        "path": "docs/features/twice.md",
        "line": 1,
        "kind": "hint",
        "message": "Feature ohne Kennung (F-0001 …); alle Features umstellen: leno migrate feature-ids."
      },
      {
        "path": "docs/features/twice.md",
        "line": 8,
        "kind": "error",
        "message": "Kennung AC-01 ist doppelt (zuerst in Zeile 7)."
      },
      {
        "path": "docs/features/twice.md",
        "line": 9,
        "kind": "error",
        "message": "Akzeptanzkriterium ohne Kennung (AC-01 …)."
      },
      {
        "path": "docs/inbox/N-0002-ohne-ergebnis.md",
        "line": 6,
        "kind": "error",
        "message": "Status „erledigt“ ohne Ergebnis (result: Commit der Korrektur)."
      },
      {
        "path": "docs/inbox/N-0003-verworfen.md",
        "line": 5,
        "kind": "hint",
        "message": "Bezug „I-0099“ gibt es im Repo nicht."
      },
      {
        "path": "docs/inbox/N-0004-falsch.md",
        "line": 1,
        "kind": "error",
        "message": "Bezug fehlt (about: z. B. ein Pfad, eine Kennung wie F-0003, ein Skill, ein leno-Befehl oder mod)."
      },
      {
        "path": "docs/inbox/N-0004-falsch.md",
        "line": 1,
        "kind": "hint",
        "message": "Datum fehlt (date: JJJJ-MM-TT)."
      },
      {
        "path": "docs/inbox/N-0004-falsch.md",
        "line": 1,
        "kind": "hint",
        "message": "Text fehlt."
      },
      {
        "path": "docs/inbox/N-0004-falsch.md",
        "line": 2,
        "kind": "error",
        "message": "Der Dateiname nennt N-0004, der Kopf N-0005; beides muss übereinstimmen."
      },
      {
        "path": "docs/inbox/N-0004-falsch.md",
        "line": 3,
        "kind": "error",
        "message": "Art „wunsch“ ist unbekannt; erlaubt: idee, feedback, fehler."
      },
      {
        "path": "docs/inbox/N-0004-falsch.md",
        "line": 4,
        "kind": "error",
        "message": "Herkunft „roboter“ ist unbekannt; erlaubt: mensch, agent."
      },
      {
        "path": "docs/inbox/N-0004-falsch.md",
        "line": 5,
        "kind": "error",
        "message": "Status „offen“ ist unbekannt; erlaubt: neu, übernommen, erledigt, verworfen."
      },
      {
        "path": "docs/inbox/N-0006-Gross_Klein.md",
        "line": 1,
        "kind": "error",
        "message": "Dateiname „N-0006-Gross_Klein.md“ hat nicht die Form N-0001-<slug>.md; der Slug besteht nur aus a-z, Ziffern und Bindestrichen."
      },
      {
        "path": "docs/intents/I-0001-export.md",
        "line": 16,
        "kind": "error",
        "message": "Task T2 nennt AC-99; das gibt es im Feature „export“ nicht."
      },
      {
        "path": "docs/intents/I-0002-missing.md",
        "line": 6,
        "kind": "error",
        "message": "Feature „gibtsnicht“ gibt es nicht."
      },
      {
        "path": "docs/intents/I-0003-nofeature.md",
        "line": 10,
        "kind": "error",
        "message": "Task T1 nennt AC-01, der Intent aber kein Feature (feature:)."
      },
      {
        "path": "docs/intents/I-0004-broken.md",
        "line": 1,
        "kind": "error",
        "message": "Kein YAML-Frontmatter zwischen zwei „---“-Zeilen gefunden."
      },
      {
        "path": "notes/import.md",
        "line": 1,
        "kind": "hint",
        "message": "Feature ohne Kennung (F-0001 …); alle Features umstellen: leno migrate feature-ids."
      },
      {
        "path": "notes/unknown.md",
        "line": 2,
        "kind": "hint",
        "message": "Objekttyp „gibtsnicht“ im Kopf ist unbekannt."
      },
      {
        "path": "notes/vision.md",
        "line": null,
        "kind": "hint",
        "message": "Abschnitt „Lösungsansatz“ fehlt."
      },
      {
        "path": "notes/vision.md",
        "line": null,
        "kind": "hint",
        "message": "Abschnitt „Mission“ fehlt."
      },
      {
        "path": "notes/vision.md",
        "line": null,
        "kind": "hint",
        "message": "Abschnitt „Nutzen und Mehrwert“ fehlt."
      },
      {
        "path": "notes/vision.md",
        "line": null,
        "kind": "hint",
        "message": "Abschnitt „Problem“ fehlt."
      },
      {
        "path": "notes/vision.md",
        "line": null,
        "kind": "hint",
        "message": "Abschnitt „Strategie“ fehlt."
      },
      {
        "path": "notes/vision.md",
        "line": null,
        "kind": "hint",
        "message": "Abschnitt „Vision“ fehlt."
      }
    ]
  }
}
