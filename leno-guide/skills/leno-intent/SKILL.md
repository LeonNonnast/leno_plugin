---
name: leno-intent
description: Leno Guide – Arbeitsweise Intent → Task → Commit. Klammert jede Änderung (feature, bugfix, refactoring, docs, patch) als Intent auf einem Branch, zerlegt sie in reviewbare Tasks mit Pflichten (ADR, TRD, Doku, Test) und lässt das Vorgehen vor jedem Commit deterministisch prüfen. Verwenden, wenn in einem Repository mit leno.yaml eine Änderung begonnen, ein Branch angelegt, committet, ein Task oder Intent abgeschlossen wird, sowie bei Task-Trailern, Leno-Ausnahmen und LENO-Prüfmeldungen.
---

# Intent → Task → Commit

## Haltung

**Jede Änderung hat eine Klammer.** Ein Intent organisiert eine Änderung auf genau einem Branch. Er verlinkt die maßgebliche Spezifikation; nur wenn es keine gibt, hält er das kleine Änderungsziel und dessen Prüfung selbst fest.

**Tasks tragen die Verpflichtung.** Ein Task ist ein reviewbares Ergebnis, kann mehrere Commits umfassen und benennt seine Pflichten: ADR, TRD, Doku, Test. Wer einen Task abschließt, belegt, dass die Pflichten erfüllt sind.

**Eine Information, ein Ort.** Für die Zuständigkeit der Dokumente gilt `../leno-guide/references/session-start.md`, Abschnitt „Eine Information, ein Ort“. Im Intent werden fachliche Akzeptanzkriterien, technische Designs und Entscheidungsgründe verlinkt. Task-Ergebnisse beschreiben nur den jeweiligen Arbeitsanteil; Arbeitsstatus und Pflichten stehen ausschließlich im Frontmatter.

## Begriffe

| Begriff | Aufgabe | Ort |
|---|---|---|
| Intent | Klammer für eine Änderung; Typ, Status, Tasks | `docs/intents/I-0012-kurztitel.md` |
| Task | reviewbares Ergebnis mit Pflichten, ein oder mehrere Commits | im Frontmatter des Intents, IDs `T1`, `T2` … |
| Commit | Arbeitsschritt eines Tasks | Trailer `Task: I-0012/T1` |
| ADR | Änderung an Zielsetzung oder Richtung | `docs/adr/` |
| TRD | aktuelles technisches Design eines Bausteins | `docs/trd/` |

Pfade stehen in `leno.yaml`; bestehende Ablagen des Projekts gehen vor.

## Ablauf

1. **Anlegen:** Freie ID mit `python3 .leno/leno_check.py next-id`. Branch `<typ>/I-0012-kurztitel` (`feature/`, `fix/`, `refactor/`, `docs/`, `patch/`). Intent mit `../leno-guide/scripts/create.py intent` anlegen (siehe „Dateien anlegen“); Startstatus ist `planned`.
2. **Feinentwurf (`planned`):** Vorhandene Spezifikation verlinken, nur offene Änderungsfragen klären und Tasks mit passenden Pflichten schneiden. ADR oder TRD nur bei eigenständigem Entscheidungs- oder Designbedarf anlegen bzw. anpassen. Erlaubt sind nur Planungsdateien.
3. **Umsetzung (`in_progress`):** Jeder Commit trägt `Task: I-0012/T1`. Ein Task darf beliebig viele Commits haben, ein Commit mehrere Task-Trailer. Den Task-Status in der Intent-Datei pflegen.
4. **Task abschließen:** Im letzten Commit des Tasks `status: done` setzen. Dann prüft Leno die Pflichten über alle Commits dieses Tasks.
5. **Review (`review`):** Befunde als Commits zum betroffenen Task oder als neuer Task.
6. **Abschließen:** Den Intent auf `done` setzen. Bei relevanter Auslieferungsänderung einen kurzen Changelog-Eintrag mit Verweis ergänzen; die Pflicht dafür im betroffenen Task führen. Ein abgebrochener Intent wird `cancelled`.

Empfohlene Reihenfolge der Tasks: Feinentwurf → Umsetzung → Review-Befunde → Test und Doku. Die Prüfung erzwingt sie nicht.

## Pflichten

| Pflicht | Erfüllt, wenn in den Commits des Tasks … |
|---|---|
| `adr:ADR-0004` | das ADR geändert oder angelegt wurde |
| `trd:TRD-0007` | das TRD geändert oder angelegt wurde |
| `docs:<Pfad>` / `file:<Pfad>` | eine passende Datei geändert wurde (Glob, z. B. `docs:docs/manual/*.md`) |
| `test` | eine Testdatei geändert wurde (`test_patterns`) |
| `changelog` / `concept` | `CHANGELOG.md` bzw. `CONCEPT.md` geändert wurde |

