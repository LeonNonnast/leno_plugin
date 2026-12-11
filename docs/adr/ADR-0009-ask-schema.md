# ADR-0009 – Schema und Wizard für interaktive Fragen

Entscheidungsstatus: angenommen · Datum: 2026-12-11

<!-- Ein ADR hält eine wesentliche Entscheidung fest: Frage, Alternativen, Entscheidung, Folgen.
Die ##-Überschriften sind das Schema; nicht umbenennen. Status: vorgeschlagen, angenommen,
abgelehnt oder ersetzt (mit Verweis auf das neue ADR). Wer entschieden hat, in Klammern. -->

## Entscheidungsfrage und Kontext
[Interaktive Fragen](../features/F-0018-interactive-questions.md) brauchen ein Format, in dem ein Agent Fragen samt Kontext beschreibt, und einen Weg, die Antworten zurückzubekommen, wenn die Auswahl im Chat nicht reicht ([I-0020](../intents/I-0020-interactive-questions.md)). Zu entscheiden: Format, wie die Seite entsteht und wie die Antworten zum Agenten kommen.

## Erwogene Alternativen
Rückweg der Antworten:

- **A – lokaler Server in `leno ask`:** `127.0.0.1`, zufälliger Port, einmaliger Schlüssel; der Befehl blockiert, bis abgesendet ist, und gibt JSON aus. Der Agent ruft einen Befehl auf und liest die Ausgabe, wie bei jedem anderen leno-Befehl.
- **B – statische HTML-Datei, Antworten als Download:** kein Server. Nachteil: Der Mensch muss die Datei speichern und dem Agenten den Pfad nennen; Downloads landen je Browser woanders.
- **C – Seite schreibt in die Zwischenablage:** Nachteil: Einfügen von Hand, bei langen Antworten fehleranfällig.

Format:

- **D – JSON mit Vertrag `leno.ask/1`:** Agenten schreiben JSON zuverlässig; Go liest es mit der Standardbibliothek.
- **E – Markdown mit YAML-Kopf wie die Abläufe:** Nachteil: verschachtelte Optionen und Bedingungen passen nicht in die YAML-Teilmenge von leno.

Seite:

- **F – eine eingebettete HTML-Datei mit eigenem CSS und JS;** `leno` setzt den Fragebogen als JSON ein, das Skript baut den Wizard. Keine Abhängigkeiten, kein Netz.
- **G – Seite in Go aus Vorlagen erzeugen.** Nachteil: jede Interaktion (Bedingungen, Zurück, Übersicht) bräuchte trotzdem Skript.

## Entscheidung und Gründe
Entschieden sind **A, D und F** (Leon, 2026-12-11, nach Ansicht des Entwurfs; Zeitgrenze 30 Minuten, Rückfall auf die Auswahl im Chat, wenn kein Port geöffnet werden darf). A gibt dem Agenten die Antworten ohne Umweg; D und F halten leno bei der Standardbibliothek und die Seite offline.

### Schema `leno.ask/1`

```json
{
  "schema": "leno.ask/1",
  "title": "Offene Entscheidungen zu I-0019",
  "intro": {
    "summary": "Was jetzt zu entscheiden ist, in zwei, drei Sätzen.",
    "origin": "Woher wir kommen: Vorhaben, bisheriger Stand."
  },
  "glossary": [
    { "term": "ADR", "definition": "Architecture Decision Record: eine festgehaltene Entscheidung mit Alternativen." }
  ],
  "steps": [
    {
      "id": "adr",
      "title": "Entscheidung ADR-0008",
      "questions": [
        {
          "id": "adr_0008",
          "kind": "single",
          "label": "Nimmst du ADR-0008 an?",
          "required": true,
          "context": {
            "why": "Ohne Annahme bleibt die Entscheidung ein Vorschlag; leno phase und die Objekttypen beruhen darauf.",
            "origin": "Entstanden beim Bau der Design-Phasen (I-0019).",
            "summaries": [
              { "ref": "ADR-0008", "path": "docs/adr/ADR-0008-design-phase-objects.md",
                "text": "Erkundungen mit Kennung D-0001 unter docs/discovery/; ARCHITECTURE.md nur Leitideen und Qualitätsziele; leno phase leitet die Phase ab statt sie zu speichern; Ablauf Idee bleibt." }
            ],
            "terms": ["ADR"]
          },
          "options": [
            { "value": "accept", "label": "Annehmen", "description": "Status wird angenommen.", "recommended": true },
            { "value": "revise", "label": "Überarbeiten", "description": "Ich nenne, was sich ändern soll.", "consequence": "Das ADR bleibt vorgeschlagen." }
          ],
          "allow_other": true,
          "allow_note": true
        },
        {
          "id": "adr_0008_change",
          "kind": "text",
          "label": "Was soll sich ändern?",
          "show_if": { "question": "adr_0008", "equals": "revise" },
          "context": { "why": "Damit der Agent das ADR gezielt überarbeitet." }
        }
      ]
    }
  ]
}
```

- **Arten (`kind`):** `single`, `multi`, `line`, `text`, `confirm`, `scale` (mit `min`, `max`, `labels`).
- **Pflicht:** `id` je Schritt und Frage eindeutig; `context.why` an jeder Frage; `options` bei `single` und `multi` (mindestens zwei).
- **Bedingung:** `show_if` mit `question` und `equals` (Wert oder Liste); nur auf frühere Fragen.
- **Begriffe:** `context.terms` nennt Einträge aus `glossary`.
- **Hilfetext:** optional `help` an einer Frage, ein kurzer Satz unter der Frage; der Kontext bleibt hinter „?“.
- **Skala:** `labels` als Objekt (`{"1": "…"}`) oder als Liste ab `min`.

### Antwort `leno.ask.answers/1`

```json
{
  "schema": "leno.ask.answers/1",
  "title": "Offene Entscheidungen zu I-0019",
  "status": "submitted",
  "answers": {
    "adr_0008": { "value": "accept", "label": "Annehmen", "note": "" }
  }
}
```

Je Art: `single` → `value` und `label`; „Andere Antwort“ → `value: null`, `label: "Andere Antwort"`, Text in `other`. `multi` → `value` und `label` als Listen, freier Text in `other`. `confirm` → `value` true oder false. `scale` → `value` als Zahl, `label` aus `labels` oder die Zahl. `line`, `text` → `value` als Text. Eine optionale Frage ohne Antwort steht mit `value: null` da; `note` gibt es nur bei `allow_note`. In `show_if` steht `"other"` für „Andere Antwort“. Nicht gezeigte bedingte Fragen fehlen. `status` ist `submitted`, `cancelled`, `timeout` oder `interrupted` (von außen beendet, z. B. durch die Zeitgrenze des Werkzeugs, das den Befehl für den Agenten ausführt; ergänzt nach dem Review in I-0020/T5); nur bei `submitted` gibt es Antworten.

## Folgen und Neubewertung
- Neuer Befehl `leno ask` (`cli/cmd/leno/cmd_ask.go`, Logik und Seite unter `cli/internal/ask/`), Verträge in `smr/contract/`, beschrieben in leno-cli.
- Die Regel „wann welche Form“ steht nur im Skill `leno-guide`.
- Neu bewerten, wenn Claude Code oder Codex selbst längere Fragebögen mit Kontext darstellen können, oder wenn ein Agent in seiner Sandbox keinen Port öffnen darf.
