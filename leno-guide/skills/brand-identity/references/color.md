# Farbe

Erst sehen, wie viel Farbe das Produkt braucht, dann die Palette bauen.

### COL-01 Farbbedarf am Produktentwurf messen
- **Wozu:** Die Palette passt zur Nutzung statt zum Farbfächer.
- **Wann:** Vor der Wahl einer Markenfarbe.
- **Wie:** (1) Zwei bis drei Hauptansichten in Graustufen bauen, oder die Ansichten aus APP-01 entfärben. (2) Markieren, wo Farbe eine Aufgabe hat: Link, Hauptknopf, Status, Auswahl. (3) Nur dort Farbe einsetzen. (4) Flächenanteil schätzen und als Regel festhalten.
- **Ergebnis:** Liste der Farbrollen mit Anteil.
- **Quelle:** Abgeleitet aus dem [Fall Perplexity](case-perplexity.md) (Mockups zeigten Farbe vor allem auf Links); Schritte sind eine Praxisregel, ohne geprüfte Quelle.

### COL-02 Hell und Dunkel als Kern
- **Wozu:** Beide Modi sind gleichwertig statt nachträglich umgedreht.
- **Wann:** Digitale Marken mit Produktoberfläche.
- **Wie:** (1) Zuerst zwei neutrale Paare festlegen: Grund und Text, hell und dunkel. (2) Dann einen Akzent, der auf beiden Gründen funktioniert, bei Bedarf je Modus eigener Wert. (3) Flächen und Linien ableiten. (4) Dieselbe Ansicht in beiden Modi nebeneinander prüfen.
- **Ergebnis:** Palette mit Rollen für beide Modi.
- **Quelle:** Abgeleitet aus dem [Fall Perplexity](case-perplexity.md) (Hell- und Dunkelmodus als Kern, Akzent für Knöpfe).

### COL-03 Vom Kategoriefarbton leicht abrücken
- **Wozu:** Setzt die Entscheidung aus DIR-05 für die Farbe um: eigenständig, ohne Vertrauen zu verspielen.
- **Wann:** Die Kategorie teilt eine Farbe und die Marke soll seriös bleiben.
- **Wie:** (1) Farbtöne der Wettbewerber aus STR-04 auf einem Farbkreis eintragen. (2) Den üblichen Ton in kleinen Schritten verschieben, nach beiden Seiten. (3) Fünf Stufen im Produkt zeigen. (4) Flimmernde und sehr satte Töne streichen. (5) Den ersten Schritt wählen, der sichtbar anders ist.
- **Ergebnis:** Markenfarbe mit Abstand zu den Wettbewerbern.
- **Quelle:** Abgeleitet aus dem [Fall Perplexity](case-perplexity.md) (weg vom Reflexblau, nur leicht); Schritte sind eine Praxisregel, ohne geprüfte Quelle.

### COL-04 Warme Gegentöne
- **Wozu:** Nimmt einer Technikmarke die Kälte und erweitert die Palette über das Produkt hinaus.
- **Wann:** Die Palette besteht nur aus Neutralen und einem kühlen Akzent.
- **Wie:** (1) Zwei bis drei warme Töne ergänzen, etwa Papier, Sand, Ton. (2) Für Marketing, Bilder und Druck vorsehen, nicht für Status. (3) Mit Grund und Akzent zusammen prüfen. (4) Regel notieren, wo sie nicht vorkommen.
- **Ergebnis:** Erweiterte Palette mit Einsatzorten.
- **Quelle:** Abgeleitet aus dem [Fall Perplexity](case-perplexity.md) (warme Töne gegen den typischen Technik-Look); Beispiele und Zahl sind eine Praxisregel, ohne geprüfte Quelle.

