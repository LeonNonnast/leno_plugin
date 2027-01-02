---
name: healthz-live-commit
description: Technischer Skill – einen Endpunkt /healthz mit sichtbarem Live-Commit für eine eigene Web-App oder einen eigenen Remote-MCP-Server bauen. /healthz antwortet schnell mit ok, Version, Commit des laufenden Builds (sonst „unbekannt“) und Quelle; der Commit kommt beim Bauen oder zur Laufzeit aus der Plattform (z. B. Railway RAILWAY_GIT_COMMIT_SHA, Render RENDER_GIT_COMMIT, Vercel VERCEL_GIT_COMMIT_SHA) und erscheint auch in serverInfo.version, in der Fußzeile und auf der Seite zu Vertrauen und Sicherheit, mit Link auf genau diesen Stand im Quellcode. Verwenden bei „healthz“, „Health Check“, „Healthcheck-Pfad“, „welcher Commit läuft live“, „Live-Stand zeigen“, „Version im MCP-Server“, „serverInfo.version“, „Deploy prüfen“, „läuft der neue Stand schon“, oder wenn ein Dienst öffentlich läuft und niemand sieht, welcher Code gerade läuft.
---

# /healthz mit sichtbarem Live-Commit

## Wann

- Eine eigene Web-App oder ein eigener Remote-MCP-Server läuft öffentlich (Railway, Render, Vercel, eigener Server) und braucht einen Healthcheck für die Plattform.
- Nach einem Merge soll sich ohne Login prüfen lassen, ob der neue Stand schon live ist.
- Ein Dienst wirbt mit offenem Quellcode oder Datenschutz-Aussagen; Nutzer sollen den Live-Stand mit dem Code vergleichen können.
- Nicht für Monitoring mit Metriken, Traces oder Alarmen: das bleibt beim Hosting. Nicht für eine Prüfung aller Abhängigkeiten (Datenbank, fremde APIs): die gehört, falls nötig, in einen eigenen Endpunkt (siehe Regeln).

## Grundsatz: Der Live-Stand ist eine Angabe, kein Beweis

Ein Dienst nennt selbst, welchen Commit er ausführt. Das macht Deploys prüfbar und Aussagen über den Code vergleichbar. Es beweist aber nicht, dass genau dieser Code läuft: Der Betreiber könnte etwas anderes ausliefern. Wo die Angabe Vertrauen stützen soll (Seite zu Vertrauen und Sicherheit, Doku), steht das so dabei, zusammen mit dem Weg, den Dienst selbst zu betreiben.

## Vertrag von /healthz

```text
GET /healthz  →  200, Content-Type: text/plain; charset=utf-8

ok
version <version>
commit <voller Commit-Hash | unbekannt>
source <URL des Repos>
```

- **Erste Zeile `ok`.** Plattformen werten nur den Status aus (Railway: jeder `2xx`-Status gilt als gesund); Menschen lesen die erste Zeile.
- **Danach Schlüssel und Wert je Zeile**, Reihenfolge fest. So bleibt die Antwort mit `curl` lesbar und mit `grep` auswertbar, ohne JSON-Parser. Neue Zeilen nur hinten anfügen.
- **`commit` immer vorhanden.** Ist der Commit nicht bekannt (lokaler Build, Deploy ohne Git), steht dort das Wort `unbekannt`, nie eine leere Zeile und nie ein geschätzter Wert.
- **`source` nur bei öffentlichem Repo.** Bei einem privaten Repo die Zeile weglassen; der Commit bleibt trotzdem nützlich für den Betreiber.
- **Kein Login, keine Geheimnisse.** Keine Umgebungsvariablen außer dem Commit, keine Hostnamen, keine Konfiguration, keine Nutzerzahlen.

## Woher der Commit kommt

Reihenfolge: (1) beim Bauen eingetragen, (2) zur Laufzeit aus der Umgebung, (3) `unbekannt`. Eintrag beim Bauen ist robuster, weil das Artefakt dann seinen Commit selbst trägt, auch wenn es woanders läuft.

| Plattform | Variable | Verfügbar | Hinweis |
| --- | --- | --- | --- |
| Railway | `RAILWAY_GIT_COMMIT_SHA` | wenn der Deploy von einem GitHub-Trigger kommt | Beim Bau mit Dockerfile nur, wenn das Dockerfile sie mit `ARG RAILWAY_GIT_COMMIT_SHA` anfordert; sonst zur Laufzeit lesen. Deploys per `railway up` ohne Git haben keinen Commit: dann `unbekannt`. |
| Render | `RENDER_GIT_COMMIT` | beim Bauen und zur Laufzeit | – |
| Vercel | `VERCEL_GIT_COMMIT_SHA` | beim Bauen und zur Laufzeit | Nur mit aktivierten System-Umgebungsvariablen im Projekt. |
| eigene CI oder eigener Server | eigenes Build-Argument, z. B. `--build-arg COMMIT=$(git rev-parse HEAD)`; in GitHub Actions `GITHUB_SHA` bei Deploy aus `push` (bei `pull_request` ist es der Merge-Commit) | beim Bauen | Im Image keine `.git`-Ordner mitliefern, nur den Wert. |

