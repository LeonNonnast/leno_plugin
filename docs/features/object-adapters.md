# Feature: Objekte erkennen, auslesen und darstellen

## Verhalten und Nutzen

Als jemand, der mit KI-Agenten arbeitet, will ich, dass bestimmte Objekte im Repo erkannt, ausgelesen und sinnvoll dargestellt werden. Das geschieht über einen allgemeinen, erweiterbaren Mechanismus: Je Objekttyp ist festgelegt, wie er erkannt, ausgelesen, geprüft, erzeugt und dargestellt wird. So kommen neue Objekttypen, etwa später Todos, ohne Umbau dazu.

Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktionen „Verstehen“, „Prüfen“ und „Zeigen“. Bereitgestellt wird das über die Marketplace-CLI `leno` (siehe [cli/CONCEPT.md](../../cli/CONCEPT.md)).

Je Objekttyp gibt es fünf Funktionen:

- **Erkennen:** Regeln, woran ein Objekt dieses Typs erkannt wird. Gleiche Dateien führen immer zum selben Ergebnis.
- **Auslesen:** Die Typ-ID bestimmt, wie ein Objekt ausgelesen wird. Ergebnis ist ein strukturiertes Ergebnis je Objekt. Das Schema sind die `##`-Überschriften der jeweiligen Leno-Vorlage; was als Inhalt dasteht, wird nicht noch einmal erfasst.
- **Prüfen:** Regeln mit Meldungen, jeweils mit Datei und, wo vorhanden, Zeile.
- **Erzeugen:** über die vorhandene Leno-Vorlage und `create.py` ([Aufrufe](../../leno-guide/skills/leno-guide/references/file-tools.md)), nie über eine zweite Vorlage.
- **Darstellen:** VS Code und der Claude-Code-Mod zeigen dieselben ausgelesenen Objekte. Leitplanken: Kennzahlen, interaktiv, übersichtlich (Übersicht zuerst, Details auf Klick). Ein Klick auf ein Element führt im Mod direkt im Chat weiter; in VS Code öffnet er die Datei an der Stelle.

## Umfang und Grenzen

Dazu gehören die ersten zwei Objekttypen. Weitere Typen werden nach [add-object-type](../../.agents/skills/add-object-type/SKILL.md) hier oder in einem eigenen Feature beschrieben.

Nicht dazu gehören: weitere Objekttypen wie Todos, ADRs oder Intents, die Installation (eigene User Story „Installation“, folgt) und Abhängigkeiten zwischen Objekten über den Verweis eines Features auf sein Konzept hinaus.

### Objekttyp Konzept (`concept`)

- **Erkennen:** nach [ADR-0003](../../cli/docs/adr/ADR-0003-concept-detection.md): Typangabe im Kopf, dann `leno.yaml`, dann exakt `CONCEPT.md`. Ein Repo darf mehrere Konzepte haben.
- **Auslesen:** Schema ist die Vorlage [concept.md](../../leno-guide/skills/leno-problem-value/templates/concept.md). Dazu Ort, Titel (`#`-Überschrift) und jeder Abschnitt mit Text und Fundstelle. Geltungsbereich (Vorschlag, offen, wie in ADR-0003): Ordner der Datei und Unterordner.
- **Prüfen:** Abschnitt gehört nicht zum Schema (z. B. „Qualitätsziele“), ist leer oder kommt doppelt vor; Widerspruch bei der Erkennung nach ADR-0003. Ein fehlender Abschnitt ist vorerst nur ein Hinweis, weil Leno nicht passende Abschnitte weglassen lässt.
- **Erzeugen:** `create.py concept`.
- **Darstellen:** Kennzahlen: Anzahl der Konzepte und Anzahl der Prüfmeldungen. Liste: Titel, Ort, Ziel in einem Satz. Detail: Abschnitte in der Reihenfolge des Schemas, fehlende markiert. Klickziel: Abschnitt.

### Objekttyp Feature (`feature`)

