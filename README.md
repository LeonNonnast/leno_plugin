# Leno

Leno hilft dir, mit KI-Assistenten wie **Claude Code** oder **Codex** gut zusammenzuarbeiten – so, wie du es mit einem neuen Helfer tun würdest.

## Was passiert hier?

Stell dir vor, du bekommst einen neuen, sehr fleißigen Helfer für dein Projekt. Er ist schnell und kann viel, aber er kennt dein Projekt nicht und legt gern sofort los, ohne zu fragen, wozu eigentlich. Leno sorgt dafür, dass dieser Helfer

- **erst versteht, dann handelt:** Er fragt zuerst, für wen etwas gut sein soll und was das Wichtigste daran ist, bevor er etwas baut.
- **Schritt für Schritt vorgeht:** von der Idee über den Plan bis zum fertigen, geprüften Ergebnis. Jeder Schritt hat einen festen Platz, und man kann jederzeit einen Schritt zurückgehen.
- **ordentlich Buch führt:** Jede Information steht genau einmal an ihrem Platz. Du siehst jederzeit, was gerade läuft und warum.
- **verständlich nachfragt:** Muss er dich etwas fragen, kannst du die Antwort anklicken. Viele Fragen zeigt er als Fragebogen im Browser, eine nach der anderen. Auf Wunsch erklärt er, warum er fragt und was die Begriffe bedeuten.

Dafür gibt es hier diese Teile:

| Teil | Was er tut |
| --- | --- |
| **Leno Guide** | Die „Hausordnung“ für den Helfer: wie er vorgeht und welche Fragen er wann stellt. Wird in Claude Code und Codex installiert. |
| **Projektübersicht** | Eine Übersicht neben dem Chat in Claude Code: was es im Projekt gibt, was gerade läuft, was entschieden ist. |
| **Leno Office** | Ein Büro im Browser: Du siehst deine Assistenten und beantwortest ihre Fragen. Freiwillig; ohne Schlüssel bleibt es stumm ([Anleitung](leno-office/README.md)). |
| **`leno`** | Ein kleines Programm für das Terminal. Es prüft, ob alles am richtigen Platz steht, und liefert dem Helfer und der Übersicht verlässliche Angaben. |

Dazu kommt ein Plugin, das nicht zu Leno gehört: die [Stripe-Hub-Anbindung](stripe-hub-integration/README.md). Es hilft, eigene Apps an meinen privaten Abrechnungsdienst anzubinden, und nützt ohne Zugang zu diesem nur als Vorlage. `leno install` richtet es mit ein; es meldet sich nur, wenn ein Repo `stripe-hub` nutzt.

Warum es Leno gibt und wohin es gehen soll, steht im [Konzept](CONCEPT.md).

## Einrichten

Du brauchst einmalig ein Terminal – das Fenster, in das man Befehle tippt. Jeden grauen Kasten unten kopierst du hinein und drückst Enter.

### Was vorher da sein muss