Andere Plattformen: vor dem Bau in deren Doku die Variable nachsehen, nicht raten. Gibt es keine, das Build-Argument aus der CI nehmen.

## Wo der Commit noch erscheint

Dieselbe Angabe, an einem Ort ermittelt und überall gleich gezeigt:

- **MCP-Server: `serverInfo.version`** in der Antwort auf `initialize` als `<version>+<commit, 12 Zeichen>`, z. B. `1.4.0+827b1ff3b82a` oder `dev+827b1ff3b82a`. Das `+` ist die Form für Build-Angaben nach Semantic Versioning; ohne Commit nur die Version. So sehen Clients und Prüfer im Inspector, welcher Stand antwortet.
- **Fußzeile der Website:** „Version … · live: Commit <12 Zeichen>“, verlinkt auf `<repo>/tree/<voller Commit>`.
- **Seite zu Vertrauen und Sicherheit** (bzw. Doku): ein Punkt „Live-Stand mit dem Code vergleichen“ mit Link auf `/healthz` und auf den Commit, dazu der Satz, dass es eine Angabe des Servers und kein Beweis ist (Grundsatz oben). Die Seite selbst schreibt der Skill [mcp-public-docs](../mcp-public-docs/SKILL.md).
- **Log beim Start:** eine Zeile mit Version und Commit; so lässt sich ein Fehler im Log einem Stand zuordnen.

Angezeigt werden 12 Zeichen; `/healthz` und Links nutzen den vollen Hash.

## Ergebnis

- `/healthz` nach dem Vertrag oben, mit Tests, und der Healthcheck der Plattform zeigt darauf.
- Der Commit erscheint, an einer Stelle ermittelt, auch in `serverInfo.version`, Fußzeile, Vertrauensseite und Startlog.

## Ablauf

1. **Bestand prüfen.** Gibt es schon einen Healthcheck (z. B. `/health`, `/healthz`, `healthcheckPath` in `railway.json`)? Dann ihn erweitern, keinen zweiten anlegen. Plattform und Build-Weg (Dockerfile, Buildpack, Framework) feststellen.
2. **Commit einlesen**, an einer Stelle beim Start: Build-Wert, sonst Umgebungsvariable der Plattform, sonst leer. Leer wird erst bei der Ausgabe zu `unbekannt`.
3. **`/healthz` bauen** nach dem Vertrag oben. Schnell und ohne Abhängigkeiten: keine Datenbankabfrage, kein Aufruf fremder Dienste.
4. **Commit weiterreichen** an `serverInfo.version`, Fußzeile, Seite zu Vertrauen und Sicherheit und Startlog (Abschnitt oben).
5. **Healthcheck der Plattform eintragen**, z. B. Railway `deploy.healthcheckPath: "/healthz"` in `railway.json` (Wartezeit mit `healthcheckTimeout`, Standard 300 s); dann ersetzt Railway den alten Deploy erst, wenn der neue gesund antwortet. Railway fragt dabei vom Host `healthcheck.railway.app` an: Wer erlaubte Hosts einschränkt, muss ihn zulassen. Railway prüft nur beim Deploy, nicht danach; Überwachung im Betrieb ersetzt das nicht.
6. **Tests schreiben:** `/healthz` beginnt mit `ok` und nennt den gesetzten Commit; ohne Commit steht `commit unbekannt`; die Fußzeile bzw. Vertrauensseite verlinkt `<repo>/tree/<commit>`; `initialize` liefert `version+<12 Zeichen>`.
7. **Nach dem Deploy prüfen:** `curl -s https://<dienst>/healthz` und den Commit mit dem gemergten Stand vergleichen. Steht dort `unbekannt`, den Build-Weg aus der Tabelle oben prüfen.

### Beispiel in Go (Standardbibliothek)

```go
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

// Beim Bauen: go build -ldflags "-X main.version=$VERSION -X main.commit=$COMMIT"
var version, commit = "dev", ""

const repoURL = "https://github.com/<besitzer>/<repo>" // bei privatem Repo leer lassen

func main() {
	if commit == "" {
		commit = os.Getenv("RAILWAY_GIT_COMMIT_SHA") // je Plattform, siehe Tabelle
	}
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		c := commit
		if c == "" {
			c = "unbekannt"
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprintf(w, "ok\nversion %s\ncommit %s\n", version, c)
		if repoURL != "" {
			fmt.Fprintf(w, "source %s\n", repoURL)
		}
	})
	log.Printf("Version %s (Commit %s)", version, commit)
	log.Fatal(http.ListenAndServe(":"+os.Getenv("PORT"), nil))
}
```

