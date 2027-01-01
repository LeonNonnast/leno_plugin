# Diktat, Anruf und Wechsel

Muster S1 bis S11. Überblick: [SKILL.md](../SKILL.md); Muster mit G und T: [group-chat.md](group-chat.md); Aufrufe und Ereignisnamen: [openai.md](openai.md).

## S1 – Diktat ohne Live-Anzeige

**Wann:** Standard für Spracheingabe. Einfach, günstig, der Text erscheint am Ende.

```text
tipp auf Mikrofon:
  zustand = "Mikrofon startet …"
  stream  = mikrofon_öffnen()          # Fehler: sagen, was zu erlauben ist
  aufnahme starten, höchstens 120 s
  zustand = "Ich höre zu"              # Pegel, laufende Zeit, "Fertig"

"Fertig":
  wenn lautester Pegel ≈ 0: "Vom Mikrofon kommt kein Ton", ende
  zustand = "Schreibt auf …"
  text = POST /dictate (aufnahme)      # Schlüssel bleibt auf dem Server
  eingabefeld = was vorher dort stand + text
  wenn senden_vorgemerkt: senden()

"Senden" während des Diktats:
  senden_vorgemerkt = ja; aufnahme beenden
  # scheitert der Text, bleibt alles im Feld und nichts geht ab
```

**Regeln**
- Drei Zustände, die man unterscheiden kann: startet, hört zu, schreibt auf. Nur „hört zu“ bewegt sich mit der Stimme und zählt die Zeit. Eine Anzeige, die nach Laden aussah, ließ Menschen warten statt sprechen.
- Stille nicht verschicken, sondern melden, mit dem Namen des Mikrofons.
- Der Mensch schickt selbst ab. Die App sendet nur, wenn er beim Diktieren auf Senden getippt hat.

## S2 – Diktat mit Live-Anzeige

**Wann:** Der Mensch soll beim Sprechen mitlesen. Zweite Verbindung mit eigenen Kosten und eigener Grenze.

```text
wie S1, zusätzlich beim Start:
  vorschau = live_transkription(stream)      # eigene Verbindung
  je Ereignis:
    delta:     teile[item_id] += delta
    completed: teile[item_id]  = transcript
    eingabefeld = vorher + alle teile
beim Ende:
  vorschau schließen
  eingabefeld = vorher + text der aufnahme    # ersetzt die Vorschau
```

**Regeln**
- **Maßgeblich bleibt die Aufnahme.** Der Live-Verbindung fehlt, was vor ihrem Aufbau gesagt wurde.
- Fällt die Vorschau aus, fehlt nur die Anzeige; das Diktat läuft weiter wie S1. Die Zustände dürfen nicht von ihr abhängen.
- Das Eingabefeld ist währenddessen nicht beschreibbar, sonst überschreibt die Vorschau getippten Text.

## S3 – Anruf mit Delegation an den Chat

**Wann:** Live-Gespräch, der Mensch sieht den Chat. Das Sprachmodell führt das Gespräch, **gearbeitet** wird im normalen Lauf (G1 bis G4).

```text
anrufen(person):
  mikrofon öffnen, Tonausgabe noch im Tipp vorbereiten   # iOS
  angebot → Server → Anbieter → antwort        # Schlüssel bleibt dort
  auftrag = persönlichkeit + regeln + wissen(person)     # T3

text vom Menschen:   gesagt += delta;  sofort im Chat zeigen
text der Person:     gehört += delta;  sofort im Chat zeigen
3,5 s Ruhe:          gesagt und gehört als Nachrichten speichern

redebeitrag = gesagtes seit der letzten Pause über 2,5 s
              oder seit der letzten echten Antwort der Person
frage       = alles Gesagte seit der letzten echten Antwort
              # "Moment, ich schaue" ist keine echte Antwort
smalltalk   = alles davor

aufgabe (delegation id):
  0,9 s warten                          # Mitschrift hinkt nach
  wenn wechsel(gesagt): S5, ende
  smalltalk getrennt speichern
  antworten = chat.senden(frage, am_telefon = person), dann warten
  wenn inzwischen eine neuere Frage: still mitgeben (S6)
  wenn jemand dazugeholt wurde: S5, seine Antwort als Begrüßung
  sonst: antwort zum Aussprechen an id geben
```

