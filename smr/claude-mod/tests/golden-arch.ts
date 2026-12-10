// Erzeugt aus cli/internal/objects/testdata/arch.golden.json (TestModCopy); nicht von Hand ändern.
export const ARCH_GOLDEN = {
  "format": "leno.objects/1",
  "types": [
    "adr",
    "component",
    "feature",
    "intent"
  ],
  "counts": {
    "adr": 0,
    "component": 4,
    "feature": 0,
    "intent": 0,
    "findings": 0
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
  "findings": []
}
