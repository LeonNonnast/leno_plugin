---
id: N-0004
kind: idee  # idee | feedback | fehler
from: mensch  # mensch | agent
about: 'I-0001'
status: neu  # neu | übernommen | erledigt | verworfen
date: 2026-12-10
result:  # beim Abarbeiten: Feature, Intent oder Commit; bei verworfen der Grund
---
Prüfen, ob Codex die Hooks des Plugins leno-guide lädt: Laut Doku liest Codex dieselbe hooks/hooks.json, nachdem sie unter /hooks bestätigt wurde. Erwartet: Sitzungshinweis läuft; die Sperre vor dem Schreiben bleibt vermutlich stumm, weil apply_patch keinen file_path liefert und der Matcher nur Edit, Write, MultiEdit und NotebookEdit kennt. Ergebnis in F-0005 (offene Fachfragen) und im README des Plugins festhalten.
