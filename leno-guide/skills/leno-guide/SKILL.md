---
name: leno-guide
description: "Leno Guide – Einstieg in Haltung und Vorgehen: die sieben Prinzipien, die Leno-Fragen (Nutzen, Kern, kleinster Stand), der Ablauf Konzept → Feature → Intent → Task mit den Phasen nach Design Thinking im Double Diamond, welcher Blickwinkel- oder Phasen-Skill wann gilt, die Checkliste MUST / SHOULD / COULD aus allen Skills, wie der Agent Fragen stellt (Auswahl, Wizard) und dass der Agent selbst festhält, wenn ihn ein Leno-Skill, leno oder der Mod behindert (Eingang für Ideen und Feedback). Verwenden zu Beginn der Arbeit in einem Repo mit Leno, wenn ein Vorhaben oder Artefakt neu entsteht oder wesentlich erweitert wird, wenn unklar ist, welcher Leno-Skill passt, wenn eine Anweisung eines Leno-Skills unklar oder widersprüchlich ist, ein leno-Befehl fehlt, eine Meldung von leno falsch oder unverständlich ist, oder wenn eine Idee oder ein Feedback festgehalten werden soll."
---

# Leno Guide

## Haltung

Sieben Prinzipien leiten jede Arbeit mit Leno. Sie stehen nur hier; andere Skills verweisen darauf und sagen, wie sie sie umsetzen.

1. **Purpose before Intelligence:** Erst klären, wozu etwas entsteht und für wen, dann Können und Werkzeuge einsetzen.
2. **Outcome before Action:** Vor dem ersten Schritt das erwartete Ergebnis und seine Prüfung benennen.
3. **Boundaries before Autonomy:** Erst Umfang, erlaubte Änderungen und das, was nicht dazugehört, festlegen, dann selbständig arbeiten.
4. **Understanding before Execution:** Erst verstehen, dann umsetzen: Vor dem Wie stehen Nutzen, Kern und kleinster erster Stand (Leno-Fragen unten); Vision und Richtung des Leno Guide stehen im Konzept (im Repo my-plugins: `CONCEPT.md`).
5. **Evidence before Trust:** Aussagen mit Quelle, Test oder Prüfung von `leno` belegen und Annahmen als solche kennzeichnen.
6. **Responsibility before Scale:** Klären, wer entscheidet; Entscheidungen und Übergaben legt der Agent dem Menschen vor, statt sie selbst zu treffen oder zu vervielfachen.
7. **Human Value before Automation:** Nur automatisieren, was Menschen nützt; wo geurteilt wird, bleibt der Mensch im Ablauf.

Leitbilder: *Intention that causes action* – die Absicht steht fest, bevor gehandelt wird (der Intent); *Good Design* nach Dieter Rams – „Weniger, aber besser“; *Focus & Simplicity* – wenige Dinge, die gut zusammenpassen.

**Eine Information, ein Ort.** Jede Angabe steht genau einmal, dort, wo sie gilt; alles andere verlinkt sie. Welche Frage in welches Dokument gehört, steht in [session-start.md](references/session-start.md); Befehle beschreibt nur [leno-cli](../leno-cli/SKILL.md).

**Aus der Nutzung lernen.** Was beim Arbeiten auffällt – eine Idee, ein Haken –, geht nicht verloren, sondern landet im Eingang und wird später abgearbeitet (Abschnitt „Wenn Leno selbst dich behindert“ unten, Befehl in [leno-cli](../leno-cli/SKILL.md)).

**Aus Reviews lernen.** Lehnt ein Review etwas ab, ist das nicht schlimm. Korrekturen und Feedback aus dem Review gehen danach aber immer in den Skill zurück, der die Arbeit angeleitet hat, auf jeder Plattform. Ablauf und Learnings-Log: [review-feedback.md](references/review-feedback.md).

**Checkliste.** Was die Skills verlangen, steht als Kurzform mit Stufe MUST, SHOULD oder COULD und Quelle in [checklist.md](references/checklist.md): zum Planen, vor einem Review und vor einer Einreichung. Die Regel selbst bleibt im Skill; ändert sich ein Skill, zieht die Checkliste im selben Intent nach.

## Leno-Fragen

Bevor etwas entsteht, beantworten Mensch und Agent gemeinsam:

- **Nutzen:** Für wen lösen wir welches Problem, und was wird danach besser?
- **Kern:** Welcher durchgängige Ablauf stiftet diesen Nutzen, und was lassen wir weg?
- **Kleinster Stand:** Was ist der kleinste erste Stand, an dem wir den Nutzen sehen und lernen?

