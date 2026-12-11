---
id: F-0018
---
# Feature: Interaktive Fragen

## Verhalten und Nutzen
Als jemand, dem ein Agent Fragen stellt, beantworte ich sie in einer Oberfläche statt im Fließtext: wenige einfache Fragen direkt im Chat per Auswahl, viele oder verschachtelte Fragen in einem Wizard im Browser, eine Frage je Schritt. Zu jeder Frage sehe ich auf Abruf, warum sie gestellt wird, woher wir kommen und was die Begriffe bedeuten – bei einer Entscheidung über ein ADR etwa eine kurze Zusammenfassung des ADR. So entscheide ich auf Grundlage statt aus dem Gedächtnis, und der Agent bekommt meine Antworten in fester Form zurück. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktion „Leiten“; Prinzipien Responsibility before Scale und Understanding before Execution ([leno-guide](../../leno-guide/skills/leno-guide/SKILL.md)).

## Umfang und Grenzen

### Wann welche Form
Regel im Skill `leno-guide`, gilt für jeden Leno-Skill:

- **Frage im Text:** nur eine einzelne, offene Rückfrage ohne Auswahl.
- **Auswahl im Chat:** bis zu vier Fragen mit je zwei bis vier Antworten; das Werkzeug des Assistenten zum Fragen (Claude Code: `AskUserQuestion`; Codex: `request_user_input`, Annahme, zu prüfen). Kontext steht knapp in Frage und Beschreibung der Antworten.
- **Wizard im Browser (`leno ask`):** mehr als vier Fragen, Freitext neben Auswahl, Fragen, die von früheren Antworten abhängen, oder wenn der Kontext mehr als einen Satz braucht (z. B. Zusammenfassung eines ADR).
- Gibt es kein passendes Werkzeug (z. B. ohne Browser), fällt der Agent auf die nächst einfachere Form zurück.

### Schema der Fragen (`leno.ask/1`)
Ein Fragebogen ist eine JSON-Datei nach dem Schema in [ADR-0009](../adr/ADR-0009-ask-schema.md): Titel, Einleitung (worum es geht, woher wir kommen), Glossar, Schritte mit Fragen. **Jede Frage hat Kontext:** Pflicht ist „Warum fragen wir?“; dazu optional „Woher kommen wir?“, Zusammenfassungen verknüpfter Objekte (z. B. ADR, Feature) mit Pfad und Begriffe aus dem Glossar. Antworten haben Beschriftung, Beschreibung, Folgen und eine Empfehlung. Arten: Einzelauswahl, Mehrfachauswahl, Zeile, Text, Ja/Nein, Skala. Eine Frage kann nur bei einer bestimmten früheren Antwort erscheinen. „Andere Antwort“ und eine Notiz je Frage sind möglich.

### Befehl `leno ask`
- `leno ask <datei>` prüft den Fragebogen, startet einen Server nur auf `127.0.0.1` mit zufälligem Port und einmaligem Schlüssel in der Adresse, öffnet den Browser (sonst nennt er die Adresse) und wartet. Nach dem Absenden gibt er die Antworten als JSON (`leno.ask.answers/1`) aus und beendet sich.
- `leno ask --check <datei>` prüft nur; fehlt einer Frage das „Warum“, ist der Fragebogen ungültig.
- Zeitgrenze (Standard 30 Minuten, änderbar); Abbruch im Browser oder per Strg+C ergibt einen eigenen Exit-Code und keine Antworten.
- Nur Go-Standardbibliothek; die Seite ist eine einzige eingebettete HTML-Datei ohne Netzzugriff.

### Wizard
Eine Frage je Schritt, Fortschrittsbalken, große Antwortkarten mit Empfehlung, zurück und weiter, Tastatur (Ziffern, Enter, Esc), am Ende eine Übersicht aller Antworten zum Prüfen und Ändern vor dem Absenden. Ein „?“ an jeder Frage öffnet den Kontext: Warum, Woher, Zusammenfassungen, Begriffe. Hell und dunkel nach Systemeinstellung, auch auf schmalen Fenstern bedienbar.

Nicht dazu gehören: Fragebögen speichern oder auswerten, mehrere Personen, Fragen ohne Agenten anlegen, Hosting außerhalb des eigenen Rechners.

## Akzeptanzkriterien
- AC-01: Der Skill `leno-guide` legt fest, wann ein Agent im Text, per Auswahl im Chat oder per Wizard fragt, und dass jede Frage ihren Kontext mitbringt; die Phasen-Skills verweisen darauf.
- AC-02: `leno ask --check` meldet einen Fragebogen ohne „Warum“ an einer Frage, mit unbekannter Art, doppelter Kennung oder einer Bedingung auf eine unbekannte Frage als ungültig, mit Fundstelle.
- AC-03: `leno ask` zeigt den Fragebogen als Wizard im Browser und gibt nach dem Absenden die Antworten im Vertrag `leno.ask.answers/1` aus.
- AC-04: An jeder Frage öffnet „?“ den Kontext mit Warum, Woher, Zusammenfassungen und Begriffen.
- AC-05: Vor dem Absenden zeigt der Wizard alle Antworten; jede lässt sich ändern.
- AC-06: Der Server hört nur auf `127.0.0.1`, nimmt nur Anfragen mit dem einmaligen Schlüssel an und endet nach dem Absenden, bei Abbruch oder nach der Zeitgrenze.
- AC-07: Schema und Antwort sind als Vertrag beschrieben; ein Beispiel-Fragebogen liegt bei.

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| Kein Browser zu öffnen (z. B. SSH, WSL ohne Öffner) | Adresse ausgeben; der Server wartet trotzdem |
| Browser-Tab wird geschlossen | Server wartet bis zur Zeitgrenze; erneutes Öffnen der Adresse setzt fort |
| Zweites Absenden | Abgelehnt; die ersten Antworten gelten |
| Pflichtfrage leer | Weiter ist gesperrt, mit Hinweis |
| Bedingte Frage, deren Bedingung nach Zurückgehen nicht mehr gilt | Antwort entfällt und erscheint nicht in der Ausgabe |
| Agent darf keinen Port öffnen (Sandbox) | Meldung mit Grund; der Agent fragt per Auswahl im Chat, aufgeteilt in Runden zu höchstens vier Fragen |

## Verweise und offene Fachfragen
- Intent: [I-0020](../intents/I-0020-interactive-questions.md); Entscheidung: [ADR-0009](../adr/ADR-0009-ask-schema.md).
- Offen: Name und Fähigkeiten des Frage-Werkzeugs in Codex an einer echten Sitzung prüfen; ob Codex in seiner Sandbox einen lokalen Port öffnen darf.
