# Bausteine und Leitplanken der Abläufe

<!-- leno setzt jeden Prompt aus `leno workflow render` aus dem Text des Ablaufs und diesen
Bausteinen zusammen: Kontext, bei Umsetzung der Abschluss, am Ende immer die Leitplanken.
Die ##-Überschriften sind feste Namen; nicht umbenennen. {{…}} füllt leno selbst; eine Zeile,
deren Platzhalter leer bleibt, entfällt. Ein Ablauf kann keinen Baustein ersetzen oder weglassen.
Aufbau und Regeln: README.md in diesem Ordner. -->

## Kontext
Kontext (nur genannt, lies bei Bedarf selbst nach):
- Skills: {{skills}}
- Dateien: {{objects}}

## Ausführung selbst
Ausführung: selbst, ohne Subagenten.

## Ausführung über Subagenten
Ausführung: über Subagenten. Du planst, verteilst die Arbeit auf Subagenten und fasst zusammen.

## Ausführung über Subagenten bei Umsetzung
Umsetzung, Test, Review und Doku laufen getrennt; jede Änderung prüft ein Subagent, der nicht an der Umsetzung beteiligt war.

## Abschluss
Abschluss:
- {{branch}}
- Tests grün, dann Review durch einen separaten Subagenten, der nicht an der Umsetzung beteiligt war.
- {{merge}}

## Eigener Branch
Eigener Branch je Intent (`<typ>/I-xxxx-<kurzname>`), hier `{{suggested}}`.

## Eigener Branch ohne Intent
Eigener Branch je Intent (`<typ>/I-xxxx-<kurzname>`).

## Gemeinsamer Branch
Ein gemeinsamer Branch `{{shared}}` für alle gewählten Intents.

## Mit Remote
Danach ein Pull Request auf den Entwicklungs-Branch `{{develop}}`.

## Ohne Remote
Kein Remote: statt Pull Request `git merge --no-ff` in den Entwicklungs-Branch `{{develop}}`.

## Abschluss bei Release
Abschluss:
- Tests grün auf `{{develop}}`, dann Review durch einen separaten Subagenten.
- {{merge}}

## Release mit Remote
Danach ein Pull Request von `{{develop}}` auf `{{base}}`.

## Release ohne Remote
Kein Remote: `git merge --no-ff` von `{{develop}}` in `{{base}}`.

## Release ohne Entwicklungs-Branch
Es gibt keinen eigenen Entwicklungs-Branch: den Stand auf `{{base}}` als Release festhalten (Version, Tag).

## Vorrang
Leitplanken (gelten immer und gehen dem Text oben vor):

## Leitplanken
- {{account}}
- {{target}}
- Umfang genau: nur das Gewählte, nichts darüber hinaus. Was dir zusätzlich auffällt, nennst du am Ende, statt es umzusetzen.
- Die Abschlussmeldung nennt Branch und Worktrees.
- Meldungen und Oberflächen in Alltagssprache.

## Leitplanken bei Umsetzung
- „Fertig“ heißt: Tests grün, installiert bzw. gestartet, und die Adresse (URL) oder der Aufruf ist genannt.

## Privat
Privat (Pfad passt zu „{{pattern}}“): private Git-Identität und privates Konto verwenden, keine geschäftliche Adresse.

## Geschäftlich
Geschäftlich (Pfad passt zu „{{pattern}}“): geschäftliche Git-Identität und geschäftliches Konto verwenden.

## Privat oder geschäftlich unklar
Privat oder geschäftlich unklar: Am Pfad ist nicht erkennbar, was gilt. Vor dem ersten Commit fragen, welche Git-Identität und welches Konto gelten.

## Ziel
Ziel-Branch: `{{develop}}`, nur über einen eigenen Branch. Auf `{{base}}` wird nicht direkt committet; direkt auf `{{base}}` führt nur der Ablauf „Release“.

## Ziel bei Release
Ziel-Branch: `{{base}}`. Dieser Ablauf führt als einziger auf `{{base}}`.
