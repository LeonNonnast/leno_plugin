---
id: F-0014
---
# Feature: Verschachtelte Übersicht

## Verhalten und Nutzen
Als jemand, der in ein Projekt zurückkehrt, sehe ich die Arbeit als Baum: Feature → Intent → Task, Entscheidungen beim Feature, das auf sie verweist, alles Übrige unter „ohne Feature“. So erkenne ich auf einen Blick, was zu welchem Feature gehört und wo gerade gearbeitet wird, statt flache Listen im Kopf zusammenzusetzen. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktion „Zeigen“.

## Umfang und Grenzen

### Baum
Der Baum steht im Reiter „Arbeit“ oberhalb der Liste „Zu erledigen“ ([work-progress](F-0009-work-progress.md)) und ersetzt dort die flache Liste der Features mit ihren Balken (Vorschlag, offen). Die Gruppen, die auf der Startseite „vorerst“ unter den Vorhaben stehen ([I-0005](../intents/I-0005-overview-start.md)), entfallen dann dort (Vorschlag, offen).

- **Ebene 1:** Features mit Kennung ([feature-ids](F-0012-feature-ids.md)), Titel und Fortschritt (abgedeckt von gesamt, Regel aus work-progress).
- **Ebene 2:** die Intents, die das Feature umsetzen (`feature:`), mit Status; dazu die Entscheidungen, auf die das Feature verweist.
- **Ebene 3:** die Tasks eines Intents mit Status.
- **„ohne Feature“:** Intents ohne `feature:` und Entscheidungen, auf die kein Feature verweist.
- Eine Entscheidung, auf die mehrere Features verweisen, steht bei jedem von ihnen.

Den Baum bildet der Mod aus den Beziehungen, die `leno` liefert (`implements`, `references`, [Vertrag](../../smr/contract/README.md)); er liest keine Dateien selbst.

### Auf- und zuklappen
- Vor jeder Zeile mit Unterzeilen steht links ein Zeichen: ▸ zugeklappt, ▾ aufgeklappt. Ein Klick darauf oder Enter klappt.
- Beim Öffnen sind genau die Features aufgeklappt, an denen gerade gearbeitet wird (ein Intent in Arbeit oder in Prüfung); die übrigen sind zu.
- Ein Klick auf den Text einer Zeile legt wie bisher einen Verweis ins Eingabefeld.

### Fortschrittszeile
Wird der Bereich schmal und bricht eine Zeile mit Fortschritt um, beginnt die Fortsetzung eingerückt unter dem Text, nicht unter dem Zeichen; Balken und Zahl bleiben zusammen auf einer Zeile.

### leno finden
- Der Mod sucht `leno` zuerst im `PATH`, dann in `~/go/bin`, wo `go install` es ablegt (Vorschlag, offen: auch `$GOBIN` und `$GOPATH/bin`).
- Liegt `leno` nur dort, nutzt der Mod es und zeigt den Hinweis „leno liegt nicht im PATH“ mit dem Weg, es aufzunehmen.
- Fehlt `leno` ganz, sagt der Mod „leno ist nicht installiert“; ist es da, kennt aber den nötigen Befehl nicht, „leno ist zu alt“. Bisher stehen beide Fälle gemeinsam als „fehlt oder ist zu alt“ da.

Nicht dazu gehören: Bearbeiten im Baum (außer den Knöpfen aus work-progress), Filter und Suche im Baum, Commits als eigene Ebene.

## Akzeptanzkriterien
- AC-01: Der Reiter „Arbeit“ zeigt die Features als oberste Ebene, darunter ihre Intents mit Status und darunter deren Tasks mit Status.
- AC-02: Entscheidungen stehen bei jedem Feature, das auf sie verweist; Intents und Entscheidungen ohne Feature stehen in der Gruppe „ohne Feature“.
- AC-03: Jede aufklappbare Zeile hat links ▸ (zu) oder ▾ (offen); ein Klick auf das Zeichen klappt, ein Klick auf den Text legt einen Verweis ins Eingabefeld.
- AC-04: Beim Öffnen sind genau die Features aufgeklappt, zu denen ein Intent in Arbeit oder in Prüfung gehört.
- AC-05: Bricht eine Zeile mit Fortschritt um, steht die Fortsetzung eingerückt unter dem Text, und Balken und Zahl bleiben zusammen.
- AC-06: Liegt `leno` nicht im `PATH`, aber in `~/go/bin`, funktioniert der Mod und zeigt den Hinweis „leno liegt nicht im PATH“ mit dem Weg zur Abhilfe.
- AC-07: Fehlt `leno`, sagt der Mod „nicht installiert“; ist es zu alt, sagt er „zu alt“ – nie beides in einem Hinweis.
- AC-08: Die Tests des Mods zeigen den Baum aus der echten Ausgabe von `leno` für dieses Repo.

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| Feature ohne Intent | steht zugeklappt mit Fortschritt „unbekannt“ und seinen Entscheidungen |
| Intent nennt ein Feature, das es nicht gibt | steht unter „ohne Feature“; die Prüfmeldung erscheint wie bisher |
| Intent mit sehr vielen Tasks | alle Tasks erscheinen; erledigte und abgebrochene stehen zusammengefasst als „n erledigt, m abgebrochen“ und lassen sich aufklappen (Vorschlag, offen) |
| Repo noch ohne Feature-Kennungen | Features erscheinen mit ihrem Namen statt der Kennung |
| `~/go/bin/leno` ist nicht ausführbar | gilt wie „nicht installiert“ |
| `leno` im `PATH` ist älter als das in `~/go/bin` | das im `PATH` gilt; ist es zu alt, nennt der Hinweis zusätzlich das neuere in `~/go/bin` (Vorschlag, offen) |
| Arbeitsordner mit mehreren Repos, Auswahl „alle“ | wie bei den anderen Reitern: Hinweis, dass ein Repo gewählt werden muss ([multi-repo](F-0006-multi-repo.md)) |

## Verweise und offene Fachfragen
- Arbeitsstand: [I-0011](../intents/I-0011-feature-ids.md), zusammen mit [feature-ids](F-0012-feature-ids.md).
- Weiterentwickelt in [feature-tree](F-0016-feature-tree.md): Gruppen je Feature, Filter, Details per Klick; dort ändert sich AC-03 (Klick auf den Text klappt Details auf), und die Frage zu `covers:` unten ist dort mit einem Vorschlag beantwortet.
- Offen: Steht der Baum im Reiter „Arbeit“ oder auf der Startseite? Vorschlag: „Arbeit“, weil Start den Überblick über die Vorhaben gibt.
- Offen: Ein Intent kann mit `covers: [F-xxxx/AC-yy]` Kriterien eines anderen Features abdecken ([feature-ids](F-0012-feature-ids.md) AC-10). Steht er dann auch unter diesem Feature und klappt es auf (AC-04)? Bisher hängt der Baum Intents nur über `feature:` an; so steht dieses Feature ohne Intent und zu da, obwohl daran gearbeitet wird. Vorschlag: Ja, mit dem Hinweis, dass der Intent hier nur Kriterien abdeckt (Vorschlag, offen).
