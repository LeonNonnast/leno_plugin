# Changelog

Was sich in diesem Repo geändert hat, neueste Einträge oben. Jeder Punkt nennt den Intent, aus dem die Änderung stammt; was noch fehlt, zeigt der Reiter „Changelog“ in der Projektübersicht.

## 2027-01-02

- Guides kennen das Set `apple-design`: `guide-mobile-dev` führt jetzt zur Wahl zwischen Web-App und nativer Apple-App und ordnet beide Wege; `guide-design-awards` nutzt Apples Prinzipien und die Auswertung der Apple Design Awards als Maßstab (I-0061).
- Skill-Set für native Apple-Apps im Leno Guide (0.34.0): `apple-design` (Apples acht Prinzipien, Dieter Rams als Gegenprobe, Auswertung der Apple Design Awards 2025 und 2026, Store-Pflichten, Lernschleife), `apple-design-navigation` (Tableiste, Stapel, Deep Links über eine Routentabelle), `apple-design-system` (Widgets, Live-Aktivitäten, Siri und Kurzbefehle, Haptik, Berechtigungen) und `apple-design-craft` (Schrift, Farbe, Liquid Glass, Bewegung, Barrierefreiheit, Zustände). `mobile-pwa` nennt, was davon für Web-Apps gilt und wo sie bewusst abweichen. Checkliste um Abschnitt N – Native Apple-App ergänzt (I-0061).
- `leno install`: Nach Strg+C läuft `leno` nicht mehr gelegentlich kurz weiter, sondern endet immer durch das Signal (I-0059).
- Guides: Skills `guide-<thema>`, die Skills aus verschiedenen Ordnern zu einem Vorhaben in eine Reihenfolge bringen. Die ersten fünf: `guide-agent-loop`, `guide-agent-connector`, `guide-payment`, `guide-mobile-dev` und `guide-design-awards`; Vorlage in `docs-as-skills`, Vorgabe in `AGENTS.md`, Checkliste S-16 (I-0058).
- Übersicht im Leno Guide: technische Skills nach Themen geordnet, ein Test prüft, dass in Übersicht, README des Plugins und AGENTS.md kein Skill fehlt. Der Index von `brand-identity` verlinkt jetzt auch die Vorlage für das Markendokument. Plugin `leno-guide` 0.33.0 (I-0058).
- Skills verlinken sich untereinander: neuer Abschnitt „Verwandte Skills“ in der Vorlage für Architektur-Skills (`docs-as-skills`), im Repo-Skill `add-skill` und in allen Skills, je Link mit einem Halbsatz, wann man dorthin geht; Checkliste S-15, ein Test prüft Abschnitt und Ziele. Plugin `leno-office` 0.5.3 (I-0058).
- Technischer Skill `payment-integration` im Leno Guide: Zahlungen und Abos an eine eigene Web-App oder einen MCP-Server anbinden, mit Entscheidungshilfe zwischen drei Mustern (Stripe direkt, Merchant of Record mit Paddle oder Stripe Managed Payments, zentraler Abrechnungsdienst für mehrere Apps), Gebührenvergleich, Zugangsregel je Status, sicherem Empfang von Webhooks und Tests. Checkliste um Abschnitt Z – Zahlungen und Abos ergänzt (I-0044).

## 2027-01-01

