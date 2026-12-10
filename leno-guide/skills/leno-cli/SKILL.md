---
name: leno-cli
description: Leno Guide – Befehle der CLI leno, mit Anlass und Grund. Einziger Ort der Befehlsreferenz; andere Leno-Skills verweisen hierher. Verwenden, wenn eine Leno-Datei (Konzept, Feature, Intent, ADR) angelegt, die Details einer Entscheidung, eines Intents oder eines Features gelesen, eine Entscheidung angenommen, die Objekte eines Repos samt Beziehungen, seine Worktrees oder sein Changelog gelesen, Angaben geprüft, ein Intent samt Branch angelegt, der Stand des Branches abgefragt, die nächste Intent-ID gebraucht, die Leno-Prüfung eingerichtet oder ausgeführt, ein Auftrag an einen Agenten aus einem Ablauf zusammengesetzt, nach verfügbaren Skills gefragt oder eine Idee bzw. ein Feedback im Eingang festgehalten wird.
---

# Befehle von leno

## Haltung

**Fragen an das Repo beantwortet leno, nicht die eigene Auslegung.** `leno` erkennt, liest, prüft und erzeugt nach festen Regeln. Gleiche Dateien ergeben dieselbe Antwort, für Mensch, Agent und Oberfläche. Wer ein Bild des Projekts braucht, fragt `leno`, statt Markdown selbst auszuwerten; wer eine Datei anlegt, nimmt die Vorlage aus `leno`, statt eine zu kopieren.

**Eine Information, ein Ort.** Diese Seite ist die einzige Befehlsreferenz. Andere Skills sagen, wann und warum eine Datei entsteht und was hineingehört, und verlinken für den Aufruf hierher. `leno help` zeigt dieselben Befehle in Kurzform.

## Befehle

Alle Befehle wirken im Repo des aktuellen Ordners; `--root <ordner>` vor dem Befehl wählt ein anderes. Exit-Codes: 0 in Ordnung, 1 Befund oder Abbruch, 2 falscher Aufruf.

