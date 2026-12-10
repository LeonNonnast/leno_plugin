---
id: F-0013
---
# Feature: Eingang für Ideen und Feedback

## Verhalten und Nutzen
Als jemand, der beim Arbeiten eine Idee hat oder merkt, dass etwas hakt, halte ich das mit einem Befehl fest, ohne die Arbeit zu unterbrechen – und der Agent tut dasselbe, wenn ihn ein Skill oder `leno` behindert. Später arbeite ich den Eingang ab: Aus einem Eintrag wird ein Feature, ein Intent oder eine direkte Korrektur, und der Eintrag ist danach erledigt. So geht nichts verloren, und die Plugins werden aus ihrer Nutzung besser. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Strategie „Klein am eigenen Projekt beginnen und aus der Nutzung lernen“.

## Umfang und Grenzen

### Erfassen
`leno note add --kind idee|feedback|fehler --about <ziel> [--from agent] "Text"` legt einen Eintrag `docs/inbox/N-xxxx-<slug>.md` an (anderer Ort: `inbox_dir` in `leno.yaml`). Er enthält:

- **Kennung** `N-xxxx` nach dem Muster aus [feature-ids](F-0012-feature-ids.md),
- **Art:** `idee`, `feedback` oder `fehler`,
- **Herkunft:** Mensch (Standard) oder Agent (`--from agent`),
- **Bezug:** worauf er sich bezieht, z. B. ein Pfad, eine Kennung (`F-0003`, `I-0011`), ein Skill (`leno-intent`), ein Befehl (`leno validate`) oder der Mod,
- **Status:** `neu`, `übernommen`, `erledigt` oder `verworfen`,
- Datum, Text und später das **Ergebnis** (Verweis auf Feature, Intent oder Commit bzw. Grund fürs Verwerfen).

Der Slug im Dateinamen entsteht aus dem Text: Kleinbuchstaben `a-z`, Ziffern und Bindestriche, Umlaute umschrieben (`ä` → `ae`), alles andere wird zum Bindestrich, höchstens 40 Zeichen (Vorschlag, offen); bleibt nichts übrig, heißt er `eintrag`. `inbox_dir` muss ein Pfad relativ zum Stamm des Repos sein und darf ihn nicht verlassen (kein absoluter Pfad, kein `..`); sonst meldet `leno validate` einen Fehler, und `leno note add` legt nichts an.

### Objekttyp Eingangseintrag (`note`)
Nach [object-model](F-0007-object-model.md) und [add-object-type](../../.agents/skills/add-object-type/SKILL.md):

- **Erkennen:** Ablage `docs/inbox/N-*.md` bzw. `inbox_dir` aus `leno.yaml`.
- **Auslesen:** alle Angaben oben, mit Zeile.
- **Prüfen:** unbekannte Art oder Status, fehlender Bezug, Status `übernommen` oder `erledigt` ohne Ergebnis, `verworfen` ohne Grund, `inbox_dir` außerhalb des Repos.
- **Erzeugen:** `leno note add`.
- **Darstellen:** Kennzahl auf der Startseite und Reiter „Eingang“ (unten).

Eingangseinträge zählen für die Leno-Prüfung wie Intents als Planungsdateien, damit man sie auch auf einem Branch mit Intent `planned` committen kann (Vorschlag, offen).

### Feedback zum Plugin
Bezieht sich ein Eintrag auf Leno selbst – einen Skill des Leno Guide, `leno` oder den Mod –, schreibt `leno` ihn nicht ins aktuelle Repo, sondern in den Eingang des Marketplace-Repos. Den Ort kennt `leno` aus der Installation ([installation](F-0004-installation.md)) oder aus `marketplace:` in `leno.yaml` (Vorschlag, offen). Gibt es keinen lokalen Klon, landet der Eintrag unter `~/.leno/inbox/`. Die Meldung nennt immer, wohin geschrieben wurde.

`leno note add` schreibt in einem anderen Repo als dem aktuellen nur die Datei und committet dort nie. Committet wird der Eintrag erst beim Abarbeiten im Marketplace-Repo selbst, mit dessen Git-Identität; die Identität des Ausgangsrepos (z. B. eine repo-lokale geschäftliche Adresse) gelangt so nie in das Marketplace-Repo.

