---
id: F-0016
---
# Feature: Arbeit als Baum je Feature

## Verhalten und Nutzen
Als jemand, der Agenten arbeiten lässt, sehe ich im Reiter „Arbeit“ je Feature an einem Ort, was erfüllt ist, was noch zu klären ist und welche Tasks dazu laufen, und kann eine Entscheidung oder einen Intent erst genau lesen, bevor ich sie annehme, bearbeiten lasse oder in den Chat gebe. So muss ich Kriterien, Fragen, Entscheidungen und Tasks nicht mehr aus getrennten Listen zusammensetzen. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Funktionen „Zeigen“ und „Leiten“.

Baut auf dem Baum aus [nested-overview](F-0014-nested-overview.md) und den Knöpfen aus [work-progress](F-0009-work-progress.md) auf und ändert beide an den unten genannten Stellen.

## Umfang und Grenzen

### Baum je Feature
Oberste Ebene ist je Feature eine Zeile: links das Aufklapp-Zeichen (▸ zu, ▾ offen), dann der Fortschrittsbalken, dann Kennung und Name, z. B. `▾ ███░░ F-0014 Verschachtelte Übersicht`. Der Balken folgt der Regel aus work-progress. Darunter stehen drei Gruppen, jede selbst aufklappbar:

- **Kriterien:** die Akzeptanzkriterien des Features, je mit Kennung und Text; abgedeckte gelten als erledigt.
- **Fragen und Entscheidungen:** die offenen Fachfragen des Features („Offen: …“), die Stellen mit „(Vorschlag, offen)“ und die Entscheidungen (ADRs), auf die das Feature verweist, mit ihrem Status. Abgelehnte und ersetzte Entscheidungen gelten als erledigt, angenommene, sobald sie keine offenen Fragen mehr haben.
- **Tasks:** die Intents zum Feature mit Status und darunter ihre Tasks. Zum Feature gehört ein Intent, der es mit `feature:` nennt oder mit `covers:` eines seiner Kriterien abdeckt (Vorschlag, offen; klärt die offene Frage aus nested-overview). Erledigte und abgebrochene Tasks und Intents gelten als erledigt.

Eine Gruppe ohne Einträge entfällt. Was zu keinem Feature gehört (Intents ohne Feature, Entscheidungen, auf die kein Feature verweist, offene Fragen aus ADRs ohne Feature), steht unter „ohne Feature“ mit denselben Gruppen.

Den Baum bildet der Mod aus `leno objects --json` (Beziehungen, `criteria`, `progress`, `open[]`); er liest keine Dateien selbst ([Vertrag](../../smr/contract/README.md)).

### Erledigtes und Filter
- Erledigtes steht ausgegraut da, Offenes in normaler Schrift, vorgeschlagene Entscheidungen hervorgehoben.
- Erledigte und abgebrochene Tasks stehen einzeln ausgegraut unter ihrem Intent; die Zusammenfassung „n erledigt, m abgebrochen“ aus nested-overview entfällt, weil der Filter sie ausblendet.
- Ein Filter schaltet zwischen „Offen“ und „Alle“; die Taste `f` schaltet um, solange der Bereich die Tasten hat. Oben im Reiter steht, welcher Filter gilt und wie man umschaltet.
- „Offen“ blendet Erledigtes aus. Ein Feature, in dem nichts mehr offen ist, entfällt dann ganz; ohne offene Einträge steht „nichts offen“ da.
- Beim Öffnen gilt „Offen“ (Vorschlag, offen). Die Wahl bleibt, solange der Bereich offen ist.

### Liste „Zu erledigen“
Die eigene Liste unter dem Baum entfällt: Entscheidungen, offene Tasks und ungeklärte Vorschläge stehen im Baum bei ihrem Feature oder unter „ohne Feature“. Prüfmeldungen gehören zu keiner der drei Gruppen; sie stehen als eigene kurze Gruppe „Prüfmeldungen“ unter dem Baum (Vorschlag, offen).

### Details per Klick
- Ein Klick auf den Text einer Entscheidung, eines Intents oder einer offenen Frage klappt darunter ihre Details auf; ein zweiter Klick klappt sie zu. Ein Klick legt keinen Verweis mehr ins Eingabefeld; das ändert nested-overview AC-03 und work-progress AC-03.
- **Entscheidung:** Status, Kontext, erwogene Optionen, Entscheidung mit Gründen, Folgen.
- **Intent:** Ziel (Abschnitt „Bezug und Änderung“), Tasks mit Status und abgedeckten Kriterien, Pflichten je Task, Branch, Stand (Status und erledigte von allen nicht abgebrochenen Tasks).
- **Offene Frage:** der ganze Satz und wo er steht (Datei und Zeile).
- Kriterien und Tasks haben keine eigenen Details; ein Klick auf sie legt wie bisher einen Verweis ins Eingabefeld (Vorschlag, offen).
- In den Details stehen die Knöpfe:
  - **[annehmen]** nur bei einer vorgeschlagenen Entscheidung; wirkt wie in work-progress AC-04 und zeigt danach den nächsten Schritt (siehe „Nach dem Annehmen“).
  - **[bearbeiten]** legt „Bearbeite @…“ ins Eingabefeld (work-progress AC-05).
  - **[@ in den Chat]** legt den Verweis `@…` ins Eingabefeld. Nur dieser Knopf tut das.
