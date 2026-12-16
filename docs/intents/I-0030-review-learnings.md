---
id: I-0030
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Review-Feedback in Skills zurückschreiben, Learnings aus dem Connector-Review'
status: done         # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Plattformneutraler Grundsatz „Aus Reviews lernen“ – Ablehnung ist nicht schlimm, Korrekturen und Feedback gehen immer in den Skill zurück; Ablauf, Wer-schreibt-wohin und Format des Learnings-Logs in leno-guide/references/review-feedback.md, Absatz in der Haltung des Skills leno-guide, Verweise aus claude-connector-listing, alexa-plus-mcp, mcp-public-docs und claude-widgets; Test prüft die Verweise
    duties: [test]
    covers: []
    status: done
  - id: T2
    title: Claude-Learnings in claude-connector-listing – Checkliste (keine Tool-Verweise und Verhaltensanweisungen auch in Parametern, Ergebnissen und Fehlern, mit Test im Server; alle drei Hints; Kinderdaten; Logo als echtes Favicon und Icon URL; Doku mit Fehlerbehebung §3.C; alle Empfänger; ein Name), Vorlage, Ablauf Schritt 6, Learnings-Log references/review-learnings.md; Seiten-Learnings in mcp-public-docs (Troubleshooting in der Doku-Seite, Empfänger, Kinderdaten); Version 0.14.0, Changelog
    duties: [changelog]
    covers: []
    status: done
---

## Bezug und Änderung
Nacharbeit zu [I-0029](I-0029-connector-review-learnings.md) (done).

Leon (2026-12-16) hat einen Connector erneut ins Claude-Verzeichnis eingereicht; das Review kam mit „Changes requested“ zurück. Die Befunde werden allgemein formuliert eingearbeitet, ohne den Dienst zu nennen. Leon wünscht dazu einen Grundsatz: Geht etwas im Review nicht durch, ist das nicht schlimm, aber Korrekturen und Feedback werden danach immer in den Skill zurückgeschrieben – unabhängig von der Plattform (Claude, Alexa+, ChatGPT oder andere).

Schnitt:
- **Plattformneutral an einem Ort:** Der Grundsatz steht in `leno-guide/skills/leno-guide/references/review-feedback.md`; die Skills zu Verzeichnissen verlinken ihn. Die Claude-spezifischen Befunde stehen getrennt davon in `claude-connector-listing` (Checkliste und Log).
- **Installierte Skills:** Im Plugin-Cache wird nichts geschrieben; außerhalb des Plugin-Repos gehen Befunde als Vorschlag in die Abschlussmeldung bzw. in den Eingang (Muster aus `alexa-plus-mcp`).
- Das Prüfskript `check_listing.py` bleibt unverändert; die neuen Befunde prüft man am Server und auf den Seiten, nicht im Einreichungsdokument.

Prüfung: `leno-guide/tests` laufen, `leno validate`.
