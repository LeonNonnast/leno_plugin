# Seitenprüfung

Technische Prüfungen für eine Landing- oder Produktseite, nach dem [Fremdentest](stranger-test.md). Gehört zum Skill [unslop-design](../SKILL.md). Eine Zeile gilt nur, wenn die Seite das Element hat.

| Prüfung | Wie | Was sie fängt |
| --- | --- | --- |
| Fenstergrößen | Reihe von kleinem Handy bis sehr breitem Bildschirm, nicht nur zwei Stufen | Überschrift liegt nur in bestimmten Breiten über dem Bild |
| Kein Text über Bild oder Objekt | Rechtecke von Text und Objekt je Größe vergleichen | Überlappung, die auf einem einzelnen Screenshot nicht auffällt |
| Erste Sekunde | Bild aufnehmen, **bevor** das 3D-Objekt oder Video geladen ist, bei gedrosseltem Netz (Drosseln: Ergänzung) | leerer Platz, Sprünge, Überlappung vor dem Laden |
| Echtes Scrollen | mit Radereignissen scrollen, langsam und schnell, hinunter und hinauf; nicht zu Stationen springen | übersprungene Stationen, rückwärts laufende Bewegung |
| Bewegung aus | `prefers-reduced-motion: reduce` emulieren | Animation läuft trotzdem; Inhalt erscheint ohne Animation nie |
| Hell und dunkel | beide Farbschemata | unlesbarer Text, unsichtbares Objekt |
| Lesbar ohne Animation | Text steht im HTML, auch ohne laufende Skripte (ohne Skripte: Ergänzung) | Inhalt, den nur die Animation erzeugt |
| Auffindbar | Titel, Beschreibung, Sitemap; indexierbar (Ergänzung) | Seite fehlt in Suche oder erscheint ohne Beschreibung |
| Barrierefreiheit (Ergänzung) | Kontrast, Tastaturbedienung, Textalternativen | Seite für einen Teil der Menschen nicht nutzbar |
| [Welcome-Probe](welcome.md) | Einladung öffnen, per Tastatur ausprobieren, Folge mit Screenreader prüfen, zurücksetzen, Probe überspringen | falscher Einstieg, stumme Statusänderung, Sackgasse oder eine unerwartete echte Aktion |

`llms.txt` ist höchstens ein Zusatz für andere Dienste: Die Google-Suche nutzt die Datei laut eigener Doku nicht, auch nicht für ihre KI-Funktionen, und verlangt kein besonderes Markup für KI.

## Gegenprobe

Jede neue Prüfung muss einmal rot gewesen sein:

1. Den Fehler, den sie finden soll, absichtlich einbauen (z. B. die Überschrift über das Objekt schieben).
2. Prüfung laufen lassen: Sie muss scheitern, und zwar aus diesem Grund.
3. Fehler zurücknehmen, Prüfung läuft durch.

Bleibt sie in Schritt 2 grün, prüft sie etwas anderes, als ihr Name sagt. Kommt ein behobener Fehler zurück, fehlt oft ein Zustand (Größe, Zeitpunkt, Scrolltempo): die Prüfung um ihn erweitern, nicht nur den Fehler erneut beheben.

## Bericht

- Bilder: Handy, normal, sehr breit; hell und dunkel; Bewegung aus; erste Sekunde.
- **Nicht geprüft:** ausdrücklich auflisten.
- Für das echte Gerät: Seite öffnen, schnell scrollen, zurückscrollen, drehen, Hauptknopf tippen (Auswahl: Ergänzung).
