---
name: apple-design-navigation
description: Technischer Skill – Navigation und Deep Links einer nativen Apple-App gestalten und bauen. Tableiste nur zum Navigieren, Aktionen in die Werkzeugleiste, Stapel mit Werten statt fester Ansichten, Blätter für kurze Aufgaben, eine gemeinsame Routentabelle für Universal Links, Widgets, Live-Aktivitäten, Mitteilungen und Siri, sichere Prüfung eingehender Links, Zustand wiederherstellen, Anpassung an iPad und iPhone Duo. Verwenden bei „Tab Bar“, „Tableiste“, „Navigation iOS“, „NavigationStack“, „Deep Link“, „Universal Link“, „URL-Schema“, „Link öffnet die falsche Stelle“, „Sheet“, „Zurück“, „State Restoration“. Teil des Skill-Sets apple-design.
---

# Navigation und Deep Links in Apple-Apps

Teil des Skill-Sets [apple-design](../apple-design/SKILL.md). Vorher das [Learnings-Log](../apple-design/references/learnings.md) und, falls vorhanden, `docs/apple-design.md` im Projekt lesen; danach Erkenntnisse zurückschreiben ([Lernschleife](../apple-design/SKILL.md#lernschleife)).

## Wann

- Bereiche und Wege einer nativen App werden festgelegt oder fühlen sich falsch an.
- Ein Link, ein Widget oder eine Mitteilung soll an einer bestimmten Stelle öffnen.

## Ablauf

1. **Bereiche bestimmen:** Was sucht man oft und unabhängig voneinander? Das sind die Tabs.
2. **Routentabelle schreiben**, bevor Ansichten entstehen ([Vorlage](../apple-design/references/project-log.md)): je Ziel eine Route, eine Adresse, der Bereich und der Weg zurück.
3. **Gerüst** mit Tableiste, Stapeln und leeren Zielen bauen. Alle Wege laufen schon.
4. **Deep Links** anschließen und prüfen, dann Inhalte.
5. **Zurückschreiben** ([Lernschleife](../apple-design/SKILL.md#lernschleife)).

## Tableiste

Nach Apples HIG, sofern nicht anders gesagt:

- **Nur navigieren.** Ein Tab führt in einen Bereich. Aktionen wie „Neu“ gehören in die Werkzeugleiste der Ansicht.
- **So wenige wie nötig.** Apple nennt für das iPhone keine feste Zahl; drei bis fünf ist unsere Faustregel. Ein „Mehr“-Tab versteckt Bereiche und ist zu vermeiden.
- **Immer sichtbar** beim Wechsel zwischen Bereichen. Nur ein modales Fenster darf sie verdecken; beim Scrollen verkleinern (`tabBarMinimizeBehavior`) ist erlaubt.
- **Nie ausgrauen oder ausblenden.** Ist ein Bereich leer, erklärt er, warum.
- **Symbol und Beschriftung**, möglichst ein Wort, Symbole gefüllt aus SF Symbols.
- **Badge** nur für Wichtiges.
- **Suche** als eigener Tab mit `Tab(role: .search)`; das System setzt ihn ans Ende.
- **Jeder Tab behält seinen Stand.** Wer wechselt und zurückkommt, steht, wo er war.

Web-Apps weichen hier bewusst ab: [mobile-pwa](../mobile-pwa/SKILL.md#nach-apples-prinzipien).

## Stapel und modale Ansichten

- **Hierarchie schieben, Abstecher modal zeigen.** Details öffnen im Stapel mit „Zurück“. Ein Blatt (Sheet) ist für eine kurze, abgegrenzte Aufgabe.
- **Modal nur mit klarem Nutzen:** Titel nennt die Aufgabe, der Ausgang ist sichtbar, zusätzlich zur Wischgeste. Keine App in der App.
- **Zwei Blätter übereinander vermeiden.** Erst schließen, dann das nächste öffnen.
- **Eingaben schützen:** Geht beim Schließen etwas verloren, vorher fragen und Sichern anbieten.
- **Zurück-Geste nicht überschreiben;** eigene Wischgesten bekommen immer auch einen sichtbaren Weg.
- **Werte statt Ansichten schieben:** `NavigationStack(path:)` mit `navigationDestination(for:)`. Links mit fester Zielansicht kann die App nicht programmatisch wiederherstellen. Im Pfad stehen leichte Kennungen, keine Datenmodelle.
- **Ein Stapel je Tab** (eigene Regel), damit jeder Bereich seinen Stand behält.

## Deep Links

**Eine Routentabelle für alle Eingänge.** Universal Link, Widget, Live-Aktivität, Mitteilung, Siri und Spotlight führen durch denselben Code zu denselben Zielen. Sonst öffnet jeder Eingang etwas anderes (eigene Regel).

- **Universal Links bevorzugen:** eine `https`-Adresse für Website und App. Ohne App öffnet sie im Browser. Dafür verknüpfen sich App und Website gegenseitig (Associated Domains).
- **Eigenes URL-Schema nur als Ergänzung.** Andere Apps können dasselbe Schema anmelden; welche dann öffnet, ist nicht festgelegt. Nichts Geheimes darüber schicken.
- **Jeder Link ist eine Eingabe von außen.** Host, Pfad und jeden Wert prüfen, Unbekanntes verwerfen.
- **Ein Link zeigt, er handelt nicht.** Nie direkt löschen, kaufen, senden oder Persönliches preisgeben; die App zeigt das Ziel, der Mensch bestätigt.
- **Mit Weg zurück öffnen:** richtiger Tab, darin Elternseite und Ziel. Zurück führt zur Elternseite, nicht ins Leere.
- **Anmeldung nötig?** Ziel merken, anmelden lassen, dann dorthin. Danach die Berechtigung am Server prüfen.
- **Ziel fehlt:** sagen, was los ist, und den nächsten sinnvollen Ort anbieten.
- **Ungespeichertes geht vor:** Ein Link verwirft keine offene Eingabe ohne Rückfrage.
- **Live-Aktivität:** Beide Hälften der kompakten Ansicht führen zum selben Ziel (`widgetURL(_:)`).

Skizze ab iOS 16, hier nicht kompiliert:

```swift
import Foundation

enum AppTab: Hashable, Codable { case items, profile }

enum Route: Hashable, Codable {
    case item(id: UUID)
    case step(itemID: UUID, number: Int)
    case settings

    /// Nur bekannte Adressen, sonst nil. Keine Route löst eine Aktion aus.
    init?(url: URL) {
        guard url.scheme == "https", url.host() == "app.example.com" else { return nil }
        let parts = Array(url.pathComponents.dropFirst())   // ohne "/"
        if parts == ["settings"] { self = .settings; return }
        guard parts.count == 2 || parts.count == 4, parts[0] == "items",
              let id = UUID(uuidString: parts[1]) else { return nil }
        if parts.count == 2 { self = .item(id: id); return }
        guard parts[2] == "steps", let number = Int(parts[3]), number > 0 else { return nil }
        self = .step(itemID: id, number: number)
    }

    /// Bereich, in dem das Ziel liegt.
    var tab: AppTab {
        switch self {
        case .item, .step: return .items
        case .settings: return .profile
        }
    }

    /// Weg bis zum Ziel, damit „Zurück“ zur Elternseite führt.
    var path: [Route] {
        switch self {
        case .step(let id, _): return [.item(id: id), self]
        case .item, .settings: return [self]
        }
    }
}
```

**Empfang:** Alle Wege enden bei derselben Route, auch beim kalten Start.

| Eingang | SwiftUI | UIKit mit Scenes |
| --- | --- | --- |
| Universal Link | `onOpenURL` | kalt `scene(_:willConnectTo:options:)` mit `userActivities`, sonst `scene(_:continue:)` |
| eigenes Schema, `widgetURL`, `Link` | `onOpenURL` | kalt `scene(_:willConnectTo:options:)` mit `urlContexts`, sonst `scene(_:openURLContexts:)` |
| Live-Aktivität ohne Adresse | `onContinueUserActivity` mit `NSUserActivityTypeLiveActivity` | als `NSUserActivity` |

Für `widgetURL`, `Link` und die Live-Aktivität ohne Adresse nennt Apple in UIKit nur die Methoden des App-Delegates; der Scene-Weg ist hier unsere Übertragung und am Gerät zu prüfen. Je Widget-Ansicht nur ein `widgetURL`, mehrere haben ein undefiniertes Ergebnis.

## Zustand und Bildschirm

- **Wiederherstellen:** Tab und Pfad sichern (`Codable`) und beim nächsten Start laden. Ein eingehender Link gewinnt gegen den gesicherten Stand (eigene Regel).
- **Nicht auf ein Gerät zeichnen:** Größenklassen und sichere Ränder statt fester Breiten. Auf iPad kann die Tableiste zur Seitenleiste werden (`sidebarAdaptable`).
- **iPhone Duo** (faltbar, zwei Bildschirme): Fenster ändern im Betrieb ihre Größe. Systemleisten wandern von selbst zur Seite; Ausnahme ist der innere Bildschirm im Hochformat, dort bleiben sie waagerecht. Einträge der Werkzeugleiste brauchen Titel und Symbol; reine Texteinträge bleiben in der waagerechten Leiste.
- **Auf- und zugeklappt dasselbe:** gleiche Funktionen, gleicher Stand, innen höchstens eine Ebene mehr. Eigene Layouts halten Wichtiges vom Falz fern (`ReservedRegion`) und ordnen beim Falten wenig um.

## Prüfen

- [ ] Je Route: App beendet, im Hintergrund, offen mit ungespeicherter Eingabe.
- [ ] Je Eingang (Link aus einer anderen App, Widget, Live-Aktivität, Mitteilung, Siri): dasselbe Ziel.
- [ ] Kaputte Adresse, fremder Host, gelöschtes Ziel, abgemeldet, fremdes Objekt.
- [ ] Ohne installierte App zeigt die Website das Gleiche.
- [ ] Tab wechseln und zurück: Stand erhalten. App beenden und öffnen: Stand wieder da.
- [ ] Querformat, iPad, geändertes Fenster.

Testhinweis: Öffnet die eigene App ihren Universal Link selbst, oder tippt man ihn in Safari auf derselben Domain an, öffnet sich die App laut Apple nicht. Aus Nachrichten oder Notizen testen.

## Warnsignale

- Ein Plus-Knopf in der Tableiste.
- Der Link aus der Mitteilung landet auf der Startseite.
- Für jeden Eingang gibt es eine eigene Auswertung der Adresse.
- Ein Blatt enthält eine Hierarchie mit eigenem „Zurück“.

## Verwandte Skills

- [apple-design-system](../apple-design-system/SKILL.md): Widget, Live-Aktivität oder Mitteilung, die einen Link öffnet
- [apple-design-craft](../apple-design-craft/SKILL.md): das Gerüst steht, jetzt Schrift, Farbe und Zustände
- [mobile-pwa](../mobile-pwa/SKILL.md): Navigation einer Web-App, mit den bewussten Abweichungen

## Quellen

Geprüft am 2027-01-02, teils als gespeicherte Kopie; neue Befunde gehen über die [Lernschleife](../apple-design/SKILL.md#lernschleife) zurück.

- Tableiste: <https://developer.apple.com/design/human-interface-guidelines/tab-bars.md>
- Modale Ansichten: <https://developer.apple.com/design/human-interface-guidelines/modality.md>
- Universal Links: <https://developer.apple.com/documentation/xcode/allowing-apps-and-websites-to-link-to-your-content.md>, Empfang und Sicherheit: <https://developer.apple.com/documentation/xcode/supporting-universal-links-in-your-app.md>
- URL-Schema: <https://developer.apple.com/documentation/xcode/defining-a-custom-url-scheme-for-your-app.md>
- Stapel, Pfad, Wiederherstellen: <https://developer.apple.com/documentation/swiftui/understanding-the-navigation-stack.md>
- Empfang in SwiftUI: <https://developer.apple.com/documentation/swiftui/view/onopenurl(perform:).md>
- Widget öffnet die App: <https://developer.apple.com/documentation/widgetkit/linking-to-specific-app-scenes-from-your-widget-or-live-activity.md>
- Live-Aktivität öffnet die App: <https://developer.apple.com/documentation/activitykit/launching-your-app-from-a-live-activity.md>
- iPhone Duo: <https://developer.apple.com/design/human-interface-guidelines/designing-for-iphone-duo.md>
