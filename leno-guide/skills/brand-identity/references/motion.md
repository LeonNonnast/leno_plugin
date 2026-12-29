# Bewegung und Logo-Animation

Bewegung zeigt, wie sich die Marke verhält. Sie entsteht aus der Form des Zeichens und der Aufgabe im Produkt.

### MOT-01 Bewegung aus der Form ableiten
- **Wozu:** Die Animation gehört zu diesem Zeichen und zu keinem anderen.
- **Wann:** Logo-Animation, sobald die Form steht oder als Probe (SYM-06).
- **Wie:** (1) Zeichen in seine Teile zerlegen. (2) Achsen, Schichten und Schnittpunkte benennen. (3) Fragen, welcher Gegenstand sich so bewegt (Kartei, Buch, Fenster). (4) Eine Hauptbewegung wählen und nur sie ausarbeiten.
- **Ergebnis:** Bewegungsidee in einem Satz und Skizze der Phasen.
- **Quelle:** Abgeleitet aus dem [Fall Perplexity](case-perplexity.md) (Tiefe im Sternchen erinnert an eine drehende Rollkartei); Ablauf ist eine Praxisregel, ohne geprüfte Quelle.

### MOT-02 Animation an eine Handlung binden
- **Wozu:** Die Marke erscheint, wenn der Mensch etwas tut, und überbrückt Wartezeit.
- **Wann:** Produkt mit Eingabe, Suche oder Ladezustand.
- **Wie:** (1) Auslöser wählen, etwa das Ende der Eingabe. (2) Startelement auf dem Bildschirm bestimmen, etwa den Cursor. (3) Von dort zum Zeichen überleiten. (4) Schleife für die Wartezeit und einen Abschluss festlegen. (5) Kommt das Ergebnis früher, sofort beenden.
- **Ergebnis:** Ablauf mit Auslöser, Übergang, Schleife, Ende.
- **Quelle:** Abgeleitet aus dem [Fall Perplexity](case-perplexity.md) (Cursor startet die Ladeanimation, die das Sternchen aufbaut); Schritte 4 und 5 sind eine Praxisregel, ohne geprüfte Quelle.

