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
        },
        {
          "text": "Reiter „Changelog“ zeigt die Einträge aus `CHANGELOG.md` und was noch fehlt; `leno changelog` liefert dasselbe (I-0012).",
          "line": 18,
          "section": "",
          "intents": [
            "I-0012"
          ]
        },
        {
          "text": "Reiter „Abläufe“ setzt einen Auftrag an den Agenten Schritt für Schritt zusammen; `leno workflows`, `leno workflow render` und `leno skills` liefern dasselbe (I-0013).",
          "line": 19,
          "section": "",
          "intents": [
            "I-0013"
          ]
        },
        {
          "text": "Eingang für Ideen, Feedback und Fehler: `leno note add` hält sie fest, der Reiter „Eingang“ zeigt sie nach Status (I-0014).",
          "line": 20,
          "section": "",
          "intents": [
            "I-0014"
          ]
        },
        {
          "text": "Reiter „Arbeit“ als Baum je Feature mit Kriterien, Fragen und Entscheidungen und Tasks, Filter „Offen“/„Alle“ und Details per Klick aus `leno show`; nach „annehmen“ nennt `leno adr accept` den nächsten Schritt und committet nie selbst (I-0015).",
          "line": 21,
          "section": "",
          "intents": [
            "I-0015"
          ]
        },
        {
          "text": "Nach dem Erfassen nennt `leno note add` den nächsten Schritt wie `leno adr accept`; `leno note next` und der Reiter „Eingang“ zeigen ihn für noch nicht committete Einträge, ohne aktiven Intent mit Knopf für die Commit-Anweisung (I-0017).",
          "line": 22,
          "section": "",
          "intents": [
            "I-0017"
          ]
        },
        {
          "text": "Nacharbeit an erledigten Intents über einen Folge-Intent (`leno intent new --followup`); die Commit-Prüfung nennt diesen Weg und prüft bei `git commit --amend` den ganzen Commit (I-0017).",
          "line": 23,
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
        "I-0017"
      ]
    }
  ],
  "pending": {
    "since": {
      "hash": "4ba86ff863feceeebbe1d86b3b36ed34e503d7ef",
      "subject": "docs: Changelog um I-0013, I-0014 und I-0015 ergänzt"
    },
    "count": 9,
    "limit": 200,
    "isLimited": false,
    "isShallow": false,
    "groups": [
      {
        "intent": "I-0017",
        "title": "Nacharbeiten an der Commit-Prüfung und am Eingang",
        "path": "docs/intents/I-0017-followups.md",
        "line": 1,
        "status": "review",
        "isKnown": true,
        "count": 7,
        "commits": [
          {
            "hash": "79537d039980aee902ba032becaab7f7fc60902f",
            "subject": "test: Testdaten aus leno show ohne Branch-Liste"
          },
          {
            "hash": "31da4b4730990c11a6cfc57a1d1924d1619f6fdf",
            "subject": "fix: L3 prüft bei git commit --amend den ganzen Commit (N-0003)"
          },
          {
            "hash": "58d1b74a6cc68eaf62d3941a14302f7d73c956c6",
            "subject": "fix: Skill leno-intent nennt den Aufruf nur über leno-cli"
          },
          {
            "hash": "ec50a369827320bd7ebd40830498bb71f4e47ad3",
            "subject": "feat: Folge-Intent für Nacharbeit an erledigten Intents"
          },
          {
            "hash": "1badf35fe5db9281dc0a8c53cfcb0d9c59335ef0",
            "subject": "feat: Reiter Eingang zeigt den nächsten Schritt nach dem Erfassen"
          },
          {
            "hash": "f13b14077a59cdc48d3c20ab3fb05d802d5b8d84",
            "subject": "feat: leno note add nennt den nächsten Schritt, leno note next"
          },
          {
            "hash": "b4f723500999fba8c27bb0d894be530e0bcd3cc6",
            "subject": "docs: Intent I-0017 geplant, Kriterien für die Nacharbeiten ergänzt"
          }
        ]
      },
      {
        "intent": "I-0004",
        "title": "Objektmodell und Befehle der CLI",
        "path": "docs/intents/I-0004-object-model.md",
        "line": 1,
        "status": "done",
        "isKnown": true,
        "count": 1,
        "commits": [
          {
            "hash": "ac5815177621cd84b951621bbfcfe54a71ddc3ae",
            "subject": "test: Testdaten des Mods nach den Statuskorrekturen neu erzeugt"
          }
        ]
      },
      {
        "intent": "I-0011",
        "title": "Feature-IDs und verschachtelte Übersicht",
        "path": "docs/intents/I-0011-feature-ids.md",
        "line": 1,
        "status": "done",
        "isKnown": true,
        "count": 1,
        "commits": [
          {
            "hash": "ac5815177621cd84b951621bbfcfe54a71ddc3ae",
            "subject": "test: Testdaten des Mods nach den Statuskorrekturen neu erzeugt"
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
            "hash": "88d33866ecd2e40603f94cafe34885a4c8e8e39e",
            "subject": "fix: Review-Befunde aus dem Merge von I-0015 behoben"
          }
        ]
      }
    ],
    "notes": []
  },
  "findings": []
}
