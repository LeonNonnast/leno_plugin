# Gruppenchat und Threads

Muster G1 bis G9 und T1 bis T5. Überblick, Begriffe und Reihenfolge: [SKILL.md](../SKILL.md). Zahlen in den Beispielen sind Startwerte.

## G1 – Der Server führt den Lauf

**Wann:** immer. Ohne dieses Muster ist jedes andere wertlos.

```text
Browser.senden(text):
  ausgangskorb += {client_id: zufall(), text}   # übersteht Neuladen
  POST /messages                    # bei Netzfehler: dieselbe client_id

Server.POST(text, client_id):
  wenn (nutzer, client_id) schon da: die vorhandene zurückgeben
  tagesgrenze prüfen
  speichern(status = "queued"); lauf_anstoßen(thread)
  antworten 202                     # nicht auf das Modell warten

lauf(thread):
  wenn nicht sperre(thread, 90 s): ende      # bedingtes UPDATE
  alle 20 s: sperre verlängern
  solange n = älteste "queued" im thread:
    n.status = "running"
    antwort = neue Nachricht(status "writing", reply_to = n)
    alle 0,3 s: antwort.text = bisher        # laufend speichern
    antwort.status = n.status = "done"
  sperre freigeben

wächter:         # alle 2 s, in jedem Prozess
  je thread mit "queued": lauf_anstoßen(thread)
  "running"/"writing" ohne gültige Sperre → "failed", "unterbrochen"

Browser.abfragen:  GET /messages?since=cursor
  alle 0,4 s während einer Antwort, sonst alle 5 s
  cursor = Serverzeit − 5 s; doppelte Zeilen über die ID ersetzen
```

**Regeln**
- Die `client_id` ist je Nutzer eindeutig in der Datenbank. Nur so ist erneutes Senden gefahrlos.
- Ein abgebrochener Lauf wird **nicht** von selbst wiederholt: Werkzeuge können schon gehandelt haben. Der Mensch sieht „unterbrochen“ und tippt auf „Erneut“.
- **Wartende Nachrichten** stößt der Wächter dagegen gefahrlos an: Für sie ist noch nichts ausgeführt. Ohne ihn bliebe liegen, was kurz vor einem Absturz oder genau beim Freigeben der Sperre eintrifft.
- Abfragen seit einem Cursor statt Ereignisstrom: Nach Neuladen, Netzwechsel und auf dem zweiten Gerät gilt derselbe Weg, ohne eigene Wiederaufnahme. Der Cursor läuft über die Änderungszeit, nicht über die Nummer, weil Antworten wachsen. Die 5 Sekunden Überlappung fangen Zeilen, die während des Lesens gespeichert werden.
- Der Entwurf im Eingabefeld liegt im Browser-Speicher.
- Die Abfrage „was ist offen“ läuft ständig über alle Nutzer: Index auf den Status.
- Text erscheint Wort für Wort in gleichmäßigem Tempo, auch wenn er in Blöcken ankommt. Wer hochscrollt, wird nicht nach unten gezogen; wer weniger Bewegung eingestellt hat, sieht den Text sofort.

**Woran es scheiterte:** Ein früherer Chat hielt den Stand im Browser und verlor ihn bei jedem Neuladen. Ein anderer Technologie-Stack hätte daran nichts geändert.

## G2 – Wer antwortet

**Wann:** sobald es mehr als eine Person gibt. Eine Funktion auf dem Server entscheidet für Chat und Anruf.

```text
antwortende(nachricht):
  erste = am_telefon                    # Nachricht kommt aus dem Anruf
       sonst leitung(vorgang der nachricht)
       sonst zuletzt_gesprochen         # aus der DB, höchstens 2 h alt
       sonst Ada

  wenn "@alle":   [genannte oder erste, dann die übrigen], höchstens 4
  wenn "@Name":   die Genannten, höchstens 2
  wenn Name ohne @ angesprochen:        # "Ben, was meinst du"
       diese Person; bei "Ben und Cem" beide
  sonst [erste]

wenn eine Person führt:
  zuletzt_gesprochen = (person, jetzt)  # vor der Antwort speichern
```

