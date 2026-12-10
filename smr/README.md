# smr – das Projekt sichtbar machen

smr zeigt, was in einem Repo ansteht: Features, Entscheidungen (ADRs) und die laufende Arbeit aus den Intents; Vorhaben (`CONCEPT.md`) folgen mit [I-0005](../docs/intents/I-0005-overview-start.md). Erkannt und ausgelesen wird nur in `leno`; die Oberflächen zeigen die Ausgabe von `leno objects --json` an ([Vertrag leno.objects/1](contract/README.md)).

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

Im Chat `/project-overview` eingeben. Der Bereich hat fünf Reiter: Start, Architektur, Arbeit, Dateien, Worktrees; ← und → blättern, 1 bis 5 wählen direkt, r lädt neu. Start zeigt oben die Kennzahlen, darunter Features, Entscheidungen, offene Arbeit (geplant, in Arbeit, in Prüfung) und die Prüfmeldungen von `leno`. Architektur, Dateien und Worktrees sagen, mit welchem Intent ihr Inhalt folgt. Ein Klick auf eine Zeile legt einen Verweis wie `@file:docs/intents/I-0002-project-overview.md:12` ins Eingabefeld, sodass du direkt dazu weiterfragen kannst. Die Statuszeile nennt den Intent in Arbeit und wie viele seiner Schritte erledigt sind.

Arbeit zeigt, wie weit jedes Feature ist und was als Nächstes zu tun ist ([work-progress](../docs/features/work-progress.md)). Oben steht in einer Zeile, wie die Objekte zusammenhängen: Konzept → Feature → Akzeptanzkriterium ← Task ← Intent → Commits, Entscheidungen wirken quer auf alle. Darunter je Feature ein Balken: wie viele seiner Akzeptanzkriterien erledigte Tasks schon abdecken. „unbekannt“ heißt, dass noch kein Task ein Kriterium dieses Features nennt; „keine Kriterien“, dass das Feature keine hat. Die Liste „Zu erledigen“ sammelt vorgeschlagene Entscheidungen, offene Tasks der Intents in Arbeit, ungeklärte Vorschläge und offene Fachfragen („Offen: …“) aus Features und Entscheidungen und die Prüfmeldungen, jeweils mit Datei und Zeile. Rechts neben jedem Eintrag sitzt ein kleiner Knopf:

- **annehmen** bei einer vorgeschlagenen Entscheidung: setzt sie mit `leno adr accept` auf „angenommen“, ändert sonst nichts an der Datei und zeigt das Ergebnis der Prüfung.
- **bearbeiten** bei allen anderen: legt „Bearbeite @…“ ins Eingabefeld. Abgeschickt wird erst, wenn du Enter drückst.

Hat ein Eintrag keine Datei (etwa eine Prüfmeldung zum ganzen Repo), legen Klick und „bearbeiten“ seinen Text in Anführungszeichen ins Eingabefeld. Die Meldung nach „annehmen“ bleibt stehen, bis du neu lädst, den Reiter wechselst oder eine Antwort im Chat fertig ist.

Was zählt und was als ungeklärter Vorschlag gilt, rechnet `leno` aus ([Vertrag](contract/README.md), „Fortschritt und offene Fragen“).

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
