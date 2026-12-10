# my-plugins

Plugins für Claude Code und Codex, mit denen Mensch und KI-Agent ein Projekt gleich verstehen: Der **Leno Guide** leitet Agenten an, so vorzugehen wie du (Konzept → Feature → Intent → Task), die **Projektübersicht** zeigt neben dem Chat, was im Repo ansteht. Beides stützt sich auf das Kommandozeilen-Werkzeug `leno`. Worum es geht und warum: [CONCEPT.md](CONCEPT.md).

## Was du brauchst

- **Go 1.23 oder neuer** (`go version`), um `leno` zu bauen
- **git**
- **Claude Code** (`claude`) und/oder **Codex** (`codex`); es reicht einer von beiden. Die Projektübersicht gibt es nur für Claude Code.

## Einrichten

1. Repo klonen und hineinwechseln:

   ```bash
   git clone <adresse-des-repos> my-plugins   # Adresse vom Besitzer des Repos; es ist privat
   cd my-plugins
   ```

2. `leno` bauen und installieren:

   ```bash
   (cd cli && go install ./cmd/leno)
   ```

   Das legt `leno` nach `~/go/bin` (genauer: nach `GOBIN` bzw. `$(go env GOPATH)/bin`).
   Meldet Go „error obtaining VCS status“ (etwa in einem Worktree oder einem entpackten Archiv), `-buildvcs=false` ergänzen: `(cd cli && go install -buildvcs=false ./cmd/leno)`.

3. Den Ordner aus Schritt 2 in den `PATH` aufnehmen, falls `leno version` „command not found“ meldet. Für Bash in `~/.bashrc`, für Zsh in `~/.zshrc`:

   ```bash
   echo 'export PATH="$(go env GOPATH)/bin:$PATH"' >> ~/.bashrc   # Zsh: ~/.zshrc
   ```

   Ist `GOBIN` gesetzt, stattdessen diesen Ordner eintragen. Danach ein neues Terminal öffnen.

4. Im Repo-Ordner ansehen, was `leno` einrichten würde – das ändert noch nichts:

   ```bash
   leno install
   ```

5. Einrichten:

   ```bash
   leno install --yes
   ```

   `leno` trägt den Marketplace `my-plugins` (dieser Ordner) in jedem gefundenen Client ein und installiert die Plugins. Fehlt ein Client, sagt es das und richtet den anderen trotzdem ein.

6. Claude Code bzw. Codex **neu starten**; erst eine neue Sitzung lädt die Plugins. In Codex einmal unter `/hooks` die Hooks des Leno Guide bestätigen.

7. Prüfen:

   ```bash
   leno doctor
   ```

   zeigt je Client, woher der Marketplace kommt und welche Plugins in welcher Version installiert sind.

**Wichtig:** Der Marketplace zeigt auf diesen Ordner, und die beiden Clients nutzen ihn verschieden:

- **Claude Code** liest die Plugins direkt aus diesem Ordner (`claude plugin list` zeigt „Read from: …/leno-guide“). Jede neue Sitzung nutzt den Stand, der hier gerade ausgecheckt ist, auch ohne `leno install`.
- **Codex** kopiert ein Plugin beim Einrichten nach `~/.codex/plugins/cache/my-plugins/<plugin>/<version>` und nutzt diese Kopie, bis `leno install --yes` eine neue Version einträgt.

Darum hier auf `main` bleiben und für Arbeit am Repo einen eigenen Worktree nehmen (`git worktree add …`). Wer hier den Branch wechselt, ändert damit sofort, was Claude Code lädt.

## In einem eigenen Projekt mit Leno arbeiten

Im Ordner deines Projekts (ein Git-Repo):

```bash
leno setup                          # legt leno.yaml und docs/intents/ an und richtet die Commit-Prüfung ein
leno intent new "Was ich ändern will"   # Intent und Branch in einem Schritt
```