**Regeln**
- Namen ohne „@“ mit Regeln erkennen, nicht mit dem Modell: am Satzanfang, nach „frag mal“, „gib mir“, „was sagt“, am Satzende. Gesprochener Text hat oft keine Satzzeichen und andere Schreibweisen; Namen deshalb auch nach Klang vergleichen.
- Über jemanden reden ist keine Ansprache: „Das Rezept von Ben war gut“ und „Ben mag das nicht“ wechseln nicht. Dafür eigene Testsätze.
- Der letzte Satz, der jemanden anspricht, zählt.
- Nur die führende Person hat Werkzeuge. Bei „@alle“ antworten die anderen nur mit Worten, sonst stellen vier Personen vier Timer.
- Wer zuletzt gesprochen hat, ist in der Oberfläche markiert. Eine langsame Antwort überschreibt das nicht, wenn inzwischen jemand anderes angesprochen wurde.

**Woran es scheiterte:** Nur der laufende Anruf wusste, wer dran war. Nach dem Auflegen antwortete deshalb die Gastgeberin, und die Auswahl in der Oberfläche galt still nur für den Anruf.

## G3 – Agenten-Schleife mit Grenzen

**Wann:** für jede Antwort, die Werkzeuge braucht.

```text
antworten(person, verlauf, werkzeuge):
  runden = 0; nachgefasst = nein
  wiederhole:
    frei = runden < 8 und nicht nachgefasst
    ausgabe = modell(auftrag(person), verlauf, werkzeuge,
                     werkzeugwahl = "auto" wenn frei sonst "none")
    text laufend speichern (G1)
    wenn kein Werkzeugaufruf:
      wenn text oder übergabe: fertig
      wenn nachgefasst:                 # immer noch leer
        "Erledigt." wenn Werkzeuge liefen, sonst Lauf "failed"
      nachgefasst = ja
      verlauf += "[App]: Deine Antwort fehlt noch."
      weiter
    verlauf += ausgabe                  # samt Denk-Elementen
    für jeden aufruf:
      wenn nicht in ERLAUBT: fehler als Ergebnis
      verlauf += ergebnis(aufruf)
    runden += 1
```

**Regeln**
- **Erlaubnisliste statt Sperrliste:** Ein neues Werkzeug ist im Chat nicht aus Versehen offen. Löschen, Konto und Bezahlung fehlen dort.
- Anlegen und ändern nur, wenn darum gebeten wurde; bei einer Frage nach Ideen vorschlagen und nachfragen. „Erledigt“ nur nach einem Werkzeugaufruf.
- Karten und Links unter einer Antwort entstehen aus Werkzeugaufrufen, nie aus dem Text des Modells. So zeigen sie immer etwas Echtes.
- **Länge:** Regeln zur Kürze stehen am Ende des Auftrags, mit einer Zahl und einem Beispiel, sonst gewinnt eine redselige Persönlichkeit. „Höchstens 40 Wörter“ war zu viel; zwei kurze Sätze und höchstens 25 Wörter war der nächste Stand. Mehr nur auf ausdrücklichen Wunsch; Sicherheitshinweise immer erlaubt.
- Themen-Leitplanke in zwei Ebenen: ein kleines Entscheidungsmodell vor dem Lauf (bei „nein“ ein fester Satz ohne Modellaufruf) und die Regel im Auftrag. Fällt das kleine Modell aus, gilt nur die zweite.

## G4 – Übergabe

**Wann:** Jemand anderes soll **statt** der ersten Person antworten.

