# Learnings-Log: mobile PWA

Was sich in echten Projekten gezeigt hat, neueste oben. Die gültige Regel steht im verlinkten Skill; dieses Log hält fest, woher sie kommt und wie sicher sie ist. Wie ein Eintrag entsteht: [Lernschleife](../SKILL.md#lernschleife).

## Format

Je Erkenntnis ein Abschnitt mit genau diesen vier Zeilen, ohne Namen, Adressen oder Code aus dem Projekt (ein Test prüft die Form):

```markdown
### JJJJ-MM-TT – <Befund in einem Satz>

- **Gezeigt:** was passiert ist, auf welchem Gerät oder in welcher Umgebung
- **Regel:** was daraus folgt → Link auf den Skill des Sets
- **Nachweis:** Gerät | Emulation | Doku | Bericht – womit genau
- **Stand:** gültig | zu prüfen – was noch fehlt | überholt – wodurch
```

**Nachweis:** „Gerät“ heißt am echten Handy beobachtet, „Emulation“ im Browser nachgestellt, „Doku“ beim Hersteller oder in der Norm, „Bericht“ aus einem Forum oder Artikel.

## Einträge

### 2027-01-01 – Auf iOS 26.1 lässt sich das Aufrufmenü womöglich nicht mehr unterdrücken

- **Gezeigt:** Laut einem Bericht wirkt `-webkit-touch-callout: none` dort nicht mehr.
- **Regel:** Nicht allein auf diese Eigenschaft bauen, am Gerät prüfen → [mobile-pwa-gestures](../../mobile-pwa-gestures/SKILL.md)
- **Nachweis:** Bericht – ein Beitrag im Apple-Entwicklerforum, ohne Antwort
- **Stand:** zu prüfen – langes Drücken auf Links und Bilder am iPhone mit aktuellem iOS

### 2027-01-01 – Auf iOS 26.0 bleibt der sichtbare Bereich nach dem Schließen der Tastatur hängen

- **Gezeigt:** Berichte über falsche Werte von `visualViewport` nach dem Schließen.
- **Regel:** Werte des sichtbaren Bereichs nur bei offener Tastatur verwenden → [mobile-pwa-keyboard](../../mobile-pwa-keyboard/SKILL.md)
- **Nachweis:** Bericht – Beiträge im Apple-Entwicklerforum, dort ohne bestätigte Behebung
- **Stand:** zu prüfen – ob aktuelle iOS-Versionen es noch zeigen

### 2026-12-30 – Ein fokussiertes Feld heißt nicht, dass die Tastatur offen ist

- **Gezeigt:** Die untere Leiste verschwand, sobald ein Feld den Fokus hatte, auch ohne Tastatur.
- **Regel:** Leiste erst ausblenden, wenn Fokus und deutlich kleinerer sichtbarer Bereich zusammenkommen → [mobile-pwa-keyboard](../../mobile-pwa-keyboard/SKILL.md)
- **Nachweis:** Emulation – Tests mit nachgestelltem `visualViewport`
- **Stand:** zu prüfen – Grenzwert von 150 px an kleinen Geräten im Querformat

### 2026-12-29 – Vorschläge zu „@“ lagen hinter der Tastatur

- **Gezeigt:** Die Liste schwebte unter dem Textfeld und endete still nach sechs Einträgen; gesuchte Einträge waren nicht erreichbar.
- **Regel:** Liste über das Feld oder in den Fluss, scrollbar und vollständig → [mobile-pwa-keyboard](../../mobile-pwa-keyboard/SKILL.md)
- **Nachweis:** Emulation – nachgestellt mit Touch-Ereignissen und verkleinertem sichtbaren Bereich
- **Stand:** gültig

### 2026-12-29 – Fenster von unten und Tastatur vertragen sich nicht

- **Gezeigt:** Formulare als Bottom Sheet wurden von der Tastatur verdeckt; Menü und Profil oben waren mit dem Daumen schlecht erreichbar.
- **Regel:** Eigene Seiten mit „Zurück“ und eine untere Leiste im Fluss → [mobile-pwa](../SKILL.md)
- **Nachweis:** Gerät – Rückmeldung eines Nutzers nach täglicher Verwendung
- **Stand:** gültig

### 2026-12-29 – Die Zurück-Taste verließ die Ansicht, statt das Menü zu schließen

- **Gezeigt:** Ein Menü aus langem Drücken hatte keinen Verlaufseintrag; eine Meldung mit „Rückgängig“ lag außerdem hinter der unteren Leiste.
- **Regel:** Ein Verlaufseintrag je Ebene, Meldungen über der Leiste → [mobile-pwa-layers](../../mobile-pwa-layers/SKILL.md)
- **Nachweis:** Emulation – Befund eines unabhängigen Reviews
- **Stand:** gültig

### 2026-12-28 – Langes Drücken markierte die ganze Oberfläche

- **Gezeigt:** Unter dem Finger öffnete sich ein Menü mit leerer Fläche; das Gerät markierte daraufhin alles daneben.
- **Regel:** Auswahl von außen nach innen sperren, Inhalte ausnehmen → [mobile-pwa-gestures](../../mobile-pwa-gestures/SKILL.md)
- **Nachweis:** Gerät – Fehler vom Nutzer gemeldet; die Lösung ist bisher nur in der Emulation geprüft
- **Stand:** zu prüfen – Verhalten der Lösung in iOS Safari

### 2026-12-28 – Beim Wischen war nicht erkennbar, was passiert

- **Gezeigt:** Die Zeile schob sich zur Seite, ohne Ziel und Auslösepunkt zu zeigen.
- **Regel:** Schwelle sichtbar machen und die Wirkung des Loslassens nennen → [mobile-pwa-gestures](../../mobile-pwa-gestures/SKILL.md)
- **Nachweis:** Gerät – Rückmeldung eines Nutzers; die Lösung in der Emulation geprüft
- **Stand:** gültig

### 2026-12-26 – Ein stummes Fenster verhinderte das Öffnen aus der Meldung

- **Gezeigt:** Der Service Worker wartete zu lange auf Antwort offener Fenster; danach erlauben Browser `openWindow` nicht mehr sicher.
- **Regel:** Höchstens 500 ms warten, dann ein neues Fenster öffnen → [mobile-pwa-push](../../mobile-pwa-push/SKILL.md)
- **Nachweis:** Emulation – Befund eines Reviews, Test des Service Workers
- **Stand:** zu prüfen – Wirkung an echten Geräten, besonders in Firefox

### 2026-12-24 – Der Fuß eines Menüs blieb nach dem Tippen mitten im Inhalt stehen

- **Gezeigt:** Ein klebender Fuß rückte um die Höhe der Tastatur nach oben; auf dem iPhone blieb er dort, und er verdeckte die Filter.
- **Regel:** Feld nach oben, Fuß fest, keine Rechnung mit hängenden Werten → [mobile-pwa-keyboard](../../mobile-pwa-keyboard/SKILL.md)
- **Nachweis:** Gerät – Screenshots vom iPhone
- **Stand:** gültig

### 2026-12-24 – Unter klebenden Überschriften schien Inhalt durch

- **Gezeigt:** Die Überschrift klebte am Innenabstand statt an der Kante; im Spalt war eine Karte zu sehen.
- **Regel:** Innenabstand ausgleichen, volle Breite, Fokusring innen → [mobile-pwa-layers](../../mobile-pwa-layers/SKILL.md)
- **Nachweis:** Gerät – Screenshots vom iPhone
- **Stand:** gültig

### 2026-12-01 – Wischen brach auf Touch-Geräten ab

- **Gezeigt:** Der Zeiger wurde bei jeder Bewegung neu gebunden, und `lostpointercapture` von Kindern beendete die Geste.
- **Regel:** Einmal binden, sobald die Richtung feststeht; nur das eigene Ereignis beachten → [mobile-pwa-gestures](../../mobile-pwa-gestures/SKILL.md)
- **Nachweis:** Emulation – Tests der Geste mit Touch-Zeiger
- **Stand:** gültig