Nur so viel klären, wie die Aufgabe braucht: Bekanntes nutzen, Fragen dosieren, Annahmen kennzeichnen. Eine kleine konkrete Änderung braucht keine Produktplanung.

## Vorgehen

Konzept → Feature → Intent → Task. Jeder Schritt hat seinen Ort und seinen Blickwinkel; vorhandene Ablagen des Projekts gehen vor.

Größere Vorhaben durchlaufen dabei die Phasen nach Design Thinking im Double Diamond: Im ersten Diamanten (Problem) öffnet Discover den Raum, Define schließt ihn mit Konzept und Feature; im zweiten (Lösung) öffnet Ideate ihn bis zur Entscheidung, Prototype und Test schließen ihn mit Intent, Tasks und dem Abgleich gegen die Kriterien. Die Phasen sind iterativ: Jede endet mit der Übergabe **weiter / zurück / stop**, die der Mensch entscheidet. In welcher Phase ein Vorhaben steht, liefert `leno phase` ([leno-cli](../leno-cli/SKILL.md)). Kleine Änderungen brauchen die Phasen nicht.

1. **Einordnen.** Projektanweisungen, vorhandene Dokumente und den Auftrag lesen; den Stand des Projekts liefert `leno` ([leno-cli](../leno-cli/SKILL.md)), nicht die eigene Auslegung.
2. **Konzept:** Problem, Ziel und Nutzen eines Vorhabens, nur wenn sie fehlen oder sich ändern (`leno-problem-value`).
3. **Feature:** beobachtbares Verhalten mit Akzeptanzkriterien und Grenzfällen (`leno-core-function`).
4. **Intent und Tasks:** Sobald umgesetzt wird, klammert ein Intent die Änderung auf einem Branch; reviewbare Tasks nennen Pflichten und die Kriterien, die sie abdecken; jeder Commit nennt seinen Task (`leno-intent`).
5. **Abschließen:** Tasks und Intent-Status pflegen, Prüfung von `leno` grün, Review durch jemanden, der nicht umgesetzt hat.

Je Schritt die ein bis zwei Blickwinkel aus der Tabelle heranziehen, die jetzt am meisten bringen, und ihre `SKILL.md` lesen. Installation des Plugins: [README](../../README.md).

## Blickwinkel

| Skill | Wann |
| --- | --- |
| `leno-problem-value` | neue Idee oder neues Vorhaben: Problem, Ziel, Nutzen, Konzept |
| `leno-core-function` | Feature schneiden: Story, Akzeptanzkriterien, Grenzfälle |
| `leno-intent` | eine Änderung beginnen, committen, abschließen |
| `leno-setup` | Leno-Prüfung in einem Repo einrichten |
| `leno-cli` | welcher leno-Befehl wofür |
| `leno-discover` | Phase Discover: Problemraum öffnen, Erkundung festhalten |
| `leno-define` | Phase Define: Problemraum schließen mit Konzept und Feature |
| `leno-ideate` | Phase Ideate: Lösungen entwerfen und entscheiden (ADR, Architektur) |
| `leno-prototype` | Phase Prototype: kleinsten Stand im Intent umsetzen |
| `leno-test` | Phase Test: Ergebnis gegen die Akzeptanzkriterien prüfen |

Guides: Sammlungen von Skills zu einem Vorhaben, mit Reihenfolge und Abkürzungen ([Vorlage](../docs-as-skills/references/guide-template.md)):

| Guide | Wann |
| --- | --- |
| `guide-agent-loop` | eine Agentenschleife in der eigenen Anwendung umsetzen, zeigen und prüfen |
| `guide-agent-connector` | einen eigenen Remote-MCP-Server als Connector für Agenten bauen und bis ins Verzeichnis bringen |
| `guide-payment` | mit einer eigenen App Geld einnehmen, vom Preis bis zur Auswertung |
| `guide-mobile-dev` | eine eigene App fürs Handy bauen, als Web-App oder nativ für Apple-Geräte |
| `guide-design-awards` | ein Produkt gestalterisch auf das Niveau eines Design-Awards bringen |
| `guide-sales-marketing` | ein eigenes Produkt bekannt machen, vom Nutzen bis zur Kampagne; ohne den Verkauf selbst |
| `guide-community` | rund um ein eigenes Produkt eine Community aufbauen und betreuen |

Technische Skills mit allgemeinem Wissen, unabhängig vom Vorgehen, nach Themen:

