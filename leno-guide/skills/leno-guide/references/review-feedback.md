# Rückmeldungen aus Reviews zurückschreiben

Gilt für jede Prüfung durch Dritte, unabhängig von der Plattform: Verzeichnisse und Stores (Claude, ChatGPT, Alexa+, App-Stores, Marketplaces), Zertifizierungen, rechtliche Prüfungen. Skills, die zu einer solchen Prüfung führen, verlinken diese Seite, statt die Regel zu wiederholen.

## Grundsatz

- **Eine Ablehnung ist nicht schlimm.** „Not approved“ oder „Changes requested“ gehört zum Ablauf. Ein Review zeigt günstig, was ein Skill noch nicht wusste. Befunde sachlich aufnehmen, beheben und erneut einreichen, ohne zu beschönigen oder zu dramatisieren.
- **Jede Korrektur und jedes Feedback geht in den Skill zurück**, der die Arbeit angeleitet hat, verallgemeinert auf das, was über das Projekt hinaus gilt (Schritt 3); was nur das Projekt betrifft, bleibt im Projekt. So fällt derselbe Befund beim nächsten Mal vor der Einreichung auf. Ein Review gilt erst als abgearbeitet, wenn das geschehen oder als Vorschlag übergeben ist.

## Ablauf

1. **Befunde festhalten**, so wörtlich wie möglich, mit Datum, Prüfer bzw. Plattform und Ergebnis. Zum Projekt gehören sie ins Ergebnisdokument im Repo des Projekts (etwa das Einreichungsdokument).
2. **Im Projekt beheben**, soweit der Mensch das freigibt.
3. **Verallgemeinern:** Was am Befund gilt für jedes Projekt? Ohne Namen, URLs, IDs, Kunden oder Auszüge aus dem Projekt. Je Befund drei Teile: was sich gezeigt hat, welche Regel daraus folgt, wie man sie vor der Einreichung prüft (Häkchen, Befehl, Test).
4. **Zurückschreiben**, jeweils an einen Ort ([Eine Information, ein Ort](../SKILL.md#haltung)):
   - Die Regel kommt in die Checkliste oder den Ablauf des Skills, an die passende Stelle und nicht als Anhang. Lässt sie sich automatisch prüfen, auch ins Prüfskript des Skills, mit Test.
   - Ein Kurzeintrag kommt ins Learnings-Log des Skills (`references/review-learnings.md`, Format unten). Das Log ist die Historie, die gültige Regel steht in der Checkliste.
   - Was für alle Plattformen gilt, kommt an den gemeinsamen Ort (wie diese Seite) und nicht in jeden Skill einzeln.
5. **Version und Changelog** des Plugins nachziehen, wie im Repo des Skills üblich.

## Wer wohin schreibt

- **Im Repo, aus dem der Skill stammt:** direkt ändern, mit Intent wie jede andere Änderung.
- **In jedem anderen Projekt:** Der Skill liegt nach der Installation im Plugin-Cache und wird bei jedem Update überschrieben, deshalb nichts in seinen Ordner schreiben. Stattdessen die verallgemeinerten Befunde in der Abschlussmeldung als „Vorschlag für den Skill <name>“ nennen, je Punkt mit Datum, Quelle und „geprüft“ oder „Vermutung“. Bei Skills des Leno Guide zusätzlich im Eingang festhalten (Befehl für den Eingang in [leno-cli](../../leno-cli/SKILL.md)). Der Mensch entscheidet, was ins Plugin kommt.

## Format des Learnings-Logs

Neueste Einträge oben, je Review ein Abschnitt:

```markdown
## 2026-12-16 – <Plattform>, <Ergebnis: Changes requested | Not approved | Approved>

- **<Befund in einem Satz>** → eingearbeitet in `references/review-criteria.md`, Abschnitt „<Abschnitt>“
- **<Befund>** → offen: <was noch fehlt>
```

Ein Skill ohne Log legt die Datei beim ersten Eintrag an.
