# Code-Smells und passende Refactorings

Katalog zum Skill [clean-code](../SKILL.md). Ein Smell ist ein Hinweis, kein Urteil: Erst prüfen, ob die Stelle sich wirklich schwer ändern lässt. Die Namen der Refactorings folgen Fowlers Katalog (deutsch, englischer Name in Klammern), damit man sie dort nachschlagen kann: <https://refactoring.com/catalog/>.

## Struktur und Größe

| Smell | Erkennen | Refactoring | Achtung |
| --- | --- | --- | --- |
| God-Modul | Datei mit vielen Gründen, sich zu ändern; Importe aus vielen Schichten; > ~400 Zeilen | Klasse bzw. Modul herauslösen (Extract Class), Funktion verschieben (Move Function); je Verantwortung eine Datei | Öffentliche Exporte zunächst in der alten Datei weiterreichen, damit Aufrufer und parallele Branches nicht brechen |
| Lange Funktion | > ~50 Zeilen, Kommentare als Abschnittsüberschriften | Funktion herauslösen (Extract Function), je Abschnitt eine benannte Funktion | Eine Abstraktionsebene je Funktion: Orchestrierung oben, Details darunter |
| Tiefe Verschachtelung | > 3 Ebenen Einrückung | Verschachtelte Bedingung durch Guard Clauses ersetzen (Replace Nested Conditional with Guard Clauses), Bedingung zerlegen (Decompose Conditional) | Normalfall zuletzt und ohne Einrückung |
| Lange Parameterliste | > 3–4 Parameter, oft gemeinsam weitergereicht | Parameter-Objekt einführen (Introduce Parameter Object), ganzes Objekt übergeben (Preserve Whole Object) | Das Objekt bekommt einen fachlichen Namen, keine `options`-Tasche für alles |
| Boolean-Parameter | `doThing(x, true)` schaltet Verhalten um | Parameter durch explizite Funktionen ersetzen (Remove Flag Argument) | Zwei Namen statt ein Schalter |
| Datenklumpen | dieselben Felder treten immer zusammen auf | Klasse oder Typ herauslösen (Extract Class), Parameter-Objekt | – |

## Verzweigung und Varianten

| Smell | Erkennen | Refactoring | Achtung |
| --- | --- | --- | --- |
| Wiederholter `switch` über Typ oder Anbieter | dieselbe Kaskade an mehreren Stellen | Bedingung durch Polymorphie ersetzen (Replace Conditional with Polymorphism); Adapter-Interface mit Registry oder Strategy | Erst ab zwei realen Varianten; Registry an einer Stelle beim Start befüllen |
| Magische Strings und Zahlen | Literale mit Bedeutung im Code verstreut | Magisches Literal durch Konstante ersetzen (Replace Magic Literal); Aufzählungstyp | Eine Definition, alle anderen importieren |
| Primitive Obsession | Kennungen, Beträge, Zustände als nackte Strings und Zahlen | Primitiv durch Objekt ersetzen (Replace Primitive with Object), eigener Typ mit Prüfung beim Erzeugen | Prüfung an der Grenze, danach dem Typ vertrauen |
| Spekulative Allgemeinheit | Schnittstelle mit einer Umsetzung, ungenutzte Parameter oder Haken „für später“ | Hierarchie einklappen (Collapse Hierarchy), Funktion inline (Inline Function), Parameter entfernen (Remove Parameter, im Katalog unter Change Function Declaration) | YAGNI: zurückbauen, bis die zweite Variante kommt; Ports an I/O-Grenzen bleiben auch mit einem Adapter |
| Falsche Abstraktion | gemeinsame Funktion mit Flags und Sonderfällen je Aufrufer | Funktion inline zurück an die Aufrufer (Inline Function), dann neu herauslösen, was wirklich gemeinsam ist | Duplikation ist billiger als die falsche Abstraktion |

## Kopplung und Abhängigkeiten

| Smell | Erkennen | Refactoring | Achtung |
| --- | --- | --- | --- |
| Kern kennt Adapter | Fachlogik importiert HTTP-Client, Datenbank, Dateisystem oder liest Umgebungsvariablen | Port (Schnittstelle) im Kern definieren, Adapter am Rand, Verdrahtung beim Start | Tests ersetzen den Adapter durch eine Attrappe |
| Zyklische Importe | A importiert B, B importiert A (auch über Umwege) | Gemeinsamen Teil in ein drittes Modul herauslösen, oder Abhängigkeit über einen Port umdrehen | Barrel-Dateien prüfen, sie verstecken Zyklen oft |
| Feature Envy | Funktion arbeitet vor allem mit Daten eines anderen Moduls | Funktion verschieben (Move Function) dorthin, wo die Daten liegen | – |
| Shotgun Surgery | eine fachliche Änderung braucht Edits in vielen Dateien | Funktion bzw. Feld verschieben, bis was sich gemeinsam ändert zusammenliegt | Gegenteil von Divergent Change: Datei mit vielen Gründen, sich zu ändern → aufteilen |
| Globaler Zustand | veränderliche Modulvariablen, Singletons mit Zustand | Variable kapseln (Encapsulate Variable), Zustand als Parameter oder Objekt hineinreichen | Uhr, Zufall und Konfiguration ebenso hineinreichen |

## Fehler und Daten

| Smell | Erkennen | Refactoring | Achtung |
| --- | --- | --- | --- |
| Verschluckter Fehler | leeres `catch`, `except: pass`, Fehler nur geloggt und weitergelaufen | Fehler behandeln oder mit Kontext weiterreichen; Fehlerart einführen | Nie stilles Weiterlaufen mit halbem Zustand |
| Fehler als Text | Aufrufer prüfen Fehlermeldungen mit `includes`/Regex | Typisierte Fehler (Klasse, Code, Ergebnis-Typ) | Die Grenze bildet Fehlerart auf Antwort ab (z. B. HTTP-Status) |
| Doppelte Validierung | dieselbe Prüfung in Handler, Service und Speicher | Validierung an der Systemgrenze, geprüfter Typ nach innen | – |
| Kommentar erklärt Was | Kommentar wiederholt den Code oder überbrückt schlechte Namen | Funktion herauslösen bzw. umbenennen (Rename Variable; Rename Function im Katalog unter Change Function Declaration), Kommentar löschen | Warum-Kommentare (Grund, Grenze, Verweis) bleiben |

## Reihenfolge beim Aufräumen eines großen Moduls

1. Charakterisierungstests für das öffentliche Verhalten, falls sie fehlen.
2. Reine Funktionen (ohne Seiteneffekte) in neue Dateien verschieben; alte Datei reicht die Exporte weiter.
3. Seiteneffekte (I/O, Umgebung, Zeit) an den Rand ziehen, Kern bekommt Werte oder Ports.
4. Wiederholte Verzweigungen über Varianten durch Adapter und Registry ersetzen, wenn mindestens zwei Varianten existieren.
5. Weiterreichende Exporte entfernen, sobald alle Aufrufer umgestellt sind.
6. Skill für Architektur und Erweiterungspunkte nachziehen.

Jeder Punkt ist mindestens ein eigener Commit mit grünen Tests.