Ab dann prüft `leno` jeden Commit: Er braucht eine Zeile `Task: I-0001/T1` zu einem Intent. Wie das Vorgehen gemeint ist, steht im Skill [leno-intent](leno-guide/skills/leno-intent/SKILL.md), alle Befehle in [leno-cli](leno-guide/skills/leno-cli/SKILL.md) (kurz: `leno help`). Du musst sie nicht auswendig kennen: Der Agent kennt sie über den Leno Guide.

Die Projektübersicht öffnest du in Claude Code mit `/project-overview`. Was die Reiter zeigen: [smr/README.md](smr/README.md).

## Aktualisieren

```bash
cd my-plugins
git pull
(cd cli && go install ./cmd/leno)
leno install --yes
```

Danach eine neue Sitzung starten. Claude Code sieht den neuen Stand schon nach `git pull`; `leno install --yes` trägt dort nur neue Plugins und die neue Versionsnummer ein. Codex holt sich eine neue Kopie nur, wenn sich die Version geändert hat (`version` in `.codex-plugin/plugin.json`); bei gleicher Version meldet `leno` „aktuell“, auch wenn sich der Inhalt geändert hat. Wer am Repo selbst arbeitet: [Regel zur Version](leno-guide/README.md#version).

## Entfernen

```bash
cd my-plugins
leno uninstall          # zeigt, was entfernt würde
leno uninstall --yes    # entfernt Plugins und Marketplace aus Claude Code und Codex
rm "$(command -v leno)" # leno selbst
```

In einem Projekt, in dem du `leno setup` aufgerufen hast, bleibt die Commit-Prüfung in `.git/hooks/commit-msg` stehen; dort die Zeilen mit `leno` löschen.

## Wenn etwas nicht geht

**`leno: command not found`** – `~/go/bin` liegt nicht im `PATH`. Schritt 3 oben, dann ein neues Terminal. Wo `leno` liegt: `ls "$(go env GOPATH)/bin"`.

**Ein Commit wird abgelehnt mit „LENO: leno nicht im PATH“** – derselbe Grund; die Commit-Prüfung ruft `leno` aus dem `PATH` auf.

**Die Projektübersicht sagt „leno ist nicht installiert“, „leno liegt nicht im PATH“ oder „leno ist zu alt“** – `leno` bauen bzw. neu bauen (Schritt 2, beim Aktualisieren nach `git pull`), bei „nicht im PATH“ zusätzlich Schritt 3; dann in der Übersicht mit `r` neu laden oder eine neue Sitzung starten.

**`leno doctor` oder `leno install` meldet „Codex antwortet nicht auf `codex plugin list`“** – bei manchen Codex-Versionen (beobachtet mit codex-cli 0.168.0) hängt `codex plugin list`. `leno` bricht nach 20 Sekunden ab, kann den Stand von Codex dann nicht lesen und nennt die Befehle, mit denen du Codex [von Hand einrichtest](#von-hand-einrichten). Claude Code richtet `leno` trotzdem ein. Antwortet Codex nur langsam, wartet `LENO_CLIENT_TIMEOUT=60 leno doctor` länger.

### Von Hand einrichten

Ohne `leno install`, im Repo-Ordner. Den Marketplace nur eintragen, wenn er noch nicht eingetragen ist.

Claude Code:

```bash
claude plugin marketplace add "$PWD"
claude plugin install leno-guide@my-plugins
claude plugin install project-overview@my-plugins
```

Codex (ohne Projektübersicht):

```bash
codex plugin marketplace add "$PWD"
codex plugin add leno-guide@my-plugins
```

### Sonst

**Eine andere Meldung** – `leno` nennt unter „→ Weiter“ immer den nächsten Schritt. Was `install`, `doctor` und `uninstall` genau tun: [leno-cli](leno-guide/skills/leno-cli/SKILL.md).

## Aufbau des Repos

Ordner, Konventionen und wie hier gearbeitet wird: [AGENTS.md](AGENTS.md). Plugins: [leno-guide/](leno-guide/README.md) und [smr/](smr/README.md); die CLI: [cli/](cli/README.md).