Dockerfile für Railway: `ARG RAILWAY_GIT_COMMIT_SHA=` vor dem Build-Schritt und `-X main.commit=${RAILWAY_GIT_COMMIT_SHA}` in den `-ldflags`. In anderen Sprachen gilt dasselbe Muster: Build-Wert als Konstante, sonst Umgebungsvariable beim Start.

## Regeln

- **Ein Ort für den Commit.** Ermittelt wird er einmal beim Start; `/healthz`, `serverInfo`, Seiten und Log lesen denselben Wert.
- **`Cache-Control: no-store`** an `/healthz`, damit kein Proxy oder CDN einen alten Stand zeigt.
- **Liveness, nicht Readiness.** `/healthz` sagt: Der Prozess läuft und antwortet. Soll auch die Datenbank geprüft werden, ein eigener Endpunkt (z. B. `/readyz`) mit Zeitlimit. Sonst blockiert ein kurzer Ausfall eines Dritten auf Railway jeden Deploy; auf Plattformen, die laufend prüfen, startet er den Dienst neu oder nimmt ihn vom Netz.
- **Nicht rate-limitieren wie die API.** Ein Ratenlimit am MCP-Endpunkt gilt nicht für `/healthz`; der Healthcheck der Plattform darf nie an einer Sperre scheitern.
- **Ehrlich formulieren.** Auf öffentlichen Seiten „nennt den Commit, der gerade läuft“, nicht „beweist“ (Grundsatz oben).

## Warnsignale

- `/healthz` liefert nur `ok`, und nach einem Merge weiß niemand, ob der neue Stand live ist.
- Der Commit erscheint an zwei Stellen unterschiedlich, weil er zweimal ermittelt wird.
- `commit` ist leer statt `unbekannt`, oder es steht ein Branchname statt eines Hashes dort.
- `/healthz` fragt Datenbank oder fremde Dienste ab und fällt mit ihnen aus.
- `/healthz` gibt Umgebungsvariablen, Hostnamen oder Konfiguration aus.
- Eine Seite behauptet, der Commit beweise den laufenden Code.

## Grenzen

- Der Skill deployt nichts und ändert keine Einstellungen der Plattform ohne Freigabe.
- Der Commit belegt nicht, welcher Code läuft (Grundsatz oben); dafür bleibt nur der Selbstbetrieb.
- Monitoring, Alarme und Messung der Verfügbarkeit gehören zum Hosting oder zu einem eigenen Dienst.

## Verwandte Skills

- [mcp-public-docs](../mcp-public-docs/SKILL.md): die Vertrauens- und Doku-Seiten, auf denen der Stand erscheint
- [admin-view](../admin-view/SKILL.md): Betrieb und Kosten in der Admin-Sicht zeigen
- [ci-optimization](../ci-optimization/SKILL.md): die Pipeline, die den Commit einbaut, schneller machen

## Quellen

Geprüft am 2026-12-17.

- Railway, Git-Variablen (`RAILWAY_GIT_COMMIT_SHA`, nur bei Deploy von einem GitHub-Trigger): <https://docs.railway.com/variables/reference#git-variables>
- Railway, Variablen beim Bau mit Dockerfile über `ARG`: <https://docs.railway.com/builds/dockerfiles#using-variables-at-build-time>
- Railway, Healthchecks (jeder `2xx` gilt, alter Deploy bleibt bis zum gesunden neuen, Host `healthcheck.railway.app`, Wartezeit 300 s, keine Prüfung nach dem Deploy): <https://docs.railway.com/deployments/healthchecks>, <https://docs.railway.com/platform/advanced-concepts#deploy-options>
- Render, Standard-Umgebungsvariablen (`RENDER_GIT_COMMIT`): <https://render.com/docs/environment-variables>
- Vercel, System-Umgebungsvariablen (`VERCEL_GIT_COMMIT_SHA`): <https://vercel.com/docs/environment-variables/system-environment-variables>
- Semantic Versioning 2.0.0, Build-Angaben nach `+`: <https://semver.org/#spec-item-10>
- MCP, `serverInfo` in `initialize`: <https://modelcontextprotocol.io/specification/latest/basic/lifecycle>
- Vorbild der Umsetzung (Go, Railway): ask me, `/healthz`, `serverInfo.version` und Seite „Vertrauen“: <https://github.com/LeonNonnast/ask_me/pull/5>; dort fehlt am 2026-12-17 noch `Cache-Control: no-store` an `/healthz`.
