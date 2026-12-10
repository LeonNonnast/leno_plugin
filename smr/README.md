# smr – das Projekt sichtbar machen

smr zeigt, was in einem Repo ansteht: Vorhaben (`CONCEPT.md`), Features, Entscheidungen (ADRs) und die laufende Arbeit aus den Intents. Erkannt und ausgelesen wird nur in `leno`; die Oberflächen zeigen dessen Ausgabe an ([Datenvertrag](contract/README.md)).

| Ordner | Inhalt |
| --- | --- |
| `contract/` | Form der Objektausgabe und eine per Skript erzeugte Vorschau aus diesem Repo |
| `claude-mod/` | Mod für Claude Code: Bereich „Projektübersicht“ neben dem Chat und Statuszeile |
| `vscode/` | VS-Code-Ansicht „Projektübersicht“ im Explorer |

Die Vorschau erzeugt `python3 smr/contract/gen_preview.py` neu. Solange `leno objects --json` noch nicht verfügbar ist ([I-0002](../cli/docs/intents/I-0002-project-overview.md), T4), zeigen beide Oberflächen die Vorschau und sagen das deutlich.

## Claude Code

```sh
claude --plugin-dir smr/claude-mod
```

Im Chat `/project-overview` eingeben. Der Bereich zeigt oben die Kennzahlen, darunter Vorhaben, Features, Entscheidungen und offene Arbeit (geplant, in Arbeit, in Prüfung). Ein Klick auf eine Zeile legt einen Verweis wie `@file:cli/docs/intents/I-0002-project-overview.md:12` ins Eingabefeld, sodass du direkt dazu weiterfragen kannst. Die Statuszeile nennt den Intent in Arbeit und wie viele seiner Schritte erledigt sind.

Prüfen: `claude plugin validate smr/claude-mod` und `claude plugin test smr/claude-mod`.

## VS Code

Im Explorer erscheint unter den Dateien die Ansicht „Projektübersicht“. Die Kopfzeile zeigt die Kennzahlen, darunter die Gruppen; ein Klick öffnet die Datei an der passenden Zeile. Die Ansicht liest neu, wenn sich ein `CONCEPT.md`, eine Markdown-Datei unter einem `docs/`-Ordner oder die Vorschau ändert. Sie läuft nur in vertrauenswürdigen Ordnern, weil sie `leno` und `git` startet.

Bauen und testen (Node 20 oder neuer):

```sh
cd smr/vscode
npm install
npm test
npm run package        # erzeugt project-overview.vsix
code --install-extension project-overview.vsix
```
