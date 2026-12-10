---
id: F-0002
---
# Feature: Eine Ablage für Dokumente

## Verhalten und Nutzen
Als jemand, der mit Agenten an diesem Repo arbeitet, finde ich alle Entscheidungen, Features und Intents an einem Ort, und jeder Commit wird gegen seinen Intent geprüft. So müssen Mensch und Agent nicht wissen, zu welchem Teil des Repos eine Datei gehört, um sie zu finden, und `leno` braucht je Art nur eine Ablage. Problem und Richtung: [CONCEPT.md](../../CONCEPT.md), Strategie „Eine Information, ein Ort“.

## Umfang und Grenzen
Dazu gehören:

- eine globale Ablage `docs/` im Repo-Stamm mit `adr/`, `features/` und `intents/`; die Pfade stehen in [leno.yaml](../../leno.yaml),
- Konzepte bleiben bei dem Ordner, den sie beschreiben (z. B. [CONCEPT.md](../../CONCEPT.md), [cli/CONCEPT.md](../../cli/CONCEPT.md)),
- die Commit-Prüfung durch `leno` ist in diesem Repo über den lokalen Hook eingerichtet (`leno setup`, [intent-workflow](F-0005-intent-workflow.md)) und für Pull Requests über den CI-Workflow [ci.yml](../../.github/workflows/ci.yml).

Nicht dazu gehören: mehrere Ablagen je Repo-Teil, eine eigene Ablage für TRDs (folgt bei Bedarf unter `docs/trd/`), die Einrichtung in anderen Projekten.

## Akzeptanzkriterien
- AC-01: Alle ADRs, Features und Intents des Repos liegen unter `docs/adr/`, `docs/features/` und `docs/intents/`; außerhalb davon gibt es keine weitere Ablage dieser Arten.
- AC-02: Jedes Konzept liegt als `CONCEPT.md` in dem Ordner, den es beschreibt.
- AC-03: `leno.yaml` im Repo-Stamm nennt die Ablagen und `base_branch: main`.
- AC-04: Alle Verweise auf verschobene Dateien führen zum neuen Ort; ein Link auf einen alten Ort bleibt nur, wo er bewusst Geschichte beschreibt.
- AC-05: Ein Commit ohne passenden Task-Trailer wird bei eingerichtetem Hook abgelehnt; die Meldung nennt den nächsten Schritt.
- AC-06: Ein Pull Request mit einem Commit ohne passenden Task-Trailer schlägt im CI-Workflow fehl, auch wenn der Commit lokal mit `--no-verify` entstand.

## Grenzfälle und Fehlerfälle
| Situation | Erwartetes Verhalten |
| --- | --- |
| `leno` fehlt auf einem Rechner | Der Hook lehnt jeden Commit mit dem Hinweis ab, `leno` zu installieren oder einmalig `git commit --no-verify` zu nutzen |
| Commit mit `--no-verify` | Lokal ungeprüft; im Pull Request prüft ihn der CI-Workflow mit `leno check range`. Von Hand nachprüfen lässt er sich mit `leno check range main..HEAD` |
| Das Repo liegt noch nicht auf GitHub | Der CI-Workflow [ci.yml](../../.github/workflows/ci.yml) läuft erst mit GitHub-Remote; bis dahin prüft nur der lokale Hook |
| Push direkt auf `main` ohne Pull Request | Der Workflow führt die Prüfbefehle aus, aber kein `leno check range`; die Commit-Prüfung bleibt beim lokalen Hook |
| Ein Teil des Repos braucht eigene Entscheidungen | Sie liegen trotzdem in `docs/adr/`; der Bezug steht im ADR |
| Neuer Repo-Teil mit Konzept | `CONCEPT.md` in seinem Ordner, ADRs, Features und Intents in `docs/` |

## Verweise und offene Fachfragen
- Arbeitsstand: [I-0003](../intents/I-0003-docs-layout.md).
- Mehrere Ablagen je Repo waren in [intent-workflow](F-0005-intent-workflow.md) offen; mit diesem Feature gibt es in diesem Repo nur eine.
