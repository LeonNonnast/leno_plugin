---
id: F-0007
---
# Feature: Objektmodell und Befehle der CLI

## Verhalten und Nutzen
Als jemand, der mit KI-Agenten arbeitet, will ich, dass `leno` die Objekte eines Repos – Konzepte, Features, Entscheidungen, Intents – nach festen Regeln erkennt, ausliest, prüft und anlegt und mit ihren Beziehungen in einer festen Form liefert. So zeigen Mod, Agenten und Mensch dasselbe Bild, und neue Objekttypen kommen nach einem Muster dazu, ohne Umbau. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktionen „Verstehen“, „Prüfen“ und „Zeigen“; Rolle der CLI: [cli/CONCEPT.md](../../cli/CONCEPT.md).

Dieses Feature ersetzt die Vorschau-Daten aus [smr/contract](../../smr/contract/README.md) durch die echte Ausgabe von `leno`.

## Umfang und Grenzen

### Adapter je Objekttyp
Jeder Objekttyp ist ein Adapter mit vier Funktionen in der CLI und einer im Client:

- **Erkennen:** Regeln, woran ein Objekt dieses Typs erkannt wird; Muster nach [ADR-0003](../adr/ADR-0003-concept-detection.md): Typangabe im Kopf, dann `leno.yaml`, dann Konvention. Was sich aus Syntax oder Ablage ergibt, braucht keinen Kopf.
- **Auslesen:** strukturiertes Ergebnis je Objekt. Schema sind die `##`-Überschriften der jeweiligen Vorlage; was dort steht, wird nicht noch einmal erfasst.
- **Prüfen:** Regeln mit Meldungen, jeweils mit Datei und, wo vorhanden, Zeile.
- **Erzeugen:** `leno new <typ>` aus der Vorlage des Typs ([ADR-0005](../adr/ADR-0005-templates-in-cli.md)); nie über eine zweite Vorlage.
- **Darstellen (Client):** Der Mod zeigt die ausgelesenen Objekte nach den Leitplanken Kennzahlen zuerst, Details auf Klick; ein Klick führt im Chat weiter.

Eine Registry kennt alle Adapter. Ein Scan des Repos baut daraus einen Index mit den Beziehungen zwischen Objekten:

- Feature ↔ Intent über `feature:` im Intent,
- Task → Akzeptanzkriterium über `covers:` im Task ([intent-workflow](F-0005-intent-workflow.md), AC-02, AC-03, AC-05),
- Verweise auf ADRs aus Links in Features, Intents und ADRs,
- Feature → Konzept über den Link auf eine Konzeptdatei.

Wie ein neuer Typ hinzukommt, regelt der Repo-Skill [add-object-type](../../.agents/skills/add-object-type/SKILL.md).

### Befehle
- `leno objects [--type <typ>] [--json]`: alle Objekte samt Beziehungen und Prüfmeldungen.
- `leno validate [pfad]`: Prüfmeldungen für das Repo oder eine Datei, je Zeile `Datei:Zeile: Meldung`.
- `leno new <typ> --title "…"`: legt ein Objekt aus der Vorlage an und gibt den Pfad aus.

Wann welcher Befehl passt und warum seine Antwort deterministisch ist, steht an genau einem Ort: im neuen Leno-Skill `leno-cli`. Andere Skills verweisen nur darauf und nennen keine Befehle selbst.

### Datenvertrag
Die Ausgabe mit `--json` folgt dem Vertrag `leno.objects/1` mit Versionsfeld. Er ersetzt den Entwurf `leno-objects/0` in [smr/contract](../../smr/contract/README.md); die Felder beschreibt der Vertrag, nicht dieses Feature. Golden-Tests halten die Ausgabe für feste Beispiel-Repos fest (AC-04).

