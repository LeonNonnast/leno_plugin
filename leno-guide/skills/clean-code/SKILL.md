---
name: clean-code
description: Technischer Skill – wartbaren Code schreiben und bestehenden Code ohne Verhaltensänderung umbauen (Refactoring). Grundsätze KISS, YAGNI, DRY mit Rule of Three und Warnung vor falscher Abstraktion, Single Responsibility, hohe Kohäsion und geringe Kopplung, Abhängigkeitsrichtung nach Ports & Adapters, Benennung, kleine Funktionen, frühe Rückgabe, Fehlerbehandlung an Grenzen, Seiteneffekte an den Rand, Erweiterungspunkte (Registry, Strategy, Adapter) erst bei zwei realen Varianten, Modulgrenzen; dazu ein sicherer Ablauf für Refactoring in kleinen Schritten mit stabilen Verträgen, Warnsignale und ein Maßstab für Reviews. Verwenden bei „Clean Code“, „refactoren“, „aufräumen“, „wartbar machen“, „KISS“, „DRY“, „SOLID“, „Modularität“, „Abstraktion“, „Erweiterungspunkt“, „God-Modul aufteilen“, „Code-Smell“, „Code-Review auf Wartbarkeit“, oder wenn eine Datei, Funktion oder Verzweigung über Anbieter zu groß geworden ist.
---

# Clean Code und sicheres Refactoring

## Wann

- Code soll wartbar, erweiterbar und für andere Menschen und Agenten lesbar werden, ohne neue Features.
- Ein Modul, eine Funktion oder eine Verzweigung über Anbieter ist gewachsen, und jede Änderung berührt viele Stellen.
- Ein Review soll Wartbarkeit beurteilen, nicht nur Korrektheit.
- Nicht für Formatierung und Stil, die ein Formatter oder Linter regelt, und nicht für Leistungsoptimierung: Dort gelten Messung und Profiler.

## Grundsatz: Einfach vor schlau, Verhalten vor Schönheit

Guter Code ist Code, den die nächste Person sicher ändern kann. Die Reihenfolge der Ziele folgt Kent Becks Regeln für einfaches Design: (1) die Tests laufen, (2) der Code zeigt seine Absicht, (3) keine Duplikation von Wissen, (4) so wenig Elemente wie möglich. Eine Abstraktion, die heute niemand braucht, verletzt Regel 4; eine Umstrukturierung, die das Verhalten ändert, verletzt Regel 1. Refactoring ändert die Struktur, nie das beobachtbare Verhalten.

## Regeln für den Code

### Einfachheit

- **KISS:** Die einfachste Lösung, die die Anforderung erfüllt und sich lesen lässt. Kein Framework, keine Konfiguration, keine Generik, wo eine Funktion reicht.
- **YAGNI:** Nichts für vermutete künftige Anforderungen bauen. Was man später braucht, kommt später; den Code dafür formbar halten, ist erlaubt (Refactoring fällt nicht unter YAGNI).
- **DRY mit Maß:** Doppeltes *Wissen* (eine Regel, eine Validierung, ein Format) sofort an einen Ort ziehen. Ähnlich aussehenden Code dagegen erst beim dritten Vorkommen herauslösen (Rule of Three). Duplikation ist billiger als die falsche Abstraktion: Braucht eine gemeinsame Funktion Flags und Sonderfälle je Aufrufer, sie wieder an die Aufrufer zurückgeben (inline) und neu schneiden.

### Verantwortung und Abhängigkeiten

