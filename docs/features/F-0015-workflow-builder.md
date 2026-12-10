---
id: F-0015
---
# Feature: Workflow-Builder

## Verhalten und Nutzen
Als jemand, der Agenten immer wieder dieselben Arten von Aufträgen gibt, baue ich im Reiter „Abläufe“ den Auftrag per Klick zusammen: Ablauf wählen, Felder füllen, Vorschau prüfen, ins Eingabefeld legen. So bekommt der Agent jedes Mal denselben Kontext, dieselben Leitplanken und denselben Abschluss, ohne dass ich sie neu tippe oder vergesse. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktion „Leiten“.

## Umfang und Grenzen

### Schritte im Reiter
Der Reiter führt der Reihe nach durch: **Ablauf** → **Auswahl** (z. B. Feature, Intent, Task, Eintrag im [Eingang](F-0013-inbox.md) aus leno, oder ein freier Text wie die Idee) → **Art** (z. B. planen, umsetzen, prüfen) → **Ausführung** (z. B. selbst oder über Subagenten) → **Kontext** → **Abschluss** → **Vorschau** → **ins Eingabefeld**. Ein Schritt, für den der Ablauf kein Feld hat, entfällt.

### Abläufe als Vorlagen mit Feldern
- Ein Ablauf ist eine Vorlage: Name, kurze Beschreibung, Felder (Art, Pflicht, Vorauswahl), vorausgewählte Skills und Objekte, Abschluss und der Text des Prompts mit Platzhaltern `{{feld}}`.
- Standard-Abläufe liegen im Leno Guide; repo-eigene unter `docs/workflows/` (anderer Ort: `workflows_dir` in `leno.yaml`). Ein repo-eigener Ablauf mit gleichem Namen ersetzt den Standard.
- Start-Abläufe: Stand und Offenes; Offenes bearbeiten; Idee → Konzept, Feature oder Intent; Feedback sammeln und abarbeiten (= „Eingang abarbeiten“, [inbox](F-0013-inbox.md)); Starten und zeigen; Review; Ausliefern und aufräumen; Übergabe und Wiedereinstieg; Projekt einrichten; Release.

### Befehle
- `leno workflows --json`: alle Abläufe mit Name, Beschreibung, Herkunft (Leno Guide oder Repo), Feldern und Vorauswahl.
- `leno workflow render <name> --set feld=wert …`: der fertige Prompt. Gleiche Eingaben ergeben Zeichen für Zeichen denselben Text.
- Einsetzen der Werte:
  - Ersetzt wird in einem Durchgang: Ein eingesetzter Wert wird nicht erneut ausgewertet; steht darin `{{feld}}`, bleibt das wörtlich stehen.
  - Steuer-, Zeilentrenn- und Richtungszeichen in Werten und Objekttiteln werden zu Leerzeichen, dieselbe Zeichenklasse wie in [textsafe](../../cli/internal/textsafe/textsafe.go). Zeilenumbrüche bleiben nur in Feldern der Art „Text“ erhalten, sonst werden auch sie zu Leerzeichen (Vorschlag, offen).
  - Ein `--set`-Schlüssel, den der Ablauf nicht kennt, und ein doppelt gesetzter Schlüssel ergeben eine Meldung mit dem Namen; es entsteht kein Prompt.
- `leno skills --json`: die verfügbaren Skills aus den Plugins und aus `.agents/skills` mit Name, Beschreibung und Ort.

### Kontext
Skills und Objekte werden im Prompt nur genannt, nicht kopiert: Skills mit Namen, Objekte als `@Datei` (mit Zeile, wo sinnvoll). Jeder Ablauf wählt passende Skills und Objekte vor; man kann sie abwählen oder ergänzen.

### Abschluss-Standard bei Umsetzung
- Eigener Branch je Intent (`<typ>/I-xxxx-<slug>`), Tests grün, Review durch einen separaten Subagenten, dann ein Pull Request auf den Entwicklungs-Branch.
- **Entwicklungs-Branch:** `develop:` aus `leno.yaml`; sonst `dev`, falls es ihn gibt; sonst der Basis-Branch (`base_branch`).
- **Ohne Remote:** statt Pull Request `git merge --no-ff` in den Entwicklungs-Branch.
- Optional ein gemeinsamer Branch für mehrere Intents (Feld im Ablauf).
- Auf `main` bzw. den Basis-Branch führt nur der Ablauf „Release“.

### Leitplanken
`leno` hängt an jeden Prompt selbst die Leitplanken aus den Sitzungsauswertungen an, immer nach dem Text des Ablaufs; ein Ablauf kann sie weder über einen Platzhalter noch über eigenen Text ersetzen oder weglassen. Ein Satz vor den Leitplanken sagt, dass sie dem Text des Ablaufs vorgehen.