### MOT-03 Phasenplan (Storyboard)
- **Wozu:** Timing wird besprochen, bevor jemand animiert.
- **Wann:** Vor jeder Logo-Animation.
- **Wie:** (1) Wenige Schlüsselbilder zeichnen, so wenige wie möglich. (2) Je Bild Zeit, sichtbare Teile und wohin der Blick geht notieren. (3) Teile nacheinander bewegen, damit keine Handlung mit einer anderen konkurriert. (4) Folgeteile leicht verzögern. (5) Letztes Bild ist exakt das ruhende Logo.
- **Ergebnis:** Storyboard mit Zeiten.
- **Quelle:** [IBM Design Language, Classic principles](https://www.ibm.com/design/language/animation/classic-principles); Schritt 5 ist eine Praxisregel, ohne geprüfte Quelle.

### MOT-04 Produktiv oder ausdrucksstark
- **Wozu:** Trennt Arbeitsbewegung von großen Momenten.
- **Wann:** Marke mit Produkt und Marketing.
- **Wie:** (1) Alle Bewegungen auflisten. (2) Produktiv: Knopf, Aufklappen, Tabelle, also schnell und unauffällig. (3) Ausdrucksstark: neue Seite, wichtigste Aktion, Systemmeldung. (4) Je Klasse eigene Kurven und Dauern (MOT-05).
- **Ergebnis:** Zuordnung jeder Bewegung.
- **Quelle:** [Carbon Design System, Motion](https://carbondesignsystem.com/elements/motion/overview/).

### MOT-05 Dauer und Kurven als Werte
- **Wozu:** Alle bauen dieselbe Bewegung.
- **Wann:** Sobald Bewegung in Code oder Vorlagen geht.
- **Wie:** (1) Drei bis sechs Dauern festlegen; Carbon nutzt 70, 110, 150, 240, 400 und 700 ms, von Knopf bis Hintergrund. (2) Zwei bis drei Kurven: Standard, Eintritt, Austritt; bei Carbon produktiv (0.2, 0, 0.38, 0.9), (0, 0, 0.38, 0.9), (0.2, 0, 1, 0.9), ausdrucksstark (0.4, 0.14, 0.3, 1), (0, 0, 0.3, 1), (0.4, 0.14, 1, 1). (3) Größere Wege und Flächen länger. (4) Als Tokens ablegen (GOV-02).
- **Ergebnis:** Tabelle mit Namen, Wert und Einsatz.
- **Quelle:** [Carbon Design System, Motion](https://carbondesignsystem.com/elements/motion/overview/); [designsystems.com, Motion in your system](https://designsystems.com/5-steps-for-including-motion-design-in-your-system/).

### MOT-06 Zwölf Prinzipien, auf die Marke angewendet
- **Wozu:** Gibt der Bewegung einen Charakter statt Zufall.
- **Wann:** Die Animation läuft, wirkt aber mechanisch oder albern.
- **Wie:** Der Reihe nach prüfen: (1) Schnell anlaufen, weich auslaufen, ohne langes Nachziehen. (2) Nebenbewegung stützt die Hauptbewegung. (3) Gewicht passt zur Form. (4) Verformung und Nachfedern nur, wenn STR-01 verspielt ist; IBM vermeidet beides. (5) Höchstens ein Moment der Überraschung.
- **Ergebnis:** Überarbeitete Fassung mit notierten Änderungen.
- **Quelle:** [IBM Design Language, Classic principles](https://www.ibm.com/design/language/animation/classic-principles); Schritt 4 (Ausnahme) und die Zahl in Schritt 5 sind eine Praxisregel, ohne geprüfte Quelle.

### MOT-07 Ruhige Fassung und Grenzen
- **Wozu:** Bewegung schadet niemandem und lenkt nicht ab.
- **Wann:** Für jede Bewegung im Web, Pflichtprüfung.
- **Wie:** (1) Bei `prefers-reduced-motion: reduce` Standbild oder Überblendung zeigen. (2) Was von selbst startet, länger als fünf Sekunden läuft und neben anderem Inhalt steht, braucht Pause, Stopp oder Ausblenden (SC 2.2.2, Stufe A); eine Ladeanimation kann ausgenommen sein, wenn in dieser Phase niemand etwas bedienen kann und die Seite ohne sie eingefroren oder defekt wirken könnte, oder wenn sie allein auf der Seite steht. (3) Nie mehr als dreimal je Sekunde blitzen (SC 2.3.1, Stufe A). (4) Durch Bedienung ausgelöste, nicht nötige Bewegung abschaltbar machen (SC 2.3.3, Stufe AAA).
- **Ergebnis:** Ruhige Fassung je Animation und Prüfvermerk.
- **Quelle:** W3C: [SC 2.2.2](https://www.w3.org/WAI/WCAG22/Understanding/pause-stop-hide), [SC 2.3.1](https://www.w3.org/WAI/WCAG22/Understanding/three-flashes-or-below-threshold), [SC 2.3.3](https://www.w3.org/WAI/WCAG22/Understanding/animation-from-interactions).

### MOT-08 Bewegungsvorlagen für Social Media
- **Wozu:** Auch wer nicht animieren kann, baut Beiträge in Markenbewegung.
- **Wann:** Regelmäßige Beiträge oder Ankündigungen.
- **Wie:** (1) Drei wiederkehrende Beitragsarten wählen. (2) Je Art eine Vorlage, in der nur Text und Bild getauscht werden. (3) Formate je Plattform ableiten. (4) Kurven und Dauern aus MOT-05 fest einbauen.
- **Ergebnis:** Vorlagensatz mit kurzer Anleitung.
- **Quelle:** [Jitter, Perplexity](https://jitter.video/customers/perplexity) (wiederverwendbare Vorlagen, Herstellerbericht); Zahl und Schritt 4 sind eine Praxisregel, ohne geprüfte Quelle.

### MOT-09 Übergabe an die Entwicklung
- **Wozu:** Die gebaute Bewegung entspricht dem Entwurf.
- **Wann:** Bewegung wird programmiert.
- **Wie:** (1) Zeitstrahl mit Dauer und Überlappung zeichnen. (2) Je Element Start- und Endwerte für Deckkraft, Größe, Position und Farbe nennen. (3) Einheitlich benennen, etwa „Card-Fade-In“. (4) Gebaute Fassung neben dem Entwurf ansehen.
- **Ergebnis:** Spezifikation mit Zeitstrahl und Werten.
- **Quelle:** [designsystems.com, Motion in your system](https://designsystems.com/5-steps-for-including-motion-design-in-your-system/); Schritt 4 ist eine Praxisregel, ohne geprüfte Quelle.
