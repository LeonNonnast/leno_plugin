# smr – das Projekt sichtbar machen

smr zeigt, was in einem Repo ansteht: Features, Entscheidungen (ADRs), die laufende Arbeit aus den Intents und die Architektur aus den Komponenten; Vorhaben (`CONCEPT.md`) folgen mit [I-0005](../docs/intents/I-0005-overview-start.md). Erkannt und ausgelesen wird nur in `leno`; die Oberflächen zeigen die Ausgabe von `leno objects --json` an ([Vertrag leno.objects/1](contract/README.md)).

| Ordner | Inhalt |
| --- | --- |
| `contract/` | Form der Objektausgabe von `leno` |
| `claude-mod/` | Mod für Claude Code: Bereich „Projektübersicht“ mit Reitern neben dem Chat und Statuszeile |
| `vscode/` | VS-Code-Ansicht „Projektübersicht“ im Explorer |

Beide Oberflächen brauchen `leno` im `PATH` ([Bauen](../cli/README.md)), z. B. aus dem Ordner `cli`: `go install ./cmd/leno`.

## Claude Code

```sh
claude --plugin-dir smr/claude-mod
```

Im Chat `/project-overview` eingeben. Der Bereich hat fünf Reiter: Start, Architektur, Arbeit, Dateien, Worktrees; ← und → blättern, 1 bis 5 wählen direkt, r lädt neu. Start zeigt oben die Kennzahlen, darunter Features, Entscheidungen, offene Arbeit (geplant, in Arbeit, in Prüfung) und die Prüfmeldungen von `leno`. Architektur zeigt die Teile des Repos immer in zwei Ebenen: oben die Gruppen nach Art mit Pfeilen, z. B. „Clients (Mod, VS-Code-Ansicht) → CLI (Befehle)“, darunter je Gruppe ihre Komponenten oder, bei nur einer, deren Teile. Enter oder Klick öffnet eine Komponente mit ›; sie steht dann oben, ihre Teile darunter. Backspace oder z geht zurück. Ein Klick auf einen Eintrag ohne › (z. B. einen Befehl) oder auf die oberste Zeile einer geöffneten Komponente legt einen Verweis auf seine Datei ins Eingabefeld. Komponenten sind Ordner mit `CONCEPT.md` oder Manifest; was sich nicht ableiten lässt, steht als `kind:` und `uses:` im Kopf des Konzepts ([architecture-view](../docs/features/architecture-view.md)). Die übrigen Reiter sagen, mit welchem Intent ihr Inhalt folgt. Ein Klick auf eine Zeile legt einen Verweis wie `@file:docs/intents/I-0002-project-overview.md:12` ins Eingabefeld, sodass du direkt dazu weiterfragen kannst. Die Statuszeile nennt den Intent in Arbeit und wie viele seiner Schritte erledigt sind.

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
