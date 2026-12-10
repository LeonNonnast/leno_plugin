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
        "I-0016"
      ]
    }
  ],
  "pending": {
    "since": {
      "hash": "0d325f94ae2f8da7aeab834ebeb4e63fe1ea0b51",
      "subject": "docs: I-0001 T8 erledigt, Intent in Prüfung"
    },
    "count": 19,
    "limit": 200,
    "isLimited": false,
    "isShallow": false,
    "groups": [
      {
        "intent": "I-0016",
        "title": "Installation über leno",
        "path": "docs/intents/I-0016-installation.md",
        "line": 1,
        "status": "done",
        "isKnown": true,
        "count": 6,
        "commits": [
          {
            "hash": "c1d5a5408d19e06345bacadc8d14caabff110d09",
            "subject": "fix: nächster Schritt wiederholt --from, --name und --client"
          },
          {
            "hash": "47bd62f294c412d999bf22d66b3c971ae2916cde",
            "subject": "docs: Grenzfälle der Installation und Befehle nach dem Review ergänzt"
          },
          {
            "hash": "37731883a14afa2ae92787bbed999c807192ae41",
            "subject": "fix: Review-Befunde zu leno install, doctor und uninstall"
          },
          {
            "hash": "ce1618294ced2b3e9bdd075cd0863b53b85f98d9",
            "subject": "docs: leno install, doctor und uninstall im Skill leno-cli und in cli/README"
          },
          {
            "hash": "6feb280f450600c798404e07f54cea3e3d21c872",
            "subject": "feat: leno install, doctor und uninstall für Claude Code und Codex"
          },
          {
            "hash": "df9016de95624df565a419571ea6978e9c793f02",
            "subject": "docs: Intent I-0016 und offene Fachfragen der Installation geklärt"
          }
        ]
      },
      {
        "intent": "I-0001",
        "title": "Arbeiten mit Intents über leno",
        "path": "docs/intents/I-0001-intent-workflow.md",
        "line": 1,
        "status": "review",
        "isKnown": true,
        "count": 5,
        "commits": [
          {
            "hash": "bd869bef7260092d3df320416fc9f1199078da83",
            "subject": "test: Mod-Tests hängen nicht mehr am Stand von I-0001"
          },
          {
            "hash": "37a805896a9f52ea5bbf133513469d81998e21b7",
            "subject": "test: Testdaten des Mods nach dem Merge von I-0001 neu erzeugt"
          },
          {
            "hash": "c384c57d0ce1b48f18eb62ff442531073d6067e7",
            "subject": "fix: leno-cli verlinkt das CI-Beispiel nicht mehr aus dem Plugin hinaus"
          },
          {
            "hash": "7d311825060a766114babf915fc8b6b7db7e4ecf",
            "subject": "fix: Plugin leno-guide verlinkt nur in sich, Version 0.4.0"
          },
          {
            "hash": "e0922a2e3eb0e473f831b1260e39de588b61e57d",
            "subject": "fix: Hooks finden leno wie der Mod und melden ein Fehlen nur beim Start"
          }
        ]
      },
      {
        "intent": "I-0003",
        "title": "Eine Ablage für Dokumente",
        "path": "docs/intents/I-0003-docs-layout.md",
        "line": 1,
        "status": "in_progress",
        "isKnown": true,
        "count": 4,
        "commits": [
          {
            "hash": "f976b361f9ef3f4bda5197211d342e6d118b403a",
            "subject": "test: Testdaten des Mods nach dem Merge von I-0003 neu erzeugt"
          },
          {
            "hash": "a06c41e230399178a6fd7a3fea861582ae9c7b21",
            "subject": "fix: Re-Review-Befunde zum CI-Workflow behoben"
          },
          {
            "hash": "490298690a280eab35aa2f4bcc1a3d818317ff20",
            "subject": "fix: Review-Befunde zum CI-Workflow behoben"
          },
          {
            "hash": "465202974e8c6914f87779e35e3df47a4f778ec5",
            "subject": "ci: GitHub-Actions-Workflow prüft Pull Requests mit leno check range"
          }
        ]
      },
      {
        "intent": "I-0007",
        "title": "Architektur in zwei Ebenen",
        "path": "docs/intents/I-0007-architecture-view.md",
        "line": 1,
        "status": "done",
        "isKnown": true,
        "count": 4,
        "commits": [
          {
            "hash": "48732b79e9ccec845ec30ca2265bc904e490f0df",
            "subject": "test: Testdaten des Mods nach dem Merge von I-0007 neu erzeugt"
          },
          {
            "hash": "d13376260d0bd951e66a2d19f4e861771f7fd889",
            "subject": "docs: I-0007 abgeschlossen"
          },
          {
            "hash": "bf706aaabee500e3209273332cc60a2a3b097ee1",
            "subject": "fix: Review-Befunde zu I-0007 T4 behoben"
          },
          {
            "hash": "b0f2fb810d8c6746dd44d51a8c530c972301a23d",
            "subject": "feat: Architektur zeigt „Clients (Mod, VS-Code-Ansicht) → CLI (Befehle)“"
          }
        ]
      }
    ],
    "notes": []
  },
  "findings": []
}