**Regeln**
- Der Anbieter liefert weder den Wortlaut der Aufgabe noch das Ende eines Redebeitrags; die App bestimmt beides selbst, wie oben.
- Kein zweiter Weg zu den Werkzeugen. Werkzeugliste, Themenprüfung, Persönlichkeit und Verlauf bleiben an einer Stelle. Der Preis ist eine kurze Pause, bis der Lauf fertig ist.
- In den Auftrag: Fragen zu Daten und alles, was etwas ändert, als Aufgabe an die App geben; nichts behaupten, bevor das Ergebnis da ist.
- **Nicht vorlesen, was schon dasteht:** ein kurzer Satz mit dem Wichtigsten, ganz vorgelesen nur auf Bitte.
- Was die Stimme rund um eine Aufgabe sagt („Moment …“ und die Wiedergabe), wird nicht gespeichert: Die Antwort steht schon im Chat.
- Nur gezeigter Text wird durch den gespeicherten ersetzt, sobald dieser da ist. Frage vor Antwort speichern, dann stimmt die Reihenfolge.
- Gespeichertes Geplauder startet keinen Lauf und zählt nicht gegen die Nachrichtengrenze.
- Ein langer Auftrag wird abgeschnitten: Die Persönlichkeit kürzen, nicht das zuletzt Gesagte.
- Antwort, die zu lange dauert: Das sagen und auf den Chat verweisen.

## S4 – Anruf ohne Anzeige

**Wann:** Hände und Augen sind beschäftigt, das Telefon liegt weg, oder die Oberfläche hat keinen Chat.

**Abgeleitet aus S3, nicht erprobt.** Technisch derselbe Anruf; es ändern sich die Regeln.

```text
wie S3, aber im Auftrag:
  "Der Mensch sieht nichts. Sag alles, was er zum Weitermachen
   braucht, in kurzen Stücken, und frag, ob es weitergehen soll."
  listen: höchstens drei Punkte, dann nachfragen
  ändernde Aktion: vorher nennen, danach das Ergebnis bestätigen
speichern wie in S3, damit man später nachlesen kann
```

**Regeln**
- „Steht im Chat“ ist hier keine Antwort. Ob der Mensch hinsieht, muss die App wissen, z. B. über eine Einstellung; raten sollte sie es nicht.
- Was man sonst sieht, braucht einen Ton oder einen Satz: wer spricht, dass nachgesehen wird, dass aufgelegt wurde.
- Im Browser endet der Anruf bei gesperrtem Bildschirm (S11). Wirklich freihändig geht das nur mit Telefonanschluss oder eigener App.

## S5 – Sprecherwechsel im Anruf

**Wann:** „Hey Ben, wie siehst du das?“, während Ada am Telefon ist, oder Ada holt Ben dazu. Ein Anrufsymbol genügt für alle.

```text
0,7 s nach dem letzten Wort:
  name = server.angesprochen(redebeitrag)   # S3; Regeln aus G2
  wenn name ≠ am_telefon: übergeben(name, frage = redebeitrag)

übergeben(name, frage):
  was vor der Frage gesagt wurde, bei Ada speichern
  alte Sitzung schließen, Mikrofon und Tonausgabe offen lassen
  neue Sitzung mit Bens Stimme, Auftrag und wissen(Ben)
  bei Start: anweisung "Die Person hat dich angesprochen und gesagt:
                        „{frage}“. Antworte jetzt sofort."
  dazugeholt statt angesprochen (seine Antwort steht schon im Chat):
    bei Start diese Antwort aussprechen lassen, nicht erneut speichern
  währenddessen aufgelegt:
    kein neuer Anruf; die Frage als Nachricht an Ben geben (S7)
```

