# leno – Marketplace-CLI – Konzept

Teil des übergeordneten Vorhabens: [CONCEPT.md](../CONCEPT.md).

## Vision

Wer mit dem Marketplace arbeitet, braucht genau ein Werkzeug: Es richtet alles ein und liefert Menschen, Agenten und Oberflächen dieselben verlässlichen Antworten über ein Projekt.

## Mission

Wir bündeln die Funktionen der Plugins an einer Stelle und machen sie für Menschen und Agenten gleichermaßen aufrufbar – mit festen Regeln statt Interpretation.

## Problem

- **Einrichten ist mühsam.** Die Plugins müssen je Assistent einzeln eingerichtet und aktuell gehalten werden. Beleg: Der Leno Guide war in Claude Code nicht installiert und hat deshalb nicht gewirkt.
- **Funktionen sind verstreut.** Jedes Plugin bringt eigene Skripte mit. Wer sie nutzen will – Mensch, Agent oder Oberfläche –, muss wissen, wo welche liegt und wie sie aufgerufen wird.
- **Ohne feste Regeln entstehen unterschiedliche Ergebnisse.** Liest jeder Agent und jede Oberfläche ein Projekt selbst aus, kommen verschiedene Bilder heraus.

Betroffen bin zuerst ich selbst bei der Arbeit mit KI-Agenten in der Kommandozeile, später weitere Nutzer des Marketplace (Annahme).

## Ziel

Ein Befehl richtet den Marketplace ein, und ein Werkzeug beantwortet alle Fragen der Plugins über ein Projekt – für jeden Aufrufer gleich.

## Lösungsansatz

1. **Einrichten.** Den Marketplace mit seinen Plugins für Claude Code und Codex in einem Schritt installieren, aktualisieren und entfernen.
2. **Objekte erkennen und auslesen.** Die Objekte eines Projekts nach festen Regeln finden und als strukturiertes Ergebnis liefern.
3. **Prüfen.** Feststellen, ob Angaben eindeutig auslesbar sind und nichts doppelt steht.
4. **Erzeugen.** Neue Objekte nach den Vorlagen der Plugins anlegen.
5. **Bereitstellen.** Agenten und Oberflächen wie Mod und VS Code nutzen dieselben Funktionen, statt eigene Regeln zu haben.

## Nutzen und Mehrwert

- **Für Menschen:** ein Einstieg, ein Befehl zum Einrichten, eine Stelle für Hilfe.
- **Für Agenten:** verlässliche, maschinenlesbare Antworten statt eigener Auslegung.
- **Für Oberflächen:** dieselben Ergebnisse wie im Chat, ohne eigene Auswertung.

## Strategie

- **Eine Installation, ein Werkzeug.**
- **Verlässlich statt interpretiert.** Feste Regeln liefern das Ergebnis; Agenten nutzen es.
- **Plugins bleiben getrennt.** Die CLI bündelt nur deren Funktionen und vermischt ihre Inhalte nicht.
- **Für Agenten gemacht.** Jede Funktion ist aufrufbar und liefert ihre Ausgabe auch maschinenlesbar.
- **Klein anfangen.** Zuerst Einrichten und die ersten Objekttypen, dann erweitern.
