# Tools für Claude-Widgets

> Referenz aus dem Skill `claude-widgets`. Checkliste je Tool und ein Beispiel. Stand 2026-12-16; Quellen im Skill.

## Checkliste je Lese-Tool

- [ ] Beantwortet eine Widget-Frage in **einem Aufruf**, ohne Folgeaufrufe je Eintrag.
- [ ] `annotations.readOnlyHint: true` und `title` gesetzt; das Tool ändert wirklich nichts.
- [ ] Nur lesen: kein Parameter, der Methode, Pfad oder Abfrage frei wählt.
- [ ] `outputSchema` beschreibt die Antwort; das Ergebnis trägt `structuredContent`, das dazu passt, und eine kurze Textfassung in `content`.
- [ ] Oberste Ebene ist ein Objekt; Listen stehen darin (`items`), nicht als nackte Liste.
- [ ] Standardgrenze (z. B. `limit: 5`, Höchstwert 20) und ein Zeitfenster mit sinnvollem Standard.
- [ ] Zeiten als ISO 8601 mit Zeitzone, Zahlen als Zahlen, Status als feste Werte (`enum`).
- [ ] Je Eintrag ein https-Link in die eigene App, damit ein Tippen dort weitermacht.
- [ ] Datensparsam: standardmäßig Anzahlen und Titel, keine Namen Dritter, keine Gesundheits- oder Finanzwerte; Details nur per Parameter.
- [ ] Leeres Ergebnis ist ein normales Ergebnis (`items: []`), kein Fehler.
- [ ] Fehler mit klarer Meldung (z. B. „Kein Team gefunden“), nicht nur „Bad Request“.
- [ ] Antwortet schnell, auch für Nutzer mit vielen Daten.

## Checkliste je Schreib-Tool fürs Widget

- [ ] Eine Aktion je Tool (abhaken, zusagen), keine Sammel-Tools.
- [ ] `destructiveHint: true`, wenn das Tool Daten ändert oder löscht (Review-Kriterien); das Widget verlangt dann je nach Aktion „Tap again“.
- [ ] `idempotentHint: true`, wenn ein zweiter gleicher Aufruf nichts weiter ändert; ein doppeltes Tippen schadet dann nicht.
- [ ] Wenige Pflichtparameter, alle aus dem Lese-Ergebnis übernehmbar (Kennung des Eintrags), keine Rückfrage, kein Formular.
- [ ] Antwort mit dem neuen Zustand in `structuredContent`, damit das Widget ohne zweiten Aufruf aktualisiert.

## Beispiel: Lese-Tool

Allgemeines Beispiel „nächste Termine“, Form der Definition nach MCP-Spezifikation:

```json
{
  "name": "get_upcoming",
  "title": "Nächste Termine",
  "description": "Liefert die nächsten Termine über alle Bereiche des Nutzers, kompakt für einen schnellen Überblick.",
  "annotations": { "readOnlyHint": true, "openWorldHint": false },
  "inputSchema": {
    "type": "object",
    "properties": {
      "days": { "type": "integer", "minimum": 1, "maximum": 31, "default": 7 },
      "limit": { "type": "integer", "minimum": 1, "maximum": 20, "default": 5 }
    }
  },
  "outputSchema": {
    "type": "object",
    "required": ["items", "generatedAt"],
    "properties": {
      "generatedAt": { "type": "string", "format": "date-time" },
      "items": {
        "type": "array",
        "items": {
          "type": "object",
          "required": ["id", "title", "start", "url"],
          "properties": {
            "id": { "type": "string" },
            "title": { "type": "string" },
            "start": { "type": "string", "format": "date-time" },
            "location": { "type": "string" },
            "count": { "type": "integer", "description": "z. B. Zusagen" },
            "status": { "type": "string", "enum": ["planned", "cancelled"] },
            "url": { "type": "string", "format": "uri" }
          }
        }
      }
    }
  }
}
```

Ergebnis:

```json
{
  "content": [{ "type": "text", "text": "2 Termine in 7 Tagen. Nächster: Training A, Di 18:00, 12 Zusagen." }],
  "structuredContent": {
    "generatedAt": "2026-12-16T09:00:00+01:00",
    "items": [
      { "id": "s1", "title": "Training A", "start": "2026-12-16T18:00:00+01:00", "location": "Halle 1", "count": 12, "status": "planned", "url": "https://app.example.com/s/s1" },
      { "id": "s2", "title": "Training B", "start": "2026-12-18T17:30:00+01:00", "count": 9, "status": "planned", "url": "https://app.example.com/s/s2" }
    ]
  }
}
```

## Warnsignale

- Ein Widget braucht zwei oder mehr Aufrufe für eine Frage.
- Ein Lese-Tool hat keinen `readOnlyHint` oder kann auch schreiben.
- Die Antwort ist eine nackte Liste oder nur Text, den das Widget zerlegen muss.
- Die Antwort enthält Namen Dritter oder sensible Werte, obwohl das Widget nur Anzahlen zeigt.
- Ein Hint wurde gesenkt, damit ein Tippen reicht, obwohl das Tool Daten ändert.
- Der Server trennt bei wiederverwendetem Refresh-Token die ganze Verbindung, ohne Kulanzfenster.