**Regeln**
- Vor jeder Antwort prüfen, ob jemand anderes gemeint ist, ohne Umweg über die Person am Telefon. Der Umweg kostete eine Zwischenantwort und ging oft schief.
- Die Stimme steht beim Start einer Sitzung fest; ein Wechsel ist deshalb immer eine neue Sitzung.
- **Mikrofon offen lassen.** iOS kann es ohne neuen Tipp verweigern.
- Nur die Frage geht mit, nicht schon Beantwortetes.
- Wird jemand dazugeholt, ohne dass etwas offen ist, sagt die App das auf seine erste Aufgabe: „Es gibt nichts Offenes, warte.“ Sonst beginnt er mit „Das habe ich nicht verstanden“.
- Name und Anzeige wechseln mit. Jede Person hat eine feste Stimme, die zu ihr passt, aus einem Feld oder der Rolle; ein Test geht alle Personen durch. Mehrere Figuren sprachen zuerst mit der falschen Stimme.

## S6 – Unterbrechen

**Wann:** Der Mensch spricht, während die Person spricht oder eine Aufgabe läuft.

| Fall | Erkennen | Verhalten |
| --- | --- | --- |
| Einwurf („mhm“, „ja genau“) | nur Füllwörter, während die Person spricht | weiterreden, nichts abschneiden |
| Ergänzung oder neue Frage, Antwort läuft noch im Chat | neue Aufgabe, die alte ist offen | beide Läufe enden; nur die letzte Antwort wird gesprochen |
| ins Wort gefallen | Satz der Person endet ohne Satzzeichen | gespeicherter Satz endet mit „ …“ |

```text
aufgabe:  nr = ++letzte_aufgabe
          antwort = chat.senden(…)
          wenn nr ≠ letzte_aufgabe:
            still mitgeben: "Überholt, nicht vorlesen: " + antwort
          sonst aussprechen

neuer Satz der Person beginnt, wenn:
  mehr als 0,7 s Pause und dazwischen hat der Mensch
  wirklich unterbrochen (mehr als Füllwörter)
```