- **Eine Verantwortung je Modul (SRP):** Ein Modul hat einen Grund, sich zu ändern. Was sich gemeinsam ändert, liegt zusammen (hohe Kohäsion); was sich unabhängig ändert, kennt sich nicht (geringe Kopplung).
- **Abhängigkeitsrichtung nach innen (Ports & Adapters):** Der fachliche Kern kennt keine Adapter (HTTP, Datenbank, Dateisystem, fremde APIs, UI). Er definiert eine Schnittstelle (Port), die Adapter erfüllen; verdrahtet wird am Rand, beim Start. So lassen sich Adapter im Test ersetzen und neue Anbieter ergänzen, ohne den Kern zu ändern.
- **Keine zyklischen Importe.** Ein Zyklus zeigt eine fehlende Grenze: gemeinsamen Teil herauslösen oder Abhängigkeit über einen Port umdrehen.
- **Konfiguration und Seiteneffekte an den Rand.** Umgebungsvariablen, Uhrzeit, Zufall, Netzwerk und Dateisystem werden am Rand gelesen und als Werte oder Schnittstellen hineingereicht. Der Kern rechnet mit Eingaben und gibt Ergebnisse zurück.

### Lesbarkeit

- **Benennung:** Namen sagen, was etwas ist oder tut, in der Sprache der Fachlichkeit; keine Abkürzungen außer etablierten. Ein Name, der „und“ braucht, verbirgt zwei Verantwortungen.
- **Kleine Funktionen, eine Abstraktionsebene:** Eine Funktion tut eine Sache auf einer Ebene, etwa orchestrieren *oder* Details rechnen, nicht beides.
- **Frühe Rückgabe statt Verschachtelung:** Sonderfälle und Fehler zuerst abfangen (Guard Clauses), der Normalfall läuft ohne Einrückung durch.
- **Keine Boolean-Parameter, die das Verhalten umschalten:** zwei benannte Funktionen oder ein Options-Objekt mit sprechendem Feld.
- **Keine magischen Strings und Zahlen:** benannte Konstanten oder ein Aufzählungstyp, an einer Stelle definiert.
- **Kommentare erklären Warum,** nicht Was. Was der Code tut, sagen Namen und Struktur; der Kommentar hält Gründe, Grenzen und Verweise (ADR, Ticket, Quelle) fest.

### Fehler und Grenzen

- **Validierung an der Systemgrenze:** Eingaben von außen (HTTP, Datei, Umgebung, fremde API) einmal an der Grenze prüfen und in einen geprüften Typ überführen; dahinter vertraut der Code dem Typ und prüft nicht erneut.
- **Typisierte Fehler:** Fehler tragen eine Art (z. B. nicht gefunden, ungültig, Konflikt, Fremddienst nicht erreichbar), auf die die Grenze ihre Antwort abbildet; keine Auswertung von Fehlertexten.
- **Keine verschluckten Fehler:** Ein Fehler wird behandelt, mit Kontext weitergereicht oder bewusst protokolliert, nie leer abgefangen.

### Erweiterungspunkte und Modulgrenzen

- **Erweiterungspunkte bewusst schaffen:** Wo Varianten wachsen (Anbieter, Formate, Kanäle, Befehle), ein Adapter-Interface mit Registry oder Strategy statt `switch`- oder `if`-Kaskaden, die über mehrere Dateien wiederholt werden. Eine neue Variante ist dann eine neue Datei plus ein Eintrag in der Registry.
- **Aber erst bei zwei realen Varianten.** Bei einer Variante bleibt es eine konkrete Funktion; die Schnittstelle entsteht beim Herauslösen der zweiten, aus dem, was beide wirklich gemeinsam haben. Zwei Varianten sind das Minimum, damit sich die Schnittstelle aus echten Gemeinsamkeiten ableiten lässt; der Anlass ist die wiederholte Kaskade, nicht die Zahl.
- **Ausnahme: Ports an I/O-Grenzen.** Ein Port zu Datenbank, Netzwerk, Uhr oder fremder API ist auch mit einem einzigen Adapter gerechtfertigt: Er trennt Seiteneffekte vom Kern, und der Test ersetzt ihn durch eine Attrappe. Die Regel „zwei reale Varianten“ gilt für Erweiterungspunkte über fachliche Varianten (Anbieter, Formate, Kanäle).
- **Öffentliche Schnittstelle je Modul klein halten.** Nach außen nur exportieren, was andere brauchen. Eine Sammeldatei (`index`, Barrel) nur an echten Modulgrenzen, nicht in jedem Ordner: Sie verschleiert Abhängigkeiten und lädt zu Zyklen ein.
- **Erweiterungspunkte dokumentieren:** Jeder Erweiterungspunkt bekommt ein Rezept „neue Variante hinzufügen“ mit Dateien und Test, im Repo als Skill nach [docs-as-skills](../docs-as-skills/SKILL.md).

