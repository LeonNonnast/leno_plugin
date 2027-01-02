---
name: add-object-type
description: Einen neuen Objekttyp für smr anlegen oder einen bestehenden ändern, also festlegen, wie eine Art von Objekt im Repo erkannt, ausgelesen, geprüft, erzeugt und dargestellt wird. Verwenden, wenn etwas Neues sichtbar werden soll, z. B. „Todos sichtbar machen“, „ADRs in der Übersicht zeigen“, „neuer Objekttyp“, „Objekttyp ändern“.
---

# Neuen Objekttyp anlegen

Grundlage ist das Feature [object-model](../../../docs/features/F-0007-object-model.md): Jeder Objekttyp ist ein Adapter mit Erkennen, Auslesen, Prüfen und Erzeugen in der CLI und Darstellen im Client. Ein neuer Typ folgt demselben Muster und bringt immer dasselbe Paket mit.

## Leitfragen

Vor dem Schreiben mit der Person klären:

1. Was ist das Objekt, und wozu soll es sichtbar werden?
2. Woran ist es erkennbar, und was davon lässt sich ableiten (Dateiname, Ablage, Syntax, Kopf)?
3. Welche Angaben gehören dazu, und woher kommt jede einzelne?
4. Mit welchen anderen Objekten hängt es zusammen, und wo steht dieser Bezug schon?
5. Was soll die Darstellung zeigen: welche Kennzahlen, welche Interaktion, welches Klickziel?

## Paket je Objekttyp

Der Reihe nach abhaken:

- [ ] **Feature und Intent** in `docs/`: Feature nach [leno-core-function](../../../leno-guide/skills/leno-core-function/SKILL.md) mit einem `###`-Abschnitt „Objekttyp … (`<typ-id>`)“ unter „Umfang und Grenzen“ (Erkennen, Auslesen, Prüfen, Erzeugen, Darstellen), dazu ein Intent nach [leno-intent](../../../leno-guide/skills/leno-intent/SKILL.md).
- [ ] **CLI-Adapter** unter `cli/internal/objects/<typ>/`: ein `objects.Adapter` mit Erkennen (`Configured`, `Convention`), Auslesen (`Read`), Prüfen (Meldungen aus `Read`, Bezüge in `Link`) und Erzeugen (`New` mit `template.md` per `go:embed`); eingebunden mit einer Zeile in `cli/internal/objects/all/all.go`. Vorbild: `feature/`. Hat ein Objekt keine eigene Markdown-Datei (z. B. ein Ordner mit Manifest), findet der Adapter es statt mit Erkennen und `Read` selbst mit `Discover` und liefert Objekte, Beziehungen und Meldungen zurück; Vorbild: `component/`.
- [ ] **Datenvertrag** in [smr/contract](../../../smr/contract/README.md): Felder des Typs ergänzt.
- [ ] **Leno-Skill:** wann und warum das Objekt entsteht und was hineingehört. Befehle nicht nennen, sondern auf den Skill [leno-cli](../../../leno-guide/skills/leno-cli/SKILL.md) verlinken.
- [ ] **Darstellung im Mod** (`smr/claude-mod/`): im Modell (`hooks/model.ts`) und im passenden Reiter (`hooks/tabs/<reiter>.tsx`).
- [ ] **Tests** für Adapter (Fall im Beispiel-Repo `cli/internal/objects/testdata/`, Golden-Ausgabe neu schreiben) und Darstellung.
- [ ] **Review** durch einen separaten Subagenten, der nicht an der Umsetzung beteiligt war.

## Regeln

- Grundsätze „Ableiten vor Erfassen“ und „Eine Information, ein Ort“: [CONCEPT.md](../../../CONCEPT.md), Strategie; Konventionen: [AGENTS.md](../../../AGENTS.md).
- Erkennen nach dem Muster von [ADR-0003](../../../docs/adr/ADR-0003-concept-detection.md): Kopf, dann `leno.yaml`, dann Konvention. Was sich aus Syntax ergibt, braucht keinen Kopf.
- Typ-ID englisch und klein geschrieben.
- Hat ein Objekt eine eigene Datei und wird von anderen genannt, bekommt es eine Kennung mit einem eigenen Präfix je Typ (`F-` Feature, `I-` Intent, `ADR-` Entscheidung, `N-` Eintrag im Eingang), die vorn im Dateinamen steht. Bezüge nennen die Kennung, nicht den Titel. `NewSpec.Prefix` und `NextID` in der CLI vergeben sie. Ob die Kennung auch im Kopf steht und ob gelöschte Kennungen frei werden, legt der Typ fest; Vorbild für beides ist das Feature ([feature-ids](../../../docs/features/F-0012-feature-ids.md), Code `feature/new.go`).
- Arbeitsstand steht nur im Intent; ein Objekttyp liest keinen Status aus anderen Quellen.
- Ein ADR nur bei einer wesentlichen Entscheidung, etwa einer neuen Erkennungsregel mit Alternativen.

## Beispiel: Todos (Skizze)

- **Typ-ID:** `todo`
- **Erkennen:** Kommentare `TODO` und `FIXME` im Code, aus der Syntax, ohne Kopf.
- **Auslesen:** Text, Datei und Zeile, Markierung, Ordner.
- **Prüfen:** Todo ohne Text wird gemeldet.
- **Erzeugen:** entfällt, Todos entstehen im Code.
- **Darstellen:** Anzahl je Ordner und Markierung; ein Klick legt einen Verweis ins Eingabefeld.

## Verwandte Skills

- [add-method](../add-method/SKILL.md): der Typ gehört zu einer neuen Methode
- [leno-cli](../../../leno-guide/skills/leno-cli/SKILL.md): Befehle, die Objekte anlegen, prüfen und zeigen
- [leno-core-function](../../../leno-guide/skills/leno-core-function/SKILL.md): das Feature zum neuen Typ schreiben
