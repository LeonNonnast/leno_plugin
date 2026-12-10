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
        "I-0012"
      ]
    }
  ],
  "pending": {
    "since": {
      "hash": "fc12359e01318d2a7d5f5bf404060f16ba24ec91",
      "subject": "chore: I-0012 erledigt, Eintrag im Changelog"
    },
    "count": 18,
    "limit": 200,
    "isLimited": false,
    "isShallow": false,
    "groups": [
      {
        "intent": "I-0014",
        "title": "Eingang für Ideen und Feedback",
        "path": "docs/intents/I-0014-inbox.md",
        "line": 1,
        "status": "done",
        "isKnown": true,
        "count": 9,
        "commits": [
          {
            "hash": "59d9cb6037946cf9ce29bc9dcbbd5896732305ca",
            "subject": "fix: zweites Review zu I-0014 – Pfade mit Zeilenangabe, Testdaten des Mods"
          },
          {
            "hash": "70727057afc235b1650b39548c0ecbb4ef83b256",
            "subject": "fix: Review zu I-0014 – Eingang abgesichert, Kennzahl einheitlich, Ablauf präzisiert"
          },
          {
            "hash": "3e8bc81f0a35ebea6ea989fd47a577a242c5d4ba",
            "subject": "chore: I-0014 zur Prüfung, Testdaten des Mods aktualisiert"
          },
          {
            "hash": "5450532ad76c9c4a1f6b8aa6b53664de35023535",
            "subject": "docs: Eingang in leno-cli, smr und Planungsdateien beschrieben"
          },
          {
            "hash": "b9bf5e1bcd4eb04883899b11bb84d7660b0ebbe3",
            "subject": "feat: Ablauf „Eingang abarbeiten“ im Workflow-Builder"
          },
          {
            "hash": "3090af66e6e0d38f2b8856e738ab0db6b2c6b0cb",
            "subject": "feat: Kennzahl „Eingang: n neu“ und Reiter „Eingang“ im Mod"
          },
          {
            "hash": "c2a4735694cb45b731fdabb95088c86f1e6db79d",
            "subject": "feat: Skill leno-guide mit Anweisung, Behinderungen selbst zu erfassen"
          },
          {
            "hash": "e06cb51255032177ab43cd4de59b3e22d40b8cdf",
            "subject": "test: Feedback zum Plugin landet im Klon des Marketplace-Repos"
          },
          {
            "hash": "b292a3e4afca203cbf1d1863a8c38dc43cad87be",
            "subject": "feat: Objekttyp Eingangseintrag und leno note add"
          }
        ]
      },
      {
        "intent": "I-0013",
        "title": "Workflow-Builder",
        "path": "docs/intents/I-0013-workflow-builder.md",
        "line": 1,
        "status": "done",
        "isKnown": true,
        "count": 9,
        "commits": [
          {
            "hash": "4e467a13bd201a27218ebf7587e19bc3a89dcccc",
            "subject": "chore: I-0013 erledigt"
          },
          {
            "hash": "9e1d5f0a840b7fbfbe916149a6857181da725401",
            "subject": "fix: zweites Review zu I-0013 – Hinweis ohne offene Tasks, Art bei „Offenes bearbeiten“"
          },
          {
            "hash": "b599f4e26d04a76ef660f4f18cc8c2fd83327f11",
            "subject": "fix: Review-Befunde zu I-0013 behoben"
          },
          {
            "hash": "247ce0ea72e74ceda11892ef6a6bea14c7c4a293",
            "subject": "chore: I-0013 zur Prüfung"
          },
          {
            "hash": "854955ebbe8528c1b7448b89a2386f35be442fce",
            "subject": "docs: Abläufe in leno-cli, smr, Vertrag und Feature beschrieben"
          },
          {
            "hash": "07ac04b8682e641d89d7e53a43da4356e3bb8300",
            "subject": "feat: Reiter „Abläufe“ im Mod"
          },
          {
            "hash": "bf09946f088acc6266e6db86dd8ac43ceb89689d",
            "subject": "feat: leno workflows, leno workflow render und leno skills"
          },
          {
            "hash": "08b2ca448a3ed27883634e434b81acab614cb027",
            "subject": "feat: Start-Abläufe und Leitplanken im Leno Guide"
          },
          {
            "hash": "a73f52e726c63de2b6981b2a7877a489eeb6abad",
            "subject": "docs: ADR-0007 Format und Ort der Ablauf-Vorlagen vorgeschlagen"
          }
        ]
      }
    ],
    "notes": []
  },
  "findings": []
}