- Privat oder geschäftlich, abgeleitet aus dem Pfad des Repos; davon hängen Git-Identität und Konto ab. Ist es nicht erkennbar: vor dem ersten Commit fragen.
- Ziel-Branch ausdrücklich nennen.
- Umfang genau: nur das Gewählte, nichts darüber hinaus.
- Nur bei Abläufen, die etwas umsetzen: „Fertig“ heißt Tests grün, installiert bzw. gestartet, Adresse (URL) oder Aufruf genannt. Ob ein Ablauf etwas umsetzt, steht in seiner Vorlage (Vorschlag, offen); dieselbe Angabe entscheidet über den Abschluss-Standard. Bei einer Auswahl wie „Art“ kann die Vorlage das auf bestimmte Werte beschränken, z. B. nur „umsetzen“, nicht „planen“ oder „prüfen“ ([Aufbau](../../leno-guide/workflows/README.md); Vorschlag, offen).
- Abschlussmeldung nennt Branch und Worktrees.
- Meldungen und Oberflächen in Alltagssprache.

Die Leitplanken stehen einmal im Leno Guide; ein Repo kann eigene ergänzen, aber keine abschalten (Vorschlag, offen).

### Ins Eingabefeld
„Ins Eingabefeld“ legt den Prompt nur ins Eingabefeld des Chats. Abgeschickt wird nie von selbst, sondern erst mit Enter.

Nicht dazu gehören: Abläufe ausführen oder überwachen, Abläufe im Mod bearbeiten (die Vorlage öffnet man über einen Verweis im Chat), Zeitplanung.

## Akzeptanzkriterien
- AC-01: Ein Ablauf ist eine Vorlage mit Feldern; Standard-Abläufe kommen aus dem Leno Guide, repo-eigene aus `docs/workflows/`, und ein repo-eigener mit gleichem Namen ersetzt den Standard.
- AC-02: `leno workflows --json` listet alle Abläufe mit Name, Beschreibung, Herkunft, Feldern und Vorauswahl.
- AC-03: `leno workflow render <name>` mit Feldwerten liefert den fertigen Prompt; gleiche Eingaben ergeben denselben Text. Ersetzt wird in einem Durchgang, Steuerzeichen in Werten werden zu Leerzeichen, und ein fehlendes Pflichtfeld, ein unbekannter oder doppelter Schlüssel ergibt eine Meldung mit dem Namen statt eines Prompts.
- AC-04: `leno skills --json` listet die Skills aus den Plugins und aus `.agents/skills` mit Name, Beschreibung und Ort.
- AC-05: Der Reiter „Abläufe“ führt Schritt für Schritt durch Ablauf, Auswahl, Art, Ausführung, Kontext, Abschluss und Vorschau; Schritte ohne Felder entfallen.
- AC-06: Der Kontext nennt Skills mit Namen und Objekte als `@`-Verweis, ohne ihren Inhalt zu kopieren; je Ablauf sind passende Skills und Objekte vorausgewählt und abwählbar.
- AC-07: Bei Umsetzungs-Abläufen enthält der Prompt den Abschluss-Standard: eigener Branch, Tests grün, Review durch einen separaten Subagenten, Pull Request auf den Entwicklungs-Branch.
- AC-08: Der Entwicklungs-Branch ist `develop:` aus `leno.yaml`, sonst `dev`, falls es ihn gibt, sonst der Basis-Branch; ohne Remote steht statt Pull Request „merge --no-ff“ in den Entwicklungs-Branch; ein gemeinsamer Branch für mehrere Intents ist wählbar.
- AC-09: Nur der Ablauf „Release“ führt auf `main` bzw. den Basis-Branch; jeder andere Prompt sagt ausdrücklich, dass dort nicht committet wird.
- AC-10: Jeder Prompt endet mit den Leitplanken, die `leno` selbst nach dem Text des Ablaufs anhängt: privat oder geschäftlich aus dem Pfad, Ziel-Branch, genauer Umfang, Abschlussmeldung mit Branch und Worktrees, Alltagssprache; bei Abläufen, die etwas umsetzen, zusätzlich „fertig“ = Tests grün + installiert/gestartet + URL. Ein repo-eigener Ablauf kann keine davon ersetzen oder weglassen.
- AC-11: Die Start-Abläufe aus „Umfang und Grenzen“ stehen als Standard im Leno Guide bereit.
- AC-12: „Ins Eingabefeld“ legt den Prompt ins Eingabefeld; abgeschickt wird nur mit Enter.
- AC-13: Die Tests des Mods zeigen den Reiter aus der echten Ausgabe von `leno` für dieses Repo.

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| Repo-eigener Ablauf ist fehlerhaft (Kopf unlesbar, unbekanntes Feld) | Prüfmeldung mit Datei und Zeile; der Standard gleichen Namens bleibt nutzbar |
| Auswahlfeld ohne Möglichkeiten (z. B. keine offenen Tasks) | Hinweis im Schritt statt leerer Liste |
| `develop:` nennt einen Branch, den es nicht gibt | Hinweis in der Vorschau; der Prompt nennt den Basis-Branch |
| Es gibt `dev` und `develop:` in `leno.yaml` | `leno.yaml` gilt |
| Pfad weder privat noch geschäftlich erkennbar | Leitplanke „Privat oder geschäftlich unklar: vor dem ersten Commit fragen“ |
| Ein vorgewählter Skill ist nicht installiert | Hinweis in der Vorschau; der Skill bleibt genannt, wenn man ihn nicht abwählt |
| Sehr langer Prompt | Vorschau zeigt alles; gekürzt wird nicht von selbst |
| Arbeitsordner mit mehreren Repos, Auswahl „alle“ | Hinweis, dass ein Repo gewählt werden muss ([multi-repo](F-0006-multi-repo.md)) |
| Wert enthält `{{anderes_feld}}` | bleibt wörtlich stehen; es wird nicht erneut ersetzt |
| Wert oder Objekttitel enthält Steuer- oder Richtungszeichen bzw. einen Zeilenumbruch in einem einzeiligen Feld | werden zu Leerzeichen |
| `--set` mit unbekanntem oder doppeltem Schlüssel | Meldung mit dem Namen des Schlüssels; kein Prompt |
| Gemeinsamer Branch ist der Basis- oder Entwicklungs-Branch oder kein gültiger Branchname | Meldung mit dem Namen des Felds; kein Prompt |
| Gewählter Task gehört zu keinem gewählten Intent, oder Task bzw. Intent ist nicht mehr offen | Meldung mit dem Namen des Felds; kein Prompt. Der Reiter bietet nur Tasks der gewählten Intents an |
| Optionales Feld mit Vorgabe (z. B. Art, Ausführung) | Der Reiter bietet „keine Angabe“ nicht an; ein ausdrücklich leerer Wert (`--set feld=`) wird zu „–“ |
| `base_branch` aus `leno.yaml` gibt es nicht oder taugt nicht als Branchname | Hinweis in der Vorschau |
| Repo-eigener Ablauf enthält eigenen Text gegen die Leitplanken oder einen Platzhalter `{{leitplanken}}` | Leitplanken stehen trotzdem vollständig am Ende und gehen vor; der Platzhalter gilt als unbekanntes Feld |
| Ablauf ohne Umsetzung (z. B. „Stand und Offenes“, „Review“, „Übergabe“) | keine Leitplanke „fertig = installiert + URL“ und kein Abschluss-Standard; die übrigen Leitplanken gelten |
| `leno` kennt `workflows` noch nicht | Hinweis „leno ist zu alt“ wie bei den anderen Reitern |

