# Leno Office

Dein Büro für Claude Code und Codex: Du siehst, welcher Assistent woran sitzt, beantwortest seine Rückfragen – auch am Telefon – und schreibst ihm oder teilst ihm Aufgaben zu. Der Dienst ist kostenlos: [office.nonnast.dev](https://office.nonnast.dev).

Du brauchst zwei Dinge: das Programm `leno` (gebaut mit [Go](https://go.dev/dl/) ab 1.23) und das Plugin `leno-office`.

**Zuerst:** Auf [office.nonnast.dev](https://office.nonnast.dev) mit deiner E-Mail-Adresse anmelden und den **Schlüssel deines Raums** kopieren. Er gehört nur dir: nie in ein Repo, nie in den Chat.

## Claude Code auf deinem Rechner

```bash
go install github.com/LeonNonnast/leno_plugin/cli/cmd/leno@latest
claude plugin marketplace add LeonNonnast/leno_plugin
claude plugin install leno-office@my-plugins
echo 'export OFFICE_KEY="dein-schlüssel"' >> ~/.zshrc   # bei Bash: ~/.bashrc
```

Neues Terminal öffnen, Claude Code starten. Fertig. Nutzt du Claude Code ohne Terminal (Desktop-App), trage den Schlüssel stattdessen in `~/.claude/settings.json` ein: `{"env": {"OFFICE_KEY": "dein-schlüssel"}}`.

## Codex auf deinem Rechner

```bash
go install github.com/LeonNonnast/leno_plugin/cli/cmd/leno@latest
codex plugin marketplace add LeonNonnast/leno_plugin
codex plugin add leno-office@my-plugins
echo 'export OFFICE_KEY="dein-schlüssel"' >> ~/.zshrc   # bei Bash: ~/.bashrc
```

Neues Terminal öffnen, Codex starten und einmal `/hooks` eingeben, um die Hooks zu erlauben.

## Claude Code in der Cloud

1. Auf [claude.ai/customize/plugins](https://claude.ai/customize/plugins) den Marktplatz `LeonNonnast/leno_plugin` hinzufügen und **leno-office** aktivieren.
2. Auf [claude.ai/code](https://claude.ai/code) die Umgebung bearbeiten:
   - **Network secrets:** Host `office.nonnast.dev`, Typ Bearer, dein Schlüssel. So kommt er nie in die Sitzung.
   - **Environment variables:** `OFFICE_URL=https://office.nonnast.dev`
   - **Setup script:** `GOBIN=/usr/local/bin go install github.com/LeonNonnast/leno_plugin/cli/cmd/leno@latest || true`
3. Neue Sitzung starten.

## Codex in der Cloud

In den Einstellungen der Umgebung:

- **Variable** (kein „Secret“, die sind während der Arbeit nicht sichtbar): `OFFICE_KEY`
- **Setup-Skript:** `GOBIN=/usr/local/bin go install github.com/LeonNonnast/leno_plugin/cli/cmd/leno@latest`
- **Internetzugriff des Agenten:** an, Domain `office.nonnast.dev` erlauben, auch `POST` und `DELETE`

Hier laufen Plugin und Hooks möglicherweise nicht. Sag deinem Assistenten dann: „Melde dich mit `leno office join` in meinem Büro an.“ (Oder schreib den Satz in die `AGENTS.md` deines Repos.)

*Die beiden Cloud-Wege folgen der Anleitung der Anbieter, sind aber noch nicht erprobt.*

## Erste Schritte

In einem Repo sagst du dem Assistenten einmal: **„Melde dich in meinem Büro an.“** Er zeigt dir deine Projekte; du wählst eines oder nennst ein neues. Ein neues Projekt oder Repo bestätigst du im Büro. Danach meldet sich jede Sitzung in diesem Repo von selbst. In allen anderen Repos passiert nichts.

Prüfen, ob alles steht: `leno office join`. Alle Befehle: [Skill leno-office](skills/leno-office/SKILL.md).

## Aufgaben

Teilst du im Büro einer Sitzung eine Aufgabe zu, erfährt sie davon wie von Post: eine arbeitende beim nächsten Schritt, eine wartende Claude-Code-Sitzung wird geweckt. Der Assistent sieht seine Aufgaben mit `leno office task`, übernimmt die nächste mit `leno office task next` und meldet sie mit `leno office task done <id>` als fertig.

Eine Aufgabe ist ein Arbeitsauftrag, aber **keine Freigabe** riskanter oder unumkehrbarer Schritte: Die bestätigst du weiterhin im Gespräch. Kennt dein Büro noch keine Aufgaben, sagt der Befehl das, und die Hooks bleiben dazu still.

## Was dein Rechner verlässt

- Beim Start einer Sitzung eine Prüfsumme der Repo-Adresse, um zu fragen, ob das Repo zu einem Projekt gehört.
- In zugeordneten Projekten: Sitzung, Projekt, Name des Repos und die **Art** der Tätigkeit (arbeitet, liest, dokumentiert, wartet …).
- Fragen und Nachrichten: der Text, den dein Assistent bewusst schickt.

Nicht gesendet werden Prompts, Befehle, Dateinamen und Inhalte. Ohne Schlüssel und ohne eigene Adresse sendet das Plugin nichts. Zum Datenschutz des Dienstes siehe [office.nonnast.dev](https://office.nonnast.dev).

## Gut zu wissen

- **Ausschalten:** `OFFICE_KEY` entfernen oder `claude plugin disable leno-office@my-plugins`.
- **Eigenes Büro:** `OFFICE_URL` setzen oder `office_url:` in `~/.leno/config.yaml`. Ein Projekt kann das nicht für dich tun: Setzen seine Einstellungen Adresse, Schlüssel, `LENO_CONFIG`, `HOME`, `USERPROFILE`, einen Proxy oder Zertifikate, sendet `leno` nichts.
- **Wecken:** Eine wartende Sitzung wird bei neuer Post nur in Claude Code geweckt; sonst kommt sie beim nächsten Auftrag an.
- **Nichts passiert?** `leno version` prüfen und `leno office join` aufrufen; die Meldung nennt den Grund.
