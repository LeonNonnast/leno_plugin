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
    "since": null,
    "count": 72,
    "limit": 200,
    "isLimited": false,
    "isShallow": false,
    "groups": [
      {
        "intent": "I-0015",
        "title": "Arbeit als Baum je Feature",
        "path": "docs/intents/I-0015-feature-tree.md",
        "line": 1,
        "status": "review",
        "isKnown": true,
        "count": 11,
        "commits": [
          {
            "hash": "2202fe4d8b32f033f952cfefe3cf23812d660019",
            "subject": "fix: Reiter Arbeit nach Review zu I-0015"
          },
          {
            "hash": "57db8a02512232cbf3b7d4fd90755cfc447c9b32",
            "subject": "fix: leno show und adr accept nach Review zu I-0015"
          },
          {
            "hash": "78d618dff559de106d89c13a56e88c0b287f8b75",
            "subject": "chore: I-0015 zur Prüfung"
          },
          {
            "hash": "a9a975f265acdf67e2ad9f0778a6864db0c3eaa5",
            "subject": "docs: leno show, nächster Schritt nach dem Annehmen und Baum je Feature beschrieben"
          },
          {
            "hash": "3ab86428d4fb83f54a20452b5954a0ecab1447f2",
            "subject": "feat: Mod zeigt nach dem Annehmen den nächsten Schritt"
          },
          {
            "hash": "7f04659959541cb335cf3e28f812b8f2b5fc44e1",
            "subject": "feat: Details per Klick im Reiter Arbeit aus leno show"
          },
          {
            "hash": "84708343cfd98a7d7759133e36cabf5aba3657ea",
            "subject": "feat: Filter „Offen“/„Alle“ im Reiter Arbeit"
          },
          {
            "hash": "762663edcaac9e50a27dbb30def73e4349dd1ac3",
            "subject": "feat: Reiter Arbeit als Baum je Feature mit Gruppen"
          },
          {
            "hash": "bb2a8cae0399057871e1777cf0ffe406a14c88e3",
            "subject": "feat: leno adr accept nennt den nächsten Schritt"
          },
          {
            "hash": "d2772da4a19517a01a7a7118267e22d1a5fb03c3",
            "subject": "feat: leno show liefert Details zu Entscheidung, Intent und Feature"
          },
          {
            "hash": "9851e30ff31dff5aa9305e48d24016462334a244",
            "subject": "docs: Planung angelegt – Arbeit als Baum je Feature (F-0016, I-0015)"
          }
        ]
      },
      {
        "intent": "I-0011",
        "title": "Feature-IDs und verschachtelte Übersicht",
        "path": "docs/intents/I-0011-feature-ids.md",
        "line": 1,
        "status": "review",
        "isKnown": true,
        "count": 9,
        "commits": [
          {
            "hash": "a106590b356959edc545889c1dbc41b9d500a536",
            "subject": "fix: Review-Befunde zu I-0011 behoben"
          },
          {
            "hash": "1d4a41a04a6349e1b3d3c22a0126b0024b599e8a",
            "subject": "chore: I-0011 zur Prüfung"
          },
          {
            "hash": "494a12dd4f126f6c309a4cbe05ec057338572b5c",
            "subject": "docs: Kennung, Baum und Suche nach leno in Skills und Beschreibungen"
          },
          {
            "hash": "54ac59733d0e27c0c08af02438af495eb4b09f4e",
            "subject": "feat: Reiter Arbeit als Baum, leno auch aus ~/go/bin, Kennzahl geänderte Dateien"
          },
          {
            "hash": "332f6f77f961c0eb01a1540e6e5ef60602662262",
            "subject": "docs: Repo mit leno migrate feature-ids auf Feature-Kennungen umgestellt"
          },
          {
            "hash": "c7c7d7c60712aed16c0dc48830bc094c2fe3f6e9",
            "subject": "feat: Feature-Kennungen in leno – lesen, prüfen, vergeben, umstellen"
          },
          {
            "hash": "5fd9394ae0a947bed2fb4230e9d5ff77913512ae",
            "subject": "Review Planung: Übergang für feature:, eine Regel für Task-Zeilen, Pflicht changelog als Bestand"
          },
          {
            "hash": "7e22f54a79efa75686fec2e1b28033855e6b6f9f",
            "subject": "Review Planung: Eingang, Workflow-Builder, Changelog und Feature-IDs geschärft"
          },
          {
            "hash": "bd0463c47ca8a6b46b8f7f2ae237548cca6f010d",
            "subject": "Planung: Feature-IDs, verschachtelte Übersicht, Changelog, Workflow-Builder, Eingang"
          }
        ]
      },
      {
        "intent": "I-0001",
        "title": "Arbeiten mit Intents über leno",
        "path": "docs/intents/I-0001-intent-workflow.md",
        "line": 1,
        "status": "in_progress",
        "isKnown": true,
        "count": 10,
        "commits": [
          {
            "hash": "39665ba9ba5e708ae71b61214802a0f3e15ffb8f",
            "subject": "fix: Intent-IDs in parallelen Worktrees, Hooks blockieren nicht bei Exit 2"
          },
          {
            "hash": "9e099a3c2a7068a5e4bf5460c7ea22ca1186796d",
            "subject": "fix: Review-Befunde zu I-0001 behoben"
          },
          {
            "hash": "8da286187e94d8fa9fb58a5f7dec22cb69dda281",
            "subject": "docs: Skills und README beschreiben das Arbeiten mit Intents über leno"
          },
          {
            "hash": "7e280b904f1f26e2acc9b800d6b90749ed7bc105",
            "subject": "feat: leno check commit-msg und range liefern auf Wunsch JSON"
          },
          {
            "hash": "d10ceeea9b538cda34d837ab60036912bb86d6ad",
            "subject": "feat: Agenten-Hooks im Plugin leno-guide für Sitzungshinweis und Sperre"
          },
          {
            "hash": "eba68f42c6db4ee8d5fc2e31076279465056190e",
            "subject": "feat: leno intent new, current, guard und L7 in der Commit-Prüfung"
          },
          {
            "hash": "f546a9501270876bcbb3e76d95353b92ee5805f6",
            "subject": "feat: Intent-Vorlage und Schema kennen feature: und covers:"
          },
          {
            "hash": "0af562631dcca11eebd3dbdfaea69275a1a5527e",
            "subject": "docs: Entscheidungen zu Sperre, aktivem Intent und fehlendem leno als Vorschlag"
          },
          {
            "hash": "58da7170436ebd55c6dab137ecd73f359d7d6e1a",
            "subject": "feat: Prüflogik für Intents in der Go-CLI leno"
          },
          {
            "hash": "d3681965814e8a4585b1f322eaa8ac9a9f39ac5a",
            "subject": "docs: Planung I-0001 – Arbeiten mit Intents über leno"
          }
        ]
      },
      {
        "intent": "I-0010",
        "title": "Mehrere Repos in einem Arbeitsordner",
        "path": "docs/intents/I-0010-multi-repo.md",
        "line": 1,
        "status": "done",
        "isKnown": true,
        "count": 5,
        "commits": [
          {
            "hash": "df33aaa7de3c4fdf13cd7380b7958a1502cf943a",
            "subject": "Review I-0010: Repo-Liste robust, Worktrees nur einmal in der Summe"
          },
          {
            "hash": "5e9e7679ebedb11c3a8dc47d2cc86d2e5ca8ea7a",
            "subject": "Mod: Repos und gewähltes Repo nach dem ersten Lesen gleichzeitig lesen"
          },
          {
            "hash": "4c0f6544ba567f8b97928f1abaf5d3de1d5c595d",
            "subject": "Doku: mehrere Repos in einem Arbeitsordner"
          },
          {
            "hash": "02c5c4d4c3505ad09cdeae87a68cee9bef9f7e46",
            "subject": "Mod: Auswahl der Repos oben rechts, gilt für alle Reiter"
          },
          {
            "hash": "fbffc119ad64b274811562679a4ece1ffaf9b2bb",
            "subject": "leno overview --workspace: Übersicht je Repo und als Summe"
          }
        ]
      },
      {
        "intent": "I-0007",
        "title": "Architektur in zwei Ebenen",
        "path": "docs/intents/I-0007-architecture-view.md",
        "line": 1,
        "status": "in_progress",
        "isKnown": true,
        "count": 4,
        "commits": [
          {
            "hash": "20d7c77850fd1e1b7381cb87a891b1887e3fade0",
            "subject": "fix: Review-Befunde zu I-0007 (Rahmen, Klickziele, Hooks-Pfade, Filter, AC-08)"
          },
          {
            "hash": "c84d5749a09cb1a36dca7237c94f56f8bd78ea0c",
            "subject": "docs: kind und uses im Konzeptkopf, Reiter Architektur beschrieben"
          },
          {
            "hash": "5bc46cecc38c66339cdc8ea26f222d8e3c5c142b",
            "subject": "feat: Reiter Architektur im Mod mit zwei Ebenen"
          },
          {
            "hash": "e0d3d83fbcffb5b925c4db57359f227eeb4d1209",
            "subject": "feat: Objekttyp Komponente mit Art, Kindern und Beziehungen"
          }
        ]
      },
      {
        "intent": "I-0005",
        "title": "Startseite der Projektübersicht",
        "path": "docs/intents/I-0005-overview-start.md",
        "line": 1,
        "status": "done",
        "isKnown": true,
        "count": 6,
        "commits": [
          {
            "hash": "c4136c98337e90b1a37c05e1395fbe2bee9ca646",
            "subject": "fix: Review-Befunde zu I-0005 (Idee, leere Abschnitte, Titel, unlesbares Konzept, Kennzahlen)"
          },
          {
            "hash": "0d8bb778db8ab75b7587008ebf4bba192f941da0",
            "subject": "docs: Startseite in der Beschreibung von smr erklärt"
          },
          {
            "hash": "44bf76533d9ad4dd80fd69372f199b44cc73c045",
            "subject": "feat: Startseite im Mod mit Kennzahlen und aufklappbaren Vorhaben"
          },
          {
            "hash": "f8ce9ede54ae90f0f66645ffc7d470454f34f130",
            "subject": "feat: leno overview liefert Kennzahlen und Konzepte in einem Aufruf"
          },
          {
            "hash": "b5c5225c0d5e9a27234c86724f3fcec9865454e8",
            "subject": "feat: Objekttyp Konzept vollständig (Erkennen, Auslesen, Prüfen)"
          },
          {
            "hash": "a0e90109bb0d8f48e64fdf29308017db9e5e6316",
            "subject": "docs: Konzepte für smr, Mod und VS-Code-Ansicht"
          }
        ]
      },
      {
        "intent": "I-0006",
        "title": "Arbeit und Fortschritt",
        "path": "docs/intents/I-0006-work-progress.md",
        "line": 1,
        "status": "done",
        "isKnown": true,
        "count": 6,
        "commits": [
          {
            "hash": "98897a2e9bf7d5fd9c24c3e3a88c225040390bcd",
            "subject": "fix: Statuszeile im ADR außerhalb von Code-Blöcken und Kommentaren"
          },
          {
            "hash": "f0160e6e3c5e9a79ff125921608f18463438d4f4",
            "subject": "fix: Review-Befunde zu I-0006 (Statuszeile, Zitate, Meldung, Begriffe, Einträge ohne Datei)"
          },
          {
            "hash": "72822091af9820c5150a2ecb20d70af19e7c3e1f",
            "subject": "docs: Reiter „Arbeit“ in der Beschreibung von smr erklärt"
          },
          {
            "hash": "ad73e38dd9a90c33746d71baebf57c0f468187c5",
            "subject": "feat: Reiter „Arbeit“ mit Fortschritt, Liste „Zu erledigen“, annehmen und bearbeiten"
          },
          {
            "hash": "6e15b0091d62ff5366063ff83aeb64cc75592701",
            "subject": "feat: Fortschritt je Feature und offene Vorschläge in leno objects"
          },
          {
            "hash": "64a81b987f9f6197da8185db357f59888a2d130a",
            "subject": "feat: leno adr accept nimmt eine Entscheidung an und prüft danach"
          }
        ]
      },
      {
        "intent": "I-0008",
        "title": "Geänderte Dateien live",
        "path": "docs/intents/I-0008-files-view.md",
        "line": 1,
        "status": "done",
        "isKnown": true,
        "count": 5,
        "commits": [
          {
            "hash": "d5c280aca9292a6cbc79f8e82112e63068ffa9ac",
            "subject": "fix: leno files fasst doppelte Pfade in linearer Zeit zusammen"
          },
          {
            "hash": "4f205f1bb039509fb86b51a890fceb4a9d0627d9",
            "subject": "fix: Review-Befunde zu I-0008 (Sperren, doppelte Pfade, Wurzel, Ordner)"
          },
          {
            "hash": "895b2ca0863ee0015e7d70df5279326850213660",
            "subject": "docs: Reiter „Dateien“ in smr erklärt; I-0008 zur Prüfung"
          },
          {
            "hash": "fa797cb8e25d855386d2addfbb757e3c48e1cc76",
            "subject": "feat: Reiter „Dateien“ zeigt geänderte Dateien live"
          },
          {
            "hash": "a9857d05f21524fc30f2ea3c9e0f4f75dfff4831",
            "subject": "feat: leno files liefert die geänderten Dateien aus git status"
          }
        ]
      },
      {
        "intent": "I-0009",
        "title": "Worktrees im Blick",
        "path": "docs/intents/I-0009-worktrees-view.md",
        "line": 1,
        "status": "done",
        "isKnown": true,
        "count": 4,
        "commits": [
          {
            "hash": "ff06727d2d2f61602ee0691329191a9eed16d708",
            "subject": "fix: Review-Befunde zu I-0009 (Sperren, Steuerzeichen, Haupt-Worktree, Laden im Mod)"
          },
          {
            "hash": "feed69fbfd43e8340825c2ac8807a48087cb3a33",
            "subject": "docs: Reiter „Worktrees“ in smr erklärt, offene Fachfragen im Feature"
          },
          {
            "hash": "7fc11dbed87a02957d839f7077c86414788e6bd9",
            "subject": "feat: Reiter „Worktrees“ im Mod und Kennzahl aktiver Worktrees"
          },
          {
            "hash": "7c462aecb98372c11f5ffdb08a5cb5c4aeceebec",
            "subject": "feat: leno worktrees zeigt Worktrees mit Abstand zur Basis und Zustand"
          }
        ]
      },
      {
        "intent": "I-0004",
        "title": "Objektmodell und Befehle der CLI",
        "path": "docs/intents/I-0004-object-model.md",
        "line": 1,
        "status": "in_progress",
        "isKnown": true,
        "count": 5,
        "commits": [
          {
            "hash": "5324f821aa1c53e477a863faff44c8072c92dbd7",
            "subject": "fix: leno new --dir nur für Konzepte"
          },
          {
            "hash": "87324311632e355481bd97d1218160b8d8980dcb",
            "subject": "fix: Review-Befunde zu I-0004 (Titel im Kopf, Eingaben, Filter, Begriffe)"
          },
          {
            "hash": "1ec8d02b9ac44d34454463866dd83c8727a6c6c4",
            "subject": "feat: leno new ersetzt create.py; Skill leno-cli als Befehlsreferenz"
          },
          {
            "hash": "d29adfe5dce2422b1ce23acbbe06944dd23824cf",
            "subject": "feat: Mod liest leno objects, Reiter als Gerüst; Vertrag leno.objects/1"
          },
          {
            "hash": "8741309f58fc3cc8954066cb26d7d88921a01035",
            "subject": "feat: Objektmodell in leno – objects, validate, new"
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
        "count": 1,
        "commits": [
          {
            "hash": "fa38ac64dd02184bcb3b3abbfec7fc8820041067",
            "subject": "feat: eine Ablage unter docs/, Planung I-0003 bis I-0010"
          }
        ]
      },
      {
        "intent": "I-0002",
        "title": "Projektübersicht sichtbar machen",
        "path": "docs/intents/I-0002-project-overview.md",
        "line": 1,
        "status": "done",
        "isKnown": true,
        "count": 1,
        "commits": [
          {
            "hash": "8f99c59dc6f83a52fb00625fee1bb53d210cda7f",
            "subject": "feat: Projektübersicht als Claude-Code-Mod und VS-Code-Ansicht"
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
        "count": 5,
        "commits": [
          {
            "hash": "5f734c31ade6513ebdd15cd7188f5223a605c4a7",
            "subject": "chore: I-0001 zur Prüfung"
          },
          {
            "hash": "e74dc2a17edea40439e3f401b278e374682ed1fe",
            "subject": "chore: I-0005 zur Prüfung"
          },
          {
            "hash": "995bd0805edc7d352f958d9994ab96e6408613c1",
            "subject": "chore: I-0005 beginnt"
          },
          {
            "hash": "36b0fae11da2ca1a3a0e09416c0625c541f2c410",
            "subject": "feat: leno-intent und leno-setup übernommen"
          },
          {
            "hash": "3a2fe08b9b4a03fb19290cf87c88d941ae653c03",
            "subject": "chore: Grundgerüst my_plugins"
          }
        ]
      }
    ],
    "notes": [
      "CHANGELOG.md ist noch in keinem Commit: Gezählt wird seit Beginn."
    ]
  },
  "findings": []
}