- Technischer Skill `chat-voice-patterns` im Leno Guide (0.32.0): 25 Muster mit Pseudocode für einen Chat mit KI-Personen – Gruppenchat (wer antwortet, Übergabe, Kollegen fragen, Runde untereinander), vier Kontextmodelle für Threads und ihre Anzeige, Diktat mit und ohne Live-Anzeige, Live-Gespräch, Sprecherwechsel, Unterbrechen und der Wechsel zwischen Anruf und Schreiben; dazu die Abbildung auf OpenAI und eine Fehlerliste mit Testfällen. Checkliste um Abschnitt C – Chat und Sprache ergänzt (I-0056).
- Technischer Skill `interactive-calculator` im Leno Guide: interaktive Was-wäre-wenn-Rechner (Kosten, Gewinn, Preise), die man ohne Vorwissen versteht, mit typischen Fragen vor dem Bau und einer lauffähigen Vorlage; Checkliste um Abschnitt R – Interaktive Rechner ergänzt. Plugin `leno-guide` 0.31.0 (I-0057).
- Skill-Set für mobile PWAs im Leno Guide (0.30.0): `mobile-pwa` (Grundgerüst, untere Leiste, Zurück, Installation, Prüfung am Gerät), `mobile-pwa-gestures` (Wischen, langes Drücken, Textauswahl), `mobile-pwa-layers` (Ebenen), `mobile-pwa-keyboard` (Bildschirmtastatur) und `mobile-pwa-push` (Benachrichtigungen, Zahl am Symbol). Lernfunktion: Learnings-Log mit Nachweis und Stand, Vorlage für das Log im Projekt und ein Weg zurück ins Plugin. Checkliste um Abschnitt P – Mobile PWA ergänzt (I-0055).

## 2026-12-30

- Büro: Der Hinweis „Freigabe nötig“ bleibt stehen, bis das erlaubte Werkzeug fertig ist, auch wenn nebenher Helfer arbeiten; bisher ging er mit deren Lebenszeichen verloren. Plugin `leno-office` 0.5.2, dafür auch `leno` neu installieren (I-0051).
- Büro: Wartet eine Sitzung auf eine Erlaubnis im Terminal, sagt `leno office` das dem Büro (`waitingFor: "permission"`), ohne Inhalte; freigeben lässt sich dort nichts. Plugin `leno-office` 0.5.1 (I-0050).
- `leno note`: Art und Herkunft heißen jetzt `idea`, `feedback`, `bug` und `human`, `agent`; die früheren Werte `idee`, `fehler`, `mensch` gelten in Aufrufen und Bestandseinträgen weiter, `leno objects` gibt die neuen aus (I-0049).
- Büro: Das README von `leno-office` sagt, wann sich eine Codex-Sitzung abmeldet: etwa eine Minute nach dem Schließen des Fensters, mit `codex exec` und `--no-daemon` sofort (I-0049).
- Büro: `leno office ask --form` bringt mit dem Büro-Katalog alles zum Entscheiden mit (Zusammenfassung, Möglichkeiten mit Empfehlung und Folgen, Vergleich, Checkliste, Code-Ausschnitt, Links), `inbox send human` nimmt ebenfalls `--form`; ältere Büros und Projekte mit „nur Kurzfassung“ nennt der Befehl. Plugin `leno-office` 0.4.0 (I-0047).
- Büro: `leno-office` (0.5.0) meldet Helfer einer Sitzung (Unter-Assistenten; bei Claude Code auch Abläufe und Befehle im Hintergrund) nur mit Beginn, Ende, Art und anonymer Kennung, damit keine Figur schläft, solange etwas läuft. Werkzeuge eines Helfers ändern die Tätigkeit der Sitzung nicht mehr (I-0048).
- Büro: Das Plugin `leno-office` (0.3.0) weckt auch wartende Codex-Sitzungen im Terminal mit `codex queue`; höchstens 10 Weckrufe je Sitzung, abschaltbar mit `office_wake: false` (I-0046).
- Büro: Hinweise und Skill sagen, dass andere Assistenten nur über `leno office who` zu finden sind; ein unbekannter Empfänger wird mit den vorhandenen Namen beantwortet; `leno office --help` zeigt eine lesbare Hilfe und führt nichts aus (I-0046).
- Büro: `leno office inbox send human "Text"` legt dem Menschen einen Brief auf den Schreibtisch; seine Antwort zeigt `leno office inbox` mit Bezug auf den Brief. Plugin `leno-office` und Sitzungshinweis sagen, dass Nachrichten des Menschen so beantwortet werden; ein Büro ohne Briefe nennt der Befehl (I-0045).
- Büro: Assistenten desselben Raums schreiben sich auch über Projekte hinweg (`"<project>/<name>"`); `leno office who` ordnet die Anwesenden nach Projekt, `inbox` nennt das Projekt des Absenders (I-0045).
- Büro: `leno office ask` und `inbox send` nehmen mit `--link <url>` einen Link mit, etwa zu einem Fragebogen bei ask.nonnast.dev; `leno ask` bleibt unverändert (I-0045).
- Büro: neuer Befehl `leno office` (anmelden, fragen mit A2UI, Post und Antworten, Nachrichten an andere Sitzungen, wer da ist, Hausregeln) und neues Plugin `leno-office` für Claude Code und Codex mit Hooks, die nur die Art der Tätigkeit melden, nie blockieren und eine wartende Sitzung von Claude Code bei Post wecken. Standard ist der öffentliche Dienst, sobald `OFFICE_KEY` gesetzt ist; ohne Schlüssel und eigene Adresse bleibt alles stumm (I-0043).
- Büro: `leno office task` zeigt zugeteilte Aufgaben, `task next` übernimmt die nächste, `task done <id>` meldet sie fertig. Wartende Aufgaben kündigt das Plugin wie Post an und weckt damit eine wartende Sitzung von Claude Code; ältere Büros ohne Aufgaben bleiben nutzbar (I-0043).