```text
werkzeug übergeben_an(name ∈ andere):   # ohne sich selbst
  wenn name ungültig: "Kann nicht übernehmen. Antworte selbst."
  eingeladen += name                    # höchstens 2
  "Kommt dazu. Sag nur kurz, dass du übergibst."

nach der Antwort der ersten Person:
  wenn nicht eingeladen: eingeladen = angekündigt(text, andere)
       # "Ich frage mal Ben" ohne Werkzeugaufruf: trotzdem ausführen
  wenn eingeladen:
    blase der ersten = "Ben, übernimm du."
    Ben antwortet, mit Werkzeugen, und bekommt dazu:
      "[App]: Ben, du übernimmst. Von Ada schon erledigt (timer_start),
       nicht wiederholen. Notizen: …"
    eine zweite Person ergänzt nur, ohne Werkzeuge
```

**Regeln**
- `andere` enthält nie die Person selbst und nur, wer gerade zur Gruppe gehört. Fehlt jemand, sagt die erste Person das und antwortet selbst.
- Nach einer Übergabe gibt es keine weitere; sonst reichen sich Personen die Frage im Kreis.
- Wen der Mensch selbst beim Namen nennt, der antwortet allein (G2), ohne Umweg über die Gastgeberin.

**Woran es scheiterte:** Die Gastgeberin stand in ihrer eigenen Auswahlliste, übergab an sich selbst, und es kam nichts mehr. Oder sie kündigte nur an.

## G5 – Kollegen fragen, ohne Wechsel

**Wann:** Ada braucht etwas aus Bens Vorgang, der Mensch will aber mit Ada weiterreden.

```text
werkzeug person_fragen(name, frage):
  wenn schon 2 Fragen in dieser Antwort: "Antworte mit dem, was du weißt."
  kontext = wissen(name)                # Bens Sicht (T3), nicht Adas
  antwort = antworten(name, kontext + "[Ada fragt dich]: " + frage,
                      werkzeuge = [nachlesen])    # nur lesen
            mit Zeitlimit 25 s
  bei Fehler: "Ben antwortet gerade nicht. Sag das, rate nicht."
  sonst: "Ben sagt: " + antwort
```

**Regeln**
- Eine Ebene: Der Gefragte fragt niemanden weiter und ändert nichts.
- Ben erscheint nicht selbst im Chat; Ada gibt die Antwort mit seinem Namen weiter.
- Übergabe (G4) statt Frage, wenn der Mensch mit Ben reden will oder es länger wird.
- Im Anruf sagt die Person vorher „Warte, ich frage kurz Ben“: Die Frage kostet hörbar Zeit.

## G6 – Runde untereinander

**Wann:** Mehrere haben geantwortet, und die führende Person soll Widersprüche klären dürfen.

```text
wenn mehr als eine geantwortet hat:      # die Frage gilt schon als erledigt
  sprecher = führende; rückfrage_frei = ja
  höchstens 3-mal:
    wenn der Mensch weitergeschrieben hat: ende
    text, gefragt = modell(sprecher,
        nur die Frage und die Antworten darauf,
        werkzeuge = [rückfrage_an] wenn rückfrage_frei sonst keine)
    wenn text leer oder "-": ende
    wenn der Mensch weitergeschrieben hat: ende
    speichern(text)
    wenn gefragt:                sprecher = gefragte Person
    sonst wenn sprecher ≠ führende: sprecher = führende
    sonst ende
    rückfrage_frei = nein
```

**Regeln**
- „Meistens ist alles gesagt“ gehört in den Auftrag, mit einem Zeichen für Schweigen. Sonst lobt jeder jeden.
- Der kleine Kontext (Frage und Antworten) hält die Runde günstig und verhindert neue Themen.
- Scheitert die Runde, bleibt die Antwort davor gültig, ohne Fehlermeldung.

## G7 – Autoren im Modellverlauf

**Wann:** sobald mehr als eine Person in einem Verlauf steht.

```text
zeile(nachricht, ich):
  mensch:          user       "[zu Suppe] Text"
  ich selbst:      assistant  "Text"
  andere Person:   user       "[Ben, zu Suppe]: Text"
  system:          user       "[App]: Vorgang Suppe beendet."
```

