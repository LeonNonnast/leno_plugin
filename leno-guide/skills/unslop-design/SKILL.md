---
name: unslop-design
description: Technischer Skill – Landingpages, Start- und Produktseiten bauen oder überarbeiten, die erklären, was das Produkt ist. Für Welcome-Bereich, /hi, erste interaktive Probe, Übergänge und Moments of Delight sowie „Unslop“, „AI-Slop“, unklare Hero-Texte, Scroll-Animation, 3D und Fremdentest. Mit Kernsatz vor dem Bau, einer Aufgabe je Abschnitt und Seitenprüfung mit Gegenprobe.
---

# Unslop-Design: Seiten, die sagen, was das Produkt ist

## Wann

- Eine Landingpage, Start- oder Produktseite entsteht neu, besonders mit einem Agenten.
- Eine vorhandene Seite sieht ordentlich aus, aber Besucher können nicht sagen, was das Produkt ist.
- Vor dem Veröffentlichen einer solchen Seite, als Maßstab.
- Nicht für den Aufbau einer Marke (Name, Stimme, Farben, Schrift), die schriftliche Spezifikation einzelner UI-Komponenten oder rein dekorative Effekte. Der Skill liest eine vorhandene Marke, er erfindet keine.

## Grundsatz: Erst sagen, dann schmücken

Slop heißt hier: Die Seite sieht fertig aus und sagt nichts. Der Fall hinter diesem Skill: Eine mit KI gebaute Seite bestand 18 von 18 Prüfungen, und ihr Autor verwarf sie 35 Minuten nach dem Veröffentlichen. Acht Abschnitte, ein Preis für ein Produkt, das niemand kaufen konnte, und die zentrale Idee kam nicht vor.

**Eine Prüfung beantwortet nur die Frage, die man ihr stellt.** Grüne Prüfungen belegen Technik, nicht Verständnis. Die wichtigste Frage stellt deshalb kein Test, sondern ein Fremder: Was ist das hier?

## Ablauf

1. **Ausgangslage erfragen.** Was ist das Produkt, für wen, was kann ein Besucher **heute** wirklich tun, was ist noch nicht fertig? Unfertiges wird auf der Seite so benannt.
2. **Kernsatz.** Die Idee in einem Satz. Braucht sie drei, ist sie noch nicht klar. **Der Mensch gibt den Satz frei**, vorher wird nichts gebaut. Zu Beginn jedes weiteren Schritts den Satz wiederholen und den Schritt daran messen.
3. **Referenzen mit Urteil.** Etwa drei fremde Seiten ansehen, vom Menschen genannt oder vom Agenten vorgeschlagen (Anzahl und Auswahl: Ergänzung). Je Seite festhalten: eine Sache nehmen, eine lassen, Grund dazu. Übernommen werden Ideen, nie Code, Bilder oder Texte.
4. **Marke lesen.** Stimme, Farben und Schriften aus vorhandenen Dateien übernehmen. Gibt es keine, zwei Richtungen vorschlagen, der Mensch wählt. Dazu festhalten, für wen die Seite ist und was das Produkt anders macht; Farben allein überzeugen niemanden.
5. **Abschnitte.** Als Textgliederung, noch ohne Gestaltung: je Abschnitt genau eine Aufgabe in einem Satz. Hat einer zwei, teilen oder streichen; hat er keine, streichen. **Der Mensch gibt die Liste frei.**
6. **Text.** Schreiben, kürzen, testen. Jeder Satz ohne Aufgabe fällt weg. Ein echtes Beispiel statt eines erfundenen, und es zeigt genau das, was die Seite verspricht. Dann der **Fremdentest** nur mit dem Text ([stranger-test.md](references/stranger-test.md)), wiederholt mit jeweils frischem Chat, bis die Antwort zum Kernsatz passt.
7. **Bauen.** Die Seite mit diesem Text und der gelesenen Marke umsetzen, zuerst ohne Bewegung (eigener Schritt: Ergänzung).
8. **Ein bewegtes Objekt,** falls Bewegung etwas erklärt. Drei Vorschläge, eine Empfehlung, **der Mensch wählt.** Gut ist das Objekt, das den Kernsatz zeigt, nicht das schönste. Trägt keines etwas bei, bleibt die Seite ohne (Ergänzung).
9. **Scroll-Effekt,** nur wenn das Objekt auf Scrollen reagiert. Es durchläuft feste Stationen (Zustände): Ein Scrollschritt bewirkt eine erkennbare Änderung, vorwärts wie rückwärts, ohne eine Station zu überspringen.
10. **Prüfen** nach [page-checks.md](references/page-checks.md), auch Auffindbarkeit (`llms.txt` höchstens als Zusatz), jede neue Prüfung mit Gegenprobe. Den Fremdentest mit Bildern der fertigen Seite wiederholen und die Seite selbst öffnen und ansehen.
11. **Berichten.** Bilder der Seite, was **nicht** geprüft wurde, und eine kurze Liste für das echte Gerät. **Veröffentlicht wird nur mit Freigabe des Menschen.**

Bei einer vorhandenen Seite mit dem Fremdentest anfangen: Er zeigt, ob der Text reicht oder ob es am Kernsatz fehlt (Ergänzung).

## Vom ersten Besuch zur eigenen Erfahrung