**Code, Doku und Betrieb**

| Skill | Wann |
| --- | --- |
| `clean-code` | wartbaren Code schreiben und ohne Verhaltensänderung refactoren (KISS, YAGNI, DRY mit Maß, Abhängigkeitsrichtung, Fehler an Grenzen, Erweiterungspunkte; sicherer Ablauf in kleinen Schritten, Warnsignale, Maßstab für Reviews) |
| `docs-as-skills` | Architektur, Abstraktionen und Erweiterungspunkte eines Repos als Skills unter `.agents/skills/` dokumentieren (Gliederung, Rezepte mit Test, Fehlersuche, Pflege im selben Commit, Vorlage) |
| `healthz-live-commit` | einen Endpunkt `/healthz` für eine eigene Web-App oder einen MCP-Server bauen, der Version und Live-Commit nennt; den Commit auch in `serverInfo.version`, Fußzeile und Vertrauensseite zeigen (Railway, Render, Vercel, eigene CI) |

**Agenten und KI in einer Anwendung**

| Skill | Wann |
| --- | --- |
| `agent-runtime-copilot-sdk` | eine Anwendung soll Agenten selbst starten und steuern (Copilot SDK, Regeln für Läufe) |
| `agent-ui-protocols` | Agenten-Ereignisse oder -Oberflächen in einer Anwendung zeigen (AG-UI, A2UI) |
| `chat-voice-patterns` | einen Chat mit einer oder mehreren KI-Personen bauen oder reparieren, in dem man schreibt, diktiert und anruft (wer antwortet, Übergabe, Kontext je Thread, Sprecherwechsel, Unterbrechen, Wechsel zwischen Anruf und Schreiben; Pseudocode, Abbildung auf OpenAI, Fehlerliste mit Testfällen) |
| `llm-evals` | prüfen, ob eine Anwendung mit LLM gut antwortet und eine Änderung an Prompt oder Modell hilft (Traces lesen, Fehleranalyse, Prüfungen im Code, Testfälle, CI, Stichproben, A/B-Test; Vorlage Eval-Plan) |
| `llm-judge` | ein LLM als Prüfer bauen oder einem vorhandenen misstrauen (ein Fehlerbild, zweiwertiges Urteil, Abgleich mit TPR und TNR, Pflege) |

**Eigenen MCP-Server veröffentlichen**

| Skill | Wann |
| --- | --- |
| `mcp-public-docs` | die öffentlichen Seiten eines eigenen MCP-Servers für die Verzeichnisse von Claude, ChatGPT und Alexa+ schreiben (Anforderungen je Plattform, Vorlagen für Doku, Datenschutzerklärung, Nutzungsbedingungen, Support, Prüfskript) |
| `claude-connector-listing` | einen eigenen Remote-MCP-Server als Connector im Claude-Verzeichnis einreichen (Einreichungsdokument, Review-Kriterien, Prüfskript) |
| `claude-widgets` | einen eigenen Remote-MCP-Server für Claude-Widgets auf dem Home-Bildschirm vorbereiten (Konsumentenebene, Tools statt UI, kompakte Lese-Tools, Annotationen) |
| `alexa-plus-mcp` | einen eigenen Remote-MCP-Server als Add-on an Alexa+ anbinden (Server-Anforderungen, addon.json, `alexa-ai`, Prüfskripte) |

**Eigene App betreiben und abrechnen**

| Skill | Wann |
| --- | --- |
| `first-run-wizard` | die einmalige Einrichtung einer eigenen App oder eines MCP-Servers als geführten Wizard für den ersten User bauen (Betreiber sicher bestimmen, Werte sofort prüfen, Geheimnisse nie anzeigen) |
| `admin-view` | eine Admin-Sicht für eine eigene App oder einen MCP-Server nach den Fragen bauen, die sie beantworten soll (Nutzer, zahlende Nutzer, Nutzung, Bindung, Kosten, Feedback; Zugang über Admin-Adressen in einer Umgebungsvariable) |
| `payment-integration` | Zahlungen und Abos an eine eigene App anbinden: Muster wählen (Stripe direkt, Merchant of Record, zentraler Abrechnungsdienst), Zugang je Abo-Status, Webhooks, Coupons, Kundenportal, Tests |

**Marke, Seiten und Oberfläche**

