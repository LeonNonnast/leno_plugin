---
name: guide-agent-loop
description: Guide – Sammlung und Reihenfolge der Skills, mit denen man eine Agentenschleife (Agent Loop) in der eigenen Anwendung umsetzt – Laufzeit und Regeln für Läufe, Ereignisse in der Oberfläche, Evals, LLM als Prüfer, Chat und Sprache. Sagt je Schritt, welcher Skill dran ist, warum jetzt und was man überspringt; die Regeln stehen in den Skills. Verwenden bei „Agent Loop implementieren“, „Agentenschleife bauen“, „App mit Agenten von Anfang bis Ende“, „KI-App bauen“, „welche Skills brauche ich für meinen Agenten“, oder wenn mehrere dieser Themen auf einmal anstehen. Für ein einzelnes Thema direkt dessen Skill nehmen.
---

# Guide: Agentenschleife umsetzen

## Wann

- Eine eigene Anwendung soll Agenten selbst ausführen: Modell aufrufen, Werkzeuge nutzen, weitermachen, bis das Ziel erreicht oder der Lauf beendet ist.
- Eine Schleife läuft schon, aber Abbruch, Oberfläche oder Qualität fehlen.
- Nicht, wenn nur ein Thema offen ist: dann direkt dessen Skill.

## Reihenfolge

Den Skill eines Schritts erst laden, wenn der Schritt dran ist.

| Schritt | Skill | Warum an dieser Stelle | Was der nächste Schritt davon braucht |
| --- | --- | --- | --- |
| 1 | [agent-runtime-copilot-sdk](../agent-runtime-copilot-sdk/SKILL.md) | Ob es überhaupt eine Schleife braucht und nach welchen Regeln Läufe starten, enden und verbrauchen, trägt alles Weitere. | Läufe mit Ereignissen und Verbrauch |
| 2 | [agent-ui-protocols](../agent-ui-protocols/SKILL.md) | Erst wenn Ereignisse da sind, lässt sich entscheiden, wie sie und Rückfragen in die Oberfläche kommen. | Ereignisstrom in der Oberfläche |
| 3 | [llm-evals](../llm-evals/SKILL.md) | Mit den ersten echten Traces beginnen, nicht erst vor dem Start. | Fehlerbilder und Prüfungen im Code |
| 4 | [llm-judge](../llm-judge/SKILL.md) | Nur für Fehlerbilder, die Schritt 3 nicht mit Code prüfen kann. | abgeglichener Prüfer für CI und Betrieb |
| 5 | [chat-voice-patterns](../chat-voice-patterns/SKILL.md) | Mehrere KI-Personen, Diktat und Anruf kommen auf eine Schleife, deren Qualität schon messbar ist. | – |

## Abkürzungen

| Lage | Weglassen |
| --- | --- |
| Einzelner Modellaufruf ohne Werkzeuge | Schritte 1 und 2 |
| Es gibt schon eine andere Laufzeit | Schritt 1, aber dessen Regeln für Läufe lesen |
| Lauf ohne Oberfläche, z. B. nachts | Schritt 2 |
| Jede Prüfung geht mit Code | Schritt 4 |
| Kein Chat und keine Sprache | Schritt 5 |

## Pflichten

Was ohne Ausnahme gilt, steht in der Checkliste, Abschnitte [A – Agenten](../leno-guide/references/checklist.md#a--agenten-in-einer-eigenen-anwendung), [Q – Evals und Judges](../leno-guide/references/checklist.md#q--qualität-von-ki-funktionen-evals-und-judges) und [C – Chat und Sprache](../leno-guide/references/checklist.md#c--chat-und-sprache-mit-ki-personen). Vor dem Start für andere die Zeilen mit MUST der zutreffenden Abschnitte durchgehen.

## Lücken

Dazu gibt es hier keinen Skill:

- Wahl von Modell und Anbieter;
- andere Laufzeiten als das Copilot SDK; allgemein gelten nur die Regeln für Läufe aus [agent-runtime-copilot-sdk](../agent-runtime-copilot-sdk/SKILL.md);
- eine Suche über eigene Dokumente (RAG) aufbauen; nur ihre Prüfung steht in [llm-evals](../llm-evals/SKILL.md).

## Verwandte Skills

- [guide-agent-connector](../guide-agent-connector/SKILL.md): Agenten eigene Werkzeuge und Daten über einen MCP-Server geben
- [guide-mobile-dev](../guide-mobile-dev/SKILL.md): die Anwendung am Handy bedienen
- [guide-payment](../guide-payment/SKILL.md): die Anwendung soll Geld einnehmen
- [admin-view](../admin-view/SKILL.md): Kosten, Nutzung und Feedback der ersten Nutzer sehen
- [leno-guide](../leno-guide/SKILL.md): Nutzen, Kern und kleinsten Stand klären, bevor gebaut wird