## Ablauf: Refactoring sicher durchführen

1. **Grüne Ausgangsbasis.** Vor dem ersten Schritt laufen alle Tests. Fehlt ein Test für das Verhalten, das umgebaut wird, zuerst einen Charakterisierungstest schreiben, der das heutige Verhalten festhält.
2. **Verhalten bleibt gleich.** Kein Feature, keine Fehlerbehebung im selben Schritt. Ein gefundener Fehler wird notiert und getrennt behoben, mit eigenem Test.
3. **Kleine Schritte, Commit je Schritt.** Jeder Schritt ist ein benanntes Refactoring (Funktion herauslösen, Modul verschieben, Parameter-Objekt einführen …), danach laufen die Tests, dann der Commit. Ein Schritt, der scheitert, wird zurückgenommen statt repariert.
4. **Herauslösen statt Neuschreiben (Parallel Change; im Großen Strangler Fig).** Neue Struktur neben der alten aufbauen (expand), Aufrufer schrittweise umstellen (migrate), die alte Stelle zuletzt entfernen (contract). Kein großer Wurf, der erst am Ende wieder läuft.
5. **Öffentliche Verträge stabil halten.** HTTP-API, exportierte Funktionen, Datenformate, Ereignisse und Persistenz (Schema, Dateien, Schlüssel) ändern sich im Refactoring nicht. Muss ein Vertrag sich ändern, ist das eine eigene Änderung mit Migration (in Leno: ein eigener Intent).
6. **Konflikte mit parallelen Branches klein halten.** Code in neue Dateien herauslösen statt große Dateien umzuformatieren; die alte Datei behält zunächst einen dünnen Verweis. Kein Massen-Reformat gemischt mit Logik: Formatierung, wenn überhaupt, als eigener Commit.
7. **Doku im selben Schritt.** Ändert sich eine Modulgrenze oder ein Erweiterungspunkt, wird der zugehörige Skill im selben Commit oder Task nachgezogen ([docs-as-skills](../docs-as-skills/SKILL.md)).

Aufräumen beim Vorbeigehen (Pfadfinderregel: den Code etwas besser hinterlassen) ist erwünscht, aber als eigener Commit vor oder nach der fachlichen Änderung, nie im selben.

Welches Refactoring zu welchem Code-Smell passt, steht im Katalog [smells-and-refactorings.md](references/smells-and-refactorings.md).

## Warnsignale

- Ein Modul mit mehr als etwa 400 Zeilen oder mehreren Gründen, sich zu ändern (God-Modul).
- Eine Funktion mit mehr als etwa 50 Zeilen oder mehr als drei Ebenen Einrückung.
- Dieselbe `switch`- oder `if`-Kaskade über Anbieter oder Typen an mehreren Stellen.
- Magische Strings und Zahlen, dieselbe Validierung an mehreren Stellen.
- Boolean-Parameter, die das Verhalten umschalten; lange Parameterlisten.
- Zyklische Importe; der Kern importiert einen Adapter, ein Framework oder liest selbst Umgebungsvariablen.
- Leere `catch`-Blöcke oder Fehler, die nur als Text weitergereicht werden.
- Eine gemeinsame Abstraktion mit Flags je Aufrufer; eine Schnittstelle mit genau einer Umsetzung „für später“, die keine I/O-Grenze ist.
- Ein Refactoring-Commit, der auch Verhalten, Formatierung oder Abhängigkeiten ändert.