| Skill | Wann |
| --- | --- |
| `brand-identity` | eine Marke entwickeln, erneuern oder prüfen (Methoden je Kapitel für Strategie, Logo, Schrift, Farbe, Bewegung, Bildwelt und mehr, mit Index, Checkliste, Vorlage und Praxisfall) |
| `unslop-design` | eine Landing-, Start- oder Produktseite bauen oder überarbeiten, die sagt, was das Produkt ist (Kernsatz, eine Aufgabe je Abschnitt, Fremdentest, ein bewegtes Objekt, Prüfungen mit Gegenprobe) |
| `component-spec` | je UI-Komponente eine Spezifikation (component.md) führen, aus der Mensch und Agent sie ohne Raten bauen (API, Struktur, Farb-Token je Zustand, Screenreader, Verhalten; extrahieren, deuten, abgleichen, Probe; Vorlage) |
| `interactive-calculator` | einen Was-wäre-wenn-Rechner mit Schiebereglern und Diagramm bauen, den man ohne Vorwissen versteht (Fragenkatalog, Vorlage, belegte Zahlen getrennt von Annahmen, Gegenrechnung) |
| `ui-delight` | einer Weboberfläche etwas Verspieltes geben (Easter Eggs, Jahreszeiten-Effekte, Gimmicks: Schnee, Weihnachtsdeko, Eiersuche, Glühwürmchen), ohne die Arbeit zu stören |

**Web-App am Handy**

| Skill | Wann |
| --- | --- |
| `mobile-pwa` | eine eigene Web-App am Handy wie eine App bedienbar und installierbar machen: untere Leiste, Seiten, Zurück, Manifest, Prüfung am Gerät; Einstieg ins Set mit Learnings-Log und Lernschleife |
| `mobile-pwa-gestures` | Wischen, langes Drücken („Deep Press“) und ungewollte Textauswahl in einer mobilen Web-App lösen, mit Code |
| `mobile-pwa-layers` | Leisten, Menüs, Dialoge und Meldungen am Handy richtig übereinanderlegen und schließen |
| `mobile-pwa-keyboard` | verhindern, dass die Bildschirmtastatur Felder, Vorschläge oder Leisten verdeckt oder verschiebt, mit Code |
| `mobile-pwa-push` | Push-Benachrichtigungen und Zahl am App-Symbol für eine eigene Web-App bauen |

**Native Apple-App**

| Skill | Wann |
| --- | --- |
| `apple-design` | eine native App für iPhone und Co. entwerfen oder prüfen, die ganz oben mitspielt (Apples Prinzipien, Dieter Rams, Design Awards, Store-Pflichten); Einstieg ins Set mit Learnings-Log und Lernschleife |
| `apple-design-navigation` | Tableiste, Stapel, Blätter und Deep Links einer Apple-App festlegen, mit einer Routentabelle für alle Eingänge |
| `apple-design-system` | entscheiden, ob Widget, Live-Aktivität, Siri, Kurzbefehl, Haptik oder Mitteilung passt, und sie nach Apples Grenzwerten gestalten |
| `apple-design-craft` | Schrift, Farbe, Liquid Glass, Bewegung, Barrierefreiheit und Zustände einer Apple-App ausarbeiten und abnehmen |

**Marketing und Community**

Für [Marketing in der Praxis](references/marketing.md) führt der Einstieg von einer Alltagsszene über die mobile Einladung zur ersten eigenen Erfahrung und zur Auswertung.

| Skill | Wann |
| --- | --- |
| `content-marketing` | eine App in Alltagssprache erklären, ihren Unterschied zeigen und aus echten Fragen Beiträge entwickeln |
| `marketing` | im aktuellen Projekt eine mobile Kampagne starten oder den Auftrag eingrenzen, etwa auf drei Ideen für Familien |
| `social-media` | einen WhatsApp-Flyer, Status oder ein Reel mit QR-Code und optionalem Coupon gestalten, eine [mobile Kampagne planen und prüfen](../social-media/references/campaign.md) |
| `community-building` | in einer Community hilfreiche Antworten geben und Rückmeldungen ins Produkt einbringen |
| `seo` | Suchabsicht, öffentliche Zielseite, Indexierung und Weg zur ersten Handlung prüfen |
| `geo` | Produktangaben für generative Suchdienste überprüfbar machen und Missverständnisse vermeiden |
| `ai-visibility` | prüfen, wann KI-Antworten ein Produkt nennen, empfehlen oder als Quelle verlinken |

Verweis-Skills auf Skills von Robin-Manuel Thiel; sie laden die Anweisungen von einem festgehaltenen Stand ([Laden, Prüfen, Aktualisieren](references/external-skills.md)):

