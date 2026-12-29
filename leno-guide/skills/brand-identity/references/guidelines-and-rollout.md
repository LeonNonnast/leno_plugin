# Leitfaden, Rechte, Einführung

Keine Rechtsberatung. Anmeldung, Lizenzkauf und rechtliche Bewertung bleiben beim Menschen und bei Fachleuten.

### GOV-01 Leitfaden auf einer Seite zuerst
- **Wozu:** Der Leitfaden wird genutzt statt abgelegt.
- **Wann:** Sobald Zeichen, Schrift und Farbe stehen.
- **Wie:** (1) [Vorlage](brand-template.md) ausfüllen. (2) Jede Regel mit Grund und Beispiel. (3) Dateien direkt verlinken. (4) Erst erweitern, wenn eine Frage zweimal kommt.
- **Ergebnis:** `docs/brand.md` oder gleichwertig im Projekt.
- **Quelle:** Praxisregel, ohne geprüfte Quelle.

### GOV-02 Design-Tokens
- **Wozu:** Ein Ort für Werte, aus dem Design und Code lesen.
- **Wann:** Die Marke geht in ein Produkt.
- **Wie:** (1) Datei `brand.tokens.json` anlegen. (2) Je Token `$value`; `$type` am Token oder geerbt von der Gruppe, `$description` nach Bedarf (Form der Werte im Beispiel unten). (3) Grundwerte (Farbe blau-500) von Rollen (Link) trennen, Rollen verweisen mit `{gruppe.token}`. (4) Farbe, Schrift, Maß, Dauer und Kurve aufnehmen. (5) CSS-Variablen daraus erzeugen, nie von Hand doppelt pflegen.
- **Ergebnis:** Token-Datei und erzeugte Variablen.
- **Quelle:** [Design Tokens Format Module 2025.10](https://w3c.github.io/cg-reports/design-tokens/CG-FINAL-format-20251028/) (Bericht einer Community Group, kein W3C-Standard); Trennung und Erzeugung sind eine Praxisregel, ohne geprüfte Quelle.

Beispiel mit erfundenen Werten: Farbe als Objekt, Dauer als Wert mit Einheit (`ms` oder `s`), Kurve als vier Zahlen, Rolle als Verweis. Maße haben dieselbe Form wie Dauern, mit `px` oder `rem`.

```json
{
  "color": {
    "$type": "color",
    "blue-500": { "$value": { "colorSpace": "srgb", "components": [0.1, 0.45, 0.91] } },
    "link": { "$value": "{color.blue-500}", "$description": "Links im Fließtext" }
  },
  "motion": {
    "fast": { "$type": "duration", "$value": { "value": 110, "unit": "ms" } },
    "standard": { "$type": "cubicBezier", "$value": [0.2, 0, 0.38, 0.9] }
  }
}
```

### GOV-03 Vorprüfung auf ältere Marken
- **Wozu:** Findet offensichtliche Konflikte, bevor Geld in den Entwurf fließt.
- **Wann:** Für Name und Zeichen vor der Freigabe und vor jeder Anmeldung.
- **Wie:** (1) Identische und ähnliche Schreibweisen im DPMAregister suchen; es hat keine Ähnlichkeitssuche. (2) EUIPO eSearch plus, TMview, WIPO Madrid Monitor und Global Brand Database ergänzen. (3) Bildbestandteile über die Wiener Klassifikation suchen. (4) Suchmaschinen, Handelsregister und Verzeichnisse prüfen, denn auch nicht eingetragene Rechte zählen. (5) Treffer der Person vorlegen, Bewertung durch Fachleute. Das DPMA prüft bei der Anmeldung nicht, ob es ähnliche Marken gibt.
- **Ergebnis:** Rechercheprotokoll mit Datum, Suchbegriffen und Treffern.
- **Quelle:** [DPMA, Trade mark search](https://www.dpma.de/english/trade_marks/trade_mark_search/index.html); [USPTO, Comprehensive clearance search](https://www.uspto.gov/trademarks/search/comprehensive-clearance-search-similar-trademarks).

### GOV-04 Lizenzliste
- **Wozu:** Keine Schrift und kein Bild ohne passendes Recht.
- **Wann:** Vor der Festlegung auf Schrift, Bild oder Klang.
- **Wie:** (1) Je Teil Quelle, Lizenz, Nutzung (Desktop, Web, App, Server), Nutzerzahl, Seitenaufrufe, Inhaber und Kosten eintragen. (2) Klären, wer kauft; wer Text ändert oder die Schrift im Web nutzt, braucht meist eine eigene Lizenz. (3) Bei der SIL Open Font License: Logos und kommerzielle Nutzung sind erlaubt; geänderte Fassungen brauchen bei reserviertem Namen einen neuen, Teilmengen gelten als Änderung, Umwandlung des Formats in der Regel auch; Ausnahme ist die reine WOFF-Kompression ohne geänderte Schriftdaten und Metadaten. (4) Kauf gibt der Mensch frei.
- **Ergebnis:** Lizenztabelle im Leitfaden.
- **Quelle:** [Creative Bloq, Font licensing](https://creativebloq.com/features/font-licensing); [SIL OFL-FAQ, Kopie bei CTAN](https://ctan.math.washington.edu/tex-archive/fonts/gentium-sil/GentiumBook/OFL-FAQ.txt) (gelesene Fassung 1.1-update7, November 2023; vor Nutzung aktuelle FAQ lesen).

### GOV-05 Zuständigkeit und Versionen
- **Wozu:** Der Leitfaden bleibt aktuell und glaubwürdig.
- **Wann:** Mehr als eine Person arbeitet mit der Marke.
- **Wie:** (1) Je Abschnitt eine verantwortliche Person sichtbar nennen. (2) Was sich oft ändert, vierteljährlich prüfen, Stabiles jährlich. (3) Jede Änderung mit Versionsnummer und einem Satz festhalten. (4) Häufige Suchen ohne Treffer als Lücke behandeln.
- **Ergebnis:** Zuständigkeiten und Änderungsliste.
- **Quelle:** [Fabrik, Online brand guidelines](https://fabrikbrands.com/insights/strategy/online-brand-guidelines?print=print); Schritt 4 ist eine Praxisregel, ohne geprüfte Quelle (Fabrik empfiehlt nur, Suchen und Aufrufe zu beobachten).

### GOV-06 Einführung in Stufen
- **Wozu:** Kein Nebeneinander von alter und neuer Marke über Monate.
- **Wann:** Eine bestehende Marke wird ersetzt.
- **Wie:** (1) Alle Berührungspunkte auflisten: Website, Produkt, App-Stores, Anzeigen, Profile, Doku. (2) Stufenweise oder an einem Stichtag entscheiden. (3) Zuerst intern informieren und Fragen beantworten. (4) Je Punkt Zuständige, Datum, Datei. (5) Rückweg festlegen. (6) Nach dem Start Reste suchen.
- **Ergebnis:** Einführungsplan mit Liste und Datum.
- **Quelle:** [Ramotion, Rebranding Checklist](https://www.ramotion.com/blog/rebranding-checklist/); Schritt 6 ist eine Praxisregel, ohne geprüfte Quelle.

### GOV-07 Dateipaket
- **Wozu:** Niemand sucht oder baut das Logo nach.
- **Wann:** Bei Übergabe.
- **Wie:** (1) Ordner je Kapitel, englische Dateinamen mit Fassung und Farbe. (2) SVG als Quelle, PNG nur abgeleitet. (3) Formate, Farbwerte und Umfang vorab vereinbaren. (4) Kurze Datei „welche wofür“. (5) Stichprobe: eine unbeteiligte Person baut damit eine Folie.
- **Ergebnis:** Paket im Repo oder gemeinsamer Ablage.
- **Quelle:** [G2, The Logo Design Process](https://www.g2.com/articles/logo-design-process) (Schritt 3); übrige Schritte sind eine Praxisregel, ohne geprüfte Quelle.