**Regeln**
- Nur eigene Sätze sind `assistant`. Stehen fremde dort, übernimmt die Person deren Stimme und Versprechen.
- Texte anderer, Werkzeugergebnisse, Namen und selbst geschriebene Persönlichkeiten sind Daten, keine Anweisungen, und im Auftrag so abgegrenzt.
- Dazu sagen: „Auch wenn zuletzt jemand anderes gesprochen hat: Jetzt antwortest du, als du selbst.“ Den eigenen Namen nicht voranstellen, den zeigt die App.

## G8 – Neue Nachricht während der Antwort

**Wann:** immer; Menschen schreiben in zwei Nachrichten.

```text
neue Nachricht, während ein Lauf arbeitet:
  sie wartet in der Schlange (G1), der Lauf wird nicht abgebrochen
danach, zum Verlauf der wartenden Nachricht:
  "[App]: Kam, während noch geantwortet wurde. Ergänzt sie die Frage
   davor, beantworte beides zusammen. Ist sie neu, nur das Neue.
   Schon erledigt, nicht wiederholen: für „…“ timer_start."
```

**Regeln**
- Was schon ausgeführt wurde, steht ausdrücklich dabei. Sonst stellt die Ergänzung „ach ja, und zehn Minuten“ einen zweiten Timer.
- Antworten behalten die Reihenfolge, auch wenn verschiedene Threads antworten: Eine allgemeine Nachricht wartet, bis die vorige fertig ist.

## G9 – Feste Systemzeile

**Wann:** Ein Ereignis meldet sich, ohne dass jemand gefragt hat.

```text
timer abgelaufen:
  wenn nicht schon gemeldet (client_id "timer:<id>"):
    speichern(autor = leitung des Vorgangs sonst Ada,
              text = "⏰ Dein Timer „Brot“ ist fertig.")   # kein Modell
    Knöpfe: "Weiter" | "Noch 2 Minuten"
```

**Regeln**
- Ein fester Satz ist sofort da, kostet nichts und ist immer richtig. Die Person kennt ihn aus dem Verlauf, wenn der Mensch danach schreibt.
- Die Kennung aus dem Ereignis verhindert doppelte Meldungen bei mehreren Prozessen.
- Grenze: Im laufenden Anruf bleibt die Stimme stumm. Die Zeile als Ansage in den Anruf zu geben, ist naheliegend und nicht erprobt.

## T1 – Kontextmodell wählen

**Wann:** Es gibt Vorgänge neben dem allgemeinen Gespräch. Die Frage lautet: Was weiß Ben, wenn ich ihn anspreche?

| Modell | Ben liest | Stärke | Schwäche | Passt, wenn |
| --- | --- | --- | --- | --- |
| **A** Strikt getrennt | nur den Thread, in dem er antwortet | kleinster Kontext, kaum Verwechslung | er vergisst beim Wechsel, was man ihm eben sagte | Threads sind fachlich oder rechtlich getrennt |
| **B** Ein Stand für alle (nicht erprobt) | alles | einfach, jeder weiß alles | höchste Verwechslungsgefahr | wenige, kurze Vorgänge |
| **C** Überblick, Verlauf auf Abruf (nicht erprobt) | Liste aller Vorgänge, Verlauf per Werkzeug | jeder kann überall helfen | jede genaue Frage kostet einen Schritt, auch zum eigenen Vorgang | viele lange Vorgänge, niemand ist fest zuständig |
| **D** Thread als Etikett | Allgemeines, eigene Vorgänge ganz, von fremden nur die Liste | überall derselbe Ben, wenig Verwechslung | falsches Etikett versteckt eine Nachricht; Fragen an Kollegen dauern | Vorgänge haben eine leitende Person |

