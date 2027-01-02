# Agentenanweisungen

## Einstieg

Dieses Repo stellt Funktionen bereit, mit denen Menschen und KI-Agenten ein Projekt gleich verstehen und Agenten nach der Arbeitsweise des Menschen vorgehen. Vision, Problem, Lösungsansatz und Strategie stehen in [CONCEPT.md](CONCEPT.md).

Hier werden die Projekte `leno-guide` und `show_me_repo` ohne Git-Historie zusammengeführt. Bisher übernommen: Teile von `leno-guide`; aus `show_me_repo` die Idee der Oberflächen, neu gebaut unter `smr/`.

## Struktur

| Ordner | Inhalt |
| --- | --- |
| `README.md` | Einstieg für Fremde: was das Repo ist, `leno` und die Plugins einrichten, prüfen, aktualisieren, entfernen, Fehlerbehebung; die Installationsanleitung; nur das Büro beschreibt sein eigenes README unter `leno-office/` |
| `leno-guide/` | Plugin für Haltung und Vorgehen mit Manifesten für Claude Code (`.claude-plugin/`) und Codex (`.codex-plugin/`), Installation im [README im Stamm](README.md); `hooks/hooks.json` hält die Agenten-Hooks für Claude Code (Stand beim Sitzungsstart, Sperre vor dem Schreiben ohne aktiven Intent), wirksam nach der Installation des Plugins |
| `leno-guide/workflows/` | Standard-Abläufe und Leitplanken für Prompts ([Aufbau](leno-guide/workflows/README.md)); `leno` bettet eine mit `go generate` erzeugte Kopie ein ([ADR-0007](docs/adr/ADR-0007-workflow-templates.md)) |
| `leno-guide/skills/<name>/` | ein Skill: `SKILL.md`, dazu `references/`, `scripts/`; die Befehle von `leno` beschreibt nur [leno-cli](leno-guide/skills/leno-cli/SKILL.md); je Phase nach Design Thinking ein Skill `leno-discover` bis `leno-test` ([design-phases](docs/features/F-0017-design-phases.md)); technische Skills (`agent-runtime-copilot-sdk`, `agent-ui-protocols`, `claude-connector-listing`, `alexa-plus-mcp`, `claude-widgets`, `mcp-public-docs`, `admin-view`, `healthz-live-commit`, `clean-code`, `docs-as-skills`, `llm-evals`, `llm-judge`, `component-spec`, `unslop-design`, `ui-delight`, `brand-identity`, `first-run-wizard`, `payment-integration`, `interactive-calculator`, `mobile-pwa` mit `mobile-pwa-gestures`, `mobile-pwa-layers`, `mobile-pwa-keyboard`, `mobile-pwa-push`, `chat-voice-patterns`, `apple-design` mit `apple-design-navigation`, `apple-design-system`, `apple-design-craft`, `marketing`, `content-marketing`, `social-media`, `community-building`, `seo`, `geo`, `ai-visibility`) enthalten nur allgemeines Wissen, keine Kunden, Arbeitgeberprojekte oder internen Paketnamen; Guides (`guide-agent-loop`, `guide-agent-connector`, `guide-payment`, `guide-mobile-dev`, `guide-design-awards`, `guide-sales-marketing`, `guide-community`) sammeln Skills zu einem Vorhaben in einer Reihenfolge; Verweis-Skills (`ci-optimization`, `setup-agent-environment`, `youtube-transcript-downloader`) haben keine eigenen Anweisungen, sondern laden einen fremden Skill von einem festgehaltenen Commit ([external-skills](leno-guide/skills/leno-guide/references/external-skills.md)); was alle Skills verlangen, fasst die [Checkliste MUST / SHOULD / COULD](leno-guide/skills/leno-guide/references/checklist.md) zusammen |
| `leno-guide/skills/leno-guide/` | Einstieg in Haltung, Leno-Fragen, Vorgehen und Blickwinkel; `references/session-start.md` regelt, welche Frage in welches Dokument gehört; weist den Agenten an, Behinderungen durch Leno selbst im Eingang festzuhalten ([SKILL.md](leno-guide/skills/leno-guide/SKILL.md)); dazu gemeinsame Werkzeuge (`scripts/`, `references/`): `scripts/leno_common.py` hält die Bausteine der Python-Prüfung `leno-setup/scripts/leno_check.py` (eingefroren, abgelöst durch `leno`, Entfernen offen) |
| `leno-guide/tests/` | Tests der Skripte |
| `docs/` | Ablage für das ganze Repo: `adr/` (Entscheidungen), `features/` (Features bzw. User Stories mit Akzeptanzkriterien, eine Datei je Feature, [Schema](leno-guide/skills/leno-core-function/SKILL.md)), `intents/` (Intents), `inbox/` (Eingang für Ideen und Feedback, [inbox](docs/features/F-0013-inbox.md)); Pfade in [leno.yaml](leno.yaml). Konzepte bleiben als `CONCEPT.md` bei ihrem Ordner |
| `cli/` | Marketplace-CLI `leno` (Go) mit eigenem [CONCEPT.md](cli/CONCEPT.md) und [README](cli/README.md); je Befehl eine Datei `cmd/leno/cmd_<name>.go`, je Objekttyp ein Adapter mit Vorlage unter `internal/objects/<typ>/` |
| `smr/` | Plugin, das ein Projekt sichtbar macht ([README](smr/README.md)): `contract/` (Verträge der Ausgaben von `leno objects`, `leno overview`, `leno overview --workspace`, `leno files`, `leno worktrees`, `leno changelog`, `leno workflows`, `leno workflow render`, `leno skills` und `leno ask`), `claude-mod/` (Mod für Claude Code, ein Reiter je Datei unter `hooks/tabs/`), `vscode/` (Ansicht im Explorer); erkannt wird nur in `leno`, die Oberflächen lesen keine Markdown-Dateien |
| `leno-office/` | Plugin für das Büro ([README](leno-office/README.md), die Anleitung zur Einrichtung): Hooks für Claude Code (`hooks/hooks.json`) und Codex (`hooks/codex-hooks.json`), beide über `scripts/office-hook.sh`, und der Skill mit den Befehlen; die Logik liegt in `cli/internal/office/` ([ADR-0011](docs/adr/ADR-0011-office-client.md)) |
| `.claude-plugin/marketplace.json`, `.agents/plugins/marketplace.json` | Marketplace für Claude Code (Plugins `leno-guide`, `leno-office` und Mod aus `smr/claude-mod`) bzw. Codex (`leno-guide` und `leno-office`; den Mod gibt es nur für Claude Code) |
| `.agents/skills/` | Skills für die Arbeit an diesem Repo; `.claude/skills` ist ein Symlink darauf, damit Claude Code sie findet |