Bei einem Welcome-Bereich in Schritt 1 den Besuchsweg klären und in Schritt 5 die [Probe mit Übergängen](references/welcome.md) als Teil der Gliederung entwerfen. Abschnitt oder eigene Seite wie `/hi` nach dem Anliegen beim Ankommen wählen. Das Versprechen aus der Einladung durch eine Handlung und ihre sichtbare Folge bis zum nächsten Schritt führen. Eine kleine hilfreiche Überraschung kann den Unterschied besonders deutlich machen.

Eine Probe als solche kennzeichnen und von echten Bestellungen, Einladungen oder Änderungen an Nutzerdaten trennen. Sie muss per Tastatur funktionieren und den Zustandswechsel auch als zugänglichen Text vermitteln.

## Regeln

- **Nichts erfinden:** keine Kunden, Zahlen oder Funktionen, auch keine Kundenstimmen (Ergänzung). Kein Preis für etwas, das man nicht kaufen kann.
- **Ehrlich über den Stand:** Ist das Produkt noch nicht gebaut, steht das auf der Seite; ein Beispiel darf nicht so wirken, als hätte das Produkt es erzeugt.
- **Versprechen und Beispiel passen zusammen.** Wer verspricht, Web-Apps zu bauen, zeigt als Beispiel eine Web-App, nicht nur eine einzelne Seite.
- **Höchstens eine Sache bewegt sich.**
- **Bei `prefers-reduced-motion: reduce` bewegt sich nichts;** an die Stelle der Bewegung treten immer Standbilder.
- **Lädt das Objekt langsam, hält ein Standbild seinen Platz** mit eigenem Raum, sodass nichts springt oder Text verdeckt.
- **Text bleibt ohne Animation lesbar,** für Menschen und Maschinen.

## Warnsignale

- Alle Prüfungen sind grün, aber niemand hat gefragt, was ein Besucher verstanden hat.
- Der Kernsatz steht nirgends auf der Seite, auch nicht sinngemäß.
- Preisblock, Kundenstimmen oder Kennzahlen, weil „man das so macht“.
- Ein Abschnitt lässt sich streichen, ohne dass etwas fehlt.
- Die Überschrift passt auch auf die Seite eines beliebigen anderen Produkts (Ergänzung).
- Der Scroll-Test springt zu Stationen, statt zu scrollen.
- Screenshots entstehen erst, wenn alles geladen ist.

## Als Maßstab

1. Kann ein Fremder nach einem Blick sagen, was das Produkt ist und für wen?
2. Deckt sich seine Antwort mit dem Kernsatz?
3. Hat jeder Abschnitt genau eine Aufgabe?
4. Ist jede Aussage heute wahr, jedes Beispiel echt?
5. Erklärt die Bewegung etwas, und funktioniert die Seite ohne sie?
6. Hat jede Prüfung einmal bewiesen, dass sie den Fehler findet?
7. Sagt der Bericht, was nicht geprüft wurde?

## Grenzen

- Der Ablauf stammt aus **einem** beschriebenen Fall. Ob die Seite dadurch mehr Menschen überzeugt, ist dort nicht belegt.
- Der Fremdentest mit KI ist ein schneller Filter und ersetzt keine Menschen ([Nutzertest](../leno-test/references/methods.md#nutzertest)). Eine Punktzahl daraus ist kein Maß; es zählt, was der Fremde missversteht.
- Ein Fenster in Handygröße ist kein Handy. Scrollen und 3D auf einem echten Gerät bestätigen.
- Barrierefreiheit behandelt die Quelle nur bei Bewegung. Kontrast, Tastatur und Screenreader sind zusätzlich zu prüfen (Ergänzung).
- Typische Optik von KI-Seiten (Verläufe, Kartenraster, Standardschriften) ist nicht Thema der Quelle; dieser Skill setzt beim Inhalt an.

## Verwandte Skills

- [brand-identity](../brand-identity/SKILL.md): es fehlt eine Marke, auf der die Seite aufbaut
- [component-spec](../component-spec/SKILL.md): einzelne Komponenten der Seite festhalten
- [mobile-pwa](../mobile-pwa/SKILL.md): eine App am Handy statt einer Seite
- [content-marketing](../content-marketing/SKILL.md): der Kernsatz fehlt oder klingt nach Werbung
- [seo](../seo/SKILL.md): die Seite soll über die Suche gefunden werden

## Quellen

Für den ersten Besuch siehe [Forschung, technische Hinweise und Praxisfälle](references/welcome.md#forschung-und-grenzen), geprüft am 2026-12-30.

Geprüft am 2026-12-29. Den Artikel konnte der Agent nur über einen zusammenfassenden Abruf lesen. Mit „Ergänzung“ markierte Punkte stammen nicht aus den Quellen; Warnsignale und Maßstab sind daraus abgeleitet.

- Malik Chohra, How to unslop your design with AI (Fall, Ablauf, Fremdentest, Gegenprobe): <https://codemeetai.substack.com/p/how-to-unslop-your-design-with-ai>
- GitHub, How we designed and wrote the narrative for our homepage (Gliederung als Text vor der Gestaltung): <https://github.blog/news-insights/company-news/how-we-designed-and-wrote-the-narrative-for-our-homepage/>
- GitHub, How we built the GitHub globe (Standbild, bis das 3D-Objekt bereit ist): <https://github.blog/engineering/how-we-built-the-github-globe>
- Stripe, Connect: behind the front-end experience (dekorative Bewegung bei `prefers-reduced-motion` aus): <https://stripe.com/blog/connect-front-end-experience>
- Google, Leitfaden zu KI-Funktionen in der Suche (`llms.txt` wird nicht genutzt): <https://developers.google.com/search/docs/fundamentals/ai-optimization-guide>
