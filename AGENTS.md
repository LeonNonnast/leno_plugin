# Agentenanweisungen

## Einstieg

Dieses Repo stellt Funktionen bereit, mit denen Menschen und KI-Agenten ein Projekt gleich verstehen und Agenten nach der Arbeitsweise des Menschen vorgehen. Vision, Problem, Lösungsansatz und Strategie stehen in [CONCEPT.md](CONCEPT.md).

Hier werden die Projekte `leno-guide` und `show_me_repo` ohne Git-Historie zusammengeführt. Bisher übernommen: Teile von `leno-guide`; aus `show_me_repo` die Idee der Oberflächen, neu gebaut unter `smr/`.

## Struktur

| Ordner | Inhalt |
| --- | --- |
| `leno-guide/` | Plugin für Haltung und Vorgehen (Manifest folgt) |
| `leno-guide/skills/<name>/` | ein Skill: `SKILL.md`, dazu `references/`, `templates/`, `scripts/` |
| `leno-guide/skills/leno-guide/` | vorerst nur gemeinsame Werkzeuge (`scripts/`, `references/`); `scripts/leno_common.py` ist die einzige Quelle der Bausteine, die `create.py` und `leno-setup/scripts/leno_check.py` teilen; die `SKILL.md` folgt |
| `leno-guide/tests/` | Tests der Skripte |
| `docs/features/` | Features bzw. User Stories mit Akzeptanzkriterien, eine Datei je Feature ([Schema](leno-guide/skills/leno-core-function/SKILL.md)) |
| `cli/` | Marketplace-CLI `leno` (Go) mit eigenem [CONCEPT.md](cli/CONCEPT.md) und [README](cli/README.md); ADRs, Features und Intents unter `cli/docs/` (`adr/`, `features/`, `intents/`) |
| `smr/` | Plugin, das ein Projekt sichtbar macht ([README](smr/README.md)): `contract/` (Datenvertrag und Vorschau), `claude-mod/` (Mod für Claude Code), `vscode/` (Ansicht im Explorer); erkannt wird nur in `leno`, die Oberflächen lesen keine Markdown-Dateien |
| `.claude-plugin/marketplace.json` | Marketplace für Claude Code; nennt bisher nur den Mod aus `smr/claude-mod` |
| `.agents/skills/` | Skills für die Arbeit an diesem Repo; `.claude/skills` ist ein Symlink darauf, damit Claude Code sie findet |

Wie Objekttypen erkannt, ausgelesen und dargestellt werden, beschreibt das Feature [object-adapters](docs/features/object-adapters.md).

## Konventionen

- Ordner- und Dateinamen englisch, Inhalte deutsch.
- Ordnername eines Skills = `name` im Frontmatter seiner `SKILL.md`.
- Eine Information, ein Ort: Vorhandenes ableiten oder verlinken, nicht kopieren.
- Was ins Konzept gehört, regelt [leno-problem-value](leno-guide/skills/leno-problem-value/SKILL.md).
- Skripte nutzen nur die Python-Standardbibliothek, ab Python 3.9; Go-Code (`cli/`) nur die Go-Standardbibliothek.
- Skills funktionieren in Claude Code und Codex: SKILL.md-Format, keine Claude-spezifischen Variablen in Skills. Hooks sind ein Zusatz, kein Muss.
- Neue Leno-Dateien mit `leno-guide/skills/leno-guide/scripts/create.py <typ>` anlegen ([Aufrufe](leno-guide/skills/leno-guide/references/file-tools.md)).

## Prüfen

```bash
(cd leno-guide && PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover tests)
(cd cli && test -z "$(gofmt -l .)" && go vet ./... && go test ./...)
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s smr/contract/tests
claude plugin validate smr/claude-mod && claude plugin test smr/claude-mod
(cd smr/vscode && npm test)
```

## Arbeitsweise

- Implementierung, Tests, Review und Dokumentation laufen über Subagenten. Der Hauptagent plant, verteilt und fasst zusammen.
- Jede Änderung prüft ein separater Subagent, der nicht an der Umsetzung beteiligt war.

## Git

Privates Repo. Commits nur mit der globalen privaten Git-Identität. Keine Overrides per `-c user.email=…`, `--author` oder repo-lokalem `git config user.*`, keine geschäftliche Adresse als Autor oder Committer.

Die Leno-Commit-Prüfung (Intent → Task → Commit, Skill [leno-setup](leno-guide/skills/leno-setup/SKILL.md)) ist in diesem Repo noch nicht eingerichtet.