- **Erkennen** (Vorschlag, offen): Rangfolge nach dem Muster von ADR-0003 – Typangabe im Kopf, dann `features_dir` aus `leno.yaml`, dann Ablage `docs/features/*.md`.
- **Auslesen:** Schema ist die Vorlage [feature.md](../../leno-guide/skills/leno-core-function/templates/feature.md). Dazu Ort, Titel, Story (erster Absatz von „Verhalten und Nutzen“), der Verweis auf das zugehörige Konzept (Link auf eine Konzeptdatei), Akzeptanzkriterien mit Kennung (`AC-01`) und Text sowie Grenzfälle mit Situation und erwartetem Verhalten, jeweils mit Fundstelle.
- **Prüfen:** „Verhalten und Nutzen“ oder „Akzeptanzkriterien“ fehlt; Akzeptanzkriterium ohne Kennung; Kennung doppelt; Abschnitt gehört nicht zum Schema.
- **Erzeugen:** `create.py feature --title "…" --slug <englischer-slug>`.
- **Darstellen:** Kennzahlen: Anzahl der Features, je Feature Anzahl der Akzeptanzkriterien und der Prüfmeldungen. Liste: Titel, Story in einem Satz, zugehöriges Konzept. Detail: Story, Akzeptanzkriterien, Grenzfälle. Fortschritt kommt aus den zugehörigen Intents und Tasks (Objekttyp Intent folgt; Quelle des Fortschritts: [intent-workflow AC-05](../../cli/docs/features/intent-workflow.md#akzeptanzkriterien)), nicht aus Checkboxen im Feature, weil der Arbeitsstand bei Leno nur im Intent steht. Klickziel: Feature oder einzelnes Kriterium.

Skizze eines ausgelesenen Objekts (Felder offen, Werte erfunden):

```json
{
  "type": "feature",
  "path": "docs/features/example.md",
  "title": "Beispiel",
  "concept": "CONCEPT.md",
  "criteria": [{ "id": "AC-01", "line": 12 }],
  "notes": []
}
```

## Akzeptanzkriterien

- AC-01: Für jeden Objekttyp ist in diesem Feature beschrieben, wie er erkannt, ausgelesen, geprüft, erzeugt und dargestellt wird.
- AC-02: Konzepte werden nach ADR-0003 gefunden, auch mehrere in einem Repo, und mit ihren Abschnitten ausgelesen. Fehlende Abschnitte erscheinen als Hinweis.
- AC-03: Features werden gefunden und mit Story, Verweis auf ihr Konzept, Akzeptanzkriterien und Grenzfällen ausgelesen.
- AC-04: Gleiche Dateien ergeben immer dieselbe Ausgabe.
- AC-05: Die Prüfung meldet jeden Fehler mit Datei und, wo vorhanden, Zeile.
- AC-06: Der Mod zeigt eine Übersicht mit der Anzahl der Objekte je Typ und der Anzahl der Prüfmeldungen. Ein Klick auf ein Element führt direkt im Chat weiter.
- AC-07: In VS Code öffnet ein Klick auf ein Element die Datei an der Stelle.
- AC-08: Im Normalfall muss für Erkennen, Auslesen und Darstellen keine Angabe zusätzlich gepflegt werden; ein Kopf ist nur bei Abweichungen nötig.
- AC-09 (Ziel, Vorschlag, offen): Ein neuer Objekttyp braucht nur seine Beschreibung, seine Umsetzung in der CLI und Tests, keine Änderung an den Oberflächen.

## Grenzfälle und Fehlerfälle

| Situation | Erwartetes Verhalten |
| --- | --- |
| Kein Objekt eines Typs im Repo | Leere Liste, Kennzahl 0, kein Fehler |
| Mehrere Konzepte, auch verschachtelt | Alle werden einzeln gefunden, jeweils mit Ort |
| Unbekannter Abschnitt | Wird ausgelesen und als „nicht im Schema“ gemeldet |
| Fehlender Abschnitt | Hinweis mit Datei |
| Leerer Abschnitt | Wird als leer gemeldet, nicht als fehlend |
| Listen und Tabellen in einem Abschnitt | Text bleibt unverändert erhalten |
| Datei passt zu zwei Typen | Die Prüfung meldet den Widerspruch, die Datei wird keinem Typ stillschweigend zugeordnet |
| Vorlage trägt den Namen eines Typs (z. B. `templates/concept.md`) | Kein Objekt; nur exakt `CONCEPT.md` gilt als Konzept |
| Datei nicht lesbar | Meldung mit Datei, die übrigen Objekte werden weiter ausgelesen |
| Kopf nicht lesbar | Meldung mit Datei und Zeile, Datei wird keinem Typ zugeordnet |
| `leno.yaml` verweist auf eine fehlende Datei | Meldung mit dem Eintrag in `leno.yaml` |

## Verweise und offene Fachfragen

- Abhängigkeiten: User Story „Installation“ (noch nicht angelegt); Objekttyp Intent für den Fortschritt (noch nicht beschrieben; Fortschritt definiert [intent-workflow AC-05](../../cli/docs/features/intent-workflow.md#akzeptanzkriterien)).
- Offene Fachfragen:
  - **Pflicht- und Kann-Abschnitte im Konzept:** Vorschlag: Pflicht sind Problem, Ziel und Lösungsansatz; die übrigen sind Kann-Abschnitte.
  - **Referenz beim Klick in den Chat:** Vorschlag: die Schreibweise des bestehenden Skills `smr:show` übernehmen, z. B. `@smr:feature/object-adapters/AC-03` oder `@file:<pfad>:<zeile>`.
  - **Aktualisierung:** Wann liest die Darstellung nach einer Änderung neu ein?
  - **Erkennungsregel für Features:** Vorschlag oben unter „Objekttyp Feature“.
  - **Geltungsbereich eines Konzepts:** Vorschlag in ADR-0003.
- Offene Entscheidungen, später als ADRs der CLI ([cli/](../../cli/CONCEPT.md)):
  - **Form der Objekttypen in der CLI:** deklarativ und maschinenlesbar, oder als Code?
  - **„Erzeugen“ und die Leno-Vorlagen:** wie die CLI mit `create.py` zusammenspielt, ohne doppelte Vorlagen.
  - **Neue Typen in den Oberflächen:** wie stellen die Oberflächen sie generisch dar?