- Abgeschickt wird nie etwas; das bleibt bei mir.

### Details aus leno
`leno show <kennung> [--json]` liefert die Details einer Entscheidung (`ADR-…`), eines Intents (`I-…`) oder eines Features (`F-…`) nach festen Regeln: die Abschnitte nach ihren `##`-Überschriften aus der Vorlage des Typs, ohne Kommentare und Platzhalter, und die Angaben aus dem Kopf. Den Branch eines Intents ermittelt `leno` wie `leno intent current` aus den Branches, deren Name die Kennung nennt; gibt es keinen, steht „kein Branch“ da. Der Mod parst kein Markdown, er zeigt nur die Ausgabe. Er holt die Details einer Kennung beim ersten Aufklappen und behält sie; beim Neuladen holt er die schon gelesenen neu und zeigt bis dahin die alten (Vorschlag, offen). Die Form steht als eigener Vertrag `leno.show/1` in [smr/contract](../../smr/contract/README.md).

### Nach dem Annehmen
Heute ändert „annehmen“ die ADR-Datei dort, wo der Mod läuft, auch auf `main`, und committet nicht. Auf `main` lässt die Leno-Prüfung danach keinen Commit ohne Intent zu; die Änderung bleibt offen liegen, bis jemand sie von Hand auf einen Branch bringt.

Festgelegt (entschieden von Leon am 2026-12-10, Variante A: `leno` committet nie selbst, der Mod legt die Commit-Anweisung in den Chat):

- `leno adr accept` ändert weiter nur die Statuszeile (work-progress AC-04) und committet nie selbst. Danach nennt es den nächsten Schritt, im Text und mit `--json` als Feld `next`; dieselbe Zuordnung des Branches wie `leno intent current`.
- **Auf einem Branch mit aktivem Intent:** Hinweis „committen mit `Task: I-xxxx/Tn`“; `Tn` ist der Task in Arbeit, gibt es keinen oder mehrere, steht „Task wählen“ mit den offenen Tasks da.
- **Auf der Basis (`base_branch`) oder einem Branch ohne aktiven Intent:** Hinweis, die Änderung auf einen kurzen Branch `docs/<adr-kennung>-accepted` zu bringen, dort nur die ADR-Datei mit `Leno-Exempt: all – Entscheidung <kennung> angenommen, nur die Statuszeile, gehört zu keinem Intent` zu committen und in die Basis zu mergen. Der Mod zeigt dazu den Knopf **[Commit-Anweisung in den Chat]**, der genau diese Anweisung ins Eingabefeld legt; abgeschickt wird erst von mir.

Gründe: Ein Branch-Wechsel durch `leno` mitten in einer laufenden Sitzung kann die Arbeit eines Agenten im selben Ordner stören; Commits und Merges bleiben deshalb dort, wo auch sonst entschieden wird, beim Menschen oder Agenten im Chat. Die Leno-Prüfung bleibt unverändert und wird nicht umgangen: Die Ausnahme steht begründet im Commit. Der Text der Anweisung kommt aus `leno`, damit Mod und Kommandozeile dasselbe sagen.

Nicht dazu gehören: Suche im Baum, Ablehnen oder Umschreiben von Entscheidungen, automatisches Abschicken, Committen oder Mergen durch `leno` oder den Mod, Bearbeiten von Texten im Bereich.

