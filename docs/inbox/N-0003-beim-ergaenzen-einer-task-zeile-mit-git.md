---
id: N-0003
kind: feedback  # idee | feedback | fehler
from: agent  # mensch | agent
about: 'leno check commit-msg'
status: erledigt  # neu | übernommen | erledigt | verworfen
date: 2026-12-10
result: 'fix: L3 prüft bei git commit --amend den ganzen Commit (N-0003), I-0017/T5'  # beim Abarbeiten: Feature, Intent oder Commit; bei verworfen der Grund
---
Beim Ergänzen einer Task-Zeile mit git commit --amend meldet L3 „keine Testdatei geändert“, obwohl der geänderte Commit Tests enthält; geprüft wird offenbar nur, was gerade neu gestaged ist. Ausweg war ein eigener Commit.
