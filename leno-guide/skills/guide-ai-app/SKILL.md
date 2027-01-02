---
name: guide-ai-app
description: Guide – Sammlung und Reihenfolge der Skills, mit denen eine eigene Anwendung mit Agenten oder KI-Personen entsteht – Agent-Laufzeit, Oberfläche, Chat und Sprache, Evals, LLM als Prüfer, Bedienung am Handy, Betrieb. Sagt je Schritt, welcher Skill dran ist, warum jetzt und was man überspringt; die Regeln stehen in den Skills. Verwenden bei „KI-App bauen“, „App mit Agenten von Anfang bis Ende“, „Chat-App mit KI“, „welche Skills brauche ich für meine KI-Anwendung“, oder wenn mehrere dieser Themen auf einmal anstehen. Für ein einzelnes Thema direkt dessen Skill nehmen.
---

# Guide: eigene Anwendung mit KI

## Wann

- Eine eigene Anwendung soll Agenten ausführen oder Menschen mit KI-Personen sprechen lassen.
- Eine vorhandene KI-Anwendung wächst, und unklar ist, was als Nächstes fehlt.
- Nicht, wenn nur ein Thema offen ist: dann direkt dessen Skill.

## Reihenfolge

Den Skill eines Schritts erst laden, wenn der Schritt dran ist.

| Schritt | Skill | Warum an dieser Stelle | Was der nächste Schritt davon braucht |
| --- | --- | --- | --- |
| 1 | [agent-runtime-copilot-sdk](../agent-runtime-copilot-sdk/SKILL.md) | Ob es überhaupt eine Agent-Laufzeit braucht und wie Läufe gesteuert werden, trägt alles Weitere. | Läufe mit Ereignissen und Verbrauch |
| 2 | [agent-ui-protocols](../agent-ui-protocols/SKILL.md) | Erst wenn Ereignisse da sind, lässt sich entscheiden, wie sie in die Oberfläche kommen. | Ereignisstrom in der Oberfläche |
| 3 | [chat-voice-patterns](../chat-voice-patterns/SKILL.md) | Der Chat baut auf Läufen und Ereignissen auf. | echte Gespräche als Traces |
| 4 | [llm-evals](../llm-evals/SKILL.md) | Mit den ersten echten Traces beginnen, nicht erst vor dem Start. | Fehlerbilder und Prüfungen im Code |
| 5 | [llm-judge](../llm-judge/SKILL.md) | Nur für Fehlerbilder, die Schritt 4 nicht mit Code prüfen kann. | abgeglichener Prüfer für CI und Betrieb |
| 6 | [mobile-pwa](../mobile-pwa/SKILL.md) | Einstieg ins Set für die Bedienung am Handy, sobald der Ablauf am Rechner trägt. | bedienbare App am Gerät |
| 7 | [admin-view](../admin-view/SKILL.md) | Mit den ersten Nutzern zählen Kosten, Nutzung und Feedback. | – |

## Abkürzungen

| Lage | Weglassen |
| --- | --- |
| Einzelner Modellaufruf ohne Agentenschleife, oder es gibt schon eine andere Laufzeit | Schritt 1, aber dessen Regeln für Läufe lesen |
| Kein Strom von Ereignissen in der Oberfläche | Schritt 2 |
| Kein Chat und keine Sprache | Schritt 3 |
| Jede Prüfung geht mit Code | Schritt 5 |
| Nur am Rechner benutzt | Schritt 6 |

## Pflichten

Was ohne Ausnahme gilt, steht in der Checkliste, Abschnitte [A – Agenten](../leno-guide/references/checklist.md#a--agenten-in-einer-eigenen-anwendung), [C – Chat und Sprache](../leno-guide/references/checklist.md#c--chat-und-sprache-mit-ki-personen), [Q – Evals und Judges](../leno-guide/references/checklist.md#q--qualität-von-ki-funktionen-evals-und-judges) und [P – Mobile PWA](../leno-guide/references/checklist.md#p--mobile-pwa-web-app-die-sich-am-handy-wie-eine-app-bedient). Vor dem Start für andere die Zeilen mit MUST der zutreffenden Abschnitte durchgehen.

## Lücken

Dazu gibt es hier keinen Skill:

- Wahl von Modell und Anbieter;
- eine Suche über eigene Dokumente (RAG) aufbauen; nur ihre Prüfung steht in [llm-evals](../llm-evals/SKILL.md).

## Verwandte Skills

- [guide-mcp-server](../guide-mcp-server/SKILL.md): die Anwendung bietet Tools für fremde KI-Clients an
- [component-spec](../component-spec/SKILL.md): Komponenten der Oberfläche so beschreiben, dass ein Agent sie baut
- [payment-integration](../payment-integration/SKILL.md): die Anwendung soll Geld einnehmen
- [leno-guide](../leno-guide/SKILL.md): Nutzen, Kern und kleinsten Stand klären, bevor gebaut wird