- **git** – damit holst du dir dieses Projekt auf den Rechner. Prüfen: `git --version`
- **Go** ab Version 1.23 – damit wird das Programm `leno` gebaut. Prüfen: `go version`. Fehlt es: [go.dev/dl](https://go.dev/dl/)
- **Claude Code** und/oder **Codex** – einer von beiden reicht. Die Projektübersicht gibt es nur in Claude Code.

### Schritt für Schritt

1. **Das Projekt holen** und in seinen Ordner wechseln:

   ```bash
   git clone https://github.com/LeonNonnast/leno_plugin.git
   cd leno_plugin
   ```

   Lass den Ordner `leno_plugin` danach an seinem Platz: Claude Code liest den Leno Guide von dort.

2. **Das Programm `leno` bauen:**

   ```bash
   (cd cli && go install ./cmd/leno)
   ```

3. **Prüfen, ob dein Rechner `leno` findet:**

   ```bash
   leno version
   ```

   Steht dort eine Versionsnummer, weiter mit Schritt 4. Steht dort „command not found“, nimm den Ordner, in dem `leno` liegt, einmalig in die Liste der Ordner auf, in denen dein Rechner nach Programmen sucht (sie heißt `PATH`):

   ```bash
   echo 'export PATH="$(go env GOPATH)/bin:$PATH"' >> ~/.bashrc   # bei Zsh: ~/.zshrc
   ```

   Danach ein neues Terminal öffnen und wieder in den Ordner gehen: `cd leno_plugin`

4. **Ansehen, was eingerichtet würde** – das ändert noch nichts:

   ```bash
   leno install
   ```

5. **Einrichten:**

   ```bash
   leno install --yes
   ```

   `leno` richtet den Leno Guide in Claude Code und Codex ein, die Projektübersicht nur in Claude Code, dazu [Leno Office](leno-office/README.md) (stumm, bis du ein Büro einrichtest). Hast du nur eins von beiden, sagt `leno` das und richtet das andere ein.

6. **Claude Code bzw. Codex neu starten.** Erst ein neu gestarteter Assistent kennt die Neuerungen. In Codex einmal `/hooks` eintippen und die Hooks des Leno Guide erlauben – das sind kleine Prüfungen, die Leno von selbst anstößt.

7. **Prüfen, ob alles da ist:**

   ```bash
   leno doctor
   ```

### Und jetzt?

In deinem eigenen Projekt – einem Ordner, den git verwaltet (ein sogenanntes Repo) – richtest du Leno einmal ein:

```bash
leno setup
```

Ab dann achtet `leno` darauf, dass jeder gespeicherte Arbeitsschritt (in git „Commit“ genannt) zu einem angemeldeten Vorhaben gehört. Das erledigt dein Assistent für dich. Wer selbst committet, schreibt eine Zeile wie `Task: I-0001/T1` in die Nachricht; ein neues Vorhaben legt `leno intent new "Was ich ändern will"` an. Mehr dazu im Skill [leno-intent](leno-guide/skills/leno-intent/SKILL.md).

Danach sprichst du einfach mit deinem Assistenten. Ein paar Beispiele:

| Du sagst … | Was passiert |
| --- | --- |
| „Ich habe eine Idee, lass sie uns erkunden.“ | Der Helfer sammelt erst Fragen, Beobachtungen und Quellen, bevor es um Lösungen geht. |
| „Lass uns das als Feature (eine neue Fähigkeit) beschreiben.“ | Er schreibt auf, was es können soll und woran man erkennt, dass es fertig ist. |
| „Welche Möglichkeiten gibt es?“ | Er zeigt mehrere Wege mit Vor- und Nachteilen und lässt dich entscheiden. |
| „Bau den kleinsten ersten Stand.“ | Er setzt um – jede Änderung sauber einem Vorhaben zugeordnet. |
| „Ist das fertig?“ | Er prüft das Ergebnis gegen das, was vorher vereinbart war, und bessert nichts heimlich nach. |

Die Projektübersicht öffnest du in Claude Code mit `/project-overview`. Die Schritte kannst du auch direkt aufrufen: in Claude Code etwa `/leno-guide:leno-discover`, in Codex `$leno-discover`, und genauso `leno-define`, `leno-ideate`, `leno-prototype` und `leno-test`.

## Aktualisieren

Ab und zu gibt es Neues. Im Ordner `leno_plugin`:

```bash
git pull
(cd cli && go install ./cmd/leno)
leno install --yes
```

Danach Claude Code bzw. Codex neu starten.

Gut zu wissen: Claude Code liest den Leno Guide direkt aus diesem Ordner. Lass ihn darum so, wie `git pull` ihn liefert. Codex legt sich dagegen eine eigene Kopie an und holt eine neue erst, wenn sich die Versionsnummer geändert hat; sonst meldet `leno` „aktuell“.

Wer selbst daran mitbaut: Dieser Ordner bleibt auf dem Stand `main`, gearbeitet wird in einem eigenen Arbeitsordner (`git worktree add …`), sonst lädt Claude Code sofort den halbfertigen Stand. Wann die Versionsnummer steigt: [Regel zur Version](leno-guide/README.md#version).

## Aufbau des Repos

Ein Repo ist ein Projektordner, den git verwaltet. Dieses hier ist so aufgeteilt:

| Ordner | Was drin ist |
| --- | --- |
| [`leno-guide/`](leno-guide/README.md) | Der Leno Guide: die „Hausordnung“ für den Assistenten als Skills (Anleitungen) und Abläufe (vorbereitete Aufträge) |
| [`leno-office/`](leno-office/README.md) | Plugin für das eigene Büro: Rückfragen und Post, mit eigener Kurzanleitung |
| [`smr/`](smr/README.md) | Die Projektübersicht für Claude Code und eine Ansicht für VS Code |
| [`cli/`](cli/README.md) | Das Programm `leno` |
| [`stripe-hub-integration/`](stripe-hub-integration/README.md) | Plugin, um eigene Apps an den Abrechnungsdienst `stripe-hub` anzubinden |
| [`docs/`](docs/) | Die Pläne zu diesem Projekt selbst: Ideen, Features, Vorhaben und Entscheidungen |
| [`CONCEPT.md`](CONCEPT.md) | Worum es geht und warum |
| [`AGENTS.md`](AGENTS.md) | Hinweise für alle, die hier mitbauen – Menschen wie Assistenten |
| [`LICENSE`](LICENSE) | MIT-Lizenz; sie gibt keine Rechte am Namen „Leno“ |

## Entfernen

Im Ordner `leno_plugin`:

```bash
leno uninstall          # zeigt, was entfernt würde
leno uninstall --yes    # entfernt Leno Guide, Leno Office, Projektübersicht und Marketplace aus Claude Code und Codex
rm "$(command -v leno)" # entfernt das Programm leno
```

In Projekten, in denen du `leno setup` aufgerufen hast, bleibt die Commit-Prüfung in `.git/hooks/commit-msg`; dort die Zeilen mit `leno` löschen.

## Wenn etwas nicht geht

**„leno: command not found“** – Dein Rechner findet `leno` nicht. Schritt 3 beim Einrichten, dann ein neues Terminal öffnen. Wo `leno` liegt (meist `~/go/bin`): `ls "$(go env GOPATH)/bin"`. Ist `GOBIN` gesetzt, diesen Ordner statt `$(go env GOPATH)/bin` eintragen.

**Ein Commit wird abgelehnt mit „LENO: leno nicht im PATH“** – derselbe Grund: Die Commit-Prüfung braucht `leno` im `PATH`.

**Die Projektübersicht sagt „leno ist nicht installiert“, „leno liegt nicht im PATH“ oder „leno ist zu alt“** – im Ordner `leno_plugin` `leno` neu bauen (Schritt 2), bei „nicht im PATH“ auch Schritt 3; dann in der Übersicht mit `r` neu laden oder eine neue Sitzung starten.

**Go meldet „error obtaining VCS status“** (etwa in einem Worktree oder einem entpackten Archiv) – so bauen: `(cd cli && go install -buildvcs=false ./cmd/leno)`.

**`leno` meldet „Codex antwortet nicht auf `codex plugin list`“** – Manche Codex-Versionen hängen bei diesem Befehl. `leno` gibt nach 20 Sekunden auf, richtet Claude Code trotzdem ein und nennt die Befehle für Codex. Richte Codex dann [von Hand ein](#von-hand-einrichten). Antwortet Codex nur langsam, wartet `LENO_CLIENT_TIMEOUT=60 leno install --yes` länger.

### Von Hand einrichten

Ohne `leno install`, im Ordner `leno_plugin`. Den Marketplace (die Bezugsquelle für die Plugins, hier dieser Ordner) nur eintragen, wenn er noch fehlt.

Claude Code:

```bash
claude plugin marketplace add "$PWD"
claude plugin install leno-guide@my-plugins
claude plugin install project-overview@my-plugins
claude plugin install leno-office@my-plugins
```

Codex (ohne Projektübersicht):

```bash
codex plugin marketplace add "$PWD"
codex plugin add leno-guide@my-plugins
codex plugin add leno-office@my-plugins
```

### Sonst

`leno` nennt nach jeder Meldung unter „→ Weiter“ den nächsten Schritt. Alle Befehle: `leno help`, ausführlich im Skill [leno-cli](leno-guide/skills/leno-cli/SKILL.md).
