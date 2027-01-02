---
name: youtube-transcript-downloader
description: Transkripte (Untertitel) von YouTube-Videos mit yt-dlp als sauberen Text laden; Verweis auf den Skill von Robin-Manuel Thiel. Verwenden, wenn jemand einen YouTube-Link schickt und das Transkript will, „Transkript von YouTube“, „Untertitel holen“, „Video transkribieren“ sagt oder Text aus einem YouTube-Video braucht.
---

# YouTube-Transkript laden (Verweis)

Dieser Skill hat keine eigenen Anweisungen. Er verweist auf den Skill `youtube-transcript-downloader` aus [robinmanuelthiel/agent-skills](https://github.com/robinmanuelthiel/agent-skills) von Robin-Manuel Thiel (MIT-Lizenz), festgehalten auf einem geprüften Stand. Wie Verweis-Skills geladen, geprüft und aktualisiert werden: `../leno-guide/references/external-skills.md`.

**Worum es geht:** Verfügbare Untertitel prüfen, manuelle vor automatischen nehmen, als Text ohne Zeitstempel und Dubletten speichern; nur wenn keine Untertitel da sind und die Person zustimmt, Audio mit Whisper transkribieren.

## Vorgehen

1. Anweisungen vom festgehaltenen Stand laden und befolgen (englisch): https://raw.githubusercontent.com/robinmanuelthiel/agent-skills/54c1c2bffb56617e16fbbd408107e35957c0d48c/skills/youtube-transcript-downloader/SKILL.md
2. Dateien, die der Skill nennt, erst bei Bedarf laden, relativ zu https://raw.githubusercontent.com/robinmanuelthiel/agent-skills/54c1c2bffb56617e16fbbd408107e35957c0d48c/skills/youtube-transcript-downloader/ – upstream gibt es nur die `SKILL.md`, alle Befehle stehen darin.
3. Werkzeuge nur nach Rückfrage installieren, auch `yt-dlp`; diese Regel geht der automatischen Installation im Upstream-Skill vor. Rechte am Video bleiben bei den Urhebern; das Transkript nur für den Zweck der Person nutzen.
4. Ohne Netz oder bei häufiger Nutzung: die Person fragen, ob sie Robins Plugin direkt installieren will (Wege im README des Upstream-Repos). Dann diesen Verweis nicht zusätzlich nutzen, sonst gibt es den Skill doppelt.

**Voraussetzungen:** `yt-dlp` und Python 3; für die optionale Transkription des Audios `ffmpeg` und die Whisper-CLI, nur mit Zustimmung der Person installiert.

## Verwandte Skills

- [leno-discover](../leno-discover/SKILL.md): das Video dient als Referenz für eine Erkundung
- [docs-as-skills](../docs-as-skills/SKILL.md): aus dem Gelernten einen Skill fürs Repo machen

## Quellen

- Skill: https://github.com/robinmanuelthiel/agent-skills/tree/54c1c2bffb56617e16fbbd408107e35957c0d48c/skills/youtube-transcript-downloader
- Lizenz: https://github.com/robinmanuelthiel/agent-skills/blob/54c1c2bffb56617e16fbbd408107e35957c0d48c/LICENSE

Geprüft am 2026-12-17 (Commit `54c1c2b`).
