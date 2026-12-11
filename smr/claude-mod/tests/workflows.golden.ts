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
            },
            {
              "value": "F-0017",
              "label": "F-0017 Design-Phasen als Prompts"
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
              "label": "I-0001 Arbeiten mit Intents über leno · in Prüfung"
            },
            {
              "value": "I-0003",
              "label": "I-0003 Eine Ablage für Dokumente · in Arbeit"
            },
            {
              "value": "I-0019",
              "label": "I-0019 Design-Phasen als Prompts · in Arbeit"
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
              "value": "I-0003/T8",
              "label": "I-0003/T8 CI-Workflow auf GitHub einmal grün gelaufen, ein Pull Request mit Commit ohne Task-Trailer schlägt fehl; Links zu beiden Läufen stehen unter „Offene Arbeitsfragen“"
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
        "leno-discover",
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
              "value": "N-0004",
              "label": "N-0004 Prüfen, ob Codex die Hooks des Plugins leno-guide lädt: Laut Doku liest Codex d…"
            },
            {
              "value": "N-0005",
              "label": "N-0005 leno intent new --followup … in einem Worktree zählt die eigene Branch-ID als v…"
            },
            {
              "value": "N-0006",
              "label": "N-0006 leno check range ohne --branch überspringt alle Commits, obwohl ein Branch ausg…"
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
              "label": "I-0001 Arbeiten mit Intents über leno · in Prüfung"
            },
            {
              "value": "I-0003",
              "label": "I-0003 Eine Ablage für Dokumente · in Arbeit"
            },
            {
              "value": "I-0019",
              "label": "I-0019 Design-Phasen als Prompts · in Arbeit"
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
              "label": "I-0001 Arbeiten mit Intents über leno · in Prüfung"
            },
            {
              "value": "I-0003",
              "label": "I-0003 Eine Ablage für Dokumente · in Arbeit"
            },
            {
              "value": "I-0019",
              "label": "I-0019 Design-Phasen als Prompts · in Arbeit"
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
              "label": "I-0001 Arbeiten mit Intents über leno · in Prüfung"
            },
            {
              "value": "I-0003",
              "label": "I-0003 Eine Ablage für Dokumente · in Arbeit"
            },
            {
              "value": "I-0019",
              "label": "I-0019 Design-Phasen als Prompts · in Arbeit"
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
    },
    {
      "name": "discover",
      "title": "Phase Discover – Problemraum erkunden",
      "description": "Den Problemraum eines Vorhabens öffnen, bevor eine Lösung feststeht; Ergebnis ist eine Erkundung unter docs/discovery/.",
      "origin": "leno-guide",
      "path": "leno-guide/workflows/discover.md",
      "implements": false,
      "release": false,
      "fields": [
        {
          "name": "idea",
          "label": "Idee oder Frage",
          "kind": "text",
          "step": "select",
          "required": true,
          "multiple": false,
          "default": "",
          "options": [],
          "hint": ""
        },
        {
          "name": "discovery",
          "label": "Erkundung fortsetzen (Kennung, optional)",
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
        "leno-discover",
        "leno-problem-value",
        "leno-cli"
      ],
      "objects": [
        "CONCEPT.md"
      ],
      "replaces": false
    },
    {
      "name": "define",
      "title": "Phase Define – Problem festlegen",
      "description": "Den Problemraum schließen; aus Erkundung und Gespräch entstehen Konzept und ein Feature mit Akzeptanzkriterien.",
      "origin": "leno-guide",
      "path": "leno-guide/workflows/define.md",
      "implements": false,
      "release": false,
      "fields": [
        {
          "name": "feature",
          "label": "Feature schärfen (optional)",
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
            },
            {
              "value": "F-0017",
              "label": "F-0017 Design-Phasen als Prompts"
            }
          ],
          "hint": ""
        },
        {
          "name": "input",
          "label": "Erkundung oder Vorhaben (optional)",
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
        "leno-define",
        "leno-core-function",
        "leno-cli"
      ],
      "objects": [
        "CONCEPT.md"
      ],
      "replaces": false
    },
    {
      "name": "ideate",
      "title": "Phase Ideate – Lösungen entwerfen",
      "description": "Zu einem Feature mehrere Optionen entwerfen, gegen die Akzeptanzkriterien bewerten und die Entscheidung als ADR vorlegen.",
      "origin": "leno-guide",
      "path": "leno-guide/workflows/ideate.md",
      "implements": false,
      "release": false,
      "fields": [
        {
          "name": "feature",
          "label": "Feature",
          "kind": "feature",
          "step": "select",
          "required": true,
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
            },
            {
              "value": "F-0017",
              "label": "F-0017 Design-Phasen als Prompts"
            }
          ],
          "hint": ""
        },
        {
          "name": "notes",
          "label": "Hinweise, Rahmen oder Ideen (optional)",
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
        "leno-ideate",
        "leno-cli"
      ],
      "objects": [
        "CONCEPT.md"
      ],
      "replaces": false
    },
    {
      "name": "prototype",
      "title": "Phase Prototype – kleinsten Stand bauen",
      "description": "Den kleinsten Stand eines Features in einem Intent mit Tasks umsetzen, an dem man den Nutzen sieht und lernt.",
      "origin": "leno-guide",
      "path": "leno-guide/workflows/prototype.md",
      "implements": true,
      "release": false,
      "fields": [
        {
          "name": "feature",
          "label": "Feature (neuer Intent dazu)",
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
            },
            {
              "value": "F-0017",
              "label": "F-0017 Design-Phasen als Prompts"
            }
          ],
          "hint": ""
        },
        {
          "name": "intent",
          "label": "Offener Intent fortsetzen",
          "kind": "intent",
          "step": "select",
          "required": false,
          "multiple": false,
          "default": "",
          "options": [
            {
              "value": "I-0001",
              "label": "I-0001 Arbeiten mit Intents über leno · in Prüfung"
            },
            {
              "value": "I-0003",
              "label": "I-0003 Eine Ablage für Dokumente · in Arbeit"
            },
            {
              "value": "I-0019",
              "label": "I-0019 Design-Phasen als Prompts · in Arbeit"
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
        "leno-prototype",
        "leno-intent",
        "leno-cli"
      ],
      "objects": [
        "AGENTS.md"
      ],
      "replaces": false
    },
    {
      "name": "test",
      "title": "Phase Test – gegen die Kriterien prüfen",
      "description": "Den gebauten Stand gegen die Akzeptanzkriterien und mit Menschen prüfen, ohne nachzubessern.",
      "origin": "leno-guide",
      "path": "leno-guide/workflows/test.md",
      "implements": false,
      "release": false,
      "fields": [
        {
          "name": "intent",
          "label": "Intent",
          "kind": "intent",
          "step": "select",
          "required": false,
          "multiple": false,
          "default": "",
          "options": [
            {
              "value": "I-0001",
              "label": "I-0001 Arbeiten mit Intents über leno · in Prüfung"
            },
            {
              "value": "I-0003",
              "label": "I-0003 Eine Ablage für Dokumente · in Arbeit"
            },
            {
              "value": "I-0019",
              "label": "I-0019 Design-Phasen als Prompts · in Arbeit"
            }
          ],
          "hint": ""
        },
        {
          "name": "feature",
          "label": "Feature",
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
            },
            {
              "value": "F-0017",
              "label": "F-0017 Design-Phasen als Prompts"
            }
          ],
          "hint": ""
        }
      ],
      "skills": [
        "leno-test",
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
      "name": "add-method",
      "description": "Eine neue Methodik (z. B. Design Sprint, Jobs to be Done, Pre-Mortem, Impact Mapping) oder einen neuen Phasen-Prompt in den Leno Guide aufnehmen – einordnen, nach den sieben Prinzipien rahmen und in der passenden Form ablegen (Eintrag in references/, eigene Referenz, eigener Skill, Prüfung in leno, Ablauf im Mod). Verwenden, wenn der Mensch eine Methode, ein Framework, einen Denkansatz oder ein Leitprinzip „mit reinnehmen“ will, bei „neue Methode“, „neue Phase“, „neuer Prompt“, „neues Prinzip“ oder wenn unklar ist, wohin eine Methode im Leno Guide gehört.",
      "origin": "repo",
      "plugin": "",
      "path": ".agents/skills/add-method/SKILL.md"
    },
    {
      "name": "add-object-type",
      "description": "Einen neuen Objekttyp für smr anlegen oder einen bestehenden ändern, also festlegen, wie eine Art von Objekt im Repo erkannt, ausgelesen, geprüft, erzeugt und dargestellt wird. Verwenden, wenn etwas Neues sichtbar werden soll, z. B. „Todos sichtbar machen“, „ADRs in der Übersicht zeigen“, „neuer Objekttyp“, „Objekttyp ändern“.",
      "origin": "repo",
      "plugin": "",
      "path": ".agents/skills/add-object-type/SKILL.md"
    },
    {
      "name": "leno-cli",
      "description": "Leno Guide – Befehle der CLI leno, mit Anlass und Grund. Einziger Ort der Befehlsreferenz; andere Leno-Skills verweisen hierher. Verwenden, wenn eine Leno-Datei (Konzept, Erkundung, Architektur, Feature, Intent, ADR) angelegt, die Details einer Entscheidung, eines Intents oder eines Features gelesen, die Phase eines Vorhabens abgefragt, eine Entscheidung angenommen, die Objekte eines Repos samt Beziehungen, seine Worktrees oder sein Changelog gelesen, Angaben geprüft, ein Intent samt Branch angelegt, der Stand des Branches abgefragt, die nächste Intent-ID gebraucht, die Leno-Prüfung eingerichtet oder ausgeführt, der Marketplace in Claude Code oder Codex installiert, angezeigt oder entfernt, ein Auftrag an einen Agenten aus einem Ablauf zusammengesetzt, nach verfügbaren Skills gefragt oder eine Idee bzw. ein Feedback im Eingang festgehalten wird.",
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
      "name": "leno-define",
      "description": "Leno Guide – Phase Define. Schließt den Problemraum eines Vorhabens: aus Erkundung und Gespräch entstehen Konzept (CONCEPT.md) und ein Feature mit Story, nummerierten Akzeptanzkriterien und Grenzfällen. Aufruf auch mit Kennung, z. B. „leno-define F-0017“ oder „leno-define D-0001“, um ein Feature zu schärfen bzw. aus einer Erkundung abzuleiten. Verwenden bei „Define“, „Problem festlegen“, „Konzept schreiben“, „Feature schneiden“, „Akzeptanzkriterien“, „Working Backwards“, „Pressemitteilung“, „FAQ“, „Fokus“, „Umfang begrenzen“, oder wenn eine Erkundung reif für ein Konzept ist.",
      "origin": "plugin",
      "plugin": "leno-guide",
      "path": "leno-guide/skills/leno-define/SKILL.md"
    },
    {
      "name": "leno-discover",
      "description": "Leno Guide – Phase Discover. Öffnet den Problemraum eines Vorhabens, bevor eine Lösung feststeht – Wozu, Beobachtungen, Referenzen mit Quelle, Annahmen, offene Fragen – und hält das Ergebnis als Erkundung unter docs/discovery/ fest, Rohideen im Eingang. Aufruf auch mit Kennung, z. B. „leno-discover D-0001“, um eine Erkundung fortzusetzen. Verwenden bei „Discover“, „erkunden“, „Problemraum“, „recherchieren, bevor wir planen“, „Brainstorming“, „Start with Why“, „How might we“, „5 Whys“, „Stakeholder“, „Prior Art“, „was gibt es schon“, oder wenn eine Idee noch zu unscharf für ein Konzept ist.",
      "origin": "plugin",
      "plugin": "leno-guide",
      "path": "leno-guide/skills/leno-discover/SKILL.md"
    },
    {
      "name": "leno-guide",
      "description": "Leno Guide – Einstieg in Haltung und Vorgehen: die sieben Prinzipien, die Leno-Fragen (Nutzen, Kern, kleinster Stand), der Ablauf Konzept → Feature → Intent → Task mit den Phasen nach Design Thinking im Double Diamond, welcher Blickwinkel- oder Phasen-Skill wann gilt, und dass der Agent selbst festhält, wenn ihn ein Leno-Skill, leno oder der Mod behindert (Eingang für Ideen und Feedback). Verwenden zu Beginn der Arbeit in einem Repo mit Leno, wenn ein Vorhaben oder Artefakt neu entsteht oder wesentlich erweitert wird, wenn unklar ist, welcher Leno-Skill passt, wenn eine Anweisung eines Leno-Skills unklar oder widersprüchlich ist, ein leno-Befehl fehlt, eine Meldung von leno falsch oder unverständlich ist, oder wenn eine Idee oder ein Feedback festgehalten werden soll.",
      "origin": "plugin",
      "plugin": "leno-guide",
      "path": "leno-guide/skills/leno-guide/SKILL.md"
    },
    {
      "name": "leno-ideate",
      "description": "Leno Guide – Phase Ideate. Öffnet den Lösungsraum zu einem Feature mit Akzeptanzkriterien: mehrere Optionen entwerfen, gegen die Kriterien und gutes Design bewerten und die Entscheidung als ADR vorlegen; Leitideen und Qualitätsziele in ARCHITECTURE.md. Aufruf auch mit Kennung, z. B. „leno-ideate F-0017“ oder „leno-ideate ADR-0008“, um Optionen zu einem Feature zu entwerfen bzw. eine Entscheidung fortzusetzen. Verwenden bei „Ideate“, „Lösungsideen“, „Optionen“, „Varianten“, „Alternativen abwägen“, „Architektur“, „ADR“, „Entscheidung vorbereiten“, „Crazy 8s“, „morphologischer Kasten“, „Entscheidungsmatrix“, „Dieter Rams“, „gutes Design“.",
      "origin": "plugin",
      "plugin": "leno-guide",
      "path": "leno-guide/skills/leno-ideate/SKILL.md"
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
      "name": "leno-prototype",
      "description": "Leno Guide – Phase Prototype. Setzt den kleinsten Stand eines Features um, an dem man den Nutzen sieht und lernt – in einem Intent mit Tasks auf einem Branch, jeder Commit mit Task-Trailer. Aufruf auch mit Kennung, z. B. „leno-prototype F-0017“ oder „leno-prototype I-0019“, um einen Intent zum Feature anzulegen bzw. einen offenen fortzusetzen. Verwenden bei „Prototype“, „Prototyp“, „umsetzen“, „kleinster Stand“, „MVP“, „Walking Skeleton“, „Durchstich“, „Wizard of Oz“, „Fake Door“, „Attrappe“, oder wenn eine Entscheidung angenommen ist und gebaut werden soll.",
      "origin": "plugin",
      "plugin": "leno-guide",
      "path": "leno-guide/skills/leno-prototype/SKILL.md"
    },
    {
      "name": "leno-setup",
      "description": "Richtet die Leno-Prüfung (Intent → Task → Commit) in einem Git-Repository über die CLI leno ein oder aktualisiert sie – leno.yaml, Intent-Ordner, commit-msg-Hook, CI-Schritt und die Agenten-Hooks des Plugins. Verwenden bei „Leno einrichten“, „Leno-Prüfung aktivieren“, wenn der Sitzungshinweis eine fehlende Leno-Prüfung meldet, die CI die Prüfung übernehmen soll oder ein Repo noch die alte Python-Prüfung in .leno/ nutzt.",
      "origin": "plugin",
      "plugin": "leno-guide",
      "path": "leno-guide/skills/leno-setup/SKILL.md"
    },
    {
      "name": "leno-test",
      "description": "Leno Guide – Phase Test. Prüft den gebauten Stand gegen die Akzeptanzkriterien des Features und mit Menschen, hält das Ergebnis je Kriterium im Intent fest und Erkenntnisse im Eingang – ohne nachzubessern. Aufruf auch mit Kennung, z. B. „leno-test I-0019“ oder „leno-test F-0017“, um einen Intent bzw. ein Feature zu prüfen. Verwenden bei „Test“, „prüfen“, „abnehmen“, „Abnahme“, „Akzeptanzkriterien prüfen“, „ist das fertig“, „Nutzertest“, „Feedback einholen“, „Feedback Capture Grid“, oder wenn ein Intent in Review geht.",
      "origin": "plugin",
      "plugin": "leno-guide",
      "path": "leno-guide/skills/leno-test/SKILL.md"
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
