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

Neues Terminal öffnen, Codex starten und einmal `/hooks` eingeben, um die Hooks zu erlauben. Die Hooks laufen im Hintergrunddienst von Codex: Sieht er den Schlüssel noch nicht, einmal `codex app-server daemon restart` im neuen Terminal ausführen (beendet laufende Arbeit dort).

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

Teilst du im Büro einer Sitzung eine Aufgabe zu, erfährt sie davon wie von Post: eine arbeitende beim nächsten Schritt, eine wartende wird [geweckt](#wecken-wartender-sitzungen). Der Assistent sieht seine Aufgaben mit `leno office task`, übernimmt die nächste mit `leno office task next` und meldet sie mit `leno office task done <id>` als fertig.

Eine Aufgabe ist ein Arbeitsauftrag, aber **keine Freigabe** riskanter oder unumkehrbarer Schritte: Die bestätigst du weiterhin im Gespräch. Kennt dein Büro noch keine Aufgaben, sagt der Befehl das, und die Hooks bleiben dazu still.

## Wecken wartender Sitzungen

Wartet eine Sitzung, erfährt sie von neuer Post ohne dein Zutun; sonst beim nächsten Auftrag.

- **Claude Code:** Der Weck-Hook meldet sich direkt in der Sitzung.
- **Codex:** Nach jeder Antwort wartet ein kleiner Prozess ohne Token-Verbrauch auf Post und reiht dann mit `codex queue` einen Hinweis in genau diese Sitzung ein. Er erscheint dort wie eine Eingabe, markiert als automatisch. Jeder Weckruf ist ein normaler Zug und **verbraucht Tokens**.
  - Nur für Sitzungen der Codex-Oberfläche im Terminal (Linux, macOS; erprobt mit codex-cli 0.179.0 unter Linux), nicht für `codex exec`, IDE, App oder Cloud.
  - Die Sitzung arbeitet mit ihren eigenen Rechten. Darf sie nicht ins Netz oder nach `~/.leno` schreiben, fragt Codex dich im Fenster. `leno` ändert daran nichts.
  - Höchstens ein Wächter je Sitzung, höchstens 10 Weckrufe je Sitzung, Ablauf nach knapp 12 Stunden. Er endet mit der Sitzung oder wenn ein Codex-Fenster in ihrem Ordner schließt (gibt es dort keines und unter macOS: bei jedem Codex-Fenster).
  - **Im Hintergrund** kann ein Zug laufen, wenn ein anderes Codex-Fenster offen bleibt und du im Fenster der Sitzung die Sitzung gewechselt hast, es schließt, während sie noch arbeitet, oder es in einem anderen Ordner gestartet hattest. Das Ergebnis siehst du mit `codex resume` oder `/resume` in der Sitzung und im Büro.
- **Abschalten:** `office_wake: false` in `~/.leno/config.yaml` (oder `LENO_OFFICE_WAKE=off`; bei Codex wirkt die Variable erst nach `codex app-server daemon restart`, die Datei sofort).
- **Abmelden (Codex):** Schließt du das Codex-Fenster (`/quit`, zweimal Strg+C oder Terminal zu), bleibt die Sitzung noch etwa eine Minute im Büro: Der Hintergrunddienst von Codex hält sie so lange und meldet sie dann ab. Mit `codex exec` und `codex --no-daemon` geschieht das sofort. Wird der Rechner oder der Hintergrunddienst vorher hart beendet, kann die Abmeldung ausbleiben. Erprobt mit codex-cli 0.179.0 unter Linux.

## Helfer

Wartet eine Sitzung auf eigene Unter-Assistenten oder auf Arbeit im Hintergrund, soll ihre Figur nicht schlafen. Dafür meldet das Plugin, was nebenher läuft:

- **Claude Code:** Unter-Assistenten (auch im Hintergrund und in Abläufen) beim Beginn und Ende; Befehle und Abläufe im Hintergrund, sobald die Sitzung eine Antwort beendet. Ihr Ende erfährt das Büro, wenn Claude Code danach das nächste Mal antwortet.
- **Codex:** nur Unter-Assistenten (erprobt mit codex-cli 0.179.0); Befehle im Hintergrund nennt Codex den Hooks nicht.

Ein Büro, das Helfer noch nicht kennt, ignoriert das.

## Was dein Rechner verlässt

- Beim Start einer Sitzung eine Prüfsumme der Repo-Adresse, um zu fragen, ob das Repo zu einem Projekt gehört.
- In zugeordneten Projekten: Sitzung, Projekt, Name des Repos und die **Art** der Tätigkeit (arbeitet, liest, dokumentiert, wartet …).
- Wartet die Sitzung im Terminal auf eine Erlaubnis, zusätzlich dieser Grund, damit das Büro „Freigabe nötig“ zeigen kann. Was erlaubt werden soll, geht nicht mit, und erlauben lässt sich dort nichts. Dass du zugestimmt hast, erfährt `leno` nicht: Der Hinweis bleibt, bis das erlaubte Werkzeug fertig ist, der fragende Helfer endet oder du einen neuen Auftrag gibst.
- Zu Helfern nur Beginn, Ende, Art (Unter-Assistent, Ablauf, Befehl) und eine anonyme Kennung.
- Fragen und Nachrichten: der Text, den dein Assistent bewusst schickt.

Nicht gesendet werden Prompts, Befehle, Dateinamen und Inhalte. Ohne Schlüssel und ohne eigene Adresse sendet das Plugin nichts. Zum Datenschutz des Dienstes siehe [office.nonnast.dev](https://office.nonnast.dev).

## Gut zu wissen

- **Ausschalten:** `OFFICE_KEY` entfernen oder `claude plugin disable leno-office@my-plugins`.
- **Eigenes Büro:** `OFFICE_URL` setzen oder `office_url:` in `~/.leno/config.yaml`. Ein Projekt kann das nicht für dich tun: Setzen seine Einstellungen Adresse, Schlüssel, `LENO_CONFIG`, `HOME`, `USERPROFILE`, einen Proxy oder Zertifikate, sendet `leno` nichts.
- **Wecken:** Eine wartende Sitzung wird bei neuer Post geweckt, siehe unten.
- **Nichts passiert?** `leno version` prüfen und `leno office join` aufrufen; die Meldung nennt den Grund.
