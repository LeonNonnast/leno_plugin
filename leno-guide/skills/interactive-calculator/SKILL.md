---
name: interactive-calculator
description: Technischer Skill – einen interaktiven Was-wäre-wenn-Rechner als Artefakt oder einzelne HTML-Datei bauen, den man ohne Vorwissen versteht (Kosten, Gewinn, Preise, Kapazität). Mit Fragenkatalog vor dem Bau, fertiger Vorlage mit Schiebereglern und Diagramm, Trennung von belegten Zahlen und Annahmen und Gegenrechnung. Verwenden bei „interaktiver Rechner“, „Kostenrechner“, „Gewinnrechner“, „Was wäre, wenn“, „Schieberegler“, „Break-even“, „Preise kalkulieren“, „was bleibt übrig bei X Nutzern“, „Szenarien durchspielen“, oder wenn niemand die Diagramme eines Rechners versteht.
---

# Interaktiver Rechner: Was wäre, wenn

## Wann

- Jemand will selbst ausprobieren, wie sich ein Ergebnis ändert: Gewinn, Kosten, Preise, Limits, Kapazität.
- Eine Tabelle mit Szenarien wirft immer neue „und wenn …“-Fragen auf.
- Ein vorhandener Rechner rechnet richtig, aber seine Diagramme versteht niemand.
- Nicht für laufende Kennzahlen einer App ([admin-view](../admin-view/SKILL.md)) und nicht für eine einmalige Frage, die ein Satz beantwortet. Wer die Formeln selbst ändern will, braucht eine Tabellenkalkulation.

## Grundsatz: Erst die Antwort, dann die Regler

Der Rechner beantwortet **eine** Frage mit **einer** Zahl. Alles andere erklärt, woher sie kommt und was sie ändert. Ein Diagramm, das man erklären muss, wird vereinfacht, nicht beschriftet.

## Ablauf

1. **Fragen klären** nach [questions.md](references/questions.md). Zahlen erst selbst nachschlagen, dann höchstens die drei Fragen stellen, die das Ergebnis kippen. Der Rest wird eine sichtbare Annahme.
2. **Zahlen sortieren.** Belegt ist nur, was eine Quelle und ein Datum hat. Alles andere ist eine Annahme mit Grund und bekommt einen Regler. Aufschreiben, was fehlt.
3. **Rechnung zuerst.** Als reine Funktion, noch ohne Oberfläche. Einen Fall **unabhängig gegenrechnen** (anderer Weg, z. B. je Plan einzeln in einem kleinen Skript), dazu einen sehr kleinen und einen sehr großen.
4. **Vorlage füllen.** [template.html](references/template.html) kopieren und anpassen (siehe „Die Vorlage“).
5. **Prüfen** in 390 px und breit, hell und dunkel: jeden Regler an beide Enden, jede Diagrammansicht, Summe der Anteile, kein seitliches Scrollen und nichts abgeschnitten (`overflow-x:clip` versteckt Überstehendes, also auch in den Bildern nachsehen), keine Fehler in der Konsole. Die Bilder ansehen.
6. **Zeigen und nachbessern.** Ergebnis in einem Satz nennen, dazu was belegt und was geschätzt ist. Versteht die Person etwas nicht, die Darstellung ändern statt sie im Chat zu erklären.

**Ausliefern:** als Artefakt, wenn der Client eines anlegen kann, sonst als HTML-Datei; die Vorlage ist eine einzelne Datei und lädt nichts nach. Ein Artefakt bleibt privat. **Teilen oder veröffentlichen entscheidet der Mensch**, denn jeder mit Zugriff liest alle Zahlen im Quelltext.

## Regeln für die Darstellung

- **Die Antwort als große Zahl** ganz oben. Sie bleibt beim Scrollen stehen, damit man beim Schieben sieht, was passiert. Verlust heißt „Verlust“ und ist nicht nur rot.
- **Die Überschrift des Diagramms ist die Frage:** „Was passiert, wenn mehr Leute zahlen?“ statt „Umsatz nach Conversion“.
- **Zwei Linien statt vier.** Einnahmen und Kosten; die Fläche dazwischen ist Gewinn oder Verlust und so beschriftet. Einzelne Kostenarten gehören in die Schritte darunter.
- **Die Legende ist ein Satz** mit den aktuellen Werten: „Einnahmen … und Kosten …: Die Fläche dazwischen ist dein Gewinn.“
- **„Du bist hier“** markiert die eigene Einstellung im Diagramm.
- **Wohin das Geld geht, in Schritten:** Kunden zahlen − Steuer − Kosten = dir bleiben. Je Schritt ein Balken und ein Betrag.
- **Jeder Prozentwert auch absolut:** unter „4 %“ steht „200 zahlende Kunden“.
- **Zusammensetzung dort zeigen, wo die Frage entsteht:** direkt unter dem Regler ein Balken mit Anteil, Anzahl und Betrag je Teil, mit Link zu der Stelle, an der man die Verteilung einstellt.
- **Anteile ergeben immer 100 %.** Zieht man einen, passen sich die anderen an.
- **Den Fall am Limit zeigen:** Was bleibt, wenn alle Kunden ihr Limit ausreizen? Genau so benennen, nicht „schlimmster Fall“; weniger Kunden oder teurere Anbieter können schlimmer sein.
- **Belegt, angenommen, nicht enthalten** als drei getrennte Listen auf der Seite, nicht nur im Chat.
- **Zuerst fürs Handy:** Regler mit 44 px Höhe, Alltagswörter, keine Abkürzungen. Farbe nie als einziges Merkmal, Grafikfarben mit mindestens 3:1 Kontrast.

