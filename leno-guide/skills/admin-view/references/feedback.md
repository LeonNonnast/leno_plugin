# Feedback der Nutzer: sammeln, bündeln, bearbeiten

Teil der Admin-Sicht ([SKILL.md](../SKILL.md)). Beschreibt die Bausteine und die Abwägung, ob Feedback öffentlich wird.

## Wege hinein

- **Formular in der App:** ein Feld für den Text, eine Auswahl der Kategorie (Idee, Fehler, Lob, Sonstiges), optional die Seite, auf der es abgeschickt wurde.
- **Werkzeug im MCP-Server:** ein schreibendes Werkzeug, mit dem der Nutzer über seinen Assistenten Feedback abgibt. Neutral beschrieben („Sends feedback about the app to its operators“), mit Titel und Annotationen (`readOnlyHint: false`, `destructiveHint: false`, `idempotentHint: false`, `openWorldHint: false`). Keine Aufforderung an das Modell, ungefragt Feedback zu senden; die Beschreibung sagt nur, was das Werkzeug tut.
- Beide Wege schreiben in dieselbe Tabelle und merken sich den Weg (`source: web | mcp`).
- Den Text vor dem Speichern wie andere Eingaben der Nutzer prüfen (Länge, Spam, Einschleusen von Anweisungen), wenn die App dafür schon eine Prüfung hat.

## Datenmodell

| Feld | Zweck |
| --- | --- |
| `id`, `user_id`, `created_at` | Herkunft |
| `source` | `web` oder `mcp` |
| `category` | Idee, Fehler, Lob, Sonstiges |
| `original_text` | was der Nutzer geschrieben hat, unverändert |
| `title`, `text` | vom Admin korrigierbar; anfangs Kopie bzw. aus dem Text abgeleitet |
| `status` | neu, geplant, erledigt, abgelehnt |
| `duplicate_of` | Verweis auf den Haupteintrag; Duplikate bleiben erhalten und zählen beim Haupteintrag mit |
| `admin_note` | interne Notiz, nie öffentlich |
| `is_public` | Freigabe für ein späteres öffentliches Board, Vorgabe `false` |
| `status_changed_at` | wann der Status zuletzt wechselte (für „erledigt im Zeitraum“); alternativ eine Status-Historie |
| `updated_at`, `updated_by` | wer zuletzt bearbeitet hat |

## Aktionen des Admins

- Lesen und filtern (Status, Kategorie, Weg).
- Titel und Text korrigieren (Tippfehler, persönliche Angaben entfernen); der Originaltext bleibt.
- Als Duplikat einem Haupteintrag zuordnen; Zuordnung aufheben.
- Status setzen, interne Notiz schreiben.
- Löschen nur auf Wunsch des Nutzers oder bei Missbrauch, mit Bestätigung.
- Wird ein Konto gelöscht, werden seine Einträge gelöscht oder anonymisiert (`user_id` leeren, `original_text` mit persönlichen Angaben nicht behalten); Duplikat-Zuordnungen bleiben als Zahl erhalten.

Der Nutzer sieht seine eigenen Einträge mit Status, aber nicht die Notiz des Admins.

## Öffentliches Board oder nur Admin?

| | Nur Admin | Öffentliches Board |
| --- | --- | --- |
| Wer sieht Feedback | Admins; jeder Nutzer seine eigenen Einträge | alle Nutzer (oder alle Besucher) |
| Nutzen | ehrliches, auch kritisches Feedback; schnell gebaut | Transparenz, Stimmen zeigen Gewicht, weniger Duplikate, Nutzer sehen Fortschritt |
| Aufwand | Formular, Werkzeug, Admin-Liste | zusätzlich Moderation vor der Veröffentlichung, Stimmen, Schutz vor Spam, Hinweise im Datenschutz (Texte anderer Nutzer werden gezeigt) |
| Risiko | Nutzer fühlen sich nicht gehört, wenn keine Rückmeldung kommt | leeres Board wirkt schwach; persönliche Angaben oder Beleidigungen öffentlich |
| Passt bei | wenigen Nutzern, frühem Stand | einer aktiven Gemeinschaft, die über Wünsche abstimmen will |

Empfehlung für einen frühen Stand: **erst nur Admin, mit Feld `is_public`**. Kuratierte Einträge lassen sich später freigeben, ohne Daten umzubauen. Die Wahl trifft der Mensch; der Skill legt sie ihm mit dieser Tabelle vor.
