# smr – das Projekt sichtbar machen

smr zeigt, was in einem Repo ansteht: Features, Entscheidungen (ADRs) und die laufende Arbeit aus den Intents; Vorhaben (`CONCEPT.md`) folgen mit [I-0005](../docs/intents/I-0005-overview-start.md). Erkannt und ausgelesen wird nur in `leno`; die Oberflächen zeigen die Ausgabe von `leno objects --json` an ([Vertrag leno.objects/1](contract/README.md)), der Mod für den Reiter Worktrees zusätzlich `leno worktrees --json` ([Vertrag leno.worktrees/1](contract/README.md#vertrag-lenoworktrees1)).

| Ordner | Inhalt |
| --- | --- |
| `contract/` | Form der Objekt- und Worktree-Ausgabe von `leno` |
| `claude-mod/` | Mod für Claude Code: Bereich „Projektübersicht“ mit Reitern neben dem Chat und Statuszeile |
| `vscode/` | VS-Code-Ansicht „Projektübersicht“ im Explorer |

Beide Oberflächen brauchen `leno` im `PATH` ([Bauen](../cli/README.md)), z. B. aus dem Ordner `cli`: `go install ./cmd/leno`.

## Claude Code

```sh
claude --plugin-dir smr/claude-mod
```

Im Chat `/project-overview` eingeben. Der Bereich hat fünf Reiter: Start, Architektur, Arbeit, Dateien, Worktrees; ← und → blättern, 1 bis 5 wählen direkt, r lädt neu. Start zeigt oben die Kennzahlen, darunter Features, Entscheidungen, offene Arbeit (geplant, in Arbeit, in Prüfung) und die Prüfmeldungen von `leno`. Worktrees zeigt, was in jedem Worktree des Repos läuft: oben die Basis (`base_branch` aus `leno.yaml`, sonst `main`) und wie viele Worktrees aktiv, ruhend und erledigt sind, darunter je Zustand eine Gruppe. Jede Zeile nennt den Branch, wie viele Commits er vor und hinter der Basis liegt, die offenen Dateien, den letzten Commit und warum er so eingestuft ist. Aktiv heißt: offene Änderungen oder ein Commit in den letzten 24 Stunden; erledigt heißt: gemergt oder sein Intent steht auf `done`; sonst ruhend. Ein fehlender Ordner ist markiert. Ein Klick legt einen Verweis wie `@worktree:/pfad/zum/worktree` ins Eingabefeld; ein Worktree mit Leerzeichen im Ordnerpfad ist vorerst nicht klickbar, die Zeile sagt das. Fehlt die Übersicht der Objekte, bleibt der Reiter Worktrees trotzdem erreichbar. Start zählt die aktiven Worktrees als Kennzahl. Die übrigen Reiter sagen, mit welchem Intent ihr Inhalt folgt. Ein Klick auf eine Zeile legt einen Verweis wie `@file:docs/intents/I-0002-project-overview.md:12` ins Eingabefeld, sodass du direkt dazu weiterfragen kannst. Die Statuszeile nennt den Intent in Arbeit und wie viele seiner Schritte erledigt sind.

Live mitlesen: Der Bereich liest nach jeder Antwort im Chat neu. Wer am Mod selbst arbeitet, startet Claude Code mit `--plugin-dir smr/claude-mod` aus dem Worktree, in dem er arbeitet; Änderungen am Mod lädt Claude Code dann am Ende jeder Antwort neu.

Prüfen: `claude plugin validate smr/claude-mod` und `claude plugin test smr/claude-mod`.

## VS Code

Im Explorer erscheint unter den Dateien die Ansicht „Projektübersicht“. Die Kopfzeile zeigt die Kennzahlen, darunter die Gruppen; ein Klick öffnet die Datei an der passenden Zeile. Die Ansicht liest neu, wenn sich ein `CONCEPT.md` oder eine Markdown-Datei unter einem `docs/`-Ordner ändert. Sie bleibt auf ihrem Stand; die neuen Reiter entstehen nur im Mod ([object-model](../docs/features/object-model.md)). Sie läuft nur in vertrauenswürdigen Ordnern, weil sie `leno` und `git` startet.

Bauen und testen (Node 20 oder neuer):

```sh
cd smr/vscode
npm install
npm test
npm run package        # erzeugt project-overview.vsix
code --install-extension project-overview.vsix
```