Die Grenzen bei Zeilen sind Anhaltspunkte, keine Regel: Entscheidend ist, ob sich die Stelle sicher ändern lässt.

## Als Maßstab

Fragen für ein Review auf Wartbarkeit:

1. Lässt sich die Absicht jeder Funktion aus Name und Signatur erkennen?
2. Hat jedes geänderte Modul genau einen Grund, sich zu ändern?
3. Zeigen alle Abhängigkeiten von außen nach innen; kennt der Kern keinen Adapter?
4. Wird jede Eingabe von außen genau einmal an der Grenze geprüft?
5. Wird jeder Fehler behandelt oder mit Kontext weitergereicht?
6. Ist eine neue Abstraktion über fachliche Varianten durch mindestens zwei reale Varianten gedeckt (Ports an I/O-Grenzen ausgenommen)?
7. Lässt sich ein neuer Anbieter oder eine neue Variante hinzufügen, ohne bestehende Verzweigungen zu ändern, und ist das Rezept dafür dokumentiert?
8. Blieben im Refactoring Tests grün und öffentliche Verträge gleich?

## Grenzen

- Der Skill ersetzt keine Architekturentscheidung: Wo Optionen abzuwägen sind, gehört das in ein ADR (Skill [leno-ideate](../leno-ideate/SKILL.md)).
- Sprach- und Framework-Konventionen (Formatter, Linter, Idiome) gehen vor, wo sie den Regeln hier nicht widersprechen.
- Zahlen in den Warnsignalen sind Erfahrungswerte, keine Messung.

## Verwandte Skills

- [docs-as-skills](../docs-as-skills/SKILL.md): neue Grenzen und Erweiterungspunkte nach dem Umbau dokumentieren
- [leno-ideate](../leno-ideate/SKILL.md): eine Strukturentscheidung mit mehreren Optionen abwägen
- [leno-intent](../leno-intent/SKILL.md): Umbau und Verhaltensänderung in Tasks trennen

## Quellen

Geprüft am 2026-12-19.

- Martin Fowler, Katalog der Refactorings zur 2. Auflage von „Refactoring“: <https://refactoring.com/catalog/>
- Martin Fowler, Code Smell (Hinweis auf ein tieferes Problem, nicht immer selbst eines): <https://martinfowler.com/bliki/CodeSmell.html>
- Martin Fowler, Beck Design Rules (Tests, Absicht, keine Duplikation, wenig Elemente): <https://martinfowler.com/bliki/BeckDesignRules.html>
- Martin Fowler, Yagni (Refactoring fällt nicht darunter): <https://martinfowler.com/bliki/Yagni.html>
- Martin Fowler, Opportunistic Refactoring (Aufräumen beim Vorbeigehen; zitiert die Pfadfinderregel): <https://martinfowler.com/bliki/OpportunisticRefactoring.html>
- Danilo Sato, Parallel Change (expand, migrate, contract): <https://martinfowler.com/bliki/ParallelChange.html>
- Martin Fowler, Strangler Fig (schrittweise Ablösung ganzer Systeme): <https://martinfowler.com/bliki/StranglerFigApplication.html>
- Sandi Metz, The Wrong Abstraction (Duplikation ist billiger als die falsche Abstraktion): <https://sandimetz.com/blog/2016/1/20/the-wrong-abstraction>
- Alistair Cockburn, Hexagonal (Ports & Adapters) Architecture: <https://alistair.cockburn.us/hexagonal-architecture/>
- Robert C. Martin, „Clean Code“, Prentice Hall 2008 (Buch; Pfadfinderregel).
- Martin Fowler, „Refactoring“, 2. Auflage, Addison-Wesley 2018 (Buch; Rule of Three nach Don Roberts).
- Kent Beck, „Tidy First?“, O’Reilly 2023 (Buch; Struktur und Verhalten in getrennten Commits bzw. Pull Requests).