Feedback zum Plugin beschreibt nur das Verhalten des Plugins, nie Inhalte des Projekts, in dem es auftrat; so gelangen keine Kunden- oder Geschäftsdaten in das private Marketplace-Repo. Durchgesetzt wird das so:

- **Bezug** ist bei Feedback zum Plugin nur ein Skill-Name, ein `leno`-Befehl oder `mod`, nie ein Pfad oder eine Kennung des Ausgangsrepos.
- **Text:** Enthält er den Pfad, den Ordnernamen oder den Namen des Remotes des Ausgangsrepos, legt `leno note add` nichts an und nennt die Stelle; der Text wird dann neu und allgemein formuliert (Vorschlag, offen).
- Der Skill leno-guide weist den Agenten an, Feedback zum Plugin ohne Dateinamen, Pfade, Kunden- oder Projektnamen und ohne Auszüge aus dem Projekt zu formulieren.

### Der Agent erfasst selbst
Der Skill [leno-guide](../../leno-guide/skills/leno-guide/) weist den Agenten an: Behindert ihn ein Skill oder `leno` (unklare oder widersprüchliche Anweisung, fehlender Befehl, falsche oder unverständliche Meldung), erfasst er das selbst als `feedback` oder `fehler` mit `--from agent` und nennt es in seiner Abschlussmeldung. Höchstens ein Eintrag je Ursache und Sitzung (Vorschlag, offen). Fehler im Projekt des Nutzers gehören nicht hierher.

### Im Mod
- Startseite: Kennzahl „Eingang: n neu“; ein Klick öffnet den Reiter „Eingang“.
- Reiter „Eingang“: Einträge nach Status, neue zuerst, je Zeile Art, Herkunft, Bezug und Text; ein Klick legt einen Verweis ins Eingabefeld.

### Abarbeiten
Der Ablauf „Eingang abarbeiten“ im [workflow-builder](F-0015-workflow-builder.md) wählt Einträge aus. Je Eintrag klärt der Agent mit dem Menschen:

- **Feature oder Intent anlegen:** Status `übernommen`, Ergebnis verweist darauf.
- **Direkte Korrektur:** mit dem Abschluss-Standard des Workflow-Builders (eigener Branch, Tests, Review, Pull Request bzw. Merge); Status `erledigt` im selben Commit wie die Korrektur, Ergebnis nennt den Commit.
- **Verwerfen:** Status `verworfen` mit Grund.

Gepusht wird nur, wenn es einen Remote gibt und der Mensch zustimmt.

Nicht dazu gehören: Einträge aus fremden Systemen (Issues, E-Mails), Abstimmen oder Priorisieren, Korrekturen ohne Zustimmung des Menschen.

