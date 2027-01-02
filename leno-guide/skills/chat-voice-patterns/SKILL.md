---
name: chat-voice-patterns
description: Technischer Skill – Muster mit Pseudocode für einen Chat mit einer oder mehreren KI-Personen, in dem man schreibt, diktiert und anruft. Gruppenchat (wer antwortet, Übergabe, Kollegen fragen, Runde untereinander), Threads (getrennt, geteilt, Überblick, Etikett als Filter; sichtbar, als Herkunftsangabe oder unsichtbar), Diktat mit und ohne Live-Anzeige, Live-Gespräch mit und ohne Textanzeige, Sprecherwechsel, Unterbrechen, Wechsel zwischen Anruf und Schreiben; Abbildung auf OpenAI (Responses, Transkription, GPT-Live) und eine Fehlerliste mit Testfällen. Verwenden bei „Gruppenchat“, „mehrere Agenten in einem Chat“, „Chat mit Threads“, „Kontext je Thread“, „wer antwortet“, „Agent übergibt an Agent“, „Diktieren“, „Spracheingabe“, „Sprachchat“, „Anruf mit KI“, „GPT-Live“, „Realtime“, „Stimme wechseln“, „ins Wort fallen“, „nach dem Auflegen weiterschreiben“, oder wenn ein Chat beim Neuladen seinen Stand verliert.
---

# Chat und Sprache mit KI-Personen: Muster

## Wann

- Eine eigene App bekommt einen Chat, in dem eine oder mehrere KI-Personen antworten und mit Werkzeugen handeln.
- Zu einem Chat kommen Threads, Diktat oder Live-Gespräche dazu.
- Ein vorhandener Chat verliert Nachrichten, es antwortet der Falsche, oder nach einem Anruf weiß niemand mehr, worum es ging.

Nicht hier: wie ein einzelner Agentenlauf gesteuert und abgesichert wird ([agent-runtime-copilot-sdk](../agent-runtime-copilot-sdk/SKILL.md)), Ereignisprotokolle zur Oberfläche ([agent-ui-protocols](../agent-ui-protocols/SKILL.md)), Bedienung am Handy und Bildschirmtastatur ([mobile-pwa](../mobile-pwa/SKILL.md)), wie man die Güte der Antworten misst ([llm-evals](../llm-evals/SKILL.md)).

## Begriffe

Die Beispiele verwenden überall dieselbe Gruppe: **Ada** ist Gastgeberin und antwortet, wenn niemand sonst gemeint ist; **Ben** und **Cem** sind weitere KI-Personen. Alle nutzen dasselbe Modell und unterscheiden sich nur durch ihren Auftrag.

| Begriff | Bedeutung |
| --- | --- |
| Lauf | alles, was eine Nachricht des Menschen auslöst, bis sie beantwortet ist |
| Vorgang | etwas Laufendes mit eigenem Zustand und einer leitenden Person, z. B. zwei Gerichte gleichzeitig: „Suppe“ leitet Ben, „Brot“ leitet Cem |
| Thread | wo eine Nachricht gespeichert ist: allgemein oder bei einem Vorgang |
| Delegation | das Sprachmodell im Anruf gibt eine Aufgabe an die App ab |

## Grundsätze

1. **Der Server führt das Gespräch.** Der Browser stößt an und liest mit. Verlauf, Status und „wer ist dran“ stehen in der Datenbank, nie nur im Browser oder im Speicher eines Prozesses.
2. **Ein Weg für alle Eingaben.** Tippen, Diktat und Anruf enden im selben Lauf mit denselben Werkzeugen und Regeln. Die Stimme ist eine weitere Oberfläche, kein zweiter Agent.
3. **Für den Menschen gibt es jede Person nur einmal.** Ben ist im Chat, im Vorgang und am Telefon derselbe und weiß dasselbe.
4. **Anzeige und Kontext sind zwei Entscheidungen.** Was der Mensch sieht, sagt nichts darüber, was das Modell liest.
5. **Name, Bild, Stimme und Text einer Nachricht gehören immer zu derselben Person.**
6. **Auf jede Frage folgt eine Antwort**, auch nach Übergabe, Auflegen oder Fehler; und nichts wird zweimal ausgeführt.
7. **Im Zweifel allgemein und nachfragen**, nicht raten.

## Welches Muster

### Gruppenchat und Threads

