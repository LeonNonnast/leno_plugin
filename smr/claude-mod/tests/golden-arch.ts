// Erzeugt aus cli/internal/objects/testdata/arch.golden.json (TestModCopy); nicht von Hand ändern.
export const ARCH_GOLDEN = {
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
    "adr": 0,
    "architecture": 0,
    "changelog": 0,
    "component": 4,
    "concept": 5,
    "discovery": 0,
    "feature": 0,
    "intent": 0,
    "note": 0,
    "findings": 30
  },
  "objects": [
    {
      "type": "component",
      "id": "cli",
      "title": "CLI",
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
          "name": "objects",
          "part": "command",
          "path": "cli/cmd/leno/cmd_objects.go",
          "component": null
        },
        {
          "name": "validate",
          "part": "command",
          "path": "cli/cmd/leno/cmd_validate.go",
          "component": null
        }
      ]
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
      "line": 6,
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
      "title": "Gesamtvorhaben",
      "path": "CONCEPT.md",
      "line": 1,
      "folder": ".",
      "depth": 0,
      "kind": null,
      "uses": [],
      "idea": {
        "text": "",
        "problem": "",
        "goal": "",
        "line": 0
      },
      "sections": [
        {
          "name": "Vision",
          "line": 3,
          "text": "Ein Repo wie dieses: Clients rufen die CLI auf."
        }
      ],
      "message": ""
    },
    {
      "type": "concept",
      "id": "cli",
      "title": "CLI",
      "path": "cli/CONCEPT.md",
      "line": 1,
      "folder": "cli",
      "depth": 1,
      "kind": null,
      "uses": [],
      "idea": {
        "text": "",
        "problem": "",
        "goal": "",
        "line": 0
      },
      "sections": [
        {
          "name": "Vision",
          "line": 3,
          "text": "Ein Werkzeug für alle Fragen."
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
        "text": "",
        "problem": "",
        "goal": "",
        "line": 0
      },
      "sections": [
        {
          "name": "Vision",
          "line": 3,
          "text": "Das Projekt sichtbar machen."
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
        "text": "",
        "problem": "",
        "goal": "",
        "line": 0
      },
      "sections": [
        {
          "name": "Vision",
          "line": 6,
          "text": "Die Übersicht neben dem Chat."
        }
      ],
      "message": ""
    },
    {
      "type": "concept",
      "id": "smr/vscode",
      "title": "VS-Code-Ansicht",
      "path": "smr/vscode/CONCEPT.md",
      "line": 6,
      "folder": "smr/vscode",
      "depth": 2,
      "kind": "client",
      "uses": [
        "cli"
      ],
      "idea": {
        "text": "",
        "problem": "",
        "goal": "",
        "line": 0
      },
      "sections": [
        {
          "name": "Vision",
          "line": 8,
          "text": "Die Übersicht im Explorer."
        }
      ],
      "message": ""
    }
  ],
  "relations": [
    {
      "kind": "uses",
      "from": "component:smr/claude-mod",
      "to": "component:cli"
    },
    {
      "kind": "uses",
      "from": "component:smr/vscode",
      "to": "component:cli"
    }
  ],
  "findings": [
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
      "message": "Abschnitt „Ziel“ fehlt."
    },
    {
      "path": "cli/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Lösungsansatz“ fehlt."
    },
    {
      "path": "cli/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Mission“ fehlt."
    },
    {
      "path": "cli/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Nutzen und Mehrwert“ fehlt."
    },
    {
      "path": "cli/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Problem“ fehlt."
    },
    {
      "path": "cli/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Strategie“ fehlt."
    },
    {
      "path": "cli/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Ziel“ fehlt."
    },
    {
      "path": "smr/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Lösungsansatz“ fehlt."
    },
    {
      "path": "smr/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Mission“ fehlt."
    },
    {
      "path": "smr/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Nutzen und Mehrwert“ fehlt."
    },
    {
      "path": "smr/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Problem“ fehlt."
    },
    {
      "path": "smr/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Strategie“ fehlt."
    },
    {
      "path": "smr/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Ziel“ fehlt."
    },
    {
      "path": "smr/claude-mod/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Lösungsansatz“ fehlt."
    },
    {
      "path": "smr/claude-mod/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Mission“ fehlt."
    },
    {
      "path": "smr/claude-mod/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Nutzen und Mehrwert“ fehlt."
    },
    {
      "path": "smr/claude-mod/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Problem“ fehlt."
    },
    {
      "path": "smr/claude-mod/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Strategie“ fehlt."
    },
    {
      "path": "smr/claude-mod/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Ziel“ fehlt."
    },
    {
      "path": "smr/vscode/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Lösungsansatz“ fehlt."
    },
    {
      "path": "smr/vscode/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Mission“ fehlt."
    },
    {
      "path": "smr/vscode/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Nutzen und Mehrwert“ fehlt."
    },
    {
      "path": "smr/vscode/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Problem“ fehlt."
    },
    {
      "path": "smr/vscode/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Strategie“ fehlt."
    },
    {
      "path": "smr/vscode/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Ziel“ fehlt."
    }
  ]
}
