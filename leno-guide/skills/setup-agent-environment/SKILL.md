---
name: setup-agent-environment
description: Die Umgebung eines Cloud-Coding-Agenten für ein Repo so einrichten oder reparieren, dass sie der lokalen Entwicklung entspricht – SDKs und Werkzeuge, Umgebungsvariablen, private Paketquellen (z. B. JFrog Artifactory), Cloud-Zugriff über föderierte Anmeldung ohne gespeicherte Geheimnisse, Secrets, Firewall, MCP-Server, Runner, Prüfung; Verweis auf den Skill von Robin-Manuel Thiel. Verwenden, wenn ein Repo für einen Cloud-Agenten vorbereitet, copilot-setup-steps.yml geschrieben oder repariert, dem Agenten Bauen, Testen oder Paket-Restore ermöglicht oder ihm Zugriff auf Entwicklungs-Infrastruktur wie Azure oder AKS gegeben werden soll. Unterstützt derzeit den GitHub Copilot Cloud Agent im Actions-Modus.
---

# Umgebung eines Cloud-Agenten einrichten (Verweis)

Dieser Skill hat keine eigenen Anweisungen. Er verweist auf den Skill `setup-agent-environment` aus [robinmanuelthiel/agent-skills](https://github.com/robinmanuelthiel/agent-skills) von Robin-Manuel Thiel (MIT-Lizenz), festgehalten auf einem geprüften Stand. Wie Verweis-Skills geladen, geprüft und aktualisiert werden: `../leno-guide/references/external-skills.md`.

**Worum es geht:** Eine funktionierende Umgebung mit möglichst wenigen Rechten, in der der Agent tut, was Entwickler lokal tun. Der Ablauf ist plattformunabhängig, Plattform-Details stehen in eigenen Modulen (derzeit GitHub Copilot, Actions-Modus).

## Vorgehen

1. Anweisungen vom festgehaltenen Stand laden und befolgen (englisch): https://raw.githubusercontent.com/robinmanuelthiel/agent-skills/54c1c2bffb56617e16fbbd408107e35957c0d48c/skills/setup-agent-environment/SKILL.md
2. Dateien, die der Skill nennt, erst bei Bedarf laden, relativ zu https://raw.githubusercontent.com/robinmanuelthiel/agent-skills/54c1c2bffb56617e16fbbd408107e35957c0d48c/skills/setup-agent-environment/ – dort liegen Referenzen zu Werkzeugkette, Paketquellen, Zugriff, Azure, Prüfung und Plattform-Modulen sowie Vorlagen (Terraform für Azure-Identität und JFrog-OIDC, `copilot-setup-steps.yml`, Skript für die Agenten-Konfiguration) unter `assets/` im Upstream-Ordner.
3. Der Skill ändert Repo-Einstellungen, Secrets und Cloud-Identitäten. Jede dieser Änderungen vorher mit der Person abstimmen, wie der Skill es unter „Stop and ask before“ selbst verlangt. Vorlagen vom festgehaltenen Stand laden und vor dem Anwenden lesen.
4. Ohne Netz oder bei häufiger Nutzung: die Person fragen, ob sie Robins Plugin direkt installieren will (Wege im README des Upstream-Repos). Dann diesen Verweis nicht zusätzlich nutzen, sonst gibt es den Skill doppelt.

**Voraussetzungen:** Angemeldetes `gh` mit Admin-Rechten am Repo; für Identitäten Terraform und Zugriff auf die Anbieter (z. B. Azure, JFrog).

## Verwandte Skills

- [ci-optimization](../ci-optimization/SKILL.md): dieselben Werkzeuge in der CI schneller machen
- [leno-setup](../leno-setup/SKILL.md): die Leno-Prüfung im Repo einrichten

## Quellen

- Skill: https://github.com/robinmanuelthiel/agent-skills/tree/54c1c2bffb56617e16fbbd408107e35957c0d48c/skills/setup-agent-environment
- Lizenz: https://github.com/robinmanuelthiel/agent-skills/blob/54c1c2bffb56617e16fbbd408107e35957c0d48c/LICENSE

Geprüft am 2026-12-17 (Commit `54c1c2b`).