| Befehl | Anlass | Warum so |
| --- | --- | --- |
| `leno objects [--type <typ>] [--json]` | Überblick über die Objekte des Repos (z. B. Vorhaben, Features, Entscheidungen, Intents, Komponenten, Changelog-Einträge, Einträge im Eingang) mit ihren Beziehungen und Prüfmeldungen; vor einer Änderung, um Bestehendes zu finden statt doppelt anzulegen. `--json` für Werkzeuge und Oberflächen. | Feste Erkennungsregeln (Kopf `object:`, dann `leno.yaml`, dann Ablage) und fester Vertrag [leno.objects/2](../../../smr/contract/README.md): gleiche Dateien, Zeichen für Zeichen gleiche Ausgabe. |
| `leno overview [--json]` | Wiedereinstieg: Kennzahlen (Vorhaben, Features, Akzeptanzkriterien, offene Entscheidungen, Intents in Arbeit, offene Tasks, Prüfmeldungen, neue Einträge im Eingang) und alle Konzepte mit ihrer Idee auf einen Blick. `--json` für Oberflächen wie den Mod. | Ein Aufruf statt mehrerer; dieselben Objekte wie `leno objects`, Vertrag [leno.overview/1](../../../smr/contract/README.md#vertrag-lenooverview1). |
| `leno overview --workspace [--json]` | In einem Arbeitsordner, der selbst kein Repo ist, aber Repos als direkte Unterordner enthält: die Kennzahlen der Startseite je Repo und ihre Summe; ein Repo ohne lesbare Übersicht steht mit Meldung da und fehlt in der Summe, ebenso ein weiterer Worktree eines Repos im selben Ordner. Im Repo selbst genau dieses Repo. | Mehrere Repos verstehen, ohne die Sitzung zu wechseln; Vertrag [leno.workspace/1](../../../smr/contract/README.md#vertrag-lenoworkspace1). |
| `leno files [--limit <n>] [--json]` | Welche Dateien sind gerade neu, geändert, gelöscht oder umbenannt? Für den Reiter „Dateien“ und für einen schnellen Blick, was ein Agent angefasst hat. `--limit` kürzt die Liste, die Gesamtzahl bleibt. | Quelle ist allein `git status`; jede Datei einmal, gemessen am letzten Commit. Fester Vertrag [leno.files/1](../../../smr/contract/files.md). Ohne Git-Repo ein Hinweis statt eines Fehlers. |
| `leno worktrees [--json]` | Was in den Worktrees des Repos läuft: Branch, Vorsprung und Rückstand zur Basis (`base_branch` aus `leno.yaml`, sonst `main`), offene Dateien, letzter Commit und Zustand (aktiv, ruhend, erledigt). Vor dem Aufräumen oder wenn mehrere Agenten parallel arbeiten. | Feste Regeln für den Zustand statt Schätzung, Vertrag [leno.worktrees/1](../../../smr/contract/README.md#vertrag-lenoworktrees1). |
| `leno changelog [--json]` | Was hat sich getan, und was fehlt noch im Changelog? Zeigt die Einträge aus `CHANGELOG.md` (oder der Datei aus `changelog:` in `leno.yaml`) und darüber „Noch nicht im Changelog“: die Commits seit der letzten Änderung des Changelogs, je Intent zusammengefasst. Vor einem Eintrag im Changelog, für den Reiter „Changelog“ im Mod. | Commits ohne Merge-Commits, Zuordnung über die Task-Zeile `Task: I-xxxx/Tn` nach der Regel der Commit-Prüfung, höchstens die letzten 200 (Vorschlag, offen). Ein Aufruf liefert alles, Vertrag [leno.changelog/1](../../../smr/contract/README.md#vertrag-lenochangelog1). Ohne Git-Repo nur die Einträge, mit Hinweis. |
| `leno workflows [--json]` | Welche Abläufe gibt es für Aufträge an Agenten (z. B. „Offenes bearbeiten“, „Review“, „Release“), mit welchen Feldern und welcher Vorauswahl? Standard aus dem Leno Guide, eigene des Repos unter `docs/workflows/` (`workflows_dir` in `leno.yaml`). | Ein eigener Ablauf gleichen Namens ersetzt den Standard; ein fehlerhafter erscheint als Meldung mit Datei und Zeile, der Standard bleibt. Auswahlfelder bekommen ihre Möglichkeiten aus den Objekten (Features, offene Intents und Tasks, neue Einträge im Eingang). Aufbau: [Abläufe](../../workflows/README.md); Vertrag [leno.workflows/1](../../../smr/contract/workflows.md). |
| `leno workflow render <name> [--set feld=wert …] [--skills a,b] [--objects datei,…] [--json]` | Den fertigen Prompt eines Ablaufs bauen, z. B. für einen Subagenten oder eine neue Sitzung; im Mod macht das der Reiter „Abläufe“. `--skills` und `--objects` ersetzen die Vorauswahl, leer heißt keine. | Gleiche Eingaben, gleicher Text. Ersetzt wird in einem Durchgang; Steuer- und Richtungszeichen werden zu Leerzeichen; ein unbekannter oder doppelter Schlüssel und ein fehlendes Pflichtfeld ergeben eine Meldung mit dem Namen, keinen Prompt. Danach hängt `leno` Kontext, bei Umsetzung den Abschluss-Standard und immer die Leitplanken an, die kein Ablauf ersetzen kann. Hinweise (z. B. Skill nicht installiert) stehen auf stderr bzw. in `notes`. |
| `leno skills [--json]` | Welche Skills stehen zur Verfügung: aus `.agents/skills`, aus Plugins im Repo und aus installierten Plugins von Claude Code. | Name und Beschreibung aus dem Kopf der `SKILL.md`; Vertrag [leno.skills/1](../../../smr/contract/workflows.md#lenoskills1). |
| `leno validate [pfad] [--json]` | Nach dem Bearbeiten einer Leno-Datei, vor dem Commit: Sind die Angaben eindeutig auslesbar, stimmen Bezüge (Feature, Akzeptanzkriterien)? Mit Pfad nur für diese Datei oder diesen Ordner. | Je Befund eine Zeile `Datei:Zeile: Meldung`; Exit 1 nur bei Fehlern, Hinweise lassen Exit 0. JSON im Format `leno.validate/1` mit `ok`, `errors`, `findings` (`path`, `line`, `kind`, `message`) und `next`. |
| `leno new <typ> --title "…"` | Eine neue Leno-Datei anlegen: `feature` (`--slug <englischer-slug>`, Datei `F-xxxx-<slug>.md`), `intent` (`--type feature\|bugfix\|refactoring\|docs\|patch`), `adr`, `concept` (`--dir <ordner>` für ein Konzept in einem Unterordner). Gibt den Pfad aus; danach fachlich ausfüllen. | Immer die eine Vorlage des Typs, nie eine zweite Kopie. Features, Intents und ADRs bekommen die nächste freie Kennung (Features und Intents über alle Branches; eine Feature-Kennung auch nach dem Löschen nie neu); `--id` legt sie fest. Eine vorhandene Datei wird nie überschrieben; `--dir` gilt nur für `concept`, bleibt im Repo und nie in versteckten Ordnern wie `.git`; Feature, Intent und ADR liegen immer in ihrem Ablageordner aus `leno.yaml`. |
| `leno migrate feature-ids [--yes]` | Ein Repo, dessen Features noch keine Kennung haben, einmalig umstellen. Ohne `--yes` nur zeigen, was es umbenennt und welche Verweise es ändert. | Nummeriert nach dem ersten Commit jeder Datei, benennt um, setzt `id:` im Kopf und passt `feature:` in Intents, Links und Pfadangaben an. Bricht bei ungesicherten Änderungen ab; ein zweiter Aufruf ändert nichts. Bis zur Umstellung meldet `leno validate` fehlende Kennungen nur als Hinweis. |
| `leno template <typ>` | Die Vorlage und damit das Schema eines Typs nachlesen, z. B. welche `##`-Abschnitte ein Feature hat. | Dieselbe Vorlage, nach der `leno new` anlegt und `leno validate` prüft. |
| `leno show <kennung> [--json]` | Die Details einer Entscheidung (`ADR-0003`), eines Intents (`I-0001`) oder eines Features (`F-0001`) lesen, bevor man sie annimmt, bearbeiten lässt oder in den Chat gibt; der Mod zeigt sie per Klick im Reiter „Arbeit“. | Abschnitte nach den `##`-Überschriften der Vorlage, ohne Kommentare und Platzhalter, fehlende als „nicht beschrieben“; beim Intent Stand, Tasks mit abgedeckten Kriterien und Pflichten und die Branches, deren Name die Kennung nennt (dieselbe Regel wie `leno intent current`). Gleiche Dateien und Branches, gleiche Ausgabe; Vertrag [leno.show/1](../../../smr/contract/README.md#vertrag-lenoshow1). Unbekannte Kennung: Exit 1 mit Grund. |
| `leno note add --kind idee\|feedback\|fehler --about <ziel> [--from agent] "Text"` | Eine Idee, ein Feedback oder einen Fehler festhalten, ohne die Arbeit zu unterbrechen; als Agent mit `--from agent`, wenn dich ein Leno-Skill, `leno` oder der Mod behindert ([leno-guide](../leno-guide/SKILL.md)). Bezug (`--about`) ist ein Pfad, eine Kennung (`F-0003`, `I-0011`), ein Skill (`leno-intent`), ein leno-Befehl (`leno validate`) oder `mod`. Gibt den Pfad aus. Abarbeiten: Ablauf „Eingang abarbeiten“ (`leno workflow render inbox`). | Legt `N-xxxx-<slug>.md` im Eingang an (`inbox_dir` in `leno.yaml`, Standard `docs/inbox/`; die Kennung wird nie neu vergeben), Status `neu`, und committet nie. Ein Bezug auf Leno selbst (Skill `leno-…`, leno-Befehl, `mod`) ist Feedback zum Plugin und landet im Eingang des Marketplace-Repos: `marketplace:` in `~/.leno/config.yaml` nennt den lokalen Klon, ohne Klon `~/.leno/inbox/` (Vorschlag, offen); die Meldung nennt den Ort. Nennt der Text dann Merkmale des Repos (Pfad, Ordnername, Remote, Pfade und Dateinamen im Repo; [was geprüft wird](../../../docs/features/F-0013-inbox.md#feedback-zum-plugin)), legt es nichts an und nennt die Stelle, damit keine Projektinhalte ins Marketplace-Repo gelangen. Ein Text, der mit `--` beginnt, ist Text; Optionen sind nur `--kind`, `--about`, `--from`. |
| `leno adr accept <id> [--json]` | Eine vorgeschlagene Entscheidung annehmen, nachdem der Mensch zugestimmt hat, z. B. über „annehmen“ im Reiter „Arbeit“ des Mods. | Ändert nur den Wert der Statuszeile von „vorgeschlagen“ auf „angenommen“ (Zusatz in Klammern entfällt, das Datum bleibt) und prüft das ADR danach. Abgelehnte, ersetzte oder unlesbare Statuszeilen bricht es ab, die Datei bleibt unverändert. Ablehnen oder Umschreiben gibt es bewusst nicht. Committet nie selbst, nennt aber den nächsten Schritt (`→ Weiter:`, mit `--json` im Feld `next`, Vertrag [leno.adr-accept/1](../../../smr/contract/README.md#vertrag-lenoadr-accept1)): auf einem Branch mit aktivem Intent die Zeile `Task: I-xxxx/Tn`, sonst einen kurzen Branch `docs/<kennung>-accepted`, auf dem nur die ADR-Datei mit begründetem `Leno-Exempt` committet und dann in die Basis gemergt wird. Warum so: Ein Branchwechsel durch `leno` könnte einen Agenten im selben Ordner stören, und die Leno-Prüfung bleibt unverändert. |
| `leno intent current [--json]` | Zu Beginn einer Sitzung und vor der ersten Änderung: Welcher Intent ist auf diesem Branch aktiv, welche Tasks sind offen, welche Ausnahmen (`Leno-Exempt`) wurden genutzt, und was ist der nächste Schritt? | Aktiv ist ein Intent, den der Branchname nennt und dessen Status `in_progress` oder `review` ist (Vorschlag, offen); dieselbe Zuordnung wie in der Commit-Prüfung. JSON im Format `leno.intent-current/1` mit `state` (`active`, `planned`, `closed`, `none`, `detached`, `missing`, `invalid`, `exempt`), `configured` (gibt es eine `leno.yaml`; ohne sie gilt die Standardablage, ohne Sperre und Prüfung), `noBase` (Basis nicht gefunden, Ausnahmen nicht ermittelt), `message` und `next`. |
| `leno intent new "Titel"` | Eine neue Änderung beginnen: nächste freie ID, Branch `<art>/<ID>-<kurzname>` ab dem aktuellen Stand und Intent-Datei aus der Vorlage in einem Schritt. `--type feature\|bugfix\|refactoring\|docs\|patch` (Branch `feature/`, `fix/`, `refactor/`, `docs/`, `patch/`), `--feature <kennung>` trägt das Feature ein (auch über den Slug zu finden), `--slug <kurzname>`, `--no-branch` legt nur die Datei an und schlägt den Branch vor (etwa für einen eigenen Worktree), `--json` (`leno.intent-new/1`). | Ein unbekanntes oder mehrdeutiges Feature, ein vorhandener Branch oder ungesicherte Änderungen an bekannten Dateien lehnt es ab, ohne etwas anzulegen; die Meldung nennt ähnliche Features. Die ID zählt über alle Branches. |
| `leno intent guard <pfad> [--json]` | Darf diese Datei jetzt geändert werden? Exit 0 frei, 1 gesperrt. | Frei sind Planungsdateien (Intent, Feature, ADR, TRD, Eingang, `CONCEPT.md`) und alles, solange ein Intent aktiv oder der Branch ausgenommen ist; mit `mode: warn` nur eine Warnung. Dieselbe Entscheidung trifft der Agenten-Hook. |
| `leno intent hook session-start\|pre-write` | Nur für die Agenten-Hooks des Plugins leno-guide (`hooks/hooks.json`): liest die Eingabe des Hooks als JSON von stdin und antwortet im Format von Claude Code. | Sitzungshinweis mit dem Stand des Branches; vor dem Schreiben dieselbe Entscheidung wie `guard`. Bricht `leno` ab, lässt Claude Code die Änderung mit Meldung durch. |
| `leno intent status [--json]` | Stand aller Intents: Typ, Status, erledigte Tasks. | Liest dieselben Intents wie die Commit-Prüfung. |
| `leno intent next-id [--json]` | Nächste freie Intent-ID, wenn ein Branch vor der Datei entsteht; sonst `leno intent new`. | Zählt Arbeitsordner, Intent-Dateien und Namen aller lokalen und entfernten Branches (auch einen Branch aus `intent new` in einem anderen Worktree, der noch nichts committet hat); zwei parallele Intents bekommen keine gleiche ID. JSON im Format `leno.intent-next-id/1` mit `id` und `next`. |
| `leno setup` | Leno-Prüfung in einem Repo einrichten: `leno.yaml`, Intent-Ordner, commit-msg-Hook. Gefahrlos wiederholbar. | Der Hook ruft `leno check commit-msg`; dieselben Regeln lokal und in der CI. |
| `leno check commit-msg <datei> [--json]` | Läuft im Hook vor jedem Commit; von Hand nur zur Fehlersuche. | Regeln L0–L4, L6 und L7 aus [leno-intent](../leno-intent/SKILL.md), Meldungen mit nächstem Schritt. `--json` liefert dasselbe im Format `leno.check/1` auf stdout (`ok`, je Commit `findings` mit `rule`, `text`, `next`). |
| `leno check range <basis>..<kopf> [--json]` | In der CI über alle Commits eines Pull Requests; Branch aus der CI-Umgebung oder `--branch <name>`. | Fängt Commits ab, die lokal ohne Hook entstanden sind. |
| `leno help`, `leno version` | Kurzübersicht, Version. | – |

## CI

Die Prüfung braucht die ganze Historie (`fetch-depth: 0`); den Branch liest `leno` selbst aus `GITHUB_HEAD_REF` bzw. `SYSTEM_PULLREQUEST_SOURCEBRANCH`. Werte aus dem PR kommen über `env:` statt direkt in die Befehlszeile. Actions auf einen Commit-SHA festlegen, Rechte auf `contents: read` beschränken. GitHub Actions (vollständiges Beispiel: [ci.yml](../../../.github/workflows/ci.yml) dieses Repos):

```yaml
- uses: actions/checkout@<commit-sha> # vX.Y.Z
  with:
    fetch-depth: 0
    persist-credentials: false
- if: github.event_name == 'pull_request'
  run: leno check range "origin/$BASE_REF..HEAD"
  env:
    BASE_REF: ${{ github.base_ref }}
```

Azure Pipelines:

```yaml
- checkout: self
  fetchDepth: 0
- script: leno check range "origin/$(System.PullRequest.TargetBranchName)..HEAD"
```

## Projektvorlagen

Eine eigene Vorlage je Typ und eigene Werte für `{{name}}` stehen in `leno.yaml` unter `files` ([Projektüberschreibung](../leno-guide/references/file-tools.md)). `leno new`, `leno template` und die Prüfung der Abschnitte nutzen dann die Projektvorlage.

## Als Agent

- Zu Beginn und vor der ersten Änderung `leno intent current` lesen; ohne aktiven Intent einen mit `leno intent new` anlegen (nach Rücksprache), statt eine Ausnahme zu setzen.
- Vor dem Anlegen mit `leno objects` prüfen, ob es das Objekt schon gibt.
- Neue Leno-Dateien nur mit `leno new` anlegen, nie durch Kopieren einer Vorlage.
- Nach dem Bearbeiten `leno validate <pfad>` ausführen und Fehler beheben, bevor committet wird.
- Für das Bild des Projekts `leno objects --json` lesen, statt Dateien selbst auszuwerten.

## Grenze

`leno` prüft, ob Angaben auslesbar und Bezüge vorhanden sind. Ob ein Feature fachlich trägt oder ein Kriterium gut formuliert ist, bleibt Aufgabe der Blickwinkel-Skills und des Reviews.