### Objekttyp Feature (`feature`) – erster vollständiger Typ
- **Erkennen:** Typangabe im Kopf, dann `features_dir` aus `leno.yaml`, dann Ablage `docs/features/*.md`.
- **Auslesen:** Schema ist die Vorlage [feature/template.md](../../cli/internal/objects/feature/template.md). Dazu Ort, Titel, Story (erster Absatz von „Verhalten und Nutzen“), Verweis auf das Konzept, Akzeptanzkriterien mit Kennung (`AC-01`), Text und Kennzeichen „Vorschlag, offen“ sowie Grenzfälle mit Situation und erwartetem Verhalten, jeweils mit Fundstelle.
- **Prüfen:** „Verhalten und Nutzen“ oder „Akzeptanzkriterien“ fehlt; Akzeptanzkriterium ohne Kennung; Kennung doppelt; Abschnitt gehört nicht zum Schema.
- **Erzeugen:** `leno new feature --title "…" --slug <englischer-slug>`.
- **Darstellen:** Kennzahlen: Anzahl der Features, je Feature Akzeptanzkriterien und Prüfmeldungen. Liste: Titel, Story in einem Satz, Konzept. Detail: Story, Akzeptanzkriterien, Grenzfälle. Fortschritt kommt aus den Intents ([work-progress](F-0009-work-progress.md)), nicht aus Checkboxen im Feature.

### Weitere Typen
ADR und Intent werden so weit ausgelesen, wie Index und Darstellung sie brauchen: Ort, Titel, Status und Beziehungen. Das Konzept ist als vollständiger Typ in [overview-start](F-0008-overview-start.md) beschrieben, die Komponente in [architecture-view](F-0001-architecture-view.md); bis dahin fehlen diese Typen in der Ausgabe.

### Erzeugen
`leno new` legt jeden Typ an, für den es eine Vorlage gibt: Feature, Intent, Konzept und ADR ([ADR-0005](../adr/ADR-0005-templates-in-cli.md)). Die Vorlagen liegen beim Adapter ihres Typs; `create.py` und die Vorlagen der Skills sind entfernt.

Nicht dazu gehören: Todos und andere neue Typen, die Installation von `leno` ([installation](F-0004-installation.md)) und die VS-Code-Erweiterung. Sie bleibt in diesem und den darauf aufbauenden Features ([overview-start](F-0008-overview-start.md), [work-progress](F-0009-work-progress.md), [architecture-view](F-0001-architecture-view.md), [files-view](F-0003-files-view.md), [worktrees-view](F-0010-worktrees-view.md), [multi-repo](F-0006-multi-repo.md)) auf ihrem Stand; die neuen Ansichten entstehen nur im Mod.

