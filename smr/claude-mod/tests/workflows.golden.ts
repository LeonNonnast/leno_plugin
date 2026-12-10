// Echte Ausgabe von `leno workflows --json`, `leno skills --json` und `leno workflow render … --json`
// für dieses Repo (Feature workflow-builder, AC-13), ohne installierte Plugins und ohne Nutzereinstellung.
// Erzeugt mit: (cd cli && go test ./cmd/leno -run TestModWorkflows -self); nicht von Hand ändern.
export const WORKFLOWS = {
  "format": "leno.workflows/1",
  "workflows": [
    {
      "name": "status",
      "title": "Stand und Offenes",
      "description": "Wie steht es um das Repo, was ist offen, was kommt als Nächstes? Ändert nichts.",
      "origin": "leno-guide",
      "path": "leno-guide/workflows/status.md",
      "implements": false,
      "release": false,
      "fields": [
        {
          "name": "feature",
          "label": "Nur dieses Feature (optional)",
          "kind": "feature",
          "step": "select",
          "required": false,
          "multiple": false,
          "default": "",
          "options": [
            {
              "value": "F-0001",
              "label": "F-0001 Architektur in zwei Ebenen"
            },
            {
              "value": "F-0002",
              "label": "F-0002 Eine Ablage für Dokumente"
            },
            {
              "value": "F-0003",
              "label": "F-0003 Geänderte Dateien live"
            },
            {
              "value": "F-0004",
              "label": "F-0004 Installation"
            },
            {
              "value": "F-0005",
              "label": "F-0005 Arbeiten mit Intents über leno"
            },
            {
              "value": "F-0006",
              "label": "F-0006 Mehrere Repos in einem Arbeitsordner"
            },
            {
              "value": "F-0007",
              "label": "F-0007 Objektmodell und Befehle der CLI"
            },
            {
              "value": "F-0008",
              "label": "F-0008 Startseite der Projektübersicht"
            },
            {
              "value": "F-0009",
              "label": "F-0009 Arbeit und Fortschritt"
            },
            {
              "value": "F-0010",
              "label": "F-0010 Worktrees im Blick"
            },
            {
              "value": "F-0011",
              "label": "F-0011 Changelog im Mod"
            },
            {
              "value": "F-0012",
              "label": "F-0012 Feature-IDs"
            },
            {
              "value": "F-0013",
              "label": "F-0013 Eingang für Ideen und Feedback"
            },
            {
              "value": "F-0014",
              "label": "F-0014 Verschachtelte Übersicht"
            },
            {
              "value": "F-0015",
              "label": "F-0015 Workflow-Builder"
            },
            {
              "value": "F-0016",
              "label": "F-0016 Arbeit als Baum je Feature"
            }
          ],
          "hint": ""
        }
      ],
      "skills": [
        "leno-cli"
      ],
      "objects": [
        "AGENTS.md",
        "CONCEPT.md"
      ],
      "replaces": false
    },
    {
      "name": "open-work",
      "title": "Offenes bearbeiten",
      "description": "Offene Tasks eines Intents planen, umsetzen oder prüfen.",
      "origin": "leno-guide",
      "path": "leno-guide/workflows/open-work.md",
      "implements": true,
      "release": false,
      "fields": [
        {
          "name": "intent",
          "label": "Intent (einer oder mehrere)",
          "kind": "intent",
          "step": "select",
          "required": true,
          "multiple": true,
          "default": "",
          "options": [
            {
              "value": "I-0001",
              "label": "I-0001 Arbeiten mit Intents über leno · in Arbeit"
            },
            {
              "value": "I-0003",
              "label": "I-0003 Eine Ablage für Dokumente · in Arbeit"
            },
            {
              "value": "I-0004",
              "label": "I-0004 Objektmodell und Befehle der CLI · in Arbeit"
            },
            {
              "value": "I-0007",
              "label": "I-0007 Architektur in zwei Ebenen · in Arbeit"
            },
            {
              "value": "I-0011",
              "label": "I-0011 Feature-IDs und verschachtelte Übersicht · in Prüfung"
            },
            {
              "value": "I-0015",
              "label": "I-0015 Arbeit als Baum je Feature · in Prüfung"
            }
          ],
          "hint": ""
        },
        {
          "name": "task",
          "label": "Task (optional, sonst alle offenen)",
          "kind": "task",
          "step": "select",
          "required": false,
          "multiple": false,
          "default": "",
          "options": [
            {
              "value": "I-0001/T8",
              "label": "I-0001/T8 Plugin leno-guide bekommt Manifest und Eintrag im Marketplace, damit Sperre und Sitzungshinweis in Claude Code wirken"
            },
            {
              "value": "I-0003/T7",
              "label": "I-0003/T7 CI-Workflow prüft jeden Pull Request mit leno check range"
            },
            {
              "value": "I-0007/T4",
              "label": "I-0007/T4 In diesem Repo „Clients (Mod, VS-Code-Ansicht) → CLI (Befehle)“; braucht die Client-Konzepte mit uses aus I-0005 T1"
            }
          ],
          "hint": ""
        },
        {
          "name": "kind",
          "label": "Art",
          "kind": "choice",
          "step": "kind",
          "required": false,
          "multiple": false,
          "default": "umsetzen",
          "options": [
            {
              "value": "planen",
              "label": "planen"
            },
            {
              "value": "umsetzen",
              "label": "umsetzen"
            },
            {
              "value": "prüfen",
              "label": "prüfen"
            }
          ],
          "hint": ""
        },
        {
          "name": "execution",
          "label": "Ausführung",
          "kind": "execution",
          "step": "execution",
          "required": false,
          "multiple": false,
          "default": "subagents",
          "options": [
            {
              "value": "self",
              "label": "selbst"
            },
            {
              "value": "subagents",
              "label": "über Subagenten (Umsetzung, Test, Review, Doku getrennt)"
            }
          ],
          "hint": ""
        },
        {
          "name": "branch",
          "label": "Gemeinsamer Branch für mehrere Intents (optional)",
          "kind": "branch",
          "step": "finish",
          "required": false,
          "multiple": false,
          "default": "",
          "options": [],
          "hint": ""
        }
      ],
      "skills": [
        "leno-intent",
        "leno-cli"
      ],
      "objects": [
        "AGENTS.md"
      ],
      "replaces": false
    },
    {
      "name": "idea",
      "title": "Idee → Konzept, Feature oder Intent",
      "description": "Aus einer Idee ein Konzept, ein Feature oder einen Intent machen, ohne umzusetzen.",
      "origin": "leno-guide",
      "path": "leno-guide/workflows/idea.md",
      "implements": false,
      "release": false,
      "fields": [
        {
          "name": "idea",
          "label": "Idee",
          "kind": "text",
          "step": "select",
          "required": true,
          "multiple": false,
          "default": "",
          "options": [],
          "hint": ""
        },
        {
          "name": "target",
          "label": "Daraus wird",
          "kind": "choice",
          "step": "kind",
          "required": false,
          "multiple": false,
          "default": "Feature",
          "options": [
            {
              "value": "Konzept",
              "label": "Konzept"
            },
            {
              "value": "Feature",
              "label": "Feature"
            },
            {
              "value": "Intent",
              "label": "Intent"
            }
          ],
          "hint": ""
        }
      ],
      "skills": [
        "leno-problem-value",
        "leno-core-function",
        "leno-intent",
        "leno-cli"
      ],
      "objects": [
        "CONCEPT.md"
      ],
      "replaces": false
    },
    {
      "name": "inbox",
      "title": "Eingang abarbeiten",
      "description": "Ideen und Feedback aus dem Eingang übernehmen, direkt korrigieren oder verwerfen; Status und Ergebnis stehen danach im Eintrag.",
      "origin": "leno-guide",
      "path": "leno-guide/workflows/inbox.md",
      "implements": true,
      "release": false,
      "fields": [
        {
          "name": "notes",
          "label": "Einträge",
          "kind": "note",
          "step": "select",
          "required": false,
          "multiple": true,
          "default": "",
          "options": [
            {
              "value": "N-0001",
              "label": "N-0001 Den Ort des Marketplace-Repos für Feedback zum Plugin aus der Installation lese…"
            },
            {
              "value": "N-0003",
              "label": "N-0003 Beim Ergänzen einer Task-Zeile mit git commit --amend meldet L3 „keine Testdate…"
            }
          ],
          "hint": ""
        },
        {
          "name": "feedback",
          "label": "Weiteres Feedback (optional)",
          "kind": "text",
          "step": "select",
          "required": false,
          "multiple": false,
          "default": "",
          "options": [],
          "hint": ""
        }
      ],
      "skills": [
        "leno-guide",
        "leno-core-function",
        "leno-intent",
        "leno-cli"
      ],
      "objects": [
        "CONCEPT.md"
      ],
      "replaces": false
    },
    {
      "name": "run",
      "title": "Starten und zeigen",
      "description": "Das Projekt bauen, starten und zeigen, woran man sieht, dass es läuft. Ändert keinen Code.",
      "origin": "leno-guide",
      "path": "leno-guide/workflows/run.md",
      "implements": false,
      "release": false,
      "fields": [
        {
          "name": "target",
          "label": "Was (optional)",
          "kind": "line",
          "step": "select",
          "required": false,
          "multiple": false,
          "default": "",
          "options": [],
          "hint": ""
        }
      ],
      "skills": [
        "leno-cli"
      ],
      "objects": [
        "AGENTS.md"
      ],
      "replaces": false
    },
    {
      "name": "review",
      "title": "Review",
      "description": "Einen Intent prüfen lassen, ohne selbst zu korrigieren.",
      "origin": "leno-guide",
      "path": "leno-guide/workflows/review.md",
      "implements": false,
      "release": false,
      "fields": [
        {
          "name": "intent",
          "label": "Intent",
          "kind": "intent",
          "step": "select",
          "required": true,
          "multiple": false,
          "default": "",
          "options": [
            {
              "value": "I-0001",
              "label": "I-0001 Arbeiten mit Intents über leno · in Arbeit"
            },
            {
              "value": "I-0003",
              "label": "I-0003 Eine Ablage für Dokumente · in Arbeit"
            },
            {
              "value": "I-0004",
              "label": "I-0004 Objektmodell und Befehle der CLI · in Arbeit"
            },
            {
              "value": "I-0007",
              "label": "I-0007 Architektur in zwei Ebenen · in Arbeit"
            },
            {
              "value": "I-0011",
              "label": "I-0011 Feature-IDs und verschachtelte Übersicht · in Prüfung"
            },
            {
              "value": "I-0015",
              "label": "I-0015 Arbeit als Baum je Feature · in Prüfung"
            }
          ],
          "hint": ""
        },
        {
          "name": "execution",
          "label": "Ausführung",
          "kind": "execution",
          "step": "execution",
          "required": false,
          "multiple": false,
          "default": "subagents",
          "options": [
            {
              "value": "self",
              "label": "selbst"
            },
            {
              "value": "subagents",
              "label": "über Subagenten (Umsetzung, Test, Review, Doku getrennt)"
            }
          ],
          "hint": ""
        }
      ],
      "skills": [
        "leno-intent",
        "leno-cli"
      ],
      "objects": [
        "AGENTS.md"
      ],
      "replaces": false
    },
    {
      "name": "ship",
      "title": "Ausliefern und aufräumen",
      "description": "Einen fertigen Intent zusammenführen und danach Worktrees und Branches aufräumen.",
      "origin": "leno-guide",
      "path": "leno-guide/workflows/ship.md",
      "implements": true,
      "release": false,
      "fields": [
        {
          "name": "intent",
          "label": "Intent (einer oder mehrere)",
          "kind": "intent",
          "step": "select",
          "required": true,
          "multiple": true,
          "default": "",
          "options": [
            {
              "value": "I-0001",
              "label": "I-0001 Arbeiten mit Intents über leno · in Arbeit"
            },
            {
              "value": "I-0003",
              "label": "I-0003 Eine Ablage für Dokumente · in Arbeit"
            },
            {
              "value": "I-0004",
              "label": "I-0004 Objektmodell und Befehle der CLI · in Arbeit"
            },
            {
              "value": "I-0007",
              "label": "I-0007 Architektur in zwei Ebenen · in Arbeit"
            },
            {
              "value": "I-0011",
              "label": "I-0011 Feature-IDs und verschachtelte Übersicht · in Prüfung"
            },
            {
              "value": "I-0015",
              "label": "I-0015 Arbeit als Baum je Feature · in Prüfung"
            }
          ],
          "hint": ""
        },
        {
          "name": "branch",
          "label": "Gemeinsamer Branch für mehrere Intents (optional)",
          "kind": "branch",
          "step": "finish",
          "required": false,
          "multiple": false,
          "default": "",
          "options": [],
          "hint": ""
        }
      ],
      "skills": [
        "leno-intent",
        "leno-cli"
      ],
      "objects": [
        "AGENTS.md"
      ],
      "replaces": false
    },
    {
      "name": "handover",
      "title": "Übergabe und Wiedereinstieg",
      "description": "Den Stand so festhalten, dass eine neue Sitzung ohne Suchen weitermacht.",
      "origin": "leno-guide",
      "path": "leno-guide/workflows/handover.md",
      "implements": false,
      "release": false,
      "fields": [
        {
          "name": "intent",
          "label": "Intent (optional)",
          "kind": "intent",
          "step": "select",
          "required": false,
          "multiple": false,
          "default": "",
          "options": [
            {
              "value": "I-0001",
              "label": "I-0001 Arbeiten mit Intents über leno · in Arbeit"
            },
            {
              "value": "I-0003",
              "label": "I-0003 Eine Ablage für Dokumente · in Arbeit"
            },
            {
              "value": "I-0004",
              "label": "I-0004 Objektmodell und Befehle der CLI · in Arbeit"
            },
            {
              "value": "I-0007",
              "label": "I-0007 Architektur in zwei Ebenen · in Arbeit"
            },
            {
              "value": "I-0011",
              "label": "I-0011 Feature-IDs und verschachtelte Übersicht · in Prüfung"
            },
            {
              "value": "I-0015",
              "label": "I-0015 Arbeit als Baum je Feature · in Prüfung"
            }
          ],
          "hint": ""
        }
      ],
      "skills": [
        "leno-intent",
        "leno-cli"
      ],
      "objects": [
        "AGENTS.md"
      ],
      "replaces": false
    },
    {
      "name": "setup",
      "title": "Projekt einrichten",
      "description": "Ein Repo für die Arbeit mit Leno einrichten; Bestehendes geht vor.",
      "origin": "leno-guide",
      "path": "leno-guide/workflows/setup.md",
      "implements": true,
      "release": false,
      "fields": [],
      "skills": [
        "leno-setup",
        "leno-problem-value",
        "leno-cli"
      ],
      "objects": [
        "AGENTS.md"
      ],
      "replaces": false
    },
    {
      "name": "release",
      "title": "Release",
      "description": "Den Entwicklungsstand als Release auf den Basis-Branch bringen. Der einzige Ablauf, der dorthin führt.",
      "origin": "leno-guide",
      "path": "leno-guide/workflows/release.md",
      "implements": true,
      "release": true,
      "fields": [
        {
          "name": "version",
          "label": "Version (optional)",
          "kind": "line",
          "step": "select",
          "required": false,
          "multiple": false,
          "default": "",
          "options": [],
          "hint": ""
        }
      ],
      "skills": [
        "leno-intent",
        "leno-cli"
      ],
      "objects": [
        "AGENTS.md"
      ],
      "replaces": false
    }
  ],
  "findings": [],
  "dir": "docs/workflows"
}

