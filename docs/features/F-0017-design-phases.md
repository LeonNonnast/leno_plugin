---
id: F-0017
---
# Feature: Design-Phasen als Prompts

## Verhalten und Nutzen
Als jemand, der mit Agenten ein Vorhaben von der Idee bis zum geprüften Stand bringt, rufe ich nach der Installation der Plugins in Claude Code wie in Codex eine Phase nach Design Thinking auf: `leno-discover`, `leno-define`, `leno-ideate`, `leno-prototype`, `leno-test`. Jeder Aufruf steckt den Rahmen, bevor der Agent handelt: wozu, welches Ergebnis, welche Grenzen, welche Belege, wer entscheidet. So wird vor dem Code mitgedacht, was sonst fehlt, und jedes Ergebnis landet an genau einem Ort. Eine Phase lässt sich jederzeit erneut aufrufen; das Vorhaben läuft in Schleifen statt geradeaus. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktion „Leiten“.

## Umfang und Grenzen

### Leitfaden: sieben Prinzipien
Jeder Phasen-Prompt ist nach diesen Prinzipien gebaut. Sie stehen einmal im Abschnitt „Haltung“ des Skills [leno-guide](../../leno-guide/skills/leno-guide/SKILL.md); die Phasen-Skills verweisen darauf und sagen nur, wie sie jedes Prinzip umsetzen.

1. **Purpose before Intelligence:** Erst das Wozu, dann das Können.
2. **Outcome before Action:** Erst das Ergebnis beschreiben, dann handeln.
3. **Boundaries before Autonomy:** Erst die Grenzen, dann die Freiheit.
4. **Understanding before Execution:** Erst verstehen, dann umsetzen (bisherige Haltung).
5. **Evidence before Trust:** Erst Belege, dann Vertrauen.
6. **Responsibility before Scale:** Erst klären, wer entscheidet, dann vervielfachen.
7. **Human Value before Automation:** Erst der Nutzen für Menschen, dann die Automatisierung.

Leitbilder: Intention that causes action – die Absicht des Menschen bzw. des Agenten steht vor der Handlung (Intent); Good Design nach Dieter Rams („Weniger, aber besser“) sowie Focus & Simplicity.

### Rahmen: Double Diamond, Schritte nach Design Thinking
Erster Diamant (Problem): Discover öffnet, Define schließt. Zweiter Diamant (Lösung): Ideate öffnet, Prototype und Test schließen. Die Phasen ordnen sich in das bestehende Vorgehen Konzept → Feature → Intent → Task ein, sie ersetzen es nicht.

### Je Phase ein Skill
Jede Phase ist ein Skill im Plugin `leno-guide` (`leno-guide/skills/leno-<phase>/`), aufrufbar in Claude Code und Codex; keine Claude-spezifischen Befehle. Jeder Phasen-Skill nennt:

- **Methoden** als Verweise auf `references/` des Skills oder auf bestehende Blickwinkel-Skills, die er heranzieht statt sie zu wiederholen,
- **Determinismen:** die `leno`-Befehle bzw. Skripte, die Stand und Ergebnis prüfen,
- **Ergebnis:** die Dateien, die er anlegt oder ändert,
- **Wiedereinstieg:** wie er auf einem bestehenden Ergebnis weiterarbeitet,
- und endet mit der Übergabe **weiter / zurück zu Phase X / stop**, die der Mensch entscheidet.

| Phase | Methoden | Determinismen | Ergebnis |
| --- | --- | --- | --- |
| Discover | Brainstorming, Start with Why, How might we, 5 Whys, Stakeholder-Map, Referenzen und Prior Art | `leno objects`, `leno new discovery`, `leno validate`, `leno note add` | Erkundung unter `docs/discovery/`, Rohideen im Eingang |
| Define | [leno-problem-value](../../leno-guide/skills/leno-problem-value/SKILL.md), [leno-core-function](../../leno-guide/skills/leno-core-function/SKILL.md), Working Backwards (Pressemitteilung/FAQ), Focus & Simplicity | `leno new concept`, `leno new feature`, `leno validate` | `CONCEPT.md`, Feature mit Akzeptanzkriterien |
| Ideate | Crazy 8s, morphologischer Kasten, Entscheidungsmatrix, Rams' zehn Prinzipien als Prüfliste | `leno objects --type component`, `leno new adr`, `leno adr accept`, `leno validate` | ADR, `ARCHITECTURE.md` |
| Prototype | [leno-intent](../../leno-guide/skills/leno-intent/SKILL.md), Walking Skeleton, Wizard of Oz bzw. Fake Door | `leno intent new --feature`, `leno intent current`, Commit-Prüfung, Sperre ohne Intent | Intent mit Tasks, Branch, Prototyp |
| Test | Abgleich gegen Akzeptanzkriterien, Nutzertest, Feedback Capture Grid | Tests des Repos, `leno validate`, `leno check range` | Ergebnis je Kriterium im Intent, Erkenntnisse im Eingang |

### Objekttyp Erkundung (`discovery`)
Neuer Objekttyp nach [object-model](F-0007-object-model.md) für das, was Discover findet und noch kein Konzept ist: Frage (Wozu?), Beobachtungen, Referenzen mit Quelle, Annahmen (als solche gekennzeichnet), offene Fragen.