## Akzeptanzkriterien
- AC-01: Kommt ein neuer Objekttyp hinzu, erscheinen seine Objekte in `leno objects`, seine Meldungen in `leno validate` und, falls er eine Vorlage hat, `leno new <typ>`; die Ausgabe für die bestehenden Typen bleibt dabei unverändert.
- AC-02: `leno objects --json` liefert alle Objekte des Repos mit Typ, Ort, Titel und Beziehungen (Feature ↔ Intent, Task → Akzeptanzkriterium, ADR-Verweise) im Vertrag `leno.objects/1` mit Versionsfeld.
- AC-03: `leno objects --type feature` liefert nur Objekte dieses Typs; ohne `--json` eine lesbare Liste.
- AC-04: Auf unveränderten Dateien liefert `leno objects --json` bei jedem Aufruf und auf jedem Rechner dieselbe Ausgabe, Zeichen für Zeichen.
- AC-05: `leno validate` meldet jeden Fehler als `Datei:Zeile: Meldung`; ohne Fehler endet es mit Exit-Code 0.
- AC-06: `leno new <typ> --title "…"` legt für Feature, Intent, Konzept und ADR eine Datei aus der Vorlage an und nennt ihren Pfad; eine vorhandene Datei wird nicht überschrieben.
- AC-07: Features werden mit Story, Konzept-Verweis, Akzeptanzkriterien und Grenzfällen ausgelesen.
- AC-08: ADRs und Intents erscheinen mit Ort, Titel, Status und ihren Beziehungen.
- AC-09: Im Normalfall muss für Erkennen und Auslesen keine Angabe zusätzlich gepflegt werden; ein Kopf ist nur bei Abweichungen nötig.
- AC-10: Der Mod liest die Objekte aus `leno objects --json` statt aus der Vorschau und zeigt je Typ eine Kennzahl – für Konzepte, Features und ADRs die Anzahl, für Intents die offene Arbeit (geplant, in Arbeit, in Prüfung) – und die Anzahl der Prüfmeldungen; ein Klick führt im Chat weiter.
- AC-11: Der Skill `leno-cli` beschreibt jeden Befehl mit Anlass und Grund; andere Skills nennen keine Befehle selbst, sondern verweisen darauf.
- AC-12 (Bestand aus [I-0002](../intents/I-0002-project-overview.md)): Die VS-Code-Ansicht öffnet beim Klick die Datei an der Stelle.

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| Kein Objekt eines Typs im Repo, auch wenn sein Ordner noch fehlt (frisch mit `leno setup` eingerichtet) | Leere Liste, Kennzahl 0, kein Fehler; ein in `leno.yaml` genannter, fehlender Ordner ist nur ein Hinweis |
| Unbekannter Abschnitt | Wird mit Name und Zeile ausgelesen und als „nicht im Schema“ gemeldet |
| Fehlender Pflichtabschnitt („Verhalten und Nutzen“, „Akzeptanzkriterien“) | Fehler mit Datei; andere fehlende Abschnitte werden nicht gemeldet |
| Leerer Abschnitt | Wird als leer gemeldet, nicht als fehlend |
| Listen und Tabellen in einem Abschnitt | Abschnitte erscheinen nur mit Name und Zeile, nicht mit Text. Akzeptanzkriterien kommen aus den Listenpunkten, Fortsetzungszeilen werden mit Leerzeichen angehängt; vom Zusatz in Klammern bleibt nur das Kennzeichen „Vorschlag, offen“. Grenzfälle kommen aus den Tabellenzeilen. Den vollständigen Text zeigt die Datei an der Fundstelle |
| Datei passt zu zwei Typen | Die Prüfung meldet den Widerspruch, die Datei wird keinem Typ stillschweigend zugeordnet |
| Datei oder Kopf nicht lesbar | Meldung mit Datei und, wo möglich, Zeile; die übrigen Objekte werden weiter ausgelesen |
| `leno.yaml` verweist auf eine fehlende Datei | Fehler mit dem Eintrag in `leno.yaml` |
| Intent nennt ein Feature oder Akzeptanzkriterium, das es nicht gibt | Prüfmeldung mit Datei und Zeile; der Bezug fehlt im Index |
| Client kennt eine neuere Vertragsversion nicht | Er zeigt einen Hinweis statt falscher Daten |
| `leno new` für einen Typ ohne Vorlage | Abbruch mit Meldung, keine Datei |
| Typ hat noch keinen Adapter (z. B. Konzept vor [I-0005](../intents/I-0005-overview-start.md)) | fehlt in der Ausgabe; der Mod zeigt dafür keine Kennzahl statt 0 |

## Verweise und offene Fachfragen
- Arbeitsstand: [I-0004](../intents/I-0004-object-model.md). Entscheidungen: [ADR-0003](../adr/ADR-0003-concept-detection.md), [ADR-0004](../adr/ADR-0004-intent-logic-in-cli.md), [ADR-0005](../adr/ADR-0005-templates-in-cli.md).
- Felder `feature:` und `covers:` im Intent: [intent-workflow](F-0005-intent-workflow.md), umgesetzt in [I-0001](../intents/I-0001-intent-workflow.md) T2.
- Offen: Referenz beim Klick in den Chat; vorerst `@file:<pfad>:<zeile>`.
- Form der Adapter: Code je Typ unter `cli/internal/objects/<typ>/` (umgesetzt mit [I-0004](../intents/I-0004-object-model.md)), weil Prüfregeln sich schlecht deklarativ fassen lassen.
- Offen: Name des Kopf-Feldes für die Typangabe; vorerst `object: <typ>` (Vorschlag, offen).