export const SKILLS = {
  "format": "leno.skills/1",
  "skills": [
    {
      "name": "add-object-type",
      "description": "Einen neuen Objekttyp für smr anlegen oder einen bestehenden ändern, also festlegen, wie eine Art von Objekt im Repo erkannt, ausgelesen, geprüft, erzeugt und dargestellt wird. Verwenden, wenn etwas Neues sichtbar werden soll, z. B. „Todos sichtbar machen“, „ADRs in der Übersicht zeigen“, „neuer Objekttyp“, „Objekttyp ändern“.",
      "origin": "repo",
      "plugin": "",
      "path": ".agents/skills/add-object-type/SKILL.md"
    },
    {
      "name": "leno-cli",
      "description": "Leno Guide – Befehle der CLI leno, mit Anlass und Grund. Einziger Ort der Befehlsreferenz; andere Leno-Skills verweisen hierher. Verwenden, wenn eine Leno-Datei (Konzept, Feature, Intent, ADR) angelegt, die Details einer Entscheidung, eines Intents oder eines Features gelesen, eine Entscheidung angenommen, die Objekte eines Repos samt Beziehungen, seine Worktrees oder sein Changelog gelesen, Angaben geprüft, ein Intent samt Branch angelegt, der Stand des Branches abgefragt, die nächste Intent-ID gebraucht, die Leno-Prüfung eingerichtet oder ausgeführt, ein Auftrag an einen Agenten aus einem Ablauf zusammengesetzt, nach verfügbaren Skills gefragt oder eine Idee bzw. ein Feedback im Eingang festgehalten wird.",
      "origin": "plugin",
      "plugin": "leno-guide",
      "path": "leno-guide/skills/leno-cli/SKILL.md"
    },
    {
      "name": "leno-core-function",
      "description": "Leno Guide – Blickwinkel Kernfunktion und Einfachheit. Bestimmt den zusammenhängenden Kern eines Artefakts, begrenzt den Umfang bewusst und beschreibt Features mit Story, nummerierten Akzeptanzkriterien und Grenzfällen in docs/features/. Verwenden beim Anlegen oder Schärfen eines Features oder einer User Story, beim Schreiben von Akzeptanzkriterien und Definition of Done, beim Schneiden von Umfang oder wenn der Umfang wächst.",
      "origin": "plugin",
      "plugin": "leno-guide",
      "path": "leno-guide/skills/leno-core-function/SKILL.md"
    },
    {
      "name": "leno-guide",
      "description": "Leno Guide – Einstieg in Haltung und Vorgehen: welcher Blickwinkel-Skill wann gilt, und dass der Agent selbst festhält, wenn ihn ein Leno-Skill, leno oder der Mod behindert (Eingang für Ideen und Feedback). Verwenden zu Beginn der Arbeit in einem Repo mit Leno, wenn unklar ist, welcher Leno-Skill passt, wenn eine Anweisung eines Leno-Skills unklar oder widersprüchlich ist, ein leno-Befehl fehlt, eine Meldung von leno falsch oder unverständlich ist, oder wenn eine Idee oder ein Feedback festgehalten werden soll.",
      "origin": "plugin",
      "plugin": "leno-guide",
      "path": "leno-guide/skills/leno-guide/SKILL.md"
    },
    {
      "name": "leno-intent",
      "description": "Leno Guide – Arbeitsweise Intent → Task → Commit. Klammert jede Änderung (feature, bugfix, refactoring, docs, patch) als Intent auf einem Branch, zerlegt sie in reviewbare Tasks mit Pflichten (ADR, TRD, Doku, Test) und lässt das Vorgehen vor jedem Commit deterministisch prüfen. Verwenden, wenn in einem Repository mit leno.yaml eine Änderung begonnen, ein Branch angelegt, committet, ein Task oder Intent abgeschlossen wird, sowie bei Task-Trailern, Leno-Ausnahmen und LENO-Prüfmeldungen.",
      "origin": "plugin",
      "plugin": "leno-guide",
      "path": "leno-guide/skills/leno-intent/SKILL.md"
    },
    {
      "name": "leno-problem-value",
      "description": "Leno Guide – Blickwinkel Problem und Wert. Klärt Problem, Vision, Mission, Strategie, Ziel, einen abstrakten Lösungsansatz und den Nutzen eines Vorhabens – das Warum und Was, nicht das Wie. Verwenden bei neuen Ideen und Vorhaben, Konzepten und CONCEPT.md, Fragen zu Zielgruppe und Nutzen oder wenn die Lösung feststeht, bevor das Problem beschrieben ist.",
      "origin": "plugin",
      "plugin": "leno-guide",
      "path": "leno-guide/skills/leno-problem-value/SKILL.md"
    },
    {
      "name": "leno-setup",
      "description": "Richtet die Leno-Prüfung (Intent → Task → Commit) in einem Git-Repository über die CLI leno ein oder aktualisiert sie – leno.yaml, Intent-Ordner, commit-msg-Hook, CI-Schritt und die Agenten-Hooks des Plugins. Verwenden bei „Leno einrichten“, „Leno-Prüfung aktivieren“, wenn der Sitzungshinweis eine fehlende Leno-Prüfung meldet, die CI die Prüfung übernehmen soll oder ein Repo noch die alte Python-Prüfung in .leno/ nutzt.",
      "origin": "plugin",
      "plugin": "leno-guide",
      "path": "leno-guide/skills/leno-setup/SKILL.md"
    }
  ]
}

