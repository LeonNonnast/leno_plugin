// Erzeugt aus cli/internal/objects/testdata/components.golden.json (TestModCopy); nicht von Hand ändern.
export const COMPONENTS_GOLDEN = {
  "format": "leno.objects/1",
  "types": [
    "adr",
    "component",
    "feature",
    "intent"
  ],
  "counts": {
    "adr": 0,
    "component": 10,
    "feature": 0,
    "intent": 0,
    "findings": 7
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
      "path": "ext/package.json",
      "line": null,
      "kind": "hint",
      "message": "Client „ext“ hat kein Konzept; ohne CONCEPT.md fehlt, was er nutzt (uses:)."
    },
    {
      "path": "tool/CONCEPT.md",
      "line": 2,
      "kind": "error",
      "message": "kind: „client“ widerspricht der Art „cli“ aus go.mod; es gilt „cli“."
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
