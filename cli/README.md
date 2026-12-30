# leno – Marketplace-CLI

Ein Werkzeug, das den Marketplace einrichtet und die Funktionen seiner Plugins bereitstellt; Ziel und Richtung stehen in [CONCEPT.md](CONCEPT.md).

## Bauen

Go ab 1.23, nur Standardbibliothek. Aus diesem Ordner:

```bash
go build -o leno ./cmd/leno
```

Zum Benutzen installieren, in den `PATH` aufnehmen und aktualisieren: [README im Stamm](../README.md#einrichten). Liegt `leno` nicht im `PATH`, findet der Mod es trotzdem in `GOBIN` bzw. `GOPATH/bin` und sagt das; Hook und Shell brauchen es im `PATH`.

Außerhalb eines Git-Repos (z. B. aus einem entpackten Archiv) und in manchen Worktrees braucht `go build` bzw. `go install` zusätzlich `-buildvcs=false`. Die Version setzt `-ldflags "-X main.version=<version>"`, sonst `dev`. Das gebaute Programm nicht einchecken.

Modulpfad: `github.com/LeonNonnast/leno_plugin/cli`. Installieren ohne Klon: `go install github.com/LeonNonnast/leno_plugin/cli/cmd/leno@latest`; ohne Tag `cli/vX.Y.Z` ist das der neueste Stand des Standardzweigs, mit Tags der höchste Tag.

## Aufruf

Befehle mit Anlass und Grund beschreibt nur der Skill [leno-cli](../leno-guide/skills/leno-cli/SKILL.md); `leno help` zeigt sie in Kurzform. Jeder Befehl steht in einer eigenen Datei `cmd/leno/cmd_<name>.go` und trägt sich selbst ein; jeder Objekttyp ist ein Adapter unter `internal/objects/<typ>/` (mit eingebetteter Vorlage), eingebunden mit einer Zeile in `internal/objects/all/all.go` ([add-object-type](../.agents/skills/add-object-type/SKILL.md)).

`--root <ordner>` vor dem Befehl wählt das Repo, sonst gilt der aktuelle Ordner. Die Prüfung folgt den Regeln aus dem Skill [leno-intent](../leno-guide/skills/leno-intent/SKILL.md) und liest `leno.yaml`; ohne `leno.yaml` prüft sie nichts. Befunde stehen auf stderr und nennen den nächsten Schritt; `mode: warn` meldet nur.

Exit-Codes: 0 in Ordnung, 1 Befund oder Abbruch, 2 falscher Aufruf.

Der Hook, den `leno setup` anlegt, ruft `leno` aus dem `PATH` auf; fehlt `leno`, sagt der Hook das und lässt den Commit nicht zu. `setup` warnt, wenn `leno` nicht im `PATH` liegt. In einen bestehenden Hook fügt `setup` die Zeilen nur ein, wenn er ein Shell-Skript ist (sh, bash, dash, zsh oder ohne Shebang); einen Aufruf der Python-Prüfung ersetzt es. Andere Hooks und symbolische Links ändert `setup` nicht, sondern nennt die Zeilen zum Einbauen.

Pfade in `leno.yaml` (`*_dir`, `concept`, `changelog`) müssen relativ im Repo liegen; leere, absolute oder mit `..` hinausführende Pfade lehnt `leno` ab.

Die Python-Prüfung (`leno-setup/scripts/leno_check.py`) ist eingefroren; Regel L7 (Verweise auf Features und Akzeptanzkriterien) gibt es nur in `leno`. Bewusste Abweichungen von der Python-Prüfung: Pfade mit Umlauten und Sonderzeichen werden richtig gelesen; ein Muster, das sich nicht auswerten lässt, passt auf nichts, statt die Prüfung abzubrechen; Pfade in `leno.yaml` werden geprüft; Intent- und Task-Nummern bestehen nur aus den Ziffern 0–9.

Features tragen eine Kennung `F-xxxx` im Dateinamen und im Kopf ([feature-ids](../docs/features/F-0012-feature-ids.md)); `leno new feature` vergibt die nächste über alle Branches, auch gelöschte zählen mit (`internal/objects/feature/new.go`). Ein Repo ohne Kennungen stellt `leno migrate feature-ids` um (`internal/migrate/`); bis dahin meldet `leno validate` fehlende Kennungen nur als Hinweis.

Details und Annehmen für den Reiter „Arbeit“ ([feature-tree](../docs/features/F-0016-feature-tree.md)): `leno show <kennung>` liefert die Details einer Entscheidung, eines Intents oder eines Features nach den Abschnitten der Vorlage, beim Intent mit Tasks und Branches (`internal/show/`, Vertrag [leno.show/1](../smr/contract/README.md#vertrag-lenoshow1)). `leno adr accept` nennt nach dem Annehmen den nächsten Schritt und committet nie selbst; welcher Schritt gilt, ermittelt es wie `leno intent current` (`internal/workflow/accept.go`, Vertrag [leno.adr-accept/1](../smr/contract/README.md#vertrag-lenoadr-accept1)). Dieselbe Regel (`workflow.NextStep`) nennt `leno note add` nach dem Erfassen und `leno note next` für alle neuen, noch nicht committeten Einträge im Eingang ([inbox](../docs/features/F-0013-inbox.md), Vertrag [leno.note-next/1](../smr/contract/README.md#vertrag-lenonote-next1)).

Den CI-Schritt (GitHub Actions, Azure Pipelines) beschreibt der Skill [leno-cli](../leno-guide/skills/leno-cli/SKILL.md#ci).

Arbeiten mit Intents ([intent-workflow](../docs/features/F-0005-intent-workflow.md)): `leno intent new` legt Intent und Branch in einem Schritt an (mit `--followup` einen Folge-Intent für Nacharbeit an einem erledigten Intent), `leno intent current` zeigt den Stand des Branches, `leno intent guard` entscheidet, ob eine Datei ohne aktiven Intent geändert werden darf. Die Agenten-Hooks des Plugins leno-guide ([hooks.json](../leno-guide/hooks/hooks.json)) rufen dafür `leno intent hook session-start` und `leno intent hook pre-write`; was geschieht, wenn `leno` fehlt, steht als offene Frage im Feature. Der Code liegt in `internal/workflow/`. Die Commit-Prüfung (`internal/check/`) erkennt `git commit --amend` am Aufruf von `git` im Prozessbaum (`amend.go`, nur Linux) und prüft dann den ganzen Commit.

Abläufe für Prompts ([workflow-builder](../docs/features/F-0015-workflow-builder.md)): `leno workflows`, `leno workflow render` und `leno skills`, Code in `internal/workflows/` und `internal/skills/` (nicht zu verwechseln mit `internal/workflow/`). Die Standard-Abläufe stehen im Leno Guide (`leno-guide/workflows/`); `leno` bettet eine Kopie unter `internal/workflows/std/` ein ([ADR-0007](../docs/adr/ADR-0007-workflow-templates.md)). Nach einer Änderung dort `go generate ./...` ausführen; `TestStdCopy` meldet eine veraltete Kopie. Die Testdaten des Mods schreibt `go test ./cmd/leno -run TestModWorkflows -self`.

Installation ([installation](../docs/features/F-0004-installation.md)): `leno install`, `leno doctor` und `leno uninstall` liegen in `internal/install/`. Sie rufen nur die Befehle der Clients auf (`claude plugin …`, `codex plugin …`) und lesen deren `--json`-Ausgabe; ein Mod wird mit `component.IsMod` erkannt. Jeder Aufruf hat eine Zeitgrenze (`DefaultTimeout`, `LENO_CLIENT_TIMEOUT`) und eine leere Eingabe; hängt ein Client, liefert er `TimeoutError`, und die Meldung nennt die Befehle von Hand (`manual`). Unter Unix läuft der Client in einer eigenen Prozessgruppe; Zeitgrenze und Strg+C beenden die ganze Gruppe (`procgroup_unix.go`). Die Schreibrechte prüft `leno` vorab nur unter Unix; sonst meldet der Client selbst den Fehler. Tests rufen nie einen echten Client auf: `internal/install` spielt beide in Go nach, `cmd/leno/install_test.go` legt Skripte `claude` und (hängend) `codex` in einen temporären `PATH` und setzt `HOME` auf einen temporären Ordner.

Büro ([F-0019](../docs/features/F-0019-buero-sitzungen-anmelden-fragen-und-post-ueber-leno-office.md), [ADR-0011](../docs/adr/ADR-0011-office-client.md)): `leno office` liegt in `cmd/leno/cmd_office.go` und `internal/office/` (Zugang, Sitzung, Fragen in A2UI, Hooks, Wecken); Einrichtung und Hooks im Plugin [leno-office](../leno-office/README.md). Tests sprechen mit dem nachgebauten Büro in `internal/office/officetest/` und erreichen nie einen echten Server.

Interaktive Fragen ([interactive-questions](../docs/features/F-0018-interactive-questions.md), [ADR-0009](../docs/adr/ADR-0009-ask-schema.md)): `leno ask` liegt in `internal/ask/`: `ask.go` prüft den Fragebogen (`leno.ask/1`), `render.go` setzt ihn mit dem Schlüssel in die eingebettete Seite `page.html`, `server.go` dient sie auf `127.0.0.1` und nimmt die erste Antwort an (`answers.go`, `leno.ask.answers/1`), `browser.go` öffnet den Browser. Tests öffnen nie einen Browser (`--no-open`, `askOpenBrowser` in `cmd/leno/cmd_ask.go`); Strg+C spielen sie über `askNotify` nach.

## Prüfen

```bash
test -z "$(gofmt -l .)" && go vet ./... && go test ./...
```

Golden-Tests für `leno objects --json` liegen unter `internal/objects/testdata/`, für `leno overview --json` unter `internal/overview/testdata/`, für `leno overview --workspace --json` unter `internal/workspace/testdata/`; neu schreiben mit `go test ./internal/objects -run "Golden|ModCopy" -update`, `go test ./internal/overview -update` bzw. `go test ./internal/workspace -update`, danach den Unterschied prüfen. Die echte Ausgabe dieses Repos als Testdaten des Mods schreiben `go test ./internal/overview -run TestModSelf -self` (`leno overview`) und `go test ./internal/show -run TestModSelfShow -self` (`leno show`).

Ist `python3` vorhanden, lassen die Tests dieselben Fälle auch durch die Python-Prüfung aus `leno-setup` laufen und vergleichen Exit-Code und Regeln; ohne `python3` wird dieser Vergleich übersprungen.

## Dokumentation

- Entscheidungen, Features und Intents liegen für das ganze Repo unter [docs/](../docs/) (`adr/`, `features/`, `intents/`).
