# Learnings-Log: Apple-Design

Was sich in Entwürfen, Projekten und Apples Unterlagen gezeigt hat, neueste oben. Die gültige Regel steht im verlinkten Skill; dieses Log hält fest, woher sie kommt und wie sicher sie ist. Wie ein Eintrag entsteht: [Lernschleife](../SKILL.md#lernschleife).

## Format

Je Erkenntnis ein Abschnitt mit genau diesen vier Zeilen, ohne Namen, Adressen oder Code aus dem Projekt (ein Test prüft die Form):

```markdown
### JJJJ-MM-TT – <Befund in einem Satz>

- **Gezeigt:** was passiert ist, auf welchem Gerät oder in welcher Umgebung
- **Regel:** was daraus folgt → Link auf den Skill des Sets
- **Nachweis:** Gerät | Emulation | Doku | Bericht – womit genau
- **Stand:** gültig | zu prüfen – was noch fehlt | überholt – wodurch
```

**Nachweis:** „Gerät“ heißt am echten Gerät beobachtet, „Emulation“ im Simulator nachgestellt, „Doku“ bei Apple nachgelesen, „Bericht“ aus einem Forum oder Artikel.

## Einträge

### 2027-01-02 – Eine Aktion in der Tableiste ist im Web üblich, bei Apple nicht vorgesehen

- **Gezeigt:** Ein App-Entwurf übernahm den Plus-Knopf aus der unteren Leiste einer Web-App; der Abgleich mit Apples Vorgaben beanstandete ihn.
- **Regel:** Tableiste nur zum Navigieren, „Neu“ in die Werkzeugleiste → [apple-design-navigation](../../apple-design-navigation/SKILL.md)
- **Nachweis:** Doku – HIG Tab bars, am Entwurf abgeglichen
- **Stand:** gültig

### 2027-01-02 – Mehrere laufende Vorgänge verleiten zu mehreren Karten auf dem Sperrbildschirm

- **Gezeigt:** Ein Entwurf hatte mehrere gleichzeitige Vorgänge und mehrere Knöpfe zu zeigen; Apple rät zu einer gemeinsamen Live-Aktivität mit höchstens einem Bedienelement.
- **Regel:** Eine Aktivität, vorn der nächste fällige Vorgang → [apple-design-system](../../apple-design-system/SKILL.md)
- **Nachweis:** Doku – HIG Live Activities, am Entwurf abgeglichen
- **Stand:** zu prüfen – Lesbarkeit mit mehreren Vorgängen am echten Gerät

### 2027-01-02 – Das neue Aussehen lässt sich bald nicht mehr abwählen

- **Gezeigt:** Mit dem iOS-27-SDK, ab April 2027 Pflicht für Uploads, soll der Schlüssel zum Beibehalten des alten Aussehens wirkungslos sein.
- **Regel:** Von Beginn an mit Systemkomponenten und Liquid Glass planen → [apple-design-craft](../../apple-design-craft/SKILL.md)
- **Nachweis:** Bericht – Apple-Ingenieur im Entwicklerforum; Apples Anleitung nennt die Einschränkung nicht
- **Stand:** zu prüfen – mit dem iOS-27-SDK bauen

### 2027-01-02 – Deep Links werden nirgends gelobt und trotzdem überall vorausgesetzt

- **Gezeigt:** In Apples Begründungen zu 35 Apps kommen sie nicht vor; die Richtlinien zu Widgets und Live-Aktivitäten verlangen sie.
- **Regel:** Als Grundlage einplanen, nicht als Besonderheit → [apple-design](../SKILL.md)
- **Nachweis:** Doku – Award-Seiten 2025 und 2026, HIG Widgets und Live Activities
- **Stand:** gültig