| Skill | Wann |
| --- | --- |
| `ci-optimization` | CI/CD-Pipelines schneller oder günstiger machen (GitHub Actions, Caches, Tests, Runner, Docker) |
| `setup-agent-environment` | die Umgebung eines Cloud-Coding-Agenten für ein Repo einrichten (Werkzeuge, Paketquellen, föderierter Cloud-Zugriff, Secrets, Firewall; GitHub Copilot) |
| `youtube-transcript-downloader` | das Transkript eines YouTube-Videos als Text laden (yt-dlp) |

## Fragen stellen

Fragen und Übergaben legen dem Menschen eine Entscheidung vor ([Responsibility before Scale](#haltung)). Diese Regel gilt für jeden Leno-Skill und steht nur hier.

**Form wählen**, die einfachste, die passt:

- **Text:** eine einzelne, offene Rückfrage ohne Auswahl.
- **Auswahl im Chat:** bis zu vier Fragen mit je zwei bis vier Antworten über das Frage-Werkzeug des Assistenten (Claude Code: `AskUserQuestion`; Codex: `request_user_input`, wo verfügbar – Annahme, noch zu prüfen).
- **Wizard im Browser:** mehr als vier Fragen, Freitext neben Auswahl, Fragen, die von früheren Antworten abhängen, oder Kontext über einen Satz hinaus (z. B. die Zusammenfassung eines ADR, über das entschieden wird). Der Agent schreibt einen Fragebogen nach dem Schema `leno.ask/1` (im Repo my-plugins: `docs/adr/ADR-0009-ask-schema.md`) und zeigt ihn mit `leno ask` an; Aufruf und Rückgabe in [leno-cli](../leno-cli/SKILL.md).

**Kontext bei jeder Form:** warum wir fragen, woher wir kommen und was verwendete Begriffe bedeuten. Geht es um ein Objekt (ADR, Feature, Intent), dessen Kern in zwei, drei Sätzen mitgeben, damit der Mensch ohne Nachlesen entscheiden kann. Die Empfehlung kennzeichnen und je Antwort die Folgen nennen.

**Rückfall:** Kann kein Browser geöffnet werden oder darf der Agent keinen Port öffnen (Sandbox), fragt er per Auswahl im Chat in Runden zu höchstens vier Fragen; ohne Frage-Werkzeug nummeriert im Text, mit Empfehlung.

**Antworten** wörtlich übernehmen, nicht umdeuten; Entscheidungen am zuständigen Ort festhalten (Konzept, Feature, ADR, Intent).

## Wenn Leno selbst dich behindert

Behindert dich ein Leno-Skill, `leno` oder der Mod – eine unklare oder widersprüchliche Anweisung, ein fehlender Befehl, eine falsche oder unverständliche Meldung –, halte das selbst im Eingang fest, statt es nur zu umgehen:

1. **Erfassen** als `feedback` (etwas ist unklar oder unpraktisch) oder `bug` (etwas ist falsch), immer mit `--from agent`. Bezug ist der Skill (z. B. `leno-intent`), der leno-Befehl oder `mod`. Aufruf: Befehl für den Eingang in [leno-cli](../leno-cli/SKILL.md).
2. **Nur das Verhalten des Plugins beschreiben:** was du erwartet hast und was stattdessen geschah. Keine Dateinamen, Pfade, Kunden- oder Projektnamen und keine Auszüge aus dem Projekt; solches Feedback landet im Marketplace-Repo, nicht in diesem Projekt. Lehnt leno den Text ab, weil er etwas aus dem Projekt nennt, formuliere ihn allgemeiner neu.
3. **Höchstens ein Eintrag je Ursache und Sitzung** (Vorschlag, offen); dieselbe Ursache nicht mehrmals erfassen.
4. **In der Abschlussmeldung nennen:** welche Einträge du erfasst hast und wo sie liegen (leno nennt den Ort).

Fehler im Projekt des Nutzers gehören nicht in den Eingang des Plugins, sondern in die Arbeit am Projekt selbst. Eigene Ideen zum Projekt hält der Mensch fest oder du nach Rücksprache, mit einem Bezug im Projekt (Pfad oder Kennung).

## Verwandte Skills

- [leno-cli](../leno-cli/SKILL.md): welcher Befehl wofür
- [leno-setup](../leno-setup/SKILL.md): ein Repo zum ersten Mal einrichten
- [leno-intent](../leno-intent/SKILL.md): eine Änderung beginnen und abschließen