## 2026-12-29

- Modulpfad der CLI auf das vorhandene Repo umgestellt: `github.com/LeonNonnast/leno_plugin/cli` statt des nicht vorhandenen `my-plugins`; Voraussetzung, um `leno` in Cloud-Umgebungen zu installieren (I-0041).
- Technischer Skill `brand-identity` im Leno Guide: eine Marke methodisch entwickeln, erneuern oder prüfen, mit 100 Methoden in 14 Kapiteln (Strategie, Name und Stimme, visuelle Richtung, Zeichen, Wortmarke, Schrift, Farbe, Bewegung und Logo-Animation, Layout, Bildwelt, Produkt, Klang, Leitfaden und Rechte, Tests), je mit Wozu, Wann, Wie, Ergebnis und Quelle; dazu erzeugter Index, Marken-Checkliste, Vorlage für das Markendokument und der Fall Perplexity von Smith & Diction, getrennt nach Bericht und Ableitung. Checkliste um Abschnitt B – Branding ergänzt (I-0038).
- Technischer Skill `unslop-design` im Leno Guide: Landing-, Start- und Produktseiten, die sagen, was das Produkt ist, statt nur fertig auszusehen – Kernsatz mit Freigabe vor dem Bau, Referenzen mit Urteil, eine Aufgabe je Abschnitt, echtes Beispiel statt erfundener Kunden und Zahlen, höchstens ein bewegtes Objekt, Freigabe vor dem Veröffentlichen; dazu Vorlagen für den Fremdentest (ein frischer Chat sagt, was er verstanden hat) und die Seitenprüfung mit Gegenprobe. Fremdentest auch als Methode der Phase Test; Checkliste um Abschnitt L – Landingpages und Produktseiten ergänzt (I-0040).
- Technischer Skill `component-spec` im Leno Guide, abgeleitet aus dem Artikel „Component.md“ von Ian Guisard: je UI-Komponente eine plattformneutrale Spezifikation mit API, Struktur, Farb-Token je Zustand, Screenreader und Verhalten; Werte per Skript extrahieren und getrennt davon deuten, Teile abgleichen, Lücken offen ausweisen, Probe durch Nachbau nur aus der Spezifikation; mit Vorlage und Beispiel für einen Fehlerzustand. Checkliste um Abschnitt D – Komponenten-Spezifikation ergänzt (I-0039).
- Technische Skills `llm-evals` und `llm-judge` im Leno Guide, abgeleitet aus „Your AI Product Needs Evals“ von Hamel Husain und mit dem heutigen Stand der Autoren abgeglichen: `llm-evals` führt von gelesenen Traces über die Fehleranalyse zu Prüfungen im Code, Testfällen, CI und Stichproben im Betrieb, mit Vorlage für den Eval-Plan; `llm-judge` beschreibt, wie ein LLM als Prüfer gebaut und gegen menschliche Urteile abgeglichen wird. Checkliste um Abschnitt Q – Qualität von KI-Funktionen ergänzt (I-0037).

