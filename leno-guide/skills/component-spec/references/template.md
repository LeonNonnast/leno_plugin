# Vorlage: Komponenten-Spezifikation

Vorlage zum Skill [component-spec](../SKILL.md). Platzhalter in spitzen Klammern ersetzen. Trifft ein Pflichtteil nicht zu, „Entfällt: <Grund>“ schreiben statt ihn zu löschen; optionale Teile ohne Inhalt streichen.

```markdown
# <Komponente>

<Wofür sie da ist und wann man eine andere nimmt, in ein bis zwei Sätzen.>

## API

Herkunft: <Entwurf mit Link und Stand | Code mit Commit | Entscheidung von … am …>

| Eigenschaft | Werte | Standard | Bedeutung |
| --- | --- | --- | --- |
| `<name>` | `<a \| b \| c>` | `<a>` | <was sich ändert> |

Unterkomponenten: <Name, eigene Spezifikation (Link) oder nur Teil>
Nicht erlaubt: <Kombinationen, mit Grund>
Beispiele: <zwei bis drei typische Konfigurationen>

## Struktur

Herkunft: <…>

| Element | Maß | <Größe klein> | <Größe mittel> | <Größe groß> |
| --- | --- | --- | --- | --- |
| `<element>` | <Höhe, Abstand, Radius> | `<Token oder Zahl mit Einheit>` | … | … |

## Farbe

Herkunft: <…>

| Element | <Ruhe> | <Hover> | <Fokus> | <Deaktiviert> |
| --- | --- | --- | --- | --- |
| `<element>` | `<token>` | … | … | … |

Eigener Abschnitt: <Zustand Fehler, …>

## Screenreader

Herkunft: <…>

Fokusreihenfolge: 1. <…>, 2. <…>. Verborgen, weil dekorativ: <…>

| Fokushalt und Zustand | Ansage | Web (ARIA) | iOS (VoiceOver) | Android (TalkBack) |
| --- | --- | --- | --- | --- |
| <…> | <…> | <…> | <…> | <…> |

## Verhalten

Herkunft: <…>

| Auslöser | Reaktion |
| --- | --- |
| <Tastatur, Zeiger, Zeit> | <…> |

Fehler, leer, Laden: <Reaktion, Verweis auf den eigenen Abschnitt oder „entfällt: Grund“>

## Zustand <Name>

<Je Zustand, der Farbe, Screenreader und Verhalten zugleich betrifft, ein Abschnitt; nur hier, nicht zusätzlich oben.>

| Teil | Element | Festlegung |
| --- | --- | --- |
| <Farbe, Screenreader, Verhalten> | <…> | <…> |

## Bewegung | Variantenwahl | Gegenbeispiele | Migration

<nur bei Bedarf>

## Offene Punkte

- (offen) <Frage>, entscheidet: <Person oder Rolle>
```

## Beispiel: ein Zustand als Ganzes

Textfeld im Web, nur der Fehlerzustand, angelehnt an das Beispiel im Artikel [Component.md](https://ianguisard.substack.com/p/componentmd); Beginn, Ende und offener Punkt sind ergänzt, Token-Namen sind Beispiele. Die drei Teile werden zusammen gebaut.

```markdown
## Zustand Fehler (`validationState="error"`)

| Teil | Element | Festlegung |
| --- | --- | --- |
| Farbe | Rahmen | `error-border` |
| Farbe | Fehler-Icon, Fehlermeldung | `error-content` |
| Screenreader | Eingabefeld | `aria-invalid="true"`, `aria-errormessage` zeigt auf die ID der Fehlermeldung |
| Screenreader | Fehlermeldung | `role="alert"`, sichtbar, solange der Fehler besteht |
| Screenreader | Fehler-Icon | verborgen, dekorativ |
| Verhalten | Beginn | beim Verlassen des Felds mit ungültigem Wert |
| Verhalten | Ende | sobald der Wert gültig ist; `aria-invalid` und `aria-errormessage` entfallen mit |

Offene Punkte:
- (offen) Bleibt der normale Hinweistext neben der Fehlermeldung stehen? Entscheidet: Design
```
