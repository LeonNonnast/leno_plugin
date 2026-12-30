---
id: I-0044
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Technischer Skill payment-integration'
status: done            # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Skill payment-integration mit drei Mustern (Stripe direkt, Merchant of Record, zentraler Abrechnungsdienst), Entscheidungshilfe und gemeinsamem Kern, eingetragen und in der Checkliste
    duties: [test, changelog, 'file:leno-guide/skills/payment-integration/SKILL.md']
    covers: []
    status: done
---

## Bezug und Änderung
Technischer Skill `payment-integration` im Leno Guide nach [add-skill](../../.agents/skills/add-skill/SKILL.md): Zahlungen und Abos an eine eigene App anbinden. Er hilft, zwischen drei Mustern zu wählen, und beschreibt je Muster die Anbindung; Tabellen, Zugangsregel und Empfang der Meldungen sind für alle gleich. Checkliste Abschnitt Z, Version 0.27.0.

Prüfung: `leno-guide/tests/test_skills.py`, `leno validate`, Review durch einen Subagenten, der nicht geschrieben hat.