Beim Abschluss braucht `bugfix` einen Test. Ein `feature` erzwingt kein TRD. Dokumentationspflichten nur eintragen, wenn sich deren eigenständiger Inhalt tatsächlich ändert. `docs` darf nur Dokumentation ändern, `patch` nur Abhängigkeits- und Testdateien. `refactoring` hat keine Mindestpflicht.

## Prüfregeln

Die Prüfung läuft vor jedem Commit (commit-msg-Hook) und in der CI über alle Commits des Pull Requests.

| Regel | Inhalt |
|---|---|
| L1 | Branch nennt eine Intent-ID; Intent-Datei existiert, ist gültig und passt zum Lebenszyklus. |
| L2 | Jeder Arbeits-Commit trägt einen Trailer zu einem bestehenden, nicht abgebrochenen Task dieses Intents. |
| L3 | Ein Task auf `done` hat alle Pflichten erfüllt. |
| L4 | Umfang und Mindestpflichten passen zum Intent-Typ. |
| L6 | Ein Intent auf `done` hat keine offenen Tasks und mindestens einen erledigten Task. |

L5 (pauschale ADR-Pflicht bei CONCEPT-Änderungen) entfällt; die übrigen Regelnummern bleiben stabil. Ob eine wesentliche Entscheidung ein ADR braucht, wird im Review beurteilt. Explizite ADR-, TRD- und Changelog-Pflichten prüft weiterhin L3. Ein Intent-Abschluss allein erzwingt keinen Changelog-Eintrag; dessen fachliche Relevanz wird im Review beurteilt.

Meldungen beginnen mit `LENO <Regel>` und nennen unter „Weiter“ den nächsten Schritt.

## Ausnahmen und Grenzfälle

Begründete Ausnahme als Trailer: `Leno-Exempt: <schlüssel> – <grund>`. Ohne Begründung gilt sie nicht. Schlüssel: eine konkrete Pflicht (`trd:TRD-0007`), eine Pflichtart (`test`, `trd`, `adr`, `changelog`), `trailer`, `scope` oder `all`.

Ohne Trailer zulässig: Merge-Commits, `fixup!`/`squash!`/`amend!`, Commits, die nur die Intent-Datei ändern, Branches aus `exempt_branches`. Mit `mode: warn` meldet Leno nur und blockiert nicht, etwa beim Einführen in ein bestehendes Projekt.

| Situation | Vorgehen |
|---|---|
| Kleine Korrektur ohne eigenes Ziel | Eigener Intent `patch` oder `bugfix` mit einem Task; der Aufwand ist gering. |
| Arbeit passt nicht mehr zum Intent | Neuen Intent anlegen, nicht passende Tasks auf `cancelled` setzen. |
| Task ist zu groß | Neue Tasks ergänzen; IDs nie wiederverwenden. |
| Pflicht war falsch geschnitten | Pflicht in der Intent-Datei korrigieren; die Änderung bleibt im Diff sichtbar. |
| Release- oder Notfall-Commit auf `main` | `Leno-Exempt: all – <grund>` oder `exempt_branches`. |
| Hook lokal umgangen (`--no-verify`) | Die CI prüft jeden Commit des PRs erneut. |

## Als Agent

- Vor der ersten Änderung Branch und Intent bestimmen. Fehlt ein passender Intent, ihn vorschlagen, statt eine Ausnahme zu setzen.
- Jeden Commit mit Task-Trailer versehen und den Task-Status im selben Zug pflegen.
- Ausnahmen nur mit nachvollziehbarem Grund und nach Rücksprache mit dem Nutzer.
- Bei einer LENO-Meldung den genannten nächsten Schritt ausführen; die Prüfung nicht umgehen.

## Als Maßstab

- Sind Änderung, Tasks und Status aus dem Intent verständlich und die fachlichen Details über gezielte Verweise auffindbar?
- Ist jeder Task einzeln reviewbar?
- Sind die Pflichten so geschnitten, dass ihr Nachweis etwas aussagt?

## Warnsignale

- Ausnahmen häufen sich: Regeln oder `leno.yaml` anpassen, statt sie zu umgehen.
- Dokumentationspflichten, die nur bereits beschriebene Inhalte wiederholen würden.
- Ein Intent läuft lange und sammelt fremde Arbeit.

## Grenze

Die Prüfung belegt Zuordnung, Lebenszyklus und erfüllte Pflichten. Ob ein TRD inhaltlich passt oder ein Test aussagekräftig ist, bleibt Aufgabe des Reviews.

## Referenzen und Vorlagen

- Vorlage: `templates/intent.md`
- Einrichtung und CI: Skill `leno-setup`
- Quellen: `references/sources.md`

## Dateien anlegen

Aufruf (Skriptpfad relativ zu diesem Skill; aus der Projektwurzel auflösen):

```bash
python3 ../leno-guide/scripts/create.py intent --id I-0001 --title "Änderung" --type feature
```

Gemeinsame Aufrufregeln, Projektüberschreibungen und Optionen: `../leno-guide/references/file-tools.md`.
