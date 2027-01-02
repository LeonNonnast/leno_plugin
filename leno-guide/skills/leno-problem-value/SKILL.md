---
name: leno-problem-value
description: Leno Guide – Blickwinkel Problem und Wert. Klärt Problem, Vision, Mission, Strategie, Ziel, einen abstrakten Lösungsansatz und den Nutzen eines Vorhabens – das Warum und Was, nicht das Wie. Verwenden bei neuen Ideen und Vorhaben, Konzepten und CONCEPT.md, Fragen zu Zielgruppe und Nutzen oder wenn die Lösung feststeht, bevor das Problem beschrieben ist.
---

# Problem und Wert

## Haltung

Beim konkreten Problem und gewünschten Ergebnis anfangen, nicht bei einer Technologie oder einer Feature-Idee. Betroffene, Problem und gewünschte Veränderung verstehen.

Das Konzept beschreibt das Warum und Was auf Funktionsebene, nicht das Wie:
- **Vision:** wohin es langfristig geht.
- **Mission:** wie dieses Vorhaben dazu beiträgt.
- **Problem und Ziel:** was heute fehlt und welche Veränderung erreicht sein soll.
- **Lösungsansatz:** welche Funktionen bereitgestellt werden – nicht Technik, Komponenten, Dateien oder Werkzeuge.
- **Nutzen:** was die Betroffenen gewinnen. Bei Produkten kann das erste Erlebnis den Gewinn greifbar machen.
- **Strategie:** die Leitlinien des Vorgehens.

Daraus entstehen Ausbaustufen, Anforderungen, Aufgaben und Entscheidungen; sie stehen an ihrem eigenen Ort. Neue Erkenntnisse wirken auf das Konzept zurück. Die Zuordnung steht in `../leno-guide/references/session-start.md`.

## Erstes Erlebnis im Konzept

Wenn das erste Ausprobieren zum Nutzen gehört, beschreibe unter **Nutzen und Mehrwert** in Alltagssprache, was jemand verstehen, selbst tun und weitererzählen kann. Eine Szene reicht. Kennzeichne Unbestätigtes als „(Vorschlag, offen)“.

> **Fiktives Konzept für eine Einkaufsliste (Vorschlag, offen).** Zwei Menschen kaufen an verschiedenen Orten ein. Wenn einer Brot abhakt, sieht der andere es auf seinem Zettel. Er kann an der Bäckerei vorbeigehen, ohne noch einmal anzurufen.

Die gewünschte Erfahrung bleibt auch dann gültig, wenn sich der Zugangsweg ändert. Eine [Erklärung zum Weitererzählen](../content-marketing/references/explain.md) lässt sich daraus ableiten. Welche [Probe auf der Seite](../unslop-design/references/welcome.md) das zeigt, wie die Abschnitte ineinandergreifen und wie die Probe per Tastatur funktioniert, konkretisiert das Feature.

## Als Maßstab

- Können wir Betroffene, Problem und gewünschte Veränderung benennen?
- Was davon ist belegt, was ist Annahme? Welcher Nachweis würde die Annahme stärken oder widerlegen?
- Ist die Lösung als Funktion beschrieben statt als Technik?
- Steht etwas im Konzept, das an einen anderen Ort gehört?

## Warnsignale

- Die Lösung steht fest, bevor das Problem beschrieben ist.
- Annahmen werden als Tatsachen behandelt.
- Das Konzept nennt Komponenten, Plugins, Dateiformate oder Werkzeuge.
- Das Konzept enthält Ausbaustufen, Qualitätsziele, Erfolgskriterien, offene Fragen oder Arbeitsstand.
- Neue Erkenntnisse ändern nichts an Richtung oder nächstem Schritt.

## Kopf des Konzepts: `kind` und `uses`

Ein Ordner mit `CONCEPT.md` oder Manifest ist eine Komponente in der Architektur; wie sie erkannt wird, regelt architecture-view (im Repo my-plugins: `docs/features/F-0001-architecture-view.md`). Was sich aus dem Manifest ableiten lässt, steht nicht im Konzept. Nur was sich nicht ableiten lässt, kommt in den YAML-Kopf über dem Titel – am Objekt, nicht im Text:

- `kind:` die Art, wenn kein Manifest sie ergibt: `client`, `cli`, `plugin` oder `other` (Vorschlag, offen).
- `uses:` die Komponenten, die dieser Teil nutzt, ohne dass ein Manifest es sagt, z. B. ein Client, der die CLI aufruft: Ordner relativ zum Repo als Liste, etwa `uses: [cli]` (Vorschlag, offen).

```yaml
---
uses: [cli]
---
# Mod – Konzept
```

Der Kopf ist kein Teil des Konzepttexts; das Warnsignal „Komponenten im Konzept“ gilt für den Text darunter. Widerspricht `kind:` dem Manifest oder nennt `uses:` eine unbekannte Komponente, meldet die Prüfung das mit Datei und Zeile.

## Referenzen und Vorlagen

- Quellen: `references/sources.md`
- Vorlage: in `leno` eingebettet, im Projekt als `CONCEPT.md` – Vision, Mission, Problem, Ziel, Lösungsansatz, Nutzen, Strategie

## Dateien anlegen

Ein Konzept entsteht aus der Vorlage über `leno`, auch für ein Vorhaben in einem Unterordner; Aufruf im Skill [leno-cli](../leno-cli/SKILL.md).

## Verwandte Skills

- [leno-core-function](../leno-core-function/SKILL.md): aus dem Nutzen den Kern und ein Feature schneiden
- [leno-discover](../leno-discover/SKILL.md): das Problem ist noch nicht verstanden
- [leno-define](../leno-define/SKILL.md): das Konzept als Phase eines Vorhabens schreiben
- [content-marketing](../content-marketing/SKILL.md): den Nutzen so erklären, dass man ihn weitererzählt