### COL-05 Verhältnis 60, 30, 10
- **Wozu:** Hält Farbe im Gleichgewicht.
- **Wann:** Farben stehen, aber Seiten wirken bunt oder leer.
- **Wie:** (1) 60 % neutrale Grundfarbe. (2) 30 % zweite Farbe für Navigation, Seitenleisten, Karten. (3) 10 % Akzent für Hauptknopf, Links, Wichtiges. (4) Entwurf stark verkleinern und Anteile schätzen. (5) Bei leisen Marken Akzent weiter senken.
- **Ergebnis:** Mengenregel mit Beispielseite.
- **Quelle:** [Vision Australia, 60-30-10](https://visionaustralia.org/business-consulting/digital-access/Creating-accessible-digital-colour-palettes-60-30-10-design-rule); Schritte 4 und 5 sind eine Praxisregel, ohne geprüfte Quelle.

### COL-06 Abstufungen in OKLCH
- **Wozu:** Gleiche Schritte wirken gleich hell, auch über Farbtöne hinweg.
- **Wann:** Aus wenigen Grundfarben werden Stufen und Zustände.
- **Wie:** (1) Grundfarben nach OKLCH umrechnen. (2) Helligkeit in Stufen ändern, Farbton halten, Buntheit zu den hellen und dunklen Enden hin senken, bis jede Stufe in sRGB liegt; sonst beschneidet der Browser die Farbe, und der Farbton kann kippen. (3) Zustände wie Hover relativ ableiten. (4) sRGB als Standard, P3 nur in `@media (color-gamut: p3)`. (5) Kontrast trotzdem messen (COL-07).
- **Ergebnis:** Farbstufen als Variablen.
- **Quelle:** [Evil Martians, OKLCH in CSS](https://evilmartians.com/chronicles/oklch-in-css-why-quit-rgb-hsl); das Senken der Buntheit ist eine Praxisregel, ohne geprüfte Quelle.

### COL-07 Kontrastmatrix
- **Wozu:** Lesbarkeit wird gemessen, nicht geschätzt.
- **Wann:** Vor Freigabe jeder Palette.
- **Wie:** (1) Tabelle aller erlaubten Paare aus Vorder- und Hintergrund, je Modus. (2) Text mindestens 4,5:1, großer Text (ab 18 pt, etwa 24 px, oder 14 pt fett, etwa 18,5 px) mindestens 3:1 (SC 1.4.3, Stufe AA). (3) Bedienelemente und nötige Grafikteile mindestens 3:1 zu angrenzenden Farben (SC 1.4.11, Stufe AA); das gilt auch für einen selbst gestalteten Fokusrahmen; der unveränderte Fokus des Browsers ist vom Kontrast ausgenommen, muss aber sichtbar sein. Gesperrte Bedienelemente sind ausgenommen. (4) Nicht runden: 4,499:1 ist nicht bestanden. (5) Durchgefallene Paare ändern oder verbieten. Logos sind ausgenommen, aber nicht, wenn der schwache Kontrast nur eine Gestaltungsentscheidung ist.
- **Ergebnis:** Matrix mit erlaubten Paaren.
- **Quelle:** [W3C, SC 1.4.3](https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html); [W3C, SC 1.4.11](https://www.w3.org/WAI/WCAG22/Understanding/non-text-contrast).

### COL-08 Farbe nie allein
- **Wozu:** Farbfehlsichtige und Graudrucke verlieren keine Information.
- **Wann:** Links, Status, Diagramme.
- **Wie:** (1) Jede Bedeutung mit Text, Symbol oder Form doppeln. (2) Links im Fließtext unterstreichen; unterscheiden sie sich nur in der Farbe, empfiehlt das W3C mindestens 3:1 zum umgebenden Text. (3) Farben auch in der Helligkeit unterscheiden. (4) Mit einem Simulator für Farbfehlsichtigkeit und in Graustufen prüfen.
- **Ergebnis:** Bestanden nach SC 1.4.1 (Stufe A).
- **Quelle:** [W3C, SC 1.4.1](https://www.w3.org/WAI/WCAG22/Understanding/use-of-color); [Smashing Magazine, Designing for Colorblindness](https://www.smashingmagazine.com/2024/02/designing-for-colorblindness/); Unterstreichen und Graustufen sind eine Praxisregel, ohne geprüfte Quelle.