| ID | Lage | Muster |
| --- | --- | --- |
| G1 | Chat soll Neuladen, Gerätewechsel und Abstürze überstehen | [Server führt den Lauf](references/group-chat.md#g1--der-server-führt-den-lauf) |
| G2 | mehrere Personen, eine Nachricht | [Wer antwortet](references/group-chat.md#g2--wer-antwortet) |
| G3 | eine Person antwortet und handelt | [Agenten-Schleife mit Grenzen](references/group-chat.md#g3--agenten-schleife-mit-grenzen) |
| G4 | jemand anderes passt besser | [Übergabe](references/group-chat.md#g4--übergabe) |
| G5 | jemand anderes weiß etwas, soll aber nicht übernehmen | [Kollegen fragen](references/group-chat.md#g5--kollegen-fragen-ohne-wechsel) |
| G6 | mehrere haben geantwortet und sollen aufeinander eingehen | [Runde untereinander](references/group-chat.md#g6--runde-untereinander) |
| G7 | mehrere Autoren in einem Modellverlauf | [Autoren kennzeichnen](references/group-chat.md#g7--autoren-im-modellverlauf) |
| G8 | der Mensch schreibt, während noch geantwortet wird | [Ergänzung oder neue Frage](references/group-chat.md#g8--neue-nachricht-während-der-antwort) |
| G9 | ein Ereignis ohne Frage, z. B. Timer abgelaufen | [Feste Systemzeile](references/group-chat.md#g9--feste-systemzeile) |
| T1 | mehrere Vorgänge, was weiß wer? | [Kontextmodell wählen](references/group-chat.md#t1--kontextmodell-wählen) |
| T2 | wohin gehört eine Nachricht? | [Zuordnen](references/group-chat.md#t2--nachricht-zuordnen) |
| T3 | Kontext klein halten, ohne Wichtiges zu verlieren | [Filter mit Budget](references/group-chat.md#t3--filter-mit-festem-budget) |
| T4 | Vorgang endet oder wird vergessen | [Abklingen und Schließen](references/group-chat.md#t4--notizen-abklingen-schließen) |
| T5 | Threads zeigen, andeuten oder verstecken | [Anzeige wählen](references/group-chat.md#t5--anzeige-wählen) |

### Sprache

| Der Mensch will … | sieht Text | Muster |
| --- | --- | --- |
| eine Nachricht einsprechen, günstig und einfach | erst am Ende | S1 [Diktat](references/voice.md#s1--diktat-ohne-live-anzeige) |
| beim Einsprechen mitlesen | sofort | S2 [Diktat mit Live-Anzeige](references/voice.md#s2--diktat-mit-live-anzeige) |
| sich unterhalten, Bildschirm in Sicht | sofort | S3 [Anruf mit Textanzeige](references/voice.md#s3--anruf-mit-delegation-an-den-chat) |
| sich unterhalten, ohne hinzusehen | nein, später nachlesbar | S4 [Anruf ohne Anzeige](references/voice.md#s4--anruf-ohne-anzeige) |

| ID | Lage im Anruf | Muster |
| --- | --- | --- |
| S5 | jemand anderes wird angesprochen | [Sprecherwechsel](references/voice.md#s5--sprecherwechsel-im-anruf) |
| S6 | der Mensch fällt ins Wort | [Unterbrechen](references/voice.md#s6--unterbrechen) |
| S7 | auflegen, dann schreiben | [Anruf → Schreiben](references/voice.md#s7--anruf--schreiben) |
| S8 | aus dem Chat anrufen | [Schreiben → Anruf](references/voice.md#s8--schreiben--anruf) |
| S9 | im Anruf tippen | [Tippen im Anruf](references/voice.md#s9--tippen-im-anruf) |
| S10 | kein Ton, anderes Mikrofon | [Mikrofon](references/voice.md#s10--mikrofon) |
| S11 | wann ein Anruf endet, was er kostet | [Ende und Grenzen](references/voice.md#s11--ende-und-grenzen) |

Wie die Muster auf die Schnittstellen von OpenAI abgebildet sind, mit Ereignisnamen und Grenzen: [openai.md](references/openai.md). Bei einem anderen Anbieter ändert sich vor allem diese Datei (nicht erprobt); S3, S5, S6 und S9 setzen voraus, dass er Aufgaben an die App abgibt und stille Mitgaben annimmt.

## Reihenfolge beim Bauen

Jeder Stand ist für sich nutzbar. Nicht mit der Stimme anfangen: Sie deckt jede Lücke im Chat auf.

1. **Ein Chat, der nichts vergisst:** G1, G3, G7, eine Person. Erst weiter, wenn Neuladen mitten in einer Antwort klappt.
2. **Mehrere Personen:** G2, G4, dann bei Bedarf G5, G6, G8.
3. **Vorgänge:** mit dem Menschen T1 und T5 entscheiden (in einem Repo mit Leno als ADR), dann T2 bis T4, G9.
4. **Diktat:** S1. S2 nur, wenn Mitlesen gewünscht ist; es kostet eine zweite Verbindung.
5. **Anruf mit einer Person:** S3 oder S4, dazu S10 und S11.
6. **Wechsel:** S5 bis S9. Vorher stehen die Testfälle aus der [Fehlerliste](references/failures.md).

## Prüfen

- **Je bekanntem Fehler ein Test**, vor dem Umbau: [Fehlerliste mit Testfällen](references/failures.md). Serverteil als normale Tests, Anruflogik als Browsertest mit nachgebildeter Gegenstelle.
- **Zufällige Gespräche:** Reihenfolge und Pausen der Ereignisse würfeln und prüfen, dass jedes gesagte Wort genau einmal gespeichert ist. Das fand Fehler, die ausgedachte Abläufe nicht zeigten.
- **Nachgestellt reicht nicht.** Ein Anruf bestand den nachgestellten Test und scheiterte danach in echt. Vor der Umstellung gehören ein echter Anruf mit dem echten Modell und ein echtes Telefon dazu; was davon fehlt, im Ergebnis nennen.
- **Prüfen, ob die neue Variante beim Testen wirklich an war.** Steht sie hinter einem Schalter, zeigt das Log je Lauf die Variante. Ein Schalter mit der Beschriftung „Test aus“ ließ offen, ob er den Zustand oder die Wirkung nennt, und das Lob galt dem alten Stand.
- **Ausfall:** Prozess während einer Antwort beenden, mit zwei Prozessen laufen lassen, Netz trennen und wieder senden.
- **Gesprächsdaten für die Fehlersuche ohne Inhalte:** Zahl der Ereignisse je Art, Verbindungszustand, Pegel, Bytes, keine Wörter.

## Warnsignale

- „Wer ist dran“ wird an mehr als einer Stelle entschieden.
- Der Anruf hat eigene Werkzeuge oder einen eigenen Verlauf.
- Eine Übergabe steht nur im Text der Antwort und hat keinen Aufruf ausgelöst.
- Ein abgebrochener Lauf startet von selbst neu, obwohl er schon gehandelt haben kann.
- Der Kontext wird allein wegen der Kosten getrennt, ohne sie gemessen zu haben (siehe [T1](references/group-chat.md#t1--kontextmodell-wählen)).
- Die Anzeige beim Zuhören sieht aus wie Laden.

## Offen und Grenzen

Stand 2027-01-01, aus einer Anwendung im Betrieb:

- Kontextmodell D (T1) ging mit nachgebildetem Modell geprüft in Betrieb. Ob Personen mit dem echten Modell zuverlässig fragen statt zu raten und Vorgänge nicht verwechseln, ist nicht gemessen.
- Sätze des Menschen wurden im Anruf einmal lückenhaft mitgeschrieben; die Ursache ist nicht bekannt ([F17](references/failures.md#offen)).
- Auf einem echten iPhone ist nur ein Teil geprüft; der Wechsel auf ein Bluetooth-Mikrofon nicht.
- S4, die Kontextmodelle B und C und alles, was als „nicht erprobt“ gekennzeichnet ist, ist abgeleitet, nicht gebaut.

## Verwandte Skills

- [agent-runtime-copilot-sdk](../agent-runtime-copilot-sdk/SKILL.md): Läufe der KI-Personen starten, abbrechen und begrenzen
- [agent-ui-protocols](../agent-ui-protocols/SKILL.md): Ereignisse und Oberflächen von Agenten übertragen
- [mobile-pwa](../mobile-pwa/SKILL.md): der Chat soll sich am Handy wie eine App bedienen
- [mobile-pwa-keyboard](../mobile-pwa-keyboard/SKILL.md): die Bildschirmtastatur verdeckt das Eingabefeld
- [llm-evals](../llm-evals/SKILL.md): messen, ob die Personen richtig antworten

## Quellen

Geprüft am 2027-01-01. Muster, Zahlen und Fehlerliste sind Erfahrungswissen aus einer Anwendung; Schwellen (Sekunden, Zeichen, Anzahl) sind deren Startwerte, keine Normen. Belegt sind die Aussagen zu OpenAI in [openai.md](references/openai.md), dort je Abschnitt mit Seite.
