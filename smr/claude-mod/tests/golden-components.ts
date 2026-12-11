// Erzeugt aus cli/internal/objects/testdata/components.golden.json (TestModCopy); nicht von Hand ändern.
export const COMPONENTS_GOLDEN = {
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
    "component": 10,
    "concept": 6,
    "discovery": 0,
    "feature": 0,
    "intent": 0,
    "note": 0,
    "findings": 48
  },
  "objects": [
    {
      "type": "component",
      "id": "broken",
      "title": "broken",
      "path": "broken/package.json",
      "line": 1,
      "kind": "other",
      "kindFrom": "none",
      "dir": "broken",
      "concept": null,
      "manifest": "broken/package.json",
      "parent": null,
      "children": []
    },
    {
      "type": "component",
      "id": "docs-only",
      "title": "docs-only",
      "path": "docs-only/CONCEPT.md",
      "line": 1,
      "kind": "other",
      "kindFrom": "none",
      "dir": "docs-only",
      "concept": "docs-only/CONCEPT.md",
      "manifest": null,
      "parent": null,
      "children": []
    },
    {
      "type": "component",
      "id": "ext",
      "title": "ext",
      "path": "ext/package.json",
      "line": 1,
      "kind": "client",
      "kindFrom": "manifest",
      "dir": "ext",
      "concept": null,
      "manifest": "ext/package.json",
      "parent": null,
      "children": []
    },
    {
      "type": "component",
      "id": "lib",
      "title": "lib",
      "path": "lib/go.mod",
      "line": 1,
      "kind": "other",
      "kindFrom": "none",
      "dir": "lib",
      "concept": null,
      "manifest": "lib/go.mod",
      "parent": null,
      "children": [
        {
          "name": "Unterteil",
          "part": "component",
          "path": "lib/sub/CONCEPT.md",
          "component": "lib/sub"
        },
        {
          "name": "lib",
          "part": "package",
          "path": "lib/lib.go",
          "component": null
        },
        {
          "name": "a",
          "part": "package",
          "path": "lib/a/a.go",
          "component": null
        }
      ]
    },
    {
      "type": "component",
      "id": "lib/sub",
      "title": "Unterteil",
      "path": "lib/sub/CONCEPT.md",
      "line": 1,
      "kind": "other",
      "kindFrom": "none",
      "dir": "lib/sub",
      "concept": "lib/sub/CONCEPT.md",
      "manifest": null,
      "parent": "lib",
      "children": []
    },
    {
      "type": "component",
      "id": "named",
      "title": "Benannt",
      "path": "named/CONCEPT.md",
      "line": 1,
      "kind": "client",
      "kindFrom": "manifest",
      "dir": "named",
      "concept": "named/CONCEPT.md",
      "manifest": "named/package.json",
      "parent": null,
      "children": []
    },
    {
      "type": "component",
      "id": "plug",
      "title": "plug",
      "path": "plug/.claude-plugin/plugin.json",
      "line": 1,
      "kind": "plugin",
      "kindFrom": "manifest",
      "dir": "plug",
      "concept": null,
      "manifest": "plug/.claude-plugin/plugin.json",
      "parent": null,
      "children": []
    },
    {
      "type": "component",
      "id": "tool",
      "title": "Werkzeug",
      "path": "tool/CONCEPT.md",
      "line": 4,
      "kind": "cli",
      "kindFrom": "manifest",
      "dir": "tool",
      "concept": "tool/CONCEPT.md",
      "manifest": "tool/go.mod",
      "parent": null,
      "children": [
        {
          "name": "tool",
          "part": "program",
          "path": "tool/cmd/tool/main.go",
          "component": null
        }
      ]
    },
    {
      "type": "component",
      "id": "ui",
      "title": "Oberflächenbausteine",
      "path": "ui/CONCEPT.md",
      "line": 5,
      "kind": "other",
      "kindFrom": "none",
      "dir": "ui",
      "concept": "ui/CONCEPT.md",
      "manifest": "ui/package.json",
      "parent": null,
      "children": []
    },
    {
      "type": "component",
      "id": "web",
      "title": "Web",
      "path": "web/CONCEPT.md",
      "line": 7,
      "kind": "client",
      "kindFrom": "concept",
      "dir": "web",
      "concept": "web/CONCEPT.md",
      "manifest": "web/package.json",
      "parent": null,
      "children": []
    },
    {
      "type": "concept",
      "id": "docs-only",
      "title": "docs-only",
      "path": "docs-only/CONCEPT.md",
      "line": 1,
      "folder": "docs-only",
      "depth": 1,
      "kind": null,
      "uses": [],
      "idea": {
        "text": "",
        "problem": "",
        "goal": "",
        "line": 0
      },
      "sections": [],
      "message": ""
    },
    {
      "type": "concept",
      "id": "lib/sub",
      "title": "Unterteil",
      "path": "lib/sub/CONCEPT.md",
      "line": 1,
      "folder": "lib/sub",
      "depth": 2,
      "kind": null,
      "uses": [],
      "idea": {
        "text": "",
        "problem": "",
        "goal": "",
        "line": 0
      },
      "sections": [],
      "message": ""
    },
    {
      "type": "concept",
      "id": "named",
      "title": "named",
      "path": "named/CONCEPT.md",
      "line": 1,
      "folder": "named",
      "depth": 1,
      "kind": null,
      "uses": [],
      "idea": {
        "text": "",
        "problem": "",
        "goal": "",
        "line": 0
      },
      "sections": [],
      "message": ""
    },
    {
      "type": "concept",
      "id": "tool",
      "title": "Werkzeug",
      "path": "tool/CONCEPT.md",
      "line": 4,
      "folder": "tool",
      "depth": 1,
      "kind": "client",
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
          "line": 6,
          "text": "Kind widerspricht dem Manifest."
        }
      ],
      "message": ""
    },
    {
      "type": "concept",
      "id": "ui",
      "title": "Oberflächenbausteine",
      "path": "ui/CONCEPT.md",
      "line": 5,
      "folder": "ui",
      "depth": 1,
      "kind": "library",
      "uses": [
        "web",
        "web"
      ],
      "idea": {
        "text": "",
        "problem": "",
        "goal": "",
        "line": 0
      },
      "sections": [],
      "message": ""
    },
    {
      "type": "concept",
      "id": "web",
      "title": "Web",
      "path": "web/CONCEPT.md",
      "line": 7,
      "folder": "web",
      "depth": 1,
      "kind": "client",
      "uses": [
        "ui",
        "gibtsnicht"
      ],
      "idea": {
        "text": "",
        "problem": "",
        "goal": "",
        "line": 0
      },
      "sections": [],
      "message": ""
    }
  ],
  "relations": [
    {
      "kind": "uses",
      "from": "component:tool",
      "to": "component:lib"
    },
    {
      "kind": "uses",
      "from": "component:ui",
      "to": "component:web"
    },
    {
      "kind": "uses",
      "from": "component:web",
      "to": "component:ui"
    }
  ],
  "findings": [
    {
      "path": "broken/package.json",
      "line": null,
      "kind": "error",
      "message": "Manifest nicht lesbar: invalid character 'k' looking for beginning of object key string"
    },
    {
      "path": "docs-only/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Lösungsansatz“ fehlt."
    },
    {
      "path": "docs-only/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Mission“ fehlt."
    },
    {
      "path": "docs-only/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Nutzen und Mehrwert“ fehlt."
    },
    {
      "path": "docs-only/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Problem“ fehlt."
    },
    {
      "path": "docs-only/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Strategie“ fehlt."
    },
    {
      "path": "docs-only/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Vision“ fehlt."
    },
    {
      "path": "docs-only/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Ziel“ fehlt."
    },
    {
      "path": "ext/package.json",
      "line": null,
      "kind": "hint",
      "message": "Client „ext“ hat kein Konzept; ohne CONCEPT.md fehlt, was er nutzt (uses:)."
    },
    {
      "path": "lib/sub/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Lösungsansatz“ fehlt."
    },
    {
      "path": "lib/sub/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Mission“ fehlt."
    },
    {
      "path": "lib/sub/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Nutzen und Mehrwert“ fehlt."
    },
    {
      "path": "lib/sub/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Problem“ fehlt."
    },
    {
      "path": "lib/sub/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Strategie“ fehlt."
    },
    {
      "path": "lib/sub/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Vision“ fehlt."
    },
    {
      "path": "lib/sub/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Ziel“ fehlt."
    },
    {
      "path": "named/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Lösungsansatz“ fehlt."
    },
    {
      "path": "named/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Mission“ fehlt."
    },
    {
      "path": "named/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Nutzen und Mehrwert“ fehlt."
    },
    {
      "path": "named/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Problem“ fehlt."
    },
    {
      "path": "named/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Strategie“ fehlt."
    },
    {
      "path": "named/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Vision“ fehlt."
    },
    {
      "path": "named/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Ziel“ fehlt."
    },
    {
      "path": "tool/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Lösungsansatz“ fehlt."
    },
    {
      "path": "tool/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Mission“ fehlt."
    },
    {
      "path": "tool/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Nutzen und Mehrwert“ fehlt."
    },
    {
      "path": "tool/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Problem“ fehlt."
    },
    {
      "path": "tool/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Strategie“ fehlt."
    },
    {
      "path": "tool/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Ziel“ fehlt."
    },
    {
      "path": "tool/CONCEPT.md",
      "line": 2,
      "kind": "error",
      "message": "kind: „client“ widerspricht der Art „cli“ aus go.mod; es gilt „cli“."
    },
    {
      "path": "ui/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Lösungsansatz“ fehlt."
    },
    {
      "path": "ui/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Mission“ fehlt."
    },
    {
      "path": "ui/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Nutzen und Mehrwert“ fehlt."
    },
    {
      "path": "ui/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Problem“ fehlt."
    },
    {
      "path": "ui/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Strategie“ fehlt."
    },
    {
      "path": "ui/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Vision“ fehlt."
    },
    {
      "path": "ui/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Ziel“ fehlt."
    },
    {
      "path": "ui/CONCEPT.md",
      "line": 2,
      "kind": "error",
      "message": "kind: „library“ ist keine bekannte Art; möglich: client, cli, plugin, other."
    },
    {
      "path": "ui/CONCEPT.md",
      "line": 3,
      "kind": "hint",
      "message": "uses: nennt „web“ doppelt."
    },
    {
      "path": "web/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Lösungsansatz“ fehlt."
    },
    {
      "path": "web/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Mission“ fehlt."
    },
    {
      "path": "web/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Nutzen und Mehrwert“ fehlt."
    },
    {
      "path": "web/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Problem“ fehlt."
    },
    {
      "path": "web/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Strategie“ fehlt."
    },
    {
      "path": "web/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Vision“ fehlt."
    },
    {
      "path": "web/CONCEPT.md",
      "line": null,
      "kind": "hint",
      "message": "Abschnitt „Ziel“ fehlt."
    },
    {
      "path": "web/CONCEPT.md",
      "line": 4,
      "kind": "hint",
      "message": "uses: „ui“ steht schon im Manifest; der Eintrag kann entfallen."
    },
    {
      "path": "web/CONCEPT.md",
      "line": 5,
      "kind": "error",
      "message": "uses: nennt „gibtsnicht“; eine solche Komponente gibt es nicht (Ordner relativ zum Repo, z. B. „cli“)."
    }
  ]
}
