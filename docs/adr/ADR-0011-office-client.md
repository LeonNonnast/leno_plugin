# ADR-0011 – Büro-Client in leno: eigenes Plugin, keine Adresse aus dem Repo

Entscheidungsstatus: angenommen · Datum: 2026-12-30

## Entscheidungsfrage und Kontext
Ein Büro ist ein eigener Server, den ein Mensch selbst betreibt: Dort sieht er seine Assistenten, beantwortet Rückfragen und schreibt ihnen. Wie kommen Befehle und Meldungen in jede Umgebung, ohne dass ein fremdes Projekt Daten umlenken kann und ohne dass Uneingerichtete etwas senden? Verhalten: [F-0019](../features/F-0019-buero-sitzungen-anmelden-fragen-und-post-ueber-leno-office.md).

## Erwogene Alternativen
- **A – `leno office …` in der vorhandenen CLI, Hooks im eigenen Plugin `leno-office`:** ein Programm, Büro und Methode getrennt abschaltbar.
- **B – Büro-Hooks im Plugin `leno-guide`:** nichts Zusätzliches zu installieren, aber jede Nutzung der Methode trüge das Büro mit, und dessen Hooks sperren Schreibzugriffe.
- **C – eigenes Büro-Programm:** unabhängig, aber eine zweite Verteilung neben `leno`.

## Entscheidung und Gründe
Angenommen ist **A** (2026-12-29, entschieden durch den Menschen). Verteilt wird die CLI per `go install` aus dem Modul dieses Repos.

- Standardadresse ist der öffentliche Dienst `https://office.nonnast.dev` (2026-12-30, entschieden durch den Menschen). Er gilt nur, wenn `OFFICE_KEY` gesetzt ist; ohne Schlüssel und ohne eigene Adresse wird nichts gesendet. Ändern lässt sich die Adresse in `~/.leno/config.yaml` (`office_url`) oder mit `OFFICE_URL`, nie aus einem Repo. Der Schlüssel kommt nur aus `OFFICE_KEY` und steht in keinem Repo.
- Ein Projekt darf das Büro nicht bestimmen: Die Nutzereinstellung geht der Umgebung vor; setzt ein Projekt `OFFICE_URL`, `OFFICE_KEY`, `LENO_CONFIG`, `HOME`, `USERPROFILE`, einen Proxy oder Zertifikate in seinen Einstellungen für Claude Code oder Codex (in einem Ordner vom Arbeitsordner aufwärts), sendet `leno office` nichts; Weiterleitungen folgt `leno` nicht (Vorschlag, offen).
- Hooks blockieren nie und schlagen nie sichtbar fehl; nur der Weck-Hook meldet sich (Exit 2 an Claude Code).
- Codex kennt kein `asyncRewake`, und kein Hook startet dort einen neuen Zug. Der Stop-Hook startet deshalb einen losgelösten Wächter, der den Hinweis mit `codex queue` in die Sitzung einreiht (I-0046). Er läuft nach der laufenden Arbeit, in derselben Sitzung und mit ihren Rechten. Verworfen: ein wartender Stop-Hook (hält die Sitzung besetzt) und `codex exec resume` mit eigenen Sandbox-Werten (setzt eine offene Sitzung nebenher fort und erweitert Rechte). Grenzen und Abschalten: [README des Plugins](../../leno-office/README.md#wecken-wartender-sitzungen).
- Hooks senden nur Sitzung, Projekt und Art der Tätigkeit, nie Prompts, Befehle, Dateinamen oder Inhalte.
- Helfer (I-0048): `SubagentStart`/`SubagentStop` und, bei Claude Code, `background_tasks` im Stop-Hook. Gesendet werden Beginn, Ende, eine feste Art und eine gekürzte Prüfsumme der Kennung an `POST /me/helpers`; eigene Namen von Unter-Assistenten, Beschreibungen und Befehle nicht. Belegt am 2026-12-30: Claude Code 2.1.358 feuert beide Hooks für das Agent-Werkzeug (auch im Hintergrund) und für Abläufe, codex-cli 0.179.0 für Unter-Assistenten. Das Ende eines Hintergrundbefehls zeigt sich nur im nächsten Stop.
- `leno office ask` und `leno office inbox` sind nur der A2UI-Weg vom Assistenten zur Oberfläche des Büros. `leno ask` und ask.nonnast.dev bleiben, wie sie sind, und werden weder umgestellt noch ersetzt (Klarstellung 2026-12-30); ein Fragebogen dort lässt sich im Büro verlinken (`--link`).

## Folgen und Neubewertung
- Codex bekommt eigene Hooks (`hooks/codex-hooks.json`): Ein dort unbekanntes `asyncRewake` dürfte nicht blockieren.
- `codex queue` und der gemeinsame App-Server sind junge Schnittstellen: Neu prüfen, wenn Codex sie ändert oder selbst wecken kann.
- Die Schnittstelle gehört dem Server. Anwesenheit, Post zwischen Assistenten und Hausregeln laufen über `GET /me/peers`, `POST /me/messages` und `GET /me/rules`; kennt ein älteres Büro sie nicht, sagt der Befehl das.
- Neu bewerten, wenn eine Umgebung ohne Go gebraucht wird (Release-Programme).
