---
title: Offenes bearbeiten
description: Offene Tasks eines Intents planen, umsetzen oder prüfen.
order: 2
implements: true
fields:
  - name: intent
    label: Intent (einer oder mehrere)
    kind: intent
    required: true
    multiple: true
  - name: task
    label: Task (optional, sonst alle offenen)
    kind: task
  - name: kind
    label: Art
    kind: choice
    step: kind
    options: [planen, umsetzen, prüfen]
    default: umsetzen
    implements: [umsetzen]
  - name: execution
    label: Ausführung
    kind: execution
    default: subagents
  - name: branch
    label: Gemeinsamer Branch für mehrere Intents (optional)
    kind: branch
skills: [leno-intent, leno-cli]
objects: [AGENTS.md]
---
Bearbeite Offenes aus {{intent}}. Art: {{kind}}. Task: {{task}} („–“ heißt: alle offenen Tasks der Reihe nach).

1. Lies den Intent und das Feature, das er umsetzt; prüfe mit `leno intent current`, ob der Intent auf diesem Branch aktiv ist.
2. Je Task nach der Art:
   - planen: das Vorgehen beschreiben (Schritte, betroffene Dateien, Tests); nichts ändern, nichts committen.
   - umsetzen: umsetzen, testen, den Task auf `done` setzen und mit `Task: I-xxxx/Tn` in der Commit-Nachricht committen.
   - prüfen: die Umsetzung gegen die Akzeptanzkriterien prüfen und Befunde melden; nichts ändern, nichts committen.
3. Offene Fachfragen hältst du als „(Vorschlag, offen)“ fest, statt sie selbst zu entscheiden.

{{execution}}