## Akzeptanzkriterien
- AC-01: `leno note add --kind idee|feedback|fehler --about <ziel> "Text"` legt `docs/inbox/N-xxxx-<slug>.md` mit Kennung, Art, Herkunft Mensch, Bezug, Status „neu“, Datum und Text an und nennt den Pfad.
- AC-02: Mit `--from agent` steht als Herkunft der Agent.
- AC-03: `leno validate` meldet unbekannte Art oder Status, fehlenden Bezug, einen übernommenen oder erledigten Eintrag ohne Ergebnis, einen verworfenen Eintrag ohne Grund und ein `inbox_dir` außerhalb des Repos, jeweils mit Datei und Zeile; der Slug im Dateinamen besteht nur aus `a-z`, Ziffern und Bindestrichen.
- AC-04: Bezieht sich ein Eintrag auf einen Skill, `leno` oder den Mod, schreibt `leno` ihn in den Eingang des Marketplace-Repos (Ort aus Installation oder `leno.yaml`), ohne lokalen Klon nach `~/.leno/inbox/`; die Meldung nennt den Ort.
- AC-05: Der Skill leno-guide weist den Agenten an, Behinderungen durch einen Skill oder `leno` selbst mit `--from agent` zu erfassen und in seiner Abschlussmeldung zu nennen.
- AC-06: Die Startseite zeigt die Kennzahl „Eingang: n neu“; ein Klick darauf öffnet den Reiter „Eingang“.
- AC-07: Der Reiter „Eingang“ zeigt alle Einträge nach Status, neue zuerst, je mit Art, Herkunft, Bezug und Text; ein Klick legt einen Verweis ins Eingabefeld.
- AC-08: Im Workflow-Builder gibt es den Ablauf „Eingang abarbeiten“: je Eintrag Feature oder Intent anlegen, direkt korrigieren mit dem Standard-Abschluss oder verwerfen; danach steht der Status mit Ergebnis im Eintrag, bei einer Korrektur im selben Commit.
- AC-09: Gepusht wird nur, wenn es einen Remote gibt und der Mensch zugestimmt hat; sonst bleibt es beim lokalen Commit, und die Abschlussmeldung sagt das.
- AC-10: `leno objects --json` liefert Eingangseinträge als Typ `note`; die Tests des Mods zeigen Kennzahl und Reiter aus der echten Ausgabe von `leno` für dieses Repo.
- AC-11: Feedback zum Plugin aus einem anderen Repo: `leno note add` schreibt im Marketplace-Repo bzw. unter `~/.leno/inbox/` nur die Datei und committet dort nicht; als Bezug nimmt es nur einen Skill, einen `leno`-Befehl oder den Mod an, und einen Text mit Pfad, Ordnernamen oder Remote des Ausgangsrepos lehnt es mit Hinweis auf die Stelle ab (Vorschlag, offen).

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| Ablage `docs/inbox/` fehlt | wird beim ersten Eintrag angelegt |
| Klon des Marketplace-Repos hat offene Änderungen oder steht auf einem anderen Branch | Eintrag wird geschrieben; committet wird ohnehin nicht (siehe „Feedback zum Plugin“) |
| Derselbe Text wird zweimal erfasst | zwei Einträge; abgeglichen wird beim Abarbeiten |
| Bezug nennt etwas, das es nicht gibt | Eintrag entsteht; `leno validate` gibt einen Hinweis |
| Eintrag aus einem geschäftlichen Repo zum Plugin | landet im Marketplace-Repo als Datei ohne Commit; enthält nur das Verhalten des Plugins, keine Projektinhalte |
| Eintrag zum Plugin aus einem geschäftlichen Repo nennt im Bezug oder Text einen Pfad, den Ordner- oder Kundennamen des Ausgangsrepos | `leno note add` legt nichts an und nennt die Stelle (Vorschlag, offen) |
| Text ergibt keinen Slug (nur Sonderzeichen) oder ist sehr lang | Slug `eintrag` bzw. auf 40 Zeichen gekürzt; die Kennung hält den Namen eindeutig |
| `inbox_dir` ist absolut oder enthält `..` | `leno validate` meldet einen Fehler; `leno note add` legt nichts an |
| Kein Remote | Abarbeiten endet mit lokalem Commit bzw. `merge --no-ff`; kein Push |
| Mensch lehnt Push ab | lokaler Stand bleibt; Abschlussmeldung nennt, was noch nicht gepusht ist |
| Arbeitsordner mit mehreren Repos, Auswahl „alle“ | Kennzahl als Summe; Reiter braucht ein gewähltes Repo ([multi-repo](F-0006-multi-repo.md)) |

## Verweise und offene Fachfragen
- Arbeitsstand: [I-0014](../intents/I-0014-inbox.md); baut auf [workflow-builder](F-0015-workflow-builder.md) (Ablauf „Eingang abarbeiten“) und [feature-ids](F-0012-feature-ids.md) (Kennung) auf.
- Offen: Woher kennt `leno` den Ort des Marketplace-Repos, solange es die Installation ([installation](F-0004-installation.md)) noch nicht gibt? Vorschlag: `marketplace:` in `~/.leno/config.yaml`, sonst `~/.leno/inbox/`.
- Offen: Wie gelangen Einträge aus `~/.leno/inbox/` später ins Marketplace-Repo? Vorschlag: der Ablauf „Eingang abarbeiten“ bietet an, sie zu übernehmen.
- Offen: Heißen Art und Status im Kopf deutsch (`idee`, `neu`) wie in der Befehlszeile? Vorschlag: ja, wie im Befehl.
