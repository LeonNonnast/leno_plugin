# Fremdentest

Prüft, ob jemand ohne Vorwissen aus einer Seite, einem Text oder einer Oberfläche versteht, was gemeint ist. Gehört zum Skill [unslop-design](../SKILL.md).

## Aufbau

- **Der Fremde ist ein frischer Chat** ohne Verlauf, Projektdateien, Memory oder Projektanweisungen. Der Agent, der die Seite gebaut hat, kennt die Idee und taugt nicht als Fremder. Ein Subagent nur, wenn er weder Kontext noch Projektanweisungen erbt. Kann der Agent keinen solchen Chat starten, gibt er dem Menschen Vorlage und Anhang zum Einfügen und wartet auf die Antwort (beides Ergänzung).
- **Er bekommt nur, was ein Besucher sieht:** vor dem Bau den Text, danach Bilder der Seite und ihren sichtbaren Text. Keinen Kernsatz, keine Erklärung, keinen Hinweis, was sich geändert hat (Ergänzung).
- **Je Runde ein neuer Chat.** Wer die Vorversion kennt, ist kein Fremder mehr.
- **Dasselbe Modell je Runde** (Ergänzung), sonst sagt der Vergleich wenig.

## Vorlage

Wortlaut und die Fragen 3 bis 6 sind eigene Ergänzungen; der Artikel fragt, was verkauft wird, für wen und was unklar ist.

```text
Du siehst diese Seite zum ersten Mal. Im Anhang ist ihr sichtbarer Text [und Bilder der Seite].
Nutze nur das, schlage nichts nach und rate nicht wohlwollend.

1. Was wird hier angeboten? Ein Satz in deinen Worten.
2. Für wen ist es, und was hätte diese Person davon?
3. Was könntest du auf der Seite jetzt sofort tun, und was bekämst du dann?
4. Was gibt es deiner Meinung nach schon, was noch nicht?
5. Welche Stellen sind unklar, widersprechen sich oder versprechen mehr, als das Beispiel zeigt? Zitiere sie.
6. Welchen Abschnitt würdest du nicht vermissen?

Lob ist nicht nötig. Wenn du etwas nicht erkennen kannst, schreib „nicht erkennbar“.
```

## Auswerten

1. Antwort 1 und 2 neben den Kernsatz legen. Weichen sie ab, liegt es an der Seite, nicht am Fremden.
2. Antwort 3 und 4 mit der Ausgangslage vergleichen: Hält der Fremde Unfertiges für fertig, ist die Seite nicht ehrlich genug.
3. Je Beschwerde entscheiden: Text ändern, Beispiel tauschen, Abschnitt streichen oder begründet lassen. Nicht jede ist berechtigt, jede wird gelesen.
4. Eine Note darf man erfragen, sie ist aber kein Ziel. Im beschriebenen Fall fiel sie von 7 auf 4, nachdem ein echtes Beispiel das erfundene ersetzt hatte; der Fremde war dabei ein kleineres Modell. Brauchbar war seine Beschwerde: Er hielt das Beispiel für ein Ergebnis des noch nicht gebauten Produkts.

## Aufhören

- **Fertig,** wenn ein frischer Fremder das Angebot so beschreibt, wie es der Kernsatz meint, und nichts Unfertiges für fertig hält.
- **Nach etwa drei Runden ohne Fortschritt** nicht weiter am Text feilen, sondern Kernsatz und Abschnittsliste dem Menschen neu vorlegen (Ergänzung, Erfahrungswert).
- Vor einer wichtigen Veröffentlichung zusätzlich Menschen fragen: [Nutzertest](../../leno-test/references/methods.md#nutzertest).