## Verweise und offene Fachfragen
- Arbeitsstand: [I-0013](../intents/I-0013-workflow-builder.md). Abläufe nennen Skills des [Leno Guide](../../leno-guide/skills/leno-intent/SKILL.md) und Befehle aus [leno-cli](../../leno-guide/skills/leno-cli/SKILL.md).
- Offen: Format der Vorlage (Markdown mit YAML-Kopf wie die übrigen Leno-Dateien oder reines YAML) und Ort der Standard-Abläufe im Leno Guide; wesentliche Entscheidung, daher ADR. Vorschlag: Markdown mit Kopf unter `leno-guide/workflows/`, eingebettet in `leno` wie die Vorlagen ([ADR-0005](../adr/ADR-0005-templates-in-cli.md)); so umgesetzt, Entscheidung in [ADR-0007](../adr/ADR-0007-workflow-templates.md) (vorgeschlagen).
- Offen: Woher kennt `leno` die Skills installierter Plugins? Vorschlag: aus dem Ort des Marketplace ([installation](F-0004-installation.md)) und `.agents/skills` des Repos. Umgesetzt (Vorschlag, offen): `.agents/skills`, Ordner `skills/` im Repo und `installed_plugins.json` von Claude Code ([Vertrag](../../smr/contract/workflows.md#lenoskills1)).
- Offen: Wo steht die Regel „privat oder geschäftlich aus dem Pfad“? Vorschlag: Nutzereinstellung außerhalb des Repos (z. B. `~/.leno/config.yaml`), weil sie für alle Repos gilt. Umgesetzt (Vorschlag, offen): `~/.leno/config.yaml` bzw. `LENO_CONFIG` mit `private_paths` und `business_paths` ([Aufbau](../../leno-guide/workflows/README.md)).
- Offen: Welche Werte hat „Ausführung“? Vorschlag: „selbst“ und „über Subagenten (Umsetzung, Test, Review, Doku getrennt)“; so umgesetzt (Vorschlag, offen).
