---
id: N-0007
kind: fehler  # idee | feedback | fehler
from: agent  # mensch | agent
about: 'leno new'
status: neu  # neu | übernommen | erledigt | verworfen
date: 2026-12-11
result:  # beim Abarbeiten: Feature, Intent oder Commit; bei verworfen der Grund
---
Mit --id wird eine Kennung nicht als vergeben erkannt, wenn sie nur klein geschrieben im Dateinamen oder nur im Kopf (id:) einer vorhandenen Datei steht; die Dublette meldet erst validate.

Einordnung (Leon, 2026-12-11): Fehler. Kennungen sollten tolerant erkannt werden, auch klein geschrieben oder nur im Kopf; wie genau, ist offen.
