---
name: component-spec
description: Technischer Skill – je UI-Komponente eine schriftliche Spezifikation (component.md) führen, aus der Menschen Antworten bekommen und Agenten die Komponente bauen können, ohne zu raten. Fünf Pflichtteile (API, Struktur, Farb-Token je Element und Zustand, Screenreader mit Fokusreihenfolge für VoiceOver, TalkBack und ARIA, Verhalten); Werte per Skript extrahieren, Bedeutung getrennt davon deuten, Teile gegeneinander abgleichen, Lücken offen ausweisen, mit einem Nachbau prüfen; mit Vorlage. Verwenden bei „component.md“, „Komponente spezifizieren“, „Design-System dokumentieren“, „Design-System für Agenten“, „Figma to Code“, „Design-Handoff“, „welcher Token gilt in welchem Zustand“, „Komponentenbibliothek dokumentieren“, oder wenn ein Agent eine Oberfläche nach einem Entwurf baut und Abstände, Zustände oder Barrierefreiheit nur fast stimmen.
---

# UI-Komponenten so spezifizieren, dass Mensch und Agent sie bauen können

## Wann

- Eine Komponente wird von mehreren Menschen, Agenten oder Plattformen gebaut oder verwendet.
- Ein Agent baut nach Entwurf oder Screenshot, und das Ergebnis stimmt nur fast: Abstände, Token, Zustände, Fokus.
- Dieselben Fragen zu einer Komponente kommen immer wieder („Darf ich die Größen mischen?“).
- Nicht für Einmal-Oberflächen ohne Wiederverwendung und nicht für Prototypen, deren Form noch offen ist.

## Grundsatz: Aufschreiben, was der Leser sonst rät

Ein Entwurf zeigt, wie eine Komponente aussieht. Er sagt nicht, welcher Token welchen Zustand regelt, in welcher Reihenfolge der Fokus wandert oder was der Screenreader ansagt. Früher ergänzte das ein Mensch aus Erfahrung und Nachfragen; ein Werkzeug ergänzt es durch Raten. Deshalb steht die Absicht in einer Datei je Komponente. Das Entwurfswerkzeug bleibt der Ort, an dem man entwirft, und ist eine Quelle von Angaben; was gilt, sagt die Spezifikation. Sie liegt neben dem Entwurf und ersetzt ihn nicht.

## Regeln

### Fünf Pflichtteile

Eine Markdown-Datei je Komponente, unabhängig von Plattform und Framework ([Vorlage](references/template.md)):

| Teil | Beantwortet |
| --- | --- |
| API | Welche Eigenschaften, Werte, Standardwerte und Unterkomponenten gibt es, welche Kombinationen sind erlaubt? Mit Beispielen. |
| Struktur | Welche Maße und Abstände gelten, und wie ändern sie sich mit Dichte, Größe und Form? |
| Farbe | Welcher Token gilt für jedes Element in jedem Zustand? |
| Screenreader | Fokusreihenfolge, Ansage je Fokushalt und Zustand; Unterschiede zwischen VoiceOver, TalkBack und ARIA. Was ist dekorativ und wird verborgen? |
| Verhalten | Was öffnet, schließt, bricht ab? Was gilt bei Fehler, leer und Laden? |

Trifft ein Teil nicht zu, steht das mit Grund da; ein fehlender Teil ist sonst nicht von einem vergessenen zu unterscheiden. Nur bei Bedarf dazu: Bewegung, Entscheidungsbaum für Varianten, Gegenbeispiele („so nicht“), Hinweise zur Migration.

### Inhalt