## Akzeptanzkriterien
- AC-01: Der Reiter „Arbeit“ zeigt je Feature eine Zeile mit Aufklapp-Zeichen links, Fortschrittsbalken und Kennung mit Name; darunter die Gruppen „Kriterien“, „Fragen und Entscheidungen“ und „Tasks“, Gruppen ohne Einträge entfallen.
- AC-02: „Kriterien“ zeigt alle Akzeptanzkriterien des Features, abgedeckte als erledigt.
- AC-03: „Fragen und Entscheidungen“ zeigt die offenen Fachfragen und „(Vorschlag, offen)“-Stellen des Features und die Entscheidungen, auf die es verweist, mit Status.
- AC-04: „Tasks“ zeigt die Intents zum Feature mit Status und darunter ihre Tasks mit Status.
- AC-05: Was zu keinem Feature gehört, steht unter „ohne Feature“; die eigene Liste „Zu erledigen“ gibt es nicht mehr, Prüfmeldungen stehen in einer eigenen Gruppe unter dem Baum.
- AC-06: Erledigtes steht ausgegraut da.
- AC-07: Die Taste `f` schaltet zwischen „Offen“ und „Alle“; „Offen“ blendet Erledigtes und Features ohne Offenes aus, der Reiter zeigt, welcher Filter gilt.
- AC-08: Ein Klick auf eine Entscheidung, einen Intent oder eine offene Frage klappt ihre Details auf und wieder zu, ohne etwas ins Eingabefeld zu legen.
- AC-09: Die Details einer Entscheidung zeigen Status, Kontext, Optionen, Entscheidung und Folgen; die eines Intents Ziel, Tasks, Pflichten, Branch und Stand.
- AC-10: In den Details stehen [annehmen] (nur bei vorgeschlagener Entscheidung), [bearbeiten] und [@ in den Chat]; nur [@ in den Chat] legt den Verweis ins Eingabefeld, abgeschickt wird nie.
- AC-11: `leno show <kennung> --json` liefert die Details einer Entscheidung, eines Intents oder eines Features nach dem Vertrag `leno.show/1`; gleiche Dateien und Branches ergeben dieselbe Ausgabe. Der Mod zeigt Details nur aus dieser Ausgabe.
- AC-12: Nach dem Annehmen nennt `leno adr accept` den nächsten Schritt: auf einem Branch mit aktivem Intent „committen mit `Task: I-xxxx/Tn`“, auf der Basis oder ohne aktiven Intent die Anweisung für einen kurzen Branch mit begründeter Ausnahme; mit `--json` im Feld `next`. Es committet nie selbst.
- AC-13: Hat das Annehmen im Mod eine Änderung ohne aktiven Intent hinterlassen, zeigt der Mod den nächsten Schritt aus `leno` und den Knopf [Commit-Anweisung in den Chat], der die Anweisung ins Eingabefeld legt, ohne abzuschicken.
- AC-14: Die Tests des Mods zeigen den Baum mit Gruppen, Filter und Details aus der echten Ausgabe von `leno` für dieses Repo.
- AC-15: Die Testdaten des Mods aus `leno show` für dieses Repo hängen nicht von den gerade vorhandenen lokalen Branches ab: Sie entstehen ohne Branch-Liste, und dieselben Dateien ergeben dieselben Testdaten.

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| Feature ohne Kriterien | Zeile ohne Balken mit Hinweis „keine Kriterien“ (work-progress), Gruppe „Kriterien“ entfällt; ohne Fragen und Intents gilt es nicht als erledigt und steht auch unter „Offen“ |
| Entscheidung, auf die mehrere Features verweisen | steht bei jedem von ihnen; Annehmen wirkt überall |
| Intent deckt Kriterien zweier Features ab | steht unter beiden; beim fremden Feature mit dem Hinweis „deckt hier nur Kriterien ab“ (Vorschlag, offen) |
| Filter „Offen“, aber nichts mehr offen | Hinweis „nichts offen“ und wie man auf „Alle“ umschaltet |
| `leno show` kennt die Kennung nicht | Details zeigen „nicht gefunden“, Knöpfe außer [@ in den Chat] entfallen |
| `leno` ist zu alt für `show` | Details zeigen „leno ist zu alt“, der Baum selbst bleibt nutzbar |
| Abschnitt einer Entscheidung fehlt oder ist leer | steht als „nicht beschrieben“ da, statt zu fehlen |
| Intent ohne Branch | Details zeigen „kein Branch“ |
| Annehmen auf der Basis mit weiteren offenen Änderungen im Ordner | die Anweisung nennt nur die ADR-Datei; andere Änderungen bleiben, wo sie sind |
| Entscheidung ist schon angenommen | kein [annehmen]; `leno adr accept` meldet „nichts geändert“ und keinen nächsten Schritt |
| Arbeitsordner mit mehreren Repos, Auswahl „alle“ | Hinweis, dass ein Repo gewählt werden muss ([multi-repo](F-0006-multi-repo.md)) |

## Verweise und offene Fachfragen
- Arbeitsstand: [I-0015](../intents/I-0015-feature-tree.md). Ändert [nested-overview](F-0014-nested-overview.md) AC-03 und [work-progress](F-0009-work-progress.md) AC-02 und AC-03; Annehmen und Bearbeiten bleiben wie in work-progress AC-04 bis AC-06.
- Offen: Soll die Leno-Prüfung einen Commit, der nur die Statuszeile eines ADRs ändert, ohne Intent zulassen, wie heute einen Commit, der nur die Intent-Datei ändert? Dann entfiele die Ausnahme beim Annehmen auf der Basis. Vorschlag: vorerst nein, erst wenn sich solche Ausnahmen häufen ([leno-intent](../../leno-guide/skills/leno-intent/SKILL.md), „Ausnahmen häufen sich“).
- Entschieden (Leon, 2026-12-10, Variante A): `leno adr accept` legt keinen Branch an und committet nicht, auch nicht mit `--commit`; siehe Gründe unter „Nach dem Annehmen“.
- Offen: Bleibt die Gruppe „Prüfmeldungen“ unter dem Baum, oder hängen Meldungen an dem Feature, dessen Datei sie nennen? Vorschlag: eigene Gruppe, weil viele Meldungen keine Feature-Datei nennen.
