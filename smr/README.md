# smr – das Projekt sichtbar machen

smr zeigt, was in einem Repo ansteht: die Vorhaben (`CONCEPT.md`), Features, Entscheidungen (ADRs), die laufende Arbeit aus den Intents und die Architektur aus den Komponenten. Worum es geht, steht im [Konzept](CONCEPT.md). Erkannt und ausgelesen wird nur in `leno`; die Oberflächen zeigen die Ausgabe von `leno overview --json` bzw. `leno objects --json` an, der Mod für die Reiter Changelog, Dateien, Worktrees und Abläufe zusätzlich `leno changelog --json`, `leno files --json`, `leno worktrees --json`, `leno workflows --json` und `leno skills --json`, für die Details im Reiter Arbeit `leno show --json` ([Verträge](contract/README.md)).

| Ordner | Inhalt |
| --- | --- |
| `contract/` | Form der Ausgaben von `leno`: Objekte und Startseite ([leno.objects/2, leno.overview/1](contract/README.md)), mehrere Repos ([leno.workspace/1](contract/README.md#vertrag-lenoworkspace1)), geänderte Dateien ([leno.files/1](contract/files.md)), Worktrees ([leno.worktrees/1](contract/README.md#vertrag-lenoworktrees1)), Changelog ([leno.changelog/1](contract/README.md#vertrag-lenochangelog1)), Abläufe und Skills ([leno.workflows/1, leno.workflow-render/1, leno.skills/1](contract/workflows.md)), Details ([leno.show/1](contract/README.md#vertrag-lenoshow1)), Annehmen ([leno.adr-accept/1](contract/README.md#vertrag-lenoadr-accept1)) |
| `claude-mod/` | Mod für Claude Code: Bereich „Projektübersicht“ mit Reitern neben dem Chat und Statuszeile |
| `vscode/` | VS-Code-Ansicht „Projektübersicht“ im Explorer |

Beide Oberflächen brauchen `leno` ([Bauen](../cli/README.md)), z. B. aus dem Ordner `cli`: `go install ./cmd/leno`. Der Mod sucht es zuerst im `PATH`, dann dort, wohin `go install` baut (`GOBIN`, `GOPATH/bin`, `~/go/bin`). Findet er es nur dort, zeigt er alles und sagt oben „leno liegt nicht im PATH“ mit der Zeile, die das behebt. Fehlt es ganz, heißt es „leno ist nicht installiert“; kennt das gefundene `leno` einen Befehl noch nicht, „leno ist zu alt“, nie beides zugleich. Die VS-Code-Ansicht sucht nur im `PATH`.

## Claude Code

```sh
claude --plugin-dir smr/claude-mod
```

Im Chat `/project-overview` eingeben. Der Bereich hat acht Reiter: Start, Architektur, Arbeit, Changelog, Dateien, Worktrees, Abläufe, Eingang; ← und → blättern, 1 bis 8 wählen direkt, r lädt neu.

### Startseite

Der Reiter Start ist die Startseite ([overview-start](../docs/features/F-0008-overview-start.md)) und beantwortet beim Wiedereinstieg: Wie steht es um das Projekt, und worum geht es in seinen Vorhaben?

- **Kennzahlen** oben: Vorhaben, Features, Akzeptanzkriterien, offene Entscheidungen, Intents in Arbeit, offene Tasks, erledigte Akzeptanzkriterien, Prüfmeldungen, geänderte Dateien, aktive Worktrees und „Eingang: n neu“; ein Klick auf diese öffnet den Reiter [Eingang](#eingang). Eine Kennzahl ohne gültigen Wert fehlt, statt 0 zu zeigen.
- **Vorhaben** darunter: jedes Konzept des Repos mit seinem Titel, das oberste zuerst, dann nach Ordner. Ein Klick klappt ein Vorhaben auf oder zu; beim Öffnen ist nur das oberste aufgeklappt. Aufgeklappt stehen da: **Idee** (das Problem und das Ziel in einem Satz), **Vision**, **Mission** und **Strategie**. Fehlt etwas davon, steht dort ein kurzer Hinweis, und `leno` zählt es als Prüfmeldung.
- Darunter vorerst Features, Entscheidungen, offene Arbeit und Prüfmeldungen.

Der Titel eines Vorhabens ist die erste Überschrift seines Konzepts ohne „– Konzept“; heißt sie nur „Konzept“, steht der Ordner da, im Stamm der Name des Repos. Wer dort etwa „Gesamtvorhaben“ sehen will, schreibt `# Gesamtvorhaben – Konzept`. Ein neues Vorhaben entsteht mit `leno new concept` ([Befehle](../leno-guide/skills/leno-cli/SKILL.md)). Dieselbe Startseite als Text: `leno overview`. Ein Klick auf einen Abschnitt oder eine Zeile legt einen Verweis wie `@file:docs/intents/I-0002-project-overview.md:12` ins Eingabefeld, sodass du direkt dazu weiterfragen kannst. Die Statuszeile nennt den Intent in Arbeit und wie viele seiner Schritte erledigt sind.

### Architektur

Architektur zeigt die Teile des Repos immer in zwei Ebenen: oben die Gruppen nach Art mit Pfeilen, z. B. „Clients (Mod, VS-Code-Ansicht) → CLI (Befehle)“, darunter je Gruppe ihre Komponenten oder, bei nur einer, deren Teile. Enter oder Klick öffnet eine Komponente mit ›; sie steht dann oben, ihre Teile darunter. Backspace oder z geht zurück. Ein Klick auf einen Eintrag ohne › (z. B. einen Befehl) oder auf die oberste Zeile einer geöffneten Komponente legt einen Verweis auf seine Datei ins Eingabefeld. Komponenten sind Ordner mit `CONCEPT.md` oder Manifest; was sich nicht ableiten lässt, steht als `kind:` und `uses:` im Kopf des Konzepts ([architecture-view](../docs/features/F-0001-architecture-view.md)).

### Arbeit

Arbeit zeigt je Feature an einem Ort, was erfüllt ist, was noch zu klären ist und welche Tasks dazu laufen ([feature-tree](../docs/features/F-0016-feature-tree.md), aufbauend auf [work-progress](../docs/features/F-0009-work-progress.md) und [nested-overview](../docs/features/F-0014-nested-overview.md)). Oben steht in einer Zeile, wie die Objekte zusammenhängen: Konzept → Feature → Akzeptanzkriterium ← Task ← Intent → Commits, Entscheidungen wirken quer auf alle.

Darunter steht der Baum: jedes Feature mit seiner Kennung vor dem Titel (z. B. „F-0012 Feature-IDs“) und einem Balken, wie viele seiner Akzeptanzkriterien erledigte Tasks schon abdecken. Darunter drei Gruppen, die es nur gibt, wenn sie Einträge haben:

- **Kriterien:** die Akzeptanzkriterien; abgedeckte gelten als erledigt.
- **Fragen und Entscheidungen:** offene Fachfragen („Offen: …“) und ungeklärte Vorschläge des Features und die Entscheidungen, auf die es verweist, mit Status und ihren eigenen offenen Fragen darunter.
- **Tasks:** die Intents zum Feature mit Status und darunter ihre Tasks. Ein Intent, der hier nur Kriterien mit `covers:` abdeckt, trägt den Hinweis „deckt hier nur Kriterien ab“.

Intents ohne Feature und Entscheidungen, auf die kein Feature verweist, stehen unter „ohne Feature“, die Prüfmeldungen als eigene Gruppe darunter. Erledigtes (abgedeckte Kriterien, abgelehnte oder ersetzte Entscheidungen, angenommene ohne offene Fragen, erledigte und abgebrochene Tasks und Intents) steht ausgegraut da, vorgeschlagene Entscheidungen hervorgehoben. „unbekannt“ heißt, dass noch kein Task ein Kriterium dieses Features nennt; „keine Kriterien“, dass das Feature keine hat. Ein Feature ohne Kriterien, Fragen und Intents gilt nicht als erledigt.

Oben steht, welcher Filter gilt: Beim Öffnen „Offen“, das blendet Erledigtes aus und damit auch Features, in denen nichts mehr offen ist; „Alle“ zeigt alles. Die Taste f (oder der Knopf daneben) schaltet um; die Wahl bleibt, solange der Bereich offen ist.

Das Zeichen links (▸ zu, ▾ auf) klappt auf und zu, bei Gruppen auch ein Klick auf den Namen. Beim Öffnen sind die Features mit einem Intent in Arbeit oder in Prüfung aufgeklappt, darin die Tasks und die Entscheidungen, die auf Annahme warten. Ein langer Titel bricht unter sich um; Balken und Zahl bleiben rechts zusammen.

Ein Klick auf eine Entscheidung, einen Intent oder eine offene Frage klappt darunter die Details auf, ein zweiter wieder zu. Die Details einer Entscheidung zeigen Status, Kontext, erwogene Optionen, Entscheidung mit Gründen und Folgen; die eines Intents Stand, Branch, Ziel („Bezug und Änderung“) und die Tasks mit abgedeckten Kriterien und Pflichten; ein fehlender Abschnitt steht als „nicht beschrieben“ da. Sie kommen aus `leno show <kennung> --json`, werden beim ersten Aufklappen geholt, beim Neuladen und nach „annehmen“ erneuert, solange sie aufgeklappt sind, und nach einem Fehler beim nächsten Aufklappen neu versucht. Der Stand eines Intents zählt wie seine Zeile im Baum abgebrochene Tasks nicht mit. Bei einer offenen Frage stehen der ganze Satz und wo er steht. In den Details sitzen die Knöpfe:

- **annehmen** nur bei einer vorgeschlagenen Entscheidung: setzt sie mit `leno adr accept` auf „angenommen“, ändert sonst nichts an der Datei und zeigt das Ergebnis der Prüfung und den nächsten Schritt. Committet wird nicht. Ist auf diesem Branch ein Intent aktiv, nennt der Schritt den Task für die Zeile `Task: …`; sonst (etwa auf `main`) erscheint der Knopf **Commit-Anweisung in den Chat**, der die Anweisung für einen kurzen Branch mit begründeter Ausnahme ins Eingabefeld legt. Den Knopf gibt es nur, wenn Kennung, Branch `docs/<kennung>-accepted` und Pfad der Datei zur Entscheidung passen und die Anweisung nicht zu lang ist; sonst steht nur die Meldung da.
- **bearbeiten** legt „Bearbeite @…“ ins Eingabefeld.
- **@ in den Chat** legt den Verweis `@…` ins Eingabefeld; nur dieser Knopf tut das.

Ein Klick auf ein Kriterium, einen Task oder ein Feature legt wie bisher einen Verweis ins Eingabefeld, bei einer Prüfmeldung ohne Datei ihren Text in Anführungszeichen. Abgeschickt wird erst, wenn du Enter drückst. Kennt `leno` die Kennung nicht, steht „nicht gefunden“ da und nur „@ in den Chat“; ist `leno` zu alt für `show`, sagen die Details das, der Baum bleibt nutzbar. Die Meldung nach „annehmen“ bleibt stehen, bis du neu lädst, den Reiter wechselst oder eine Antwort im Chat fertig ist.

Was zählt und was als ungeklärter Vorschlag gilt, rechnet `leno` aus ([Vertrag](contract/README.md), „Fortschritt und offene Fragen“).

### Changelog

Changelog zeigt, was sich im Projekt getan hat ([changelog-view](../docs/features/F-0011-changelog-view.md)). Oben steht „Noch nicht im Changelog“: die Commits seit der letzten Änderung von `CHANGELOG.md` (ohne Merge-Commits), je Intent zusammengefasst mit Kennung, Titel, Status und Anzahl; Commits ohne Task-Zeile `Task: I-xxxx/Tn` stehen unter „ohne Intent“, eine Kennung ohne Intent-Datei mit „Intent nicht gefunden“. Ein Klick auf eine Gruppe legt einen Prompt wie „Ergänze CHANGELOG.md um I-0011 (Feature-IDs und verschachtelte Übersicht) @file:docs/intents/I-0011-feature-ids.md:1“ ins Eingabefeld; abgeschickt wird erst mit Enter. Darunter stehen die Einträge der Datei, neueste zuerst, je mit Überschrift und Punkten; ein Klick legt einen Verweis auf die Zeile ins Eingabefeld. Gibt es noch kein `CHANGELOG.md`, sagt der Reiter das, zählt die Commits seit Beginn (höchstens die letzten 200) und schlägt beim Klick vor, die Datei anzulegen. Eine andere Datei wählt `changelog:` in `leno.yaml`. Gelesen wird nur, solange der Reiter offen ist: beim Öffnen, nach jeder Antwort und mit r. Dasselbe als Text: `leno changelog`.

### Dateien

Dateien zeigt, welche Dateien im Repo gerade neu (`+`), geändert (`M`), gelöscht (`−`) oder umbenannt (`R`) sind, mit der Gesamtzahl oben; Quelle ist `leno files --json`, also `git status`. Was sich gerade geändert hat, leuchtet etwa zwei Sekunden auf.

### Worktrees

Worktrees zeigt, was in jedem Worktree des Repos läuft: oben die Basis (`base_branch` aus `leno.yaml`, sonst `main`) und wie viele Worktrees aktiv, ruhend und erledigt sind, darunter je Zustand eine Gruppe. Jede Zeile nennt den Branch, wie viele Commits er vor und hinter der Basis liegt, die offenen Dateien, den letzten Commit und warum er so eingestuft ist. Aktiv heißt: offene Änderungen oder ein Commit in den letzten 24 Stunden; erledigt heißt: gemergt oder sein Intent steht auf `done`; sonst ruhend. Ein fehlender Ordner ist markiert. Ein Klick legt einen Verweis wie `@worktree:/pfad/zum/worktree` ins Eingabefeld; ein Worktree mit Leerzeichen im Ordnerpfad ist vorerst nicht klickbar, die Zeile sagt das. Fehlt die Übersicht der Objekte, bleibt der Reiter Worktrees trotzdem erreichbar. Start zählt die aktiven Worktrees als Kennzahl.

### Abläufe

Abläufe baut einen Auftrag an den Agenten per Klick zusammen, damit er jedes Mal denselben Kontext, dieselben Leitplanken und denselben Abschluss bekommt ([workflow-builder](../docs/features/F-0015-workflow-builder.md)). Oben steht, durch welche Schritte es geht; „weiter“ und „zurück“ führen hindurch:

1. **Ablauf** wählen, z. B. „Offenes bearbeiten“ oder „Review“. Die Standard-Abläufe kommen aus dem [Leno Guide](../leno-guide/workflows/README.md); eigene des Repos unter `docs/workflows/` ersetzen einen Standard gleichen Namens und sind markiert. Ist eine eigene Vorlage fehlerhaft, steht die Meldung mit Datei und Zeile darunter.
2. **Auswahl:** Feature, Intent oder Task aus Listen, die `leno` liefert, oder ein freier Text wie die Idee. Bei „Offenes bearbeiten“ und „Ausliefern“ sind mehrere Intents wählbar; Tasks stehen nur aus den gewählten Intents zur Wahl. Gibt es nichts zur Auswahl (z. B. keine offenen Tasks), steht dort ein Hinweis.
3. **Art** (z. B. planen, umsetzen, prüfen), **Ausführung** (selbst oder über Subagenten) und **Abschluss** (gemeinsamer Branch für mehrere Intents, nicht der Basis- oder Entwicklungs-Branch), soweit der Ablauf diese Felder hat; sonst entfällt der Schritt.
4. **Kontext:** vorausgewählte Skills und Dateien, abwählbar per Klick; weitere Skills aus „Skill ergänzen“, weitere Dateien per Pfad. Genannt werden nur Namen und `@Datei`, nicht der Inhalt. Ein Skill, den `leno skills` nicht findet, ist als „nicht installiert“ markiert.
5. **Vorschau:** der ganze Prompt, wie `leno workflow render` ihn zusammensetzt, darüber Hinweise (z. B. ein nicht installierter Skill oder ein Entwicklungs-Branch aus `leno.yaml`, den es nicht gibt). Fehlt ein Pflichtfeld, steht die Meldung von `leno` da. **ins Eingabefeld** legt den Prompt ins Eingabefeld; abgeschickt wird erst, wenn du Enter drückst.

Am Ende jedes Prompts hängt `leno` die Leitplanken an, die kein Ablauf ersetzen kann; bei Abläufen, die etwas umsetzen, davor den Abschluss mit eigenem Branch, Tests, Review und Pull Request bzw. `merge --no-ff` in den Entwicklungs-Branch. In einem Schritt mit Textfeld bewegen ← und → den Cursor statt den Reiter zu wechseln; 1 bis 8 wechseln weiter. Dasselbe ohne Mod: `leno workflows` und `leno workflow render` ([Befehle](../leno-guide/skills/leno-cli/SKILL.md)).

### Eingang

Eingang zeigt Ideen, Feedback und Fehler, die beim Arbeiten festgehalten wurden ([inbox](../docs/features/F-0013-inbox.md)): nach Status in der Reihenfolge neu, übernommen, erledigt, verworfen, je Zeile Kennung, Art, Herkunft (Mensch oder Agent), Bezug und Text, bei abgearbeiteten Einträgen das Ergebnis. Ein Klick legt einen Verweis auf den Eintrag ins Eingabefeld. Festgehalten wird mit `leno note add` ([Befehle](../leno-guide/skills/leno-cli/SKILL.md)), auch vom Agenten selbst, wenn ihn ein Leno-Skill, `leno` oder der Mod behindert; abgearbeitet mit dem Ablauf „Eingang abarbeiten“ im Reiter Abläufe. Kennt `leno` den Eingang noch nicht, sagt der Reiter, dass es zu alt ist. Liegen neue Einträge im Eingang, die noch nicht committet sind, steht oben der nächste Schritt aus `leno note next`; ohne aktiven Intent (etwa auf `main`) legt der Knopf **Commit-Anweisung in den Chat** die Anweisung für einen kurzen Branch `docs/<kennung>-inbox` mit begründeter Ausnahme ins Eingabefeld, nur wenn Kennungen, Pfade und Branch passen. Abgeschickt und committet wird nichts.

### Mehrere Repos

Liegen mehrere Repos in einem Arbeitsordner, der selbst kein Repo ist (z. B. `~/workspaces` mit je einem Ordner pro Repo), steht oben rechts eine Auswahl: „alle“ und jedes Repo ([multi-repo](../docs/features/F-0006-multi-repo.md)). Als Repo zählt jeder direkte Unterordner mit Git; tiefer wird nicht gesucht. Quelle ist `leno overview --workspace --json`; dasselbe als Text: `leno overview --workspace`.

- **Ein Repo gewählt:** Alle Reiter zeigen dieses Repo, genau wie in einer Sitzung, die im Repo selbst läuft. Verweise tragen den Ordner des Repos davor, z. B. `@file:alpha/docs/intents/I-0001.md:9`, damit sie vom Arbeitsordner aus stimmen.
- **„alle“:** Start zeigt die Summe der Kennzahlen und darunter jedes Repo mit seinen Kennzahlen; ein Klick auf ein Repo wählt es. Ein Repo ohne lesbare Übersicht steht mit seiner Meldung da, und über der Liste steht, dass es in der Summe fehlt. Die übrigen Reiter sagen, dass sie ein Repo brauchen, und „aktive Worktrees“ fehlt in der Summe (Vorschlag, offen).
- Liegen weitere Worktrees eines Repos im selben Arbeitsordner (z. B. `projekt` und `projekt-I-0010`), stehen sie mit „Worktree von projekt“ in der Liste und sind wählbar, zählen aber nicht in der Summe (Vorschlag, offen).
- Klappt ein späteres Lesen der Repos nicht (z. B. weil `leno` bei sehr vielen Repos zu lange braucht), bleiben Liste und Auswahl stehen, und ein Hinweis nennt den Grund.
- Ab zehn Repos steht über der Auswahl ein Suchfeld, das die Liste nach dem Namen filtert. Ein Repo, dessen Ordnername Leerzeichen oder ungewöhnliche Zeichen enthält, erscheint bei „alle“, ist aber nicht wählbar (Vorschlag, offen).
- Die Auswahl gilt für die ganze Sitzung, auch wenn der Bereich zu- und wieder aufgeht; eine neue Sitzung beginnt bei „alle“ (Vorschlag, offen).

Läuft die Sitzung in einem Repo, gibt es keine Auswahl, und alles bleibt wie oben beschrieben. Enthält der Ordner keine Repos oder kennt `leno` die Option `--workspace` noch nicht, steht ein Hinweis da, und die Übersicht zeigt den Ordner selbst.

Live mitlesen: Der Bereich liest nach jeder Antwort im Chat neu, den Reiter Dateien zusätzlich kurz nachdem der Agent eine Datei geschrieben hat (Edit, Write); du musst dafür nichts tun. Änderungen über die Shell erscheinen spätestens nach der Antwort oder mit r. Wer am Mod selbst arbeitet, startet Claude Code mit `--plugin-dir smr/claude-mod` aus dem Worktree, in dem er arbeitet; Änderungen am Mod lädt Claude Code dann am Ende jeder Antwort neu. Braucht die Änderung auch ein neues `leno`, baut man es aus demselben Worktree (im Ordner `cli`: `go install ./cmd/leno`), sonst zeigt der Mod den Hinweis, dass `leno` zu alt ist; liegt ein passendes `leno` in `~/go/bin`, das im `PATH` aber ist älter, nennt der Hinweis beide. Um mehrere Repos zu sehen, startet man Claude Code im Arbeitsordner darüber und gibt `--plugin-dir` mit dem vollen Pfad zu `smr/claude-mod` an.

Prüfen: `claude plugin validate smr/claude-mod` und `claude plugin test smr/claude-mod`.

## VS Code

Im Explorer erscheint unter den Dateien die Ansicht „Projektübersicht“. Die Kopfzeile zeigt die Kennzahlen, darunter die Gruppen; ein Klick öffnet die Datei an der passenden Zeile. Die Ansicht liest neu, wenn sich ein `CONCEPT.md` oder eine Markdown-Datei unter einem `docs/`-Ordner ändert. Sie bleibt auf ihrem Stand; die neuen Reiter entstehen nur im Mod ([object-model](../docs/features/F-0007-object-model.md)). Sie läuft nur in vertrauenswürdigen Ordnern, weil sie `leno` und `git` startet.

Bauen und testen (Node 20 oder neuer):

```sh
cd smr/vscode
npm install
npm test
npm run package        # erzeugt project-overview.vsix
code --install-extension project-overview.vsix
```