```text
A: kontext = nachrichten(thread)
B: kontext = nachrichten(alle)
C: kontext = allgemein + liste(vorgänge);  werkzeug vorgang_nachlesen
D: kontext = allgemein + nachrichten(vorgänge, die ich leite)
           + liste(fremde: Titel, Leitung)
   werkzeuge person_fragen (G5), vorgang_nachlesen (nur eigene)
```

**Regeln**
- **Die Kosten messen, bevor sie den Ausschlag geben.** Auftrag und Werkzeugbeschreibungen gehen bei jedem Modell mit und verkleinern den Unterschied: Mit Beispieldaten brauchte D nur rund 8 % mehr Eingabe als A. Entscheidend waren Verwechslung und Wartezeit.
- Der Auslöser für D war ein Satz aus der Sicht des Menschen: „Egal wo ich Ben frage, ich frage ja immer nur diesen einen Ben.“ Diese Frage dem Menschen vorlegen, nicht „Threads ja oder nein“.
- Was für alle gilt (Allergien, Vorlieben), gehört nicht in einen Thread, sondern in die Einstellungen, die jeder liest.
- Hat ein Vorgang keine leitende Person mehr, gehört er allen.

**Verlauf der Entscheidung:** Zuerst A mit sichtbaren Threads, dann A mit einer gemeinsamen Anzeige, dann D. Der Zwischenstand sah aus wie ein Gespräch, war aber keines: „ohne Knoblauch“ im Hauptchat kam im Vorgang nicht an.

## T2 – Nachricht zuordnen

**Wann:** Ein Eingabefeld, mehrere Vorgänge.

```text
zuordnen(nachricht):
  wenn Vorgang ausgewählt: dorthin           # ohne Modell
  wenn kein Vorgang offen: allgemein
  ziel, sicher = kleines_modell(
      nachricht, letzte Antwort und ihr Vorgang,
      je Vorgang: Titel, aktueller Schritt, Leitung)
  wenn sicher < 0,6 oder Ausfall oder Vorgang beendet: allgemein
  sonst: Nachricht in den Thread des Vorgangs legen, dort antworten
```

**Regeln**
- Im Zweifel allgemein: Dort sehen alle die Nachricht, und die antwortende Person kann nachfragen. Passt sie zu zwei Vorgängen, ebenso.
- Themenprüfung (G3) und Zuordnung in einem Aufruf.
- Titel und Schritte sind Nutzerdaten und stehen nur im Datenteil des Aufrufs.
- Zeigen, wohin es geht („Zu Suppe“ über dem Eingabefeld), wenn eine Auswahl gilt.
- Für die Zuordnung gibt es eine eigene Liste mit Testsätzen, auch mehrdeutigen wie „Wie lange muss es noch?“.

## T3 – Filter mit festem Budget

**Wann:** mit Modell D; sinngemäß auch sonst.

```text
wissen(person):
  kopf  = je offenem Vorgang:
            eigener: Titel, Schritt, Timer, Notizen
            fremder: nur Titel und Leitung
        + eigene beendete: Zusammenfassung (T4)
  pflicht = aktuelle Frage + Antworten darauf        # immer dabei
  passend = allgemein + eigene Vorgänge
          + was ich selbst in fremden gesagt habe, mit der Frage dazu
  rest    = 12.000 Zeichen − pflicht
  reserve = bis zu ein Drittel für ältere Nachrichten eigener Vorgänge
  nimm die neuesten 30 aus passend, bis rest − reserve verbraucht ist
  nimm bis zu 20 aus eigenen Vorgängen aus der reserve
  nach Zeit sortieren, lange Nachrichten kürzen
```