## Die Vorlage

[template.html](references/template.html) ist ein lauffähiger Rechner für eine erfundene Abo-App. Er zeigt alle Regeln oben.

| Stelle | Anpassen |
| --- | --- |
| `FACTS`, `PRICE_SOURCE` | belegte Werte mit Quelle und Datum |
| `PLANS`, `LIMIT` | Pläne oder andere Teile, die zusammen 100 % ergeben |
| `SLIDERS` | Annahmen mit Startwert, Grenzen, Grund und Übersetzung in etwas Greifbares |
| `AXES`, `TIERS` | Fragen des Diagramms, Stufen der Tabelle |
| `compute`, `netPrice`, `flow` | die Rechnung und ihre Schritte |
| `MISSING` | was nicht enthalten ist |
| `KEY`, `EXAMPLE` | eigener Name für gespeicherte Einstellungen; `EXAMPLE` erst auf `false`, wenn keine erfundene Zahl mehr übrig ist |
| `<title>`, `claude:search`, Texte im HTML, Farben in `:root` | Thema und Marke der Person |

Jede Zahl steht nur dort; die Listen der belegten und angenommenen Werte entstehen daraus. Hat die Frage keine Pläne, nach `PLÄNE` suchen: Der Kommentar steht an jeder Stelle, die dann entfällt oder (bei `compute`, `start`, `restore` und den Listen) gekürzt wird. Nicht mit Platzhaltern füllen.

Geht es nicht um Geld, bleiben große Zahl, Frage, zwei Linien (z. B. Bedarf und Kapazität) und „Du bist hier“.

**Nur selbst geschriebene Werte eintragen, fremde Daten vorher maskieren:** Die Texte der Konfiguration landen als HTML auf der Seite.

## Warnsignale

- Ein Diagramm mit vier Linien und einer Legende aus Fachwörtern.
- Ein Prozentwert, bei dem man selbst ausrechnen muss, wie viele das sind.
- Eine geschätzte Zahl steht neben einer belegten und sieht genauso aus.
- Der Startwert ist der schönste Fall, und niemand sagt es.
- Dieselbe Zahl steht in der Rechnung und noch einmal im Text.
- Zwanzig gleichrangige Regler. Neben dem Diagramm reichen drei, der Rest steht weiter unten.
- Die Rechnung wurde nur mit sich selbst verglichen.

## Als Maßstab

1. Versteht jemand ohne Vorwissen nach einem Blick, was die große Zahl sagt?
2. Kann er sagen, was im Diagramm gut und was schlecht ist, ohne zu fragen?
3. Hat jeder belegte Wert Quelle und Datum, jede Annahme einen Grund?
4. Steht auf der Seite, was nicht enthalten ist und was bleibt, wenn alle ihr Limit ausreizen?
5. Stimmt ein Fall mit einer unabhängigen Rechnung überein?
6. Lässt sich alles am Handy bedienen?

Die Fragen 1 und 2 beantwortet jemand, der nicht mitgebaut hat ([Fremdentest](../unslop-design/references/stranger-test.md)).

## Grenzen

- Der Ansatz stammt aus **einem** Fall: einem Kostenrechner für eine Abo-App, dessen erste Fassung mit mehreren Linien nicht verstanden wurde und dessen überarbeitete Fassung die Person gut fand. Ob er für andere Themen genauso trägt, ist nicht belegt.
- Ein Rechner macht Annahmen sichtbar, nicht wahr. Sobald es Messwerte gibt, ersetzen sie die Annahme.
- Steuern und Gebühren sind vereinfacht; das ersetzt keine Steuerberatung.

## Verwandte Skills

- [admin-view](../admin-view/SKILL.md): die eigenen Kosten und Kennzahlen im Betrieb sehen
- [payment-integration](../payment-integration/SKILL.md): Preise und Gebühren der Zahlungsanbieter
- [unslop-design](../unslop-design/SKILL.md): die Seite um den Rechner herum

## Quellen

Geprüft am 2027-01-01. Die Regeln für die Darstellung stammen aus dem Fall oben, nicht aus diesen Quellen.

- WCAG, Use of Color (Farbe nicht als einziges Merkmal): <https://github.com/w3c/wcag/blob/main/guidelines/sc/20/use-of-color.html>
- WCAG, Non-text Contrast (3:1 für Grafiken und Bedienelemente): <https://github.com/w3c/wcag/blob/main/guidelines/sc/21/non-text-contrast.html>
- WCAG, Target Size (mindestens 24 × 24 px; die 44 px sind strenger gewählt): <https://github.com/w3c/wcag/blob/main/guidelines/sc/22/target-size-minimum.html>
- Anleitung `pages` des Artefakt-Servers von Claude, im Client abgerufen (eine vollständige HTML-Datei, nur wenige erlaubte externe Quellen, neue Artefakte sind privat, `claude.hot` und `localStorage` für Einstellungen, `claude:search`)
- Skill `dataviz` aus Claude Code (Farben der Diagramme, mit dessen Prüfskript für hell und dunkel geprüft)