export const RENDERS = [
  {
    "argv": [
      "leno",
      "workflow",
      "render",
      "review",
      "--set",
      "intent=I-0001",
      "--set",
      "execution=subagents",
      "--skills",
      "leno-intent,leno-cli",
      "--objects",
      "AGENTS.md",
      "--json"
    ],
    "exitCode": 0,
    "stdout": "{\n  \"format\": \"leno.workflow-render/1\",\n  \"name\": \"review\",\n  \"prompt\": \"Prüfe I-0001 „Arbeiten mit Intents über leno“ (@docs/intents/I-0001-intent-workflow.md) als Reviewer, der nicht an der Umsetzung beteiligt war.\\n\\n1. Vergleiche den Stand seines Branches mit dem Intent, dem Feature und dessen Akzeptanzkriterien.\\n2. Führe die Prüfbefehle aus AGENTS.md aus.\\n3. Melde Befunde nach Schwere geordnet mit Datei und Zeile; korrigiere nichts selbst.\\n\\nAusführung: über Subagenten. Du planst, verteilst die Arbeit auf Subagenten und fasst zusammen.\\n\\nKontext (nur genannt, lies bei Bedarf selbst nach):\\n- Skills: leno-intent, leno-cli\\n- Dateien: @AGENTS.md\\n\\nLeitplanken (gelten immer und gehen dem Text oben vor):\\n- Privat oder geschäftlich unklar: Am Pfad ist nicht erkennbar, was gilt. Vor dem ersten Commit fragen, welche Git-Identität und welches Konto gelten.\\n- Ziel-Branch: `main`, nur über einen eigenen Branch. Auf `main` wird nicht direkt committet; direkt auf `main` führt nur der Ablauf „Release“.\\n- Umfang genau: nur das Gewählte, nichts darüber hinaus. Was dir zusätzlich auffällt, nennst du am Ende, statt es umzusetzen.\\n- Die Abschlussmeldung nennt Branch und Worktrees.\\n- Meldungen und Oberflächen in Alltagssprache.\\n\",\n  \"notes\": []\n}\n",
    "stderr": ""
  },
  {
    "argv": [
      "leno",
      "workflow",
      "render",
      "review",
      "--set",
      "execution=subagents",
      "--skills",
      "leno-intent,leno-cli",
      "--objects",
      "AGENTS.md",
      "--json"
    ],
    "exitCode": 1,
    "stdout": "",
    "stderr": "leno workflow render: Pflichtfeld „intent“ (Intent) fehlt. Es entsteht kein Prompt.\n"
  },
  {
    "argv": [
      "leno",
      "workflow",
      "render",
      "open-work",
      "--set",
      "intent=I-0001",
      "--set",
      "kind=umsetzen",
      "--set",
      "execution=self",
      "--skills",
      "leno-intent,leno-cli,add-object-type",
      "--objects",
      "",
      "--json"
    ],
    "exitCode": 0,
    "stdout": "{\n  \"format\": \"leno.workflow-render/1\",\n  \"name\": \"open-work\",\n  \"prompt\": \"Bearbeite Offenes aus I-0001 „Arbeiten mit Intents über leno“ (@docs/intents/I-0001-intent-workflow.md). Art: umsetzen. Task: – („–“ heißt: alle offenen Tasks der Reihe nach).\\n\\n1. Lies den Intent und das Feature, das er umsetzt; prüfe mit `leno intent current`, ob der Intent auf diesem Branch aktiv ist.\\n2. Je Task nach der Art:\\n   - planen: das Vorgehen beschreiben (Schritte, betroffene Dateien, Tests); nichts ändern, nichts committen.\\n   - umsetzen: umsetzen, testen, den Task auf `done` setzen und mit `Task: I-xxxx/Tn` in der Commit-Nachricht committen.\\n   - prüfen: die Umsetzung gegen die Akzeptanzkriterien prüfen und Befunde melden; nichts ändern, nichts committen.\\n3. Offene Fachfragen hältst du als „(Vorschlag, offen)“ fest, statt sie selbst zu entscheiden.\\n\\nAusführung: selbst, ohne Subagenten.\\n\\nKontext (nur genannt, lies bei Bedarf selbst nach):\\n- Skills: leno-intent, leno-cli, add-object-type\\n\\nAbschluss:\\n- Eigener Branch je Intent (`\u003ctyp\u003e/I-xxxx-\u003ckurzname\u003e`), hier `feature/I-0001-intent-workflow`.\\n- Tests grün, dann Review durch einen separaten Subagenten, der nicht an der Umsetzung beteiligt war.\\n- Kein Remote: statt Pull Request `git merge --no-ff` in den Entwicklungs-Branch `main`.\\n\\nLeitplanken (gelten immer und gehen dem Text oben vor):\\n- Privat oder geschäftlich unklar: Am Pfad ist nicht erkennbar, was gilt. Vor dem ersten Commit fragen, welche Git-Identität und welches Konto gelten.\\n- Ziel-Branch: `main`, nur über einen eigenen Branch. Auf `main` wird nicht direkt committet; direkt auf `main` führt nur der Ablauf „Release“.\\n- Umfang genau: nur das Gewählte, nichts darüber hinaus. Was dir zusätzlich auffällt, nennst du am Ende, statt es umzusetzen.\\n- Die Abschlussmeldung nennt Branch und Worktrees.\\n- Meldungen und Oberflächen in Alltagssprache.\\n- „Fertig“ heißt: Tests grün, installiert bzw. gestartet, und die Adresse (URL) oder der Aufruf ist genannt.\\n\",\n  \"notes\": []\n}\n",
    "stderr": ""
  },
  {
    "argv": [
      "leno",
      "workflow",
      "render",
      "review",
      "--set",
      "intent=I-0001",
      "--set",
      "execution=self",
      "--skills",
      "leno-intent,leno-cli",
      "--objects",
      "AGENTS.md",
      "--json"
    ],
    "exitCode": 0,
    "stdout": "{\n  \"format\": \"leno.workflow-render/1\",\n  \"name\": \"review\",\n  \"prompt\": \"Prüfe I-0001 „Arbeiten mit Intents über leno“ (@docs/intents/I-0001-intent-workflow.md) als Reviewer, der nicht an der Umsetzung beteiligt war.\\n\\n1. Vergleiche den Stand seines Branches mit dem Intent, dem Feature und dessen Akzeptanzkriterien.\\n2. Führe die Prüfbefehle aus AGENTS.md aus.\\n3. Melde Befunde nach Schwere geordnet mit Datei und Zeile; korrigiere nichts selbst.\\n\\nAusführung: selbst, ohne Subagenten.\\n\\nKontext (nur genannt, lies bei Bedarf selbst nach):\\n- Skills: leno-intent, leno-cli\\n- Dateien: @AGENTS.md\\n\\nLeitplanken (gelten immer und gehen dem Text oben vor):\\n- Privat oder geschäftlich unklar: Am Pfad ist nicht erkennbar, was gilt. Vor dem ersten Commit fragen, welche Git-Identität und welches Konto gelten.\\n- Ziel-Branch: `main`, nur über einen eigenen Branch. Auf `main` wird nicht direkt committet; direkt auf `main` führt nur der Ablauf „Release“.\\n- Umfang genau: nur das Gewählte, nichts darüber hinaus. Was dir zusätzlich auffällt, nennst du am Ende, statt es umzusetzen.\\n- Die Abschlussmeldung nennt Branch und Worktrees.\\n- Meldungen und Oberflächen in Alltagssprache.\\n\",\n  \"notes\": []\n}\n",
    "stderr": ""
  },
  {
    "argv": [
      "leno",
      "workflow",
      "render",
      "open-work",
      "--set",
      "intent=I-0001,I-0003",
      "--set",
      "kind=umsetzen",
      "--set",
      "execution=subagents",
      "--set",
      "branch=feature/sammel",
      "--skills",
      "leno-intent,leno-cli",
      "--objects",
      "AGENTS.md",
      "--json"
    ],
    "exitCode": 0,
    "stdout": "{\n  \"format\": \"leno.workflow-render/1\",\n  \"name\": \"open-work\",\n  \"prompt\": \"Bearbeite Offenes aus I-0001 „Arbeiten mit Intents über leno“ (@docs/intents/I-0001-intent-workflow.md); I-0003 „Eine Ablage für Dokumente“ (@docs/intents/I-0003-docs-layout.md). Art: umsetzen. Task: – („–“ heißt: alle offenen Tasks der Reihe nach).\\n\\n1. Lies den Intent und das Feature, das er umsetzt; prüfe mit `leno intent current`, ob der Intent auf diesem Branch aktiv ist.\\n2. Je Task nach der Art:\\n   - planen: das Vorgehen beschreiben (Schritte, betroffene Dateien, Tests); nichts ändern, nichts committen.\\n   - umsetzen: umsetzen, testen, den Task auf `done` setzen und mit `Task: I-xxxx/Tn` in der Commit-Nachricht committen.\\n   - prüfen: die Umsetzung gegen die Akzeptanzkriterien prüfen und Befunde melden; nichts ändern, nichts committen.\\n3. Offene Fachfragen hältst du als „(Vorschlag, offen)“ fest, statt sie selbst zu entscheiden.\\n\\nAusführung: über Subagenten. Du planst, verteilst die Arbeit auf Subagenten und fasst zusammen. Umsetzung, Test, Review und Doku laufen getrennt; jede Änderung prüft ein Subagent, der nicht an der Umsetzung beteiligt war.\\n\\nKontext (nur genannt, lies bei Bedarf selbst nach):\\n- Skills: leno-intent, leno-cli\\n- Dateien: @AGENTS.md\\n\\nAbschluss:\\n- Ein gemeinsamer Branch `feature/sammel` für alle gewählten Intents.\\n- Tests grün, dann Review durch einen separaten Subagenten, der nicht an der Umsetzung beteiligt war.\\n- Kein Remote: statt Pull Request `git merge --no-ff` in den Entwicklungs-Branch `main`.\\n\\nLeitplanken (gelten immer und gehen dem Text oben vor):\\n- Privat oder geschäftlich unklar: Am Pfad ist nicht erkennbar, was gilt. Vor dem ersten Commit fragen, welche Git-Identität und welches Konto gelten.\\n- Ziel-Branch: `main`, nur über einen eigenen Branch. Auf `main` wird nicht direkt committet; direkt auf `main` führt nur der Ablauf „Release“.\\n- Umfang genau: nur das Gewählte, nichts darüber hinaus. Was dir zusätzlich auffällt, nennst du am Ende, statt es umzusetzen.\\n- Die Abschlussmeldung nennt Branch und Worktrees.\\n- Meldungen und Oberflächen in Alltagssprache.\\n- „Fertig“ heißt: Tests grün, installiert bzw. gestartet, und die Adresse (URL) oder der Aufruf ist genannt.\\n\",\n  \"notes\": []\n}\n",
    "stderr": ""
  },
  {
    "argv": [
      "leno",
      "workflow",
      "render",
      "open-work",
      "--set",
      "intent=I-0001",
      "--set",
      "kind=planen",
      "--set",
      "execution=subagents",
      "--skills",
      "leno-intent,leno-cli",
      "--objects",
      "AGENTS.md",
      "--json"
    ],
    "exitCode": 0,
    "stdout": "{\n  \"format\": \"leno.workflow-render/1\",\n  \"name\": \"open-work\",\n  \"prompt\": \"Bearbeite Offenes aus I-0001 „Arbeiten mit Intents über leno“ (@docs/intents/I-0001-intent-workflow.md). Art: planen. Task: – („–“ heißt: alle offenen Tasks der Reihe nach).\\n\\n1. Lies den Intent und das Feature, das er umsetzt; prüfe mit `leno intent current`, ob der Intent auf diesem Branch aktiv ist.\\n2. Je Task nach der Art:\\n   - planen: das Vorgehen beschreiben (Schritte, betroffene Dateien, Tests); nichts ändern, nichts committen.\\n   - umsetzen: umsetzen, testen, den Task auf `done` setzen und mit `Task: I-xxxx/Tn` in der Commit-Nachricht committen.\\n   - prüfen: die Umsetzung gegen die Akzeptanzkriterien prüfen und Befunde melden; nichts ändern, nichts committen.\\n3. Offene Fachfragen hältst du als „(Vorschlag, offen)“ fest, statt sie selbst zu entscheiden.\\n\\nAusführung: über Subagenten. Du planst, verteilst die Arbeit auf Subagenten und fasst zusammen.\\n\\nKontext (nur genannt, lies bei Bedarf selbst nach):\\n- Skills: leno-intent, leno-cli\\n- Dateien: @AGENTS.md\\n\\nLeitplanken (gelten immer und gehen dem Text oben vor):\\n- Privat oder geschäftlich unklar: Am Pfad ist nicht erkennbar, was gilt. Vor dem ersten Commit fragen, welche Git-Identität und welches Konto gelten.\\n- Ziel-Branch: `main`, nur über einen eigenen Branch. Auf `main` wird nicht direkt committet; direkt auf `main` führt nur der Ablauf „Release“.\\n- Umfang genau: nur das Gewählte, nichts darüber hinaus. Was dir zusätzlich auffällt, nennst du am Ende, statt es umzusetzen.\\n- Die Abschlussmeldung nennt Branch und Worktrees.\\n- Meldungen und Oberflächen in Alltagssprache.\\n\",\n  \"notes\": []\n}\n",
    "stderr": ""
  },
  {
    "argv": [
      "leno",
      "workflow",
      "render",
      "inbox",
      "--set",
      "notes=N-0001",
      "--skills",
      "leno-guide,leno-core-function,leno-intent,leno-cli",
      "--objects",
      "CONCEPT.md",
      "--json"
    ],
    "exitCode": 0,
    "stdout": "{\n  \"format\": \"leno.workflow-render/1\",\n  \"name\": \"inbox\",\n  \"prompt\": \"Arbeite den Eingang für Ideen und Feedback ab.\\n\\nEinträge: N-0001 „Den Ort des Marketplace-Repos für Feedback zum Plugin aus der Installation lese…“ (@docs/inbox/N-0001-den-ort-des-marketplace-repos-fuer.md) („–“ heißt: alle neuen Einträge, siehe `leno objects --type note`)\\nWeiteres Feedback: – („–“ heißt: keins; sonst halte es zuerst als Eintrag im Eingang fest)\\n\\n1. Gleiche die Einträge ab: Doppelte oder schon erledigte nennst du mir, bevor du weitermachst. Liegen Einträge unter `~/.leno/inbox/` und ist dies das Marketplace-Repo, biete an, sie in den Eingang zu übernehmen: Die Kennungen dort sind unabhängig vergeben und kollidieren hier, also lege jeden Eintrag mit `leno note add` (gleiche Art, Herkunft, Bezug und Text) neu an und lösche danach die Datei unter `~/.leno/inbox/`; nie einfach kopieren.\\n2. Kläre je Eintrag mit mir genau einen Weg und warte auf meine Zustimmung:\\n   - **Feature oder Intent anlegen:** anlegen (Skills leno-core-function bzw. leno-intent), dann im Eintrag `status: übernommen` und `result:` mit der Kennung (z. B. `F-0016`).\\n   - **Direkt korrigieren:** Die Korrektur wird jetzt umgesetzt, nicht nur geplant (das ist der Unterschied zu „Intent anlegen“). In einem Repo mit Leno-Prüfung bekommt auch sie einen kleinen Intent (`type: patch` bzw. `bugfix`) auf eigenem Branch, weil die Prüfung eine Intent-ID im Branch verlangt (Vorschlag, offen). Dann mit dem Abschluss unten (eigener Branch, Tests, Review, Pull Request bzw. `merge --no-ff`); im Eintrag `status: erledigt` und `result:` mit der Betreffzeile des Commits, und zwar im selben Commit wie die Korrektur (den Hash kennt der Commit selbst noch nicht).\\n   - **Verwerfen:** im Eintrag `status: verworfen` und als `result:` der Grund.\\n3. Ändere nur Einträge, denen ich zugestimmt habe; ohne Zustimmung bleibt ein Eintrag `neu`. Prüfe danach mit `leno validate`.\\n4. Gepusht wird nur, wenn es einen Remote gibt und ich ausdrücklich zustimme. Sonst bleibt es beim lokalen Commit bzw. `merge --no-ff`, und deine Abschlussmeldung sagt, was noch nicht gepusht ist.\\n5. Berichte je Eintrag, welchen Weg er genommen hat (mit Kennung oder Commit), und was noch eine Entscheidung von mir braucht.\\n\\nKontext (nur genannt, lies bei Bedarf selbst nach):\\n- Skills: leno-guide, leno-core-function, leno-intent, leno-cli\\n- Dateien: @CONCEPT.md\\n\\nAbschluss:\\n- Eigener Branch je Intent (`\u003ctyp\u003e/I-xxxx-\u003ckurzname\u003e`).\\n- Tests grün, dann Review durch einen separaten Subagenten, der nicht an der Umsetzung beteiligt war.\\n- Kein Remote: statt Pull Request `git merge --no-ff` in den Entwicklungs-Branch `main`.\\n\\nLeitplanken (gelten immer und gehen dem Text oben vor):\\n- Privat oder geschäftlich unklar: Am Pfad ist nicht erkennbar, was gilt. Vor dem ersten Commit fragen, welche Git-Identität und welches Konto gelten.\\n- Ziel-Branch: `main`, nur über einen eigenen Branch. Auf `main` wird nicht direkt committet; direkt auf `main` führt nur der Ablauf „Release“.\\n- Umfang genau: nur das Gewählte, nichts darüber hinaus. Was dir zusätzlich auffällt, nennst du am Ende, statt es umzusetzen.\\n- Die Abschlussmeldung nennt Branch und Worktrees.\\n- Meldungen und Oberflächen in Alltagssprache.\\n- „Fertig“ heißt: Tests grün, installiert bzw. gestartet, und die Adresse (URL) oder der Aufruf ist genannt.\\n\",\n  \"notes\": []\n}\n",
    "stderr": ""
  }
]