- **Was zusammen ausgeliefert wird, steht zusammen.** Ein Zustand wie „Fehler“ betrifft Farbe, Screenreader und Verhalten zugleich. Solche Zustände stehen einmal, als Ganzes, in einem eigenen Abschnitt „Zustand <Name>“; Farbtabelle, Screenreader und Verhalten verweisen dorthin. So baut niemand nur den roten Rand. Im Web gehört zum Fehlerzustand: `aria-invalid="true"`, und `aria-errormessage` nur dazu und nur auf eine Meldung, die dann sichtbar ist.
- **Token nennen, nicht Werte kopieren.** Der Wert steht in der Token-Quelle, die Spezifikation nennt den Namen (Eine Information, ein Ort). Maße ohne Token stehen als Zahl mit Einheit.
- **API in der Sprache des Codes.** Entwurfswerkzeuge bilden Eigenschaften anders ab als Code: aus dem Schalter `leadingContent` samt Unterkomponente wird im Code *eine* Eigenschaft mit `"icon" | "image" | "text" | "none"`. Die Spezifikation nennt die Fassung, die gebaut wird.
- **Entscheidungen ausdrücklich.** „Wie üblich“ oder „siehe Entwurf“ beantwortet keine Frage.

### Extraktion und Deutung trennen

- **Werte zieht ein Skript,** nicht das Modell: Varianten, Maße, Token-Bindungen aus Entwurf, Code oder gerenderter Oberfläche. Das ist wiederholbar und kostet keine Tokens.
- **Das Modell deutet nur, was die Werte bedeuten:** welche Eigenschaft gemeint ist, was dekorativ ist, was angesagt wird.
- **Beides braucht das andere.** Werte ohne Deutung sind ein Datenhaufen, Deutung ohne Werte ist erfunden.
- **Nicht raten.** Was weder extrahiert noch entschieden ist, steht als „(offen)“ unter „Offene Punkte“, mit der Person, die es entscheiden kann. Je Teil nennt die Spezifikation ihre Herkunft (Entwurf mit Stand, Code, Entscheidung).

### Ablage und Pflege

- **Vorhandene Ablage geht vor.** Gibt es keine, liegt die Datei neben dem Code der Komponente (eigene Empfehlung, nicht aus dem Artikel).
- **Im selben Commit wie die Komponente.** Ändert sich API, Zustand, Token-Zuordnung oder Verhalten, ändert sich die Spezifikation mit.
- **Auffindbar für Agenten:** `AGENTS.md` (bzw. `CLAUDE.md`) sagt in einem Satz, wo die Spezifikationen liegen und dass sie vor dem Bauen oder Ändern einer Komponente zu lesen sind.

## Ablauf

1. **Zuschneiden.** Welche Unterkomponenten brauchen eine eigene Spezifikation, welche sind nur Teil oder Dekoration? Unklares fragt der Agent den Menschen.
2. **Extrahieren.** Werte per Skript oder Export holen und als Daten ablegen. Ohne Entwurfswerkzeug sind Code (Typen, Styles, Token) und die gerenderte Oberfläche die Quelle: berechnete Stile und Accessibility-Baum je Zustand. Heutiges Verhalten ist dabei ein Befund, noch keine Entscheidung.
3. **Deuten.** Die fünf Teile aus der [Vorlage](references/template.md) füllen, jeden aus denselben Daten. Bei großen Komponenten lassen sich die Teile getrennt bearbeiten.
4. **Abgleichen.** Kommt jeder Zustand aus der API in Farbe, Screenreader und Verhalten vor? Heißen Elemente überall gleich? Bei Lücke oder Widerspruch nur den Teil neu erarbeiten, dem er gehört, nicht die ganze Datei.
5. **Offenes vorlegen.** Offene Punkte entscheidet der Mensch; erst dann verschwindet „(offen)“.
6. **Probe.** Jemand, der nicht geschrieben hat (Mensch oder Agent ohne Vorwissen), beantwortet typische Fragen und baut die Komponente nur aus der Spezifikation. Fragen etwa für eine Button-Gruppe: In welcher Reihenfolge stehen die Aktionen, wenn sie gestapelt sind? Dürfen Größen gemischt werden? Jede Abweichung ist eine Lücke in der Spezifikation und wird dort geschlossen, nicht nur im gebauten Code.

Mit einer häufig genutzten Komponente beginnen und Vorlage und Ablauf daran schärfen, bevor weitere folgen.

## Warnsignale

