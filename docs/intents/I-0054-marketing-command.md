---
id: I-0054
type: feature
title: Marketingkampagne mit einem Kurzbefehl starten
status: done
feature: F-0020
tasks:
  - id: T1
    title: Aufruf für die Kampagne im aktuellen Projekt ohne Kopieren
    status: done
    duties: [docs:leno-guide/skills/marketing/SKILL.md]
    covers: [AC-01, AC-02]
  - id: T2
    title: Einstieg im Plugin und im Praxisindex nachweisen
    status: done
    duties: [test, changelog, docs:leno-guide/skills/leno-guide/references/checklist.md]
    covers: [AC-06]
---

## Bezug und Änderung
Nacharbeit zu [I-0053](I-0053-marketing-campaigns.md) für [Marketing](../features/F-0020-marketing-growth.md). Ein direkt aufrufbarer Skill startet den vorhandenen Auftrag im aktuellen Projekt. Ohne Argumente gelten die Standards des Startauftrags. Freitext darf Zielgruppe, Kanal und Umfang einschränken. Prüfung über Plugin-Tests, Erkennung im Client und unabhängige Gegenlese.

## Prüfung
97 Tests des Guides, Leno-Validierung und Plugin-Validierung bestanden. Claude Code listet den Befehl mit Plugin-Präfix. Die unabhängige Prüfung führte zur Gliederung nach S-10 und expliziten Hinweisen auf die Voraussetzungen für Export und QR-Ziel. Der Test der Erkennung löst keine Kampagne aus.
