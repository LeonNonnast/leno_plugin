// Echte Ausgabe von `leno changelog --json` für dieses Repo (Feature changelog-view, AC-07).
// Erzeugt mit: (cd cli && go test ./internal/changelog -run TestModSelf -self); nicht von Hand ändern.
export const CHANGELOG_SELF = {
  "format": "leno.changelog/1",
  "path": "CHANGELOG.md",
  "exists": true,
  "entries": [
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
          "text": "Projektübersicht als Mod für Claude Code und als Ansicht in VS Code (I-0002).",
          "line": 8,
          "section": "",
          "intents": [
            "I-0002"
          ]
        },
        {
          "text": "Eine Ablage für alle Dokumente unter `docs/` (I-0003).",
          "line": 9,
          "section": "",
          "intents": [
            "I-0003"
          ]
        },
        {
          "text": "Objektmodell der CLI: `leno objects`, `leno validate` und `leno new` für Konzepte, Features, Intents und Entscheidungen (I-0004).",
          "line": 10,
          "section": "",
          "intents": [
            "I-0004"
          ]
        },
        {
          "text": "Startseite mit Kennzahlen und allen Vorhaben (I-0005).",
          "line": 11,
          "section": "",
          "intents": [
            "I-0005"
          ]
        },
        {
          "text": "Reiter „Arbeit“ mit dem Fortschritt je Feature und der Liste „Zu erledigen“ (I-0006).",
          "line": 12,
          "section": "",
          "intents": [
            "I-0006"
          ]
        },
        {
          "text": "Reiter „Architektur“ zeigt die Teile des Repos in zwei Ebenen (I-0007).",
          "line": 13,
          "section": "",
          "intents": [
            "I-0007"
          ]
        },
        {
          "text": "Reiter „Dateien“ zeigt live, welche Dateien der Agent ändert (I-0008).",
          "line": 14,
          "section": "",
          "intents": [
            "I-0008"
          ]
        },
        {
          "text": "Reiter „Worktrees“ zeigt jeden Worktree mit Abstand zur Basis und Zustand (I-0009).",
          "line": 15,
          "section": "",
          "intents": [
            "I-0009"
          ]
        },
        {
          "text": "Mehrere Repos in einem Arbeitsordner, mit Auswahl oben rechts (I-0010).",
          "line": 16,
          "section": "",
          "intents": [
            "I-0010"
          ]
        },
        {
          "text": "Features mit Kennung (`F-0001`) und ein Baum Feature → Intent → Task im Reiter „Arbeit“ (I-0011).",
          "line": 17,
          "section": "",
          "intents": [
            "I-0011"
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
        "I-0011"
      ]
    }
  ],
  "pending": {
    "since": {
      "hash": "ab2843cb29482153f58b781a06a9e678dfbecf79",
      "subject": "docs: CHANGELOG.md mit den Intents I-0001 bis I-0011 angelegt"
    },
    "count": 5,
    "limit": 200,
    "isLimited": false,
    "isShallow": false,
    "groups": [
      {
        "intent": "I-0012",
        "title": "Changelog im Mod",
        "path": "docs/intents/I-0012-changelog-view.md",
        "line": 1,
        "status": "review",
        "isKnown": true,
        "count": 4,
        "commits": [
          {
            "hash": "1c04580d8a86ddff2162430a906570f20cab7cf2",
            "subject": "test: Pflicht changelog folgt dem Ort aus leno.yaml; leno-intent beschreibt es"
          },
          {
            "hash": "c2e09cec613b0a0e7d7dbdf4a04037b7c5165da5",
            "subject": "docs: Reiter und Befehl „changelog“ in smr und leno-cli erklärt"
          },
          {
            "hash": "13f845cbdece143b8780c0c07b2b2471d673f487",
            "subject": "test: Reiter „Changelog“ mit der echten Ausgabe von leno für dieses Repo"
          },
          {
            "hash": "421390165075d04463fc85bc95de88d45e102ee3",
            "subject": "feat: Reiter „Changelog“ im Mod"
          }
        ]
      },
      {
        "intent": null,
        "title": "ohne Intent",
        "path": null,
        "line": 0,
        "status": null,
        "isKnown": false,
        "count": 1,
        "commits": [
          {
            "hash": "43a92f25399a50f60efc7bc05aa47b9bad027882",
            "subject": "chore: I-0012 zur Prüfung"
          }
        ]
      }
    ],
    "notes": []
  },
  "findings": []
}
