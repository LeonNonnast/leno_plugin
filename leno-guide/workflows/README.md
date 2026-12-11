# Abläufe

Ein Ablauf ist eine Vorlage für einen Auftrag an einen Agenten: Felder, vorausgewählte Skills und Dateien, die Angabe, ob er etwas umsetzt, und der Text des Prompts mit Platzhaltern `{{feld}}`. Wozu und in welchem Format, steht im Repo my-plugins: `docs/features/F-0015-workflow-builder.md` und `docs/adr/ADR-0007-workflow-templates.md`. Auflisten und zusammensetzen mit `leno workflows` und `leno workflow render` ([leno-cli](../skills/leno-cli/SKILL.md)); im Mod baut der Reiter „Abläufe“ den Prompt per Klick.

Die Standard-Abläufe stehen hier, eine Datei je Ablauf; der Dateiname ohne `.md` ist der Name. Ein Repo legt eigene unter `docs/workflows/` ab (anderer Ort: `workflows_dir` in `leno.yaml`); ein eigener Ablauf mit gleichem Namen ersetzt den Standard. `README.md` und `guardrails.md` sind keine Abläufe.

Je Phase nach Design Thinking gibt es einen Standard-Ablauf (`discover`, `define`, `ideate`, `prototype`, `test`). Sein Text nennt nur den Phasen-Skill und setzt das Vorhaben ein; den Rahmen gibt der Skill ([leno-guide](../skills/leno-guide/SKILL.md)).

## Aufbau

```markdown
---
title: Offenes bearbeiten
description: Offene Tasks eines Intents planen, umsetzen oder prüfen.
order: 2                 # Reihenfolge in der Liste (optional)
implements: true         # setzt etwas um: Abschluss-Standard und „fertig“-Leitplanke
fields:
  - name: intent         # Platzhalter {{intent}}; klein, englisch
    label: Intent        # Beschriftung im Mod
    kind: intent         # Art, siehe unten
    required: true       # Pflichtfeld (optional)
  - name: kind
    label: Art
    kind: choice
    step: kind           # Schritt im Mod (optional), siehe unten
    options: [planen, umsetzen, prüfen]
    default: umsetzen
    implements: [umsetzen]   # nur bei diesen Werten wird umgesetzt (optional, nur bei choice)
skills: [leno-intent, leno-cli]   # vorausgewählt, abwählbar
objects: [AGENTS.md]              # vorausgewählte Dateien, als @Datei genannt
---
Bearbeite Offenes aus {{intent}}. Art: {{kind}}.
```

| Art (`kind`) | Wert | Im Prompt |
| --- | --- | --- |
| `line` | eine Zeile | der Text; Zeilenumbrüche werden zu Leerzeichen |
| `text` | mehrere Zeilen | der Text mit Zeilenumbrüchen |
| `choice` | eine der `options` | der Wert |
| `feature`, `intent`, `task`, `note` | Kennung aus leno (`F-0015`, `I-0013`, `I-0013/T2`, Eintrag im Eingang `N-0003`); `multiple: true` erlaubt mehrere, durch Komma getrennt | Kennung, Titel und `@Datei` |
| `execution` | `self` oder `subagents` | der Baustein „Ausführung …“ aus `guardrails.md`; bei `subagents` und `implements: true` dazu „… bei Umsetzung“ |
| `branch` | Name eines gemeinsamen Branches für mehrere Intents; nicht der Basis- oder Entwicklungs-Branch | ersetzt im Abschluss den eigenen Branch je Intent |

Schritte (`step`) im Mod: `select` (Auswahl, Standard), `kind` (Art), `execution` (Ausführung, Standard bei `execution`) und `finish` (Abschluss, Standard bei `branch`). Ein Schritt ohne Feld entfällt; Kontext und Vorschau gibt es immer.

## Regeln beim Zusammensetzen

- Ersetzt wird in einem Durchgang: Steht in einem Wert `{{feld}}`, bleibt das wörtlich stehen. Ein Platzhalter, der kein Feld des Ablaufs ist, macht den Ablauf ungültig.
- Steuer-, Zeilentrenn- und Richtungszeichen in Werten, Titeln und im Text des Ablaufs werden zu Leerzeichen; Zeilenumbrüche bleiben nur bei `text` (Vorschlag, offen).
- Ein leeres optionales Feld wird zu „–“; ein Feld mit `default` nur, wenn es ausdrücklich leer gesetzt ist (`--set feld=`), sonst gilt die Vorgabe.
- Ein Task muss zu einem gewählten Intent gehören; Intents und Tasks müssen offen sein, Einträge im Eingang neu.
- Danach hängt `leno` aus [guardrails.md](guardrails.md) an: den Kontext, bei `implements: true` den Abschluss und immer die Leitplanken.
- Hat ein Feld der Art `choice` eine Liste `implements`, setzt der Ablauf nur bei diesen Werten etwas um. Bei anderen Werten (z. B. Art „planen“ oder „prüfen“) entfallen der Abschluss, die „fertig“-Leitplanke und der Zusatz „… bei Umsetzung“, als hieße es `implements: false`. Ein Ablauf kann sie weder ersetzen noch weglassen. Ein Repo ergänzt eigene Leitplanken als Aufzählung in `docs/workflows/guardrails.md` (Vorschlag, offen).
- Nur der Ablauf `release` führt auf den Basis-Branch; jeder andere Prompt sagt, dass dort nicht direkt committet wird.
- Privat oder geschäftlich liest `leno` aus `~/.leno/config.yaml` (anderer Ort: Umgebungsvariable `LENO_CONFIG`) mit `private_paths` und `business_paths`, je eine Liste von Mustern wie `~/workspaces/private.*` (Vorschlag, offen). Passt keins, sagt die Leitplanke „vor dem ersten Commit fragen“.

## Standard-Abläufe ändern

Hier schreiben, danach im Ordner `cli` `go generate ./...` ausführen: `leno` bettet eine Kopie dieses Ordners ein; ein Test vergleicht beide.