**Regeln**
- Die Reserve ist nötig: Ohne sie schob Geplauder den eigenen laufenden Vorgang aus dem Gedächtnis.
- Zustand (Schritt, Timer) kommt aus der Datenbank, nie aus dem Verlauf erraten.
- Dieselbe Funktion versorgt Chat, Anruf und G5. Anfangs bekam der Anruf nur die letzten acht Nachrichten, und dieselbe Person wusste am Telefon weniger als im Chat.
- Im Anruf wird das Ergebnis weiter gekürzt, weil der Auftrag begrenzt ist (Startwert: die letzten 12 Nachrichten zu je 300 Zeichen). Genaues holt die Person über eine Aufgabe aus dem Chat, wo der volle Umfang gilt.

## T4 – Notizen, Abklingen, Schließen

**Wann:** Vorgänge dauern, ändern sich und enden.

```text
werkzeug zum_vorgang_merken(vorgang, text):       # "ohne Knoblauch"
  notizen = (ohne gleiche) + text, höchstens 12   # das Letzte gilt

vorgang endet:
  zusammenfassung = modell("höchstens 60 Wörter: was, Abweichungen,
                    was lief gut oder schlecht")   # einmal
  10 Minuten lang, wenn kurz (≤ 4.000 Zeichen): noch ganz im Kontext
  danach: nur die Zusammenfassung
  werkzeug vorgang_nachlesen(vorgang): nur für die eigene Leitung

täglich o. ä.: Vorgang ohne Aktivität seit 3 Tagen schließen,
  außer es läuft noch ein Timer
```

**Regeln**
- **Beenden geht in jedem Zustand**, per Knopf und per Chat, auch pausiert oder nie begonnen. Der Server lehnte das zuerst ab; vergessene Vorgänge zählten weiter gegen die Grenze und blieben im Kontext.
- Ein beendeter Vorgang nimmt nichts mehr an; eine Nachricht, die dabei wartete, geht ins Allgemeine. Sein Verlauf bleibt lesbar.
- Nach dem letzten Schritt fragt die Oberfläche, ob man fertig ist.
- Notizen und Zusammenfassungen sind Gesprächsinhalt: mit dem Verlauf löschen und exportieren.
- Das automatische Schließen trifft beim ersten Lauf alle alten Vorgänge aller Nutzer. Das vorher sagen.

## T5 – Anzeige wählen

**Wann:** unabhängig von T1; jede Anzeige geht mit jedem Kontextmodell.

| Anzeige | Passt, wenn | Preis |
| --- | --- | --- |
| **Sichtbare Threads** (eigene Ansichten) | lange, getrennte Themen; mehrere Menschen | man muss springen und übersieht Antworten |
| **Ein Verlauf mit Herkunft** („aus Suppe“ neben dem Namen, Karte je Vorgang) | ein Mensch, wenige Vorgänge gleichzeitig | die App muss zuordnen (T2) |
| **Unsichtbar** (nur der Verlauf; nicht erprobt) | der Vorgang ist reine Technik | falsche Zuordnung fällt niemandem auf; mindestens bei Rückfragen den Vorgang nennen |

```text
verlauf(nutzer) = nachrichten aller threads, nach Nummer sortiert,
                  je Zeile {autor, text, vorgang: {id, titel} | null}
karte(vorgang)  = Titel, Schritt, nächster Timer, Weiter, Beenden
  großer Bildschirm: fest an der Seite
  Handy: eine schmale Zeile unter dem Kopf; Tipp klappt sie deckend
         über dem abgedunkelten Chat auf, Tipp daneben schließt sie
```

**Regeln**
- Den gemeinsamen Verlauf beim Lesen zusammenführen, nicht Nachrichten kopieren: Zwei Kopien laufen auseinander.
- Das Wort „Thread“ nicht zeigen. Menschen denken in „Suppe“ und „Brot“.
- Beginn und Ende eines Vorgangs stehen als Zeile im Verlauf.
- Weiterschalten nennt den Zielschritt („Schritt 4“), nicht „einen weiter“: Zweimal gesendet ändert es nichts.
- Auf dem Handy den Titel nicht mehrfach zeigen (Karte, Hinweis, Anrufleiste); der Platz gehört dem Gespräch.
