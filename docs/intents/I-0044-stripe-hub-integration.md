---
id: I-0044
type: feature           # feature | bugfix | refactoring | docs | patch
title: 'Skill Stripe-Hub-Anbindung für eigene Apps'
status: done            # planned | in_progress | review | done | cancelled
feature:           # optional: Kennung des Features, das der Intent umsetzt (z. B. F-0003)
taskflow_ref:           # optional: Verweis auf die Darstellung in Taskflow
tasks:
  - id: T1
    title: Plugin stripe-hub-integration mit Skill stripe-hub-integration (Ablauf, App-Seite in TypeScript, Registrierung im Hub), eingetragen in beide Marketplaces, README und AGENTS.md
    duties: ["file:stripe-hub-integration/skills/stripe-hub-integration/SKILL.md", "docs:README.md", "changelog"]
    covers: []
    status: done
---

## Bezug und Änderung
Leon möchte, dass künftige eigene Apps einfacher an seinen Abrechnungsdienst `stripe-hub` (privates Repo `LeonNonnast/stripe-hub`) angebunden werden: Abo, Checkout, Coupons, Webhooks und Freischaltung. Maßgeblich bleibt der Contract im README von `stripe-hub`; der Skill beschreibt nur, was eine App und das Hub-Repo dafür tun, und verlinkt sonst dorthin. Erster Anwender ist Ankercode.

Der Skill gehört nicht zur Haltung des Leno Guide und steht darum in einem eigenen Plugin. Weil dieses Repo öffentlich ist, enthält er keine Domains, Railway-Namen, Secrets oder Personendaten aus `stripe-hub`.

Weil `leno install` jedes Plugin des Marketplace einrichtet, greift der Skill nur, wenn stripe-hub genannt wird oder das Repo dessen Env-Namen oder Callback-Route nutzt.

Prüfung: Manifeste und Marketplaces sind gültiges JSON und nennen das Plugin; `leno validate` ohne Fehler; ein separater Subagent prüft den Skill gegen den Contract von `stripe-hub`.

Ursprünglich als I-0024 angelegt (so nennt ihn der Commit aus Pull Request #3); beim Zusammenführen auf I-0044 umnummeriert, weil I-0024 auf main schon vergeben war.
