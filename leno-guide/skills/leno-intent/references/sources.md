# Quellen: Intent → Task → Commit

| Quelle | Art | Kernaussage | Bezug zur Haltung |
|---|---|---|---|
| Conventional Commits 1.0.0, https://www.conventionalcommits.org/en/v1.0.0/ | Best Practice | Strukturierte Commit-Nachrichten mit Typ und Fußzeilen machen Änderungen maschinell auswertbar. | Commit-Typen entsprechen den Intent-Typen; Trailer stehen in der Fußzeile. |
| Git-Dokumentation „git-interpret-trailers“, https://git-scm.com/docs/git-interpret-trailers | Best Practice | Trailer sind strukturierte Schlüssel/Wert-Zeilen am Ende einer Commit-Nachricht. | Grundlage für `Task:` und `Leno-Exempt:`. |
| Git-Dokumentation „githooks“, https://git-scm.com/docs/githooks | Best Practice | Der commit-msg-Hook kann einen Commit vor seiner Entstehung anhand der Nachricht prüfen und ablehnen. | Ort der deterministischen Prüfung vor dem Commit. |
<!-- Art: Norm | Best Practice | Zitat | Keynote | Buch | Artikel -->