- **Erkennen:** Dateien unter `docs/discovery/` (anderer Ort: `discovery_dir` in `leno.yaml`), mit Kennung wie die Features (Vorschlag, offen: `D-0001`).
- **Prüfen:** Schema der Abschnitte; eine Referenz ohne Quelle und eine Aussage ohne Quelle, die nicht als Annahme gekennzeichnet ist, ergeben eine Meldung (Vorschlag, offen).
- **Beziehungen:** Konzept bzw. Feature verweisen auf die Erkundung, auf der sie beruhen.
- **Erzeugen:** `leno new discovery`.

### Objekttyp Architektur (`architecture`)
`ARCHITECTURE.md` hält nur, was sich nicht ableiten lässt: **Leitideen** und **Qualitätsziele**, dazu Verweise auf die ADRs. Komponenten und ihre Beziehungen leitet `leno` ab ([architecture-view](F-0001-architecture-view.md)); sie stehen nicht in der Datei.

- **Erkennen:** `ARCHITECTURE.md` im Stamm oder neben dem `CONCEPT.md` einer Komponente.
- **Prüfen:** nur die Abschnitte „Leitideen“ und „Qualitätsziele“ (Vorschlag, offen); ein Abschnitt, der Komponenten aufzählt, ergibt eine Meldung.
- **Erzeugen:** `leno new architecture`.

### Phase eines Vorhabens ableiten
`leno phase [kennung]` (Name Vorschlag, offen) leitet ab, in welcher Phase ein Vorhaben steht, ohne sie zu speichern: Erkundung ohne Konzept bzw. Feature → Define; Feature ohne Akzeptanzkriterien → Define; Feature ohne ADR und ohne Intent → Ideate; offener Intent → Prototype; Kriterien ohne abdeckenden Task oder ohne Ergebnis → Test. Jeder Phasen-Skill beginnt damit.

### Abläufe im Mod
Je Phase ein Standard-Ablauf in `leno-guide/workflows/` nach [workflow-builder](F-0015-workflow-builder.md), dessen Text nur den Skill der Phase nennt und das Vorhaben (Kennung) einsetzt. Der bestehende Ablauf „Idee → Konzept, Feature oder Intent“ geht darin auf oder verweist auf `leno-discover` (Vorschlag, offen).

Nicht dazu gehören: die Phasen automatisch nacheinander ausführen, Phasenstand speichern, Methoden ausführlich lehren (Verweise genügen), eigene Befehle nur für Claude Code.

## Akzeptanzkriterien
- AC-01: Nach der Installation von `leno-guide` sind `leno-discover`, `leno-define`, `leno-ideate`, `leno-prototype` und `leno-test` in Claude Code und in Codex aufrufbar.
- AC-02: Die sieben Prinzipien stehen genau einmal, im Skill `leno-guide`; jeder Phasen-Skill nennt je Prinzip, wie er es umsetzt, ohne den Text der Prinzipien zu kopieren.
- AC-03: Jeder Phasen-Skill nennt Methoden, Determinismen, Ergebnis und Wiedereinstieg und endet mit der Übergabe weiter / zurück / stop.
- AC-04: Ein Phasen-Skill, der mit der Kennung eines bestehenden Ergebnisses aufgerufen wird, ergänzt dieses, statt ein neues anzulegen.
- AC-05: `leno new discovery` legt eine Erkundung an; `leno objects` und `leno validate` erkennen und prüfen sie.
- AC-06: `leno new architecture` legt eine `ARCHITECTURE.md` mit Leitideen und Qualitätszielen an; `leno validate` meldet einen Abschnitt, der Komponenten aufzählt.
- AC-07: `leno phase <kennung>` nennt die Phase eines Vorhabens und den Grund, abgeleitet aus den vorhandenen Objekten.
- AC-08: Discover, Define und Ideate ändern nur Planungsdateien; Prototype setzt einen aktiven Intent voraus.
- AC-09: Je Phase gibt es einen Standard-Ablauf, den `leno workflows` listet.

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| Phase wird ohne Kennung aufgerufen | Der Skill zeigt mit `leno objects` passende Vorhaben und fragt, ob er ein bestehendes fortsetzt oder neu anlegt |
| Test findet ein nicht erfülltes Kriterium | Übergabe nennt die Phase, mit der es weitergeht (Prototype, Ideate oder Define); nichts wird nachgebessert |
| Ideate findet keine Option, die die Kriterien erfüllt | Zurück zu Define mit Begründung |
| Ein Repo hat schon eine `ARCHITECTURE.md` mit Komponentenliste | `leno validate` meldet die Abschnitte; der Skill schlägt vor, sie durch die abgeleitete Architektur zu ersetzen |
| Prototype ohne Feature (kleine Änderung) | Intent ohne Feature wie bisher; die Phasen sind ein Angebot, kein Zwang |
| Repo ohne `docs/discovery/` | `leno new discovery` legt den Ordner an |

## Verweise und offene Fachfragen
- Intent: [I-0019](../intents/I-0019-design-phases.md).
- Offen: Kennungen der Erkundung (`D-0001`?), Name des Befehls `leno phase`, ob der Ablauf „Idee“ entfällt; Objekttypen mit dem Skill [add-object-type](../../.agents/skills/add-object-type/SKILL.md) anlegen, Entscheidungen dazu als ADR.
- Zu prüfen: ob [work-progress](F-0009-work-progress.md) die Abdeckung der Kriterien durch Tasks schon zeigt, sodass `leno phase` darauf aufbaut.
