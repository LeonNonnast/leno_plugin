# Fehlerliste mit Testfällen

Was in der Praxis schiefging. Die IDs F1 bis F17 stehen für beobachtete oder im Code gefundene Fehler; jeder ist ein Testfall für den nächsten Umbau. Muster: [group-chat.md](group-chat.md), [voice.md](voice.md).

## Sprecherwechsel

| ID | Symptom | Ursache | Regel | Testfall |
| --- | --- | --- | --- | --- |
| F1 | Ben angesprochen, Ada antwortet | Name vermutlich nur mit Satzzeichen erkannt, Frage lief über Ada | G2, S5 | „Hey Ben wie siehst du das“ wechselt sofort, auch falsch geschrieben; „Das Rezept von Ben war gut“ nicht |
| F2 | Antwort steht im Chat, wird aber nicht gesprochen; Wechsel hängt | Seitenwechsel ohne Neuladen lud zwei Skripte ohne feste Reihenfolge; der Sprachteil hing am beendeten Chat | Skripte in fester Reihenfolge; beim Verlassen alles lösen | von einer anderen Seite in den Chat, anrufen, fragen |
| F3 | Neuer Sprecher beginnt mit „Das habe ich nicht verstanden“ | er stellte eine Aufgabe, bevor jemand etwas gesagt hatte | S5: Frage mitgeben | er beantwortet genau die gestellte Frage |
| F4 | Mikrofon beim Wechsel weg | neu geöffnet, ohne Tipp | S5: offen lassen | Wechsel ohne weiteren Tipp, dieselbe Tonspur |
| F5 | nach der Übergabe Stille | Übergabe an sich selbst, an Abwesende oder nur angekündigt | G4 | je Variante: eine Antwort kommt; „Frag Ben und Cem“ ergibt zwei |
| F6 | falsche Stimme | Zuordnung nur nach einem Teil der Rollen | S5 | alle Personen durchgehen, auch selbst angelegte |

## Antworten und Bedienung

| ID | Symptom | Ursache | Regel | Testfall |
| --- | --- | --- | --- | --- |
| F7 | Antworten viel zu lang | Obergrenze zu hoch | G3, S3 | Frage nach einem Vorschlag: ein Vorschlag, eine Nachfrage |
| F8 | etwas angelegt, ohne Bitte | Frage nach Ideen als Auftrag verstanden | G3 | „Hast du eine Idee für …“ ändert nichts |
| F9 | unklar, ob das Mikrofon zuhört | Anzeige sah nach Laden aus | S1, S10 | Zuhören ist ohne ein Wort erkennbar; stummes Mikrofon wird gemeldet |
| F10 | iPhone: Senden braucht zwei Tipps, Eingabe hängt mitten im Bild | erster Tipp schließt nur die Tastatur; Seite bleibt danach verschoben | siehe unten | Tastatur auf und zu, scrollen, App wechseln, dann ein Tipp |
| F11 | Vorgang lässt sich nicht beenden | Server erlaubte es nur im Zustand „aktiv“ | T4 | beenden in jedem Zustand, per Knopf und Chat |

**F10, Lösung in Pseudocode:**

```text
knopf: mousedown → preventDefault            # Fokus bleibt im Feld
       touchend  → preventDefault, wenn innerhalb: aktion()
seite: auf dem Handy steht die Seite, nur die Nachrichten scrollen
       bei visualViewport resize/scroll, und 100/350/800 ms später:
         oben = visualViewport.pageTop
         höhe = Feld hat Fokus ? visualViewport.height : aus CSS
```

## Wechsel zwischen Anruf und Chat

| ID | Symptom | Ursache | Regel | Testfall |
| --- | --- | --- | --- | --- |
| F12 | nach dem Auflegen antwortet die falsche Person | „wer ist dran“ kannte nur der Anruf | G2, S7 | mit Cem telefonieren, auflegen, im allgemeinen Gespräch ohne Namen schreiben: Cem antwortet |
| F13 | Frage gestellt, sofort aufgelegt, keine Antwort | Frage nur gespeichert, nicht gestellt | S7 | Antwort kommt als Text; „Danke, tschüss“ löst nichts aus |
| F14 | im Anruf getippt, die Stimme weiß nichts davon | keine Rückmeldung in die Sitzung | S9 | tippen, dann mündlich danach fragen |

## Unterbrechen

| ID | Symptom | Ursache | Regel | Testfall |
| --- | --- | --- | --- | --- |
| F15 | Satz im Chat ohne Anfang | Anfang einer wiedergegebenen Antwort verworfen, Rest gespeichert | S6 | ins Wort fallen: ganzer Satz oder „ …“ |
| F16 | neue Frage, die alte Antwort wird noch vorgelesen | beide Aufgaben gleich behandelt | S6 | zweite Frage vor der ersten Antwort: nur die zweite ist zu hören; „mhm“ unterbricht nicht |

## Gedächtnis

Beim Testen mit langen, nachgebildeten Gesprächen gefunden:

| Symptom | Ursache | Regel |
| --- | --- | --- |
| Ben vergisst nach viel Geplauder seinen laufenden Vorgang | nur die neuesten Nachrichten zählten | T3: Reserve |
| Smalltalk vor einer Frage verschwindet oder wird Teil der Frage | alles Gesagte ging als eine Aufgabe weg | S3: getrennt speichern |
| nach „Hey Ben“ wird schon Beantwortetes noch einmal gefragt | der ganze Mitschnitt ging mit | S5: nur der letzte Redebeitrag |
| scheitert Bens Antwort, ist wieder Ada dran | erst nach der Antwort gespeichert, wer dran ist | G2: vorher speichern |

## Offen

- **F17:** Eigene Sätze waren im Anruf lückenhaft mitgeschrieben. Die Ursache ist nicht bekannt; der verschluckte Smalltalk oben könnte ein Teil davon sein. Testziel bleibt: Im Chat steht, was gesagt wurde.
