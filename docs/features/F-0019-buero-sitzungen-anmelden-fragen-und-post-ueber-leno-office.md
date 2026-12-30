---
id: F-0019
---
# Feature: Büro: Sitzungen anmelden, fragen und Post über leno office

## Verhalten und Nutzen
Als Mensch mit mehreren laufenden Assistenten will ich, dass sie sich in meinem Büro anmelden, mich dort fragen und dort Post bekommen, damit ich nicht jeden Verlauf einzeln öffnen muss. Richtung: [Konzept](../../CONCEPT.md).

## Umfang und Grenzen
Dazu gehört die Seite des Assistenten: die Befehle `leno office` und das Plugin `leno-office` für Claude Code und Codex, lokal und in der Cloud. Ohne weitere Angabe gilt der öffentliche Dienst, sobald ein Schlüssel gesetzt ist.

Nicht dazu gehört: der Büro-Server und seine Website, das Beantworten von Berechtigungsfragen der Kommandozeile, Sitzungen starten.

## Akzeptanzkriterien
- AC-01: In einem eingeschalteten Projekt meldet sich eine Sitzung von selbst an und am Ende wieder ab; aus einem anderen Projekt geht nur die Bitte um Zuordnung mit einer nicht lesbaren Repo-Kennung hinaus.
- AC-02: Der Assistent kann die Projekte sehen, einem beitreten oder ein neues wünschen.
- AC-03: Von selbst gesendet werden nur die Art der Tätigkeit (arbeiten, lesen, dokumentieren, Aufgabe holen, auf den Menschen warten, fertig), beim Warten auf eine Erlaubnis im Terminal dieser Grund (ohne Befehle, Dateinamen oder Inhalte; erlauben lässt sich im Büro nichts) und Helfer nach AC-18.
- AC-04: Der Assistent kann mit Freitext, Auswahl, Mehrfachauswahl oder eigener Fläche fragen und die Antwort gleich oder später holen.
- AC-05: Der Assistent liest seine Post; jede Ausgabe nennt die Zahl wartender Nachrichten.
- AC-06: Eine arbeitende Sitzung erfährt von neuer Post ohne zu fragen; eine wartende Sitzung von Claude Code oder von Codex im Terminal wird geweckt, abschaltbar und begrenzt.
- AC-07: Ohne Einrichtung oder bei nicht erreichbarem Büro arbeitet der Assistent ohne Fehler, ohne Sperre und ohne spürbare Verzögerung weiter.
- AC-08: Ein Projekt kann nicht bestimmen, an welches Büro gemeldet wird, und der Schlüssel erscheint in keiner Ausgabe.
- AC-09: Der Assistent kann die für ihn geltenden Hausregeln lesen.
- AC-10: Der Assistent kann nach Projekt geordnet sehen, wer im Raum da ist, und ihm eine Nachricht hinlegen, auch in ein anderes Projekt.
- AC-11: Der Assistent kann seine zugeteilten Aufgaben sehen, die nächste übernehmen und als fertig melden.
- AC-12: Von einer wartenden Aufgabe erfährt die Sitzung wie von Post, ohne wiederholtes Wecken und mit dem Hinweis, dass sie keine Freigabe riskanter oder unumkehrbarer Schritte ist.
- AC-13: Der Assistent kann dem Menschen einen Brief schreiben und erfährt, wie er eine Nachricht des Menschen beantwortet; kennt das Büro keine Briefe, sagt der Befehl das.
- AC-14: Der Assistent kann einer Rückfrage oder Nachricht einen Link mitgeben, etwa zu einem Fragebogen bei ask.nonnast.dev; verwirft ihn ein älteres Büro, sagt der Befehl das.
- AC-15: Der Assistent findet andere nur über das Büro; die Hinweise sagen das, und ein unbekannter Empfängername wird mit den vorhandenen Namen beantwortet.
- AC-16: `leno office` und `--help` zeigen eine lesbare Hilfe und führen nichts aus.
- AC-17: Der Assistent kann Rückfrage und Brief alles zum Entscheiden mitgeben (Büro-Katalog), ohne Geheimnisse; zeigt das Büro es nicht oder nimmt das Projekt nur Kurzfassungen, sagt der Befehl das.
- AC-18: Das Büro erfährt, welche Helfer neben einer Sitzung laufen (Unter-Assistenten, Abläufe und Befehle im Hintergrund, soweit der Assistent sie nennt), nur mit Beginn, Ende, Art und anonymer Kennung, nie Auftrag, Namen, Befehle oder Inhalte.

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| Der Mensch hat ein neues Projekt oder Repo noch nicht bestätigt | Es wird keine Tätigkeit gemeldet; der Befehl sagt, dass die Bestätigung fehlt. |
| Niemand antwortet | Der Assistent bricht nach der Zeitgrenze ab, sagt das und kann die Antwort später holen. |
| Eine Erlaubnis-Abfrage ist offen, während Helfer arbeiten | Der Grund „Erlaubnis“ bleibt im Büro stehen, bis das erlaubte Werkzeug fertig ist, der fragende Helfer endet oder ein neuer Auftrag kommt. |
| Umgebung ohne Hooks | Der Assistent meldet sich selbst per Befehl an. |
| Der Empfänger einer Nachricht ist nicht (mehr) da | Der Absender erfährt das; er bleibt selbst angemeldet. |
| Das Büro kennt einen Befehl noch nicht | Der Befehl sagt das verständlich; die Hooks bleiben still. |

## Verweise und offene Fachfragen
[ADR-0011](../adr/ADR-0011-office-client.md), Intent [I-0043](../intents/I-0043-leno-office-und-plugin-leno-office.md), Bedienung im Skill [leno-office](../../leno-office/skills/leno-office/SKILL.md).