Wie Objekttypen erkannt, ausgelesen, geprüft, erzeugt und dargestellt werden, beschreibt das Feature [object-model](docs/features/F-0007-object-model.md); einen neuen Typ anlegen: Skill [add-object-type](.agents/skills/add-object-type/SKILL.md).

## Konventionen

- Ordner- und Dateinamen englisch, Inhalte deutsch.
- Ordnername eines Skills = `name` im Frontmatter seiner `SKILL.md`.
- Eine Information, ein Ort: Vorhandenes ableiten oder verlinken, nicht kopieren.
- Was ins Konzept gehört, regelt [leno-problem-value](leno-guide/skills/leno-problem-value/SKILL.md).
- Skripte nutzen nur die Python-Standardbibliothek, ab Python 3.9; Go-Code (`cli/`) nur die Go-Standardbibliothek.
- Skills funktionieren in Claude Code und Codex: SKILL.md-Format, keine Claude-spezifischen Variablen in Skills. Hooks sind ein Zusatz, kein Muss.
- Neue Leno-Dateien mit `leno new <typ>` anlegen, danach `leno validate` ([leno-cli](leno-guide/skills/leno-cli/SKILL.md)).
- Skills im Leno Guide anlegen, ändern oder entfernen nach dem Skill [add-skill](.agents/skills/add-skill/SKILL.md); dabei die Checkliste MUST / SHOULD / COULD im selben Intent nachziehen.
- Sammlungen von Skills sind Guides: ein Skill `guide-<thema>` nach der [Vorlage](leno-guide/skills/docs-as-skills/references/guide-template.md), der Skills aus verschiedenen Ordnern in eine Reihenfolge bringt und verlinkt, ohne ihre Regeln zu wiederholen. Wird ein Skill umbenannt, verschoben oder entfernt, die Guides im selben Intent nachziehen.

## Prüfen

```bash
(cd leno-guide && PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover tests)
(cd cli && test -z "$(gofmt -l .)" && go vet ./... && go test ./...)
leno validate
claude plugin validate smr/claude-mod && claude plugin test smr/claude-mod
(cd smr/vscode && npm test)
```

Diese Befehle und bei Pull Requests `leno check range` führt der CI-Workflow [ci.yml](.github/workflows/ci.yml) aus; wie er die Werkzeuge installiert, steht dort.

## Arbeitsweise

- Implementierung, Tests, Review und Dokumentation laufen über Subagenten. Der Hauptagent plant, verteilt und fasst zusammen.
- Jede Änderung prüft ein separater Subagent, der nicht an der Umsetzung beteiligt war.

## Git

Privates Repo. Commits nur mit der globalen privaten Git-Identität. Keine Overrides per `-c user.email=…`, `--author` oder repo-lokalem `git config user.*`, keine geschäftliche Adresse als Autor oder Committer.

Es gilt die Leno-Commit-Prüfung (Intent → Task → Commit, Skill [leno-intent](leno-guide/skills/leno-intent/SKILL.md)): jeder Commit trägt `Task: I-xxxx/Tn` zu einem Intent unter `docs/intents/`. Konfiguration in [leno.yaml](leno.yaml); den lokalen Hook richtet `leno setup` ein (`leno` muss dafür im PATH liegen, siehe [cli/README.md](cli/README.md)).