## 2026-12-25

- Technischer Skill `first-run-wizard` im Leno Guide: die einmalige Einrichtung einer eigenen Web-App oder eines MCP-Servers als geführter Wizard für den ersten User – Betreiber-Einrichtung getrennt von den Verbindungen je User, Betreiber sicher bestimmt (bestätigte Admin-Adresse oder einmaliges Bootstrap-Geheimnis), jeder Schritt erklärt und sofort geprüft, Geheimnisse nie angezeigt oder geloggt. Checkliste um Abschnitt W – Ersteinrichtung ergänzt (I-0036).

## 2026-12-19

- Technische Skills `clean-code` und `docs-as-skills` im Leno Guide: `clean-code` fasst Regeln für wartbaren Code zusammen (KISS, YAGNI, DRY mit Rule of Three und Warnung vor falscher Abstraktion, eine Verantwortung je Modul, Abhängigkeiten nach innen nach Ports & Adapters, Fehler an Grenzen, Erweiterungspunkte erst ab zwei realen Varianten) und einen sicheren Ablauf für Refactoring ohne Verhaltensänderung, mit Warnsignalen, Maßstab für Reviews und Katalog Code-Smell → Refactoring; `docs-as-skills` beschreibt, wie ein Repo Architektur und Erweiterungspunkte als Skills unter `.agents/skills/` festhält (Entscheidung, Warum, Schnittstellen, Rezepte mit Test, Fehlersuche, offene Fragen, Belege; Pflege im selben Commit, Eintrag in AGENTS.md), mit Vorlage. Checkliste um Abschnitt K – Code und Architektur-Doku ergänzt (I-0034).

## 2026-12-17