- Zustände stehen in der API, aber nicht in der Farbtabelle oder beim Screenreader.
- Farbwerte wie `#d92d20` statt Token-Namen.
- Der Agent bekommt Screenshots, weil in der Spezifikation etwas fehlt.
- Derselbe Fehler wird mehrmals im erzeugten Code korrigiert, die Spezifikation bleibt gleich.
- Eine Spezifikation ohne jeden offenen Punkt, obwohl niemand gefragt wurde: Dann wurde wahrscheinlich geraten.
- Abweichung zwischen Spezifikation und Komponente, ohne dass jemand sagen kann, was gilt.

## Als Maßstab

1. Sind alle fünf Teile vorhanden oder mit Grund als nicht zutreffend gekennzeichnet?
2. Hat jedes Element in jedem Zustand einen Token?
3. Stehen Farbe, Screenreader und Verhalten eines Zustands so, dass man sie zusammen baut?
4. Ist für jede Angabe erkennbar, ob sie extrahiert, entschieden oder offen ist?
5. Lässt sich die Komponente ohne Entwurf und ohne Rückfrage bauen?

## Grenzen

- **Abgrenzung:** Architektur und Erweiterungspunkte des Codes beschreibt [docs-as-skills](../docs-as-skills/SKILL.md), den Aufbau des Codes [clean-code](../clean-code/SKILL.md), fachliche Anforderungen ein Feature ([leno-core-function](../leno-core-function/SKILL.md)). Die Komponenten-Spezifikation sagt nur, was die Komponente ist und wie sie sich verhält.
- Sie ersetzt keine Prüfung mit echten Screenreadern und keine Prüfung der Kontraste.
- Sie sagt nichts über guten Geschmack: Eine genau beschriebene Komponente kann trotzdem schlecht gestaltet sein.
- **uSpec** ist eine mögliche Umsetzung für Figma: Ein Plugin exportiert die Komponente, der Skill `create-component-md` erzeugt daraus eine geprüfte JSON-Datei und die Markdown-Datei mit den Abschnitten zu Herkunft und bekannten Lücken. Laut Doku für Cursor, Claude Code und Codex, laut Artikel frei und Open Source; Repo und Lizenz sind hier nicht geprüft. Nur nach Zustimmung des Menschen installieren.
- Dass Agenten mit solchen Dateien besser bauen, belegt der Artikel mit eigenen Beispielen, nicht mit einer Messung.

## Verwandte Skills

- [brand-identity](../brand-identity/SKILL.md): woher Farben, Schrift und Bewegung kommen
- [unslop-design](../unslop-design/SKILL.md): ganze Seiten statt einzelner Komponenten
- [docs-as-skills](../docs-as-skills/SKILL.md): Architektur statt Oberfläche dokumentieren
- [leno-core-function](../leno-core-function/SKILL.md): fachliche Anforderungen als Feature

## Quellen

Geprüft am 2026-12-29.

- Ian Guisard, Component.md (28.04.2026; Grundlage für die fünf Teile, Trennung von Extraktion und Deutung, Abgleich, Beispiele): <https://ianguisard.substack.com/p/componentmd>
- uSpec, Component Markdown (JSON als Vertrag, Markdown daraus erzeugt, Herkunft, bekannte Lücken, erneutes Bearbeiten nur des betroffenen Teils): <https://docs.uspec.design/specs/component-md.md>
- uSpec, Screen Reader (Fokushalte, Dekoration verbergen, Eigenschaften je Plattform): <https://docs.uspec.design/specs/screen-reader.md>
- MDN, `aria-errormessage` (nur mit `aria-invalid="true"`, Meldung sichtbar, Live-Region erwägen): <https://developer.mozilla.org/en-US/docs/Web/Accessibility/ARIA/Reference/Attributes/aria-errormessage>
- Eigene Ableitung ohne externe Quelle: Ablage neben dem Code, Pflege im selben Commit, Extraktion ohne Entwurfswerkzeug, Probe durch Nachbau, Zustand „Laden“ als Teil des Verhaltens, Beginn mit einer häufig genutzten Komponente, Kennzeichnung offener Punkte mit zuständiger Person.