**Regeln**
- Im Chat steht ein ganzer Satz oder ein erkennbar abgebrochener, nie ein Rest ohne Anfang.
- Die Ereignisse sagen nicht, zu welcher Antwort ein Textstück gehört. Pausen sind eine Krücke; die Zeitstempel der Ereignisse wären genauer ([openai.md](openai.md#nicht-genutzt-nicht-erprobt)).
- Bekannte Lücke: Plaudert die Person genau dann, wenn die Antwort der App eintrifft, fehlt dieser Satz im Chat.
- Zusammen beantwortet wird eine Ergänzung nach G8 im Lauf, nicht in der Stimme.

## S7 – Anruf → Schreiben

**Wann:** auflegen und weitertippen; auch: direkt nach einer Frage auflegen.

```text
auflegen:
  offen = gesagtes ohne echte Antwort
          # "Moment, ich schaue" zählt nicht als Antwort
  wenn aufgabe gemeldet, aber noch nicht an den Chat gegeben,
       oder (offen hat mehr als 2 Wörter
       und ist kein reiner Abschied):
    chat.senden(offen, am_telefon = person)   # Antwort als Text
  rest speichern
  server: zuletzt_gesprochen = person; sekunden melden
```

**Regeln**
- Was schon im Chat läuft, wird dort fertig und **nicht** noch einmal gesendet; sonst handelt es doppelt.
- Danach antwortet ohne Namen, wer am Telefon war, außer die Nachricht gehört zu einem Vorgang, den jemand anderes leitet (G2). In der Datenbank gespeichert, in der Oberfläche markiert.
- „Danke, tschüss“ ist keine Frage; „Danke, und wie lange noch?“ schon. Abschied nur annehmen, wenn kein Fragewort und keine Bitte darin steht.
- Die Seite zu verlassen ist auch ein Auflegen.

## S8 – Schreiben → Anruf

**Wann:** aus dem Chat heraus anrufen.

```text
person  = "@Name" im Eingabefeld
          sonst leitung(ausgewählter Vorgang)
          sonst zuletzt_gesprochen sonst Ada
vorgang = ausgewählter Vorgang, gilt für den ganzen Anruf
auftrag = … + wissen(person) inkl. letzter Nachrichten
bei Erfolg: zuletzt_gesprochen = person
```

**Regeln**
- Steht nur „@Ben“ im Feld, war das die Auswahl für den Anruf: Feld leeren. Einen angefangenen Entwurf stehen lassen.
- Der Auftrag enthält den Verlauf **beim Start**; was später getippt wird, muss nachgereicht werden (S9).

## S9 – Tippen im Anruf

**Wann:** Der Mensch schreibt während des Gesprächs, etwa eine Zahl oder einen Link.

```text
getippte Nachricht ist beantwortet:
  an die Stimme, ohne dass sie spricht:
    "Im Chat: Mensch: …  Ben: …"
```

**Regeln**
- Still mitgeben, nicht aussprechen: Die Antwort steht im Chat. Die Person am Telefon kennt sie ab dann und spricht sie nur an, wenn es gebraucht wird.
- Der Lauf im Chat ist derselbe wie ohne Anruf.

## S10 – Mikrofon

**Wann:** jeder Anruf, und für die Stille-Prüfung auch S1.

```text
jede Sekunde:
  wenn Ton oder Mitschrift ankommt, die Person spricht oder
       nachsieht, oder nicht messbar: stille_seit = jetzt
  sonst wenn jetzt − stille_seit > (hat_schon_funktioniert ? 30 s : 15 s):
    melden: "Vom Mikrofon „…“ kommt kein Ton", Auswahl anbieten
ton ist da: meldung verschwindet von selbst

mikrofon wechselt (entfernt, neues Standardgerät, Auswahl):
  neu = öffnen(); sender.replaceTrack(neu); alt stoppen
  kurz anzeigen: "Mikrofon gewechselt: …"
mikrofon kommt dazu: bleiben, anzeigen welches läuft, neues anbieten
```

**Regeln**
- Nur reden oder zuhören lassen, kein Fehlalarm: Eine frühe Meldung mitten im Zuhören störte mehr, als sie half.
- „Es ist still“ von „ich kann nicht messen“ unterscheiden; iOS hält die Messung manchmal an.
- Kommt Ton an, aber nach acht Sekunden keine Mitschrift, liegt es an der Verbindung: neu anrufen lassen.
- Ein Gerät, das sofort wieder endet, nicht endlos neu öffnen.

## S11 – Ende und Grenzen

**Wann:** jeder Anruf kostet je Minute. Live-Minuten sind der größte Kostentreiber, nicht der Chat-Kontext.

```text
start:  wenn zähler(monat) ≥ grenze(plan): ablehnen
        zähler += 60 s           # falls der Browser nie "Ende" meldet
ende:   zähler += max(0, sekunden − 60)
zähler: UPDATE … SET wert = wert + n   # die Datenbank addiert

auflegen von selbst:
  App im Hintergrund | 90 s Stille | Sprechzeit verbraucht
  Verbindung abgebrochen  → jeweils mit einem Satz, warum
```

**Regeln**
- Lesen, addieren, schreiben im Programm verliert Minuten, sobald zwei Prozesse laufen.
- Die Mindestminute gilt je Sitzung, also auch je Sprecherwechsel. Bei kleinen Kontingenten fällt das auf.
- Ein Limit, das nur der Browser durchsetzt, ist kein Schutz. Wie der Server ein laufendes Gespräch beenden könnte, steht in [openai.md](openai.md#nicht-genutzt-nicht-erprobt).
- Diktate (und ihre Vorschau) haben eigene Grenzen.
- Den Bildschirm während des Anrufs wach halten; „Ton einschalten“ anbieten, wenn der Browser die Wiedergabe verweigert.
- Datenschutz: Die Erklärung nennt, dass Ton an den Anbieter geht. Selbst nur Text speichern, mit Löschfrist.