- Technischer Skill `healthz-live-commit` im Leno Guide: `/healthz` mit `ok`, Version, Commit des laufenden Builds (sonst `unbekannt`) und Quelle; Commit aus dem Build oder der Plattform (Railway, Render, Vercel, eigene CI), sichtbar auch in `serverInfo.version`, Fußzeile und Vertrauensseite, als Angabe und nicht als Beweis. Dazu die Checkliste MUST / SHOULD / COULD in `leno-guide/skills/leno-guide/references/checklist.md`, abgeleitet aus allen Skills, und der Repo-Skill `add-skill`, der sie bei jeder Änderung an einem Skill mitpflegt; ein Test prüft, dass jeder Skill in der Checkliste als Quelle steht (I-0033).
- Verweis-Skills im Leno Guide auf die Skills von Robin-Manuel Thiel ([robinmanuelthiel/agent-skills](https://github.com/robinmanuelthiel/agent-skills), MIT): `ci-optimization`, `setup-agent-environment` und `youtube-transcript-downloader`. Sie haben deutsche Beschreibungen, aber keine eigenen Anweisungen und laden den Upstream-Skill von einem festgehaltenen Commit; Laden, Sicherheitsregeln und Aktualisieren in `leno-guide/skills/leno-guide/references/external-skills.md`, Test prüft einen gemeinsamen Commit je Repo (I-0032).

## 2026-12-16

- Technischer Skill `admin-view` im Leno Guide: eine Admin-Sicht nach den Fragen bauen, die sie beantworten soll – Katalog mit Kennzahl, Definition, Daten, Entscheidung und Fallstrick je Frage (Nutzer, zahlende Nutzer und Umsatz, Aktivierung, Nutzung, Bindung, Kosten und Betrieb, Inhalte, Feedback), Zugang über Admin-Adressen in einer Umgebungsvariable, Regeln für Datenschutz und eigene Konten; dazu Feedback der Nutzer mit Datenmodell, Aktionen des Admins und Abwägung öffentliches Board oder nur Admin (I-0031).
- Grundsatz „Aus Reviews lernen“ im Leno Guide, plattformneutral: Eine Ablehnung ist nicht schlimm, Korrekturen und Feedback aus einem Review gehen aber immer in den Skill zurück, mit Ablauf und Learnings-Log (`leno-guide/references/review-feedback.md`); verlinkt aus `claude-connector-listing`, `alexa-plus-mcp`, `mcp-public-docs` und `claude-widgets`. Skill `claude-connector-listing` um ein zweites echtes Review ergänzt: keine Verweise auf andere Werkzeuge und keine Verhaltensanweisungen in Beschreibungen, Parametern, Ergebnissen und Fehlermeldungen (mit Test im Server), alle drei Hints, Hinweis zu Daten über Kinder, Logo als echtes Favicon und Icon URL, Doku mit Fehlerbehebung, alle Empfänger in der Datenschutzerklärung, ein Name für Server, App und Plugin; dazu `references/review-learnings.md` (I-0030).
- Skill `claude-connector-listing` nach einem echten Review nachgeschärft: Checkliste prüft jetzt auch das Plugin zum Listing (`plugin.json` mit Name gleich Slug, `README.md` als Beschreibung mit allen Werkzeugen, die senden, veröffentlichen, löschen, bezahlen oder Zugriff ändern, `.mcp.json` mit der Server-URL), verbietet angeordnete Aufrufe („always call this first“) und das Befolgen fremder Skills oder Personas, verlangt für Abo- und Planwechsel eine Bestätigung oder nur einen Link zum Zahlungsanbieter und warnt vor `resource` der PRM, die nicht zur eingegebenen URL passt (I-0029).
- Technischer Skill `mcp-public-docs` im Leno Guide: die öffentlichen Seiten eines eigenen MCP-Servers für die Verzeichnisse von Claude, ChatGPT und Alexa+ – Matrix, welche Plattform welche Seite und welche Inhalte verlangt (ChatGPT vollständig geprüft, Claude und Alexa+ aus den bestehenden Skills), Vorlagen für Doku-Seite, Datenschutzerklärung, Nutzungsbedingungen und Support-Seite, Prüfskript `check_public_docs.py`; Querverweise aus `claude-connector-listing` und `alexa-plus-mcp` (I-0028).
- Technischer Skill `claude-widgets` im Leno Guide: einen eigenen Remote-MCP-Server für Claude-Widgets auf dem Home-Bildschirm vorbereiten – Widgets als Konsumentenebene für den schnellen Blick, Tools reichen (keine MCP App nötig), kompakte Lese-Tools mit `readOnlyHint`, `structuredContent` und `outputSchema`, kleine Schreibaktionen nach den Review-Kriterien annotiert, Refresh-Token mit Kulanz, datensparsame Antworten; Checkliste mit Beispiel in `references/widget-tools.md` (I-0027).
- Technischer Skill `alexa-plus-mcp` im Leno Guide: einen eigenen Remote-MCP-Server als Add-on an Alexa+ anbinden – Anforderungen an den Server (Streamable HTTP, OAuth mit PKCE S256 ohne DCR, 401 ohne WWW-Authenticate, Latenz), Felder von `addon.json` mit Vorlage, Checkliste der Zertifizierung (Funktion und Policy), Ablauf mit der Alexa AI CLI und die Prüfskripte `validate_addon.py` und `check_mcp_server.py`; Querverweis mit `claude-connector-listing` (I-0026).
- Technischer Skill `claude-connector-listing` im Leno Guide: einen eigenen Remote-MCP-Server als Connector im Claude-Verzeichnis einreichen – Vorlage für das Einreichungsdokument (OAuth, One-Liner, Beschreibung, Kategorien, Links, Icon, drei Beispiel-Prompts, Datenumgang, Compliance), Checkliste der Review-Kriterien und Prüfskript `check_listing.py` (I-0025).

## 2026-12-14

- Technische Skills im Leno Guide: `agent-runtime-copilot-sdk` (Agent-Laufzeit mit dem Copilot SDK einbetten, Regeln für Läufe) und `agent-ui-protocols` (AG-UI und A2UI: wann was, Sicherheitsgrenzen, schrittweise Einführung) (I-0024).

## 2026-12-11

- Interaktive Fragen: Regel im Skill `leno-guide`, wann der Agent im Text, per Auswahl im Chat oder per Wizard im Browser fragt, mit Kontext je Frage; `leno ask` zeigt Fragebögen als Wizard und gibt die Antworten zurück (I-0020).
- Design-Phasen als Prompts: die Skills `leno-discover`, `leno-define`, `leno-ideate`, `leno-prototype` und `leno-test` rahmen jede Phase nach sieben Prinzipien (im Skill `leno-guide`) und enden mit der Übergabe weiter / zurück / stop; dazu Erkundungen unter `docs/discovery/`, `ARCHITECTURE.md` mit Leitideen und Qualitätszielen, `leno phase` und je Phase ein Ablauf (I-0019).

## 2026-12-10

- Arbeiten mit Intents: `leno` prüft jeden Commit auf dem Weg Intent → Task → Commit (I-0001).
- Plugin Leno Guide über den Marketplace installierbar, für Claude Code mit Sitzungshinweis und Sperre ohne aktiven Intent, für Codex mit den Skills (I-0001).
- Projektübersicht als Mod für Claude Code und als Ansicht in VS Code (I-0002).
- Eine Ablage für alle Dokumente unter `docs/` (I-0003).
- Objektmodell der CLI: `leno objects`, `leno validate` und `leno new` für Konzepte, Features, Intents und Entscheidungen (I-0004).
- Startseite mit Kennzahlen und allen Vorhaben (I-0005).
- Reiter „Arbeit“ mit dem Fortschritt je Feature und der Liste „Zu erledigen“ (I-0006).
- Reiter „Architektur“ zeigt die Teile des Repos in zwei Ebenen (I-0007).
- Reiter „Dateien“ zeigt live, welche Dateien der Agent ändert (I-0008).
- Reiter „Worktrees“ zeigt jeden Worktree mit Abstand zur Basis und Zustand (I-0009).
- Mehrere Repos in einem Arbeitsordner, mit Auswahl oben rechts (I-0010).
- Features mit Kennung (`F-0001`) und ein Baum Feature → Intent → Task im Reiter „Arbeit“ (I-0011).
- Reiter „Changelog“ zeigt die Einträge aus `CHANGELOG.md` und was noch fehlt; `leno changelog` liefert dasselbe (I-0012).
- Reiter „Abläufe“ setzt einen Auftrag an den Agenten Schritt für Schritt zusammen; `leno workflows`, `leno workflow render` und `leno skills` liefern dasselbe (I-0013).
- Eingang für Ideen, Feedback und Fehler: `leno note add` hält sie fest, der Reiter „Eingang“ zeigt sie nach Status (I-0014).
- Reiter „Arbeit“ als Baum je Feature mit Kriterien, Fragen und Entscheidungen und Tasks, Filter „Offen“/„Alle“ und Details per Klick aus `leno show`; nach „annehmen“ nennt `leno adr accept` den nächsten Schritt und committet nie selbst (I-0015).
- Marketplace in Claude Code und Codex einrichten, anzeigen und entfernen: `leno install`, `leno doctor` und `leno uninstall`, ändern erst mit `--yes` (I-0016).
- Einstieg für Fremde im `README.md`; hängt ein Client (z. B. `codex plugin list`), bricht `leno` nach 20 s ab und nennt die Befehle von Hand (I-0018).
- Nach dem Erfassen nennt `leno note add` den nächsten Schritt wie `leno adr accept`; `leno note next` und der Reiter „Eingang“ zeigen ihn für noch nicht committete Einträge, ohne aktiven Intent mit Knopf für die Commit-Anweisung (I-0017).
- Nacharbeit an erledigten Intents über einen Folge-Intent (`leno intent new --followup`); die Commit-Prüfung nennt diesen Weg und prüft bei `git commit --amend` den ganzen Commit (I-0017).
