# addon.json

Stand: Alexa+ MCP QuickStart, zuletzt geändert 2026-12-03, geprüft am 2026-12-16. Vorlage: [addon.template.json](addon.template.json). Prüfen mit `scripts/validate_addon.py` (Aufruf in [SKILL.md](../SKILL.md)).

## Felder und Grenzen

Pfade unter `storeListing.locales.<locale>`, wenn nicht anders angegeben.

| Feld | Pflicht | Regel |
| --- | --- | --- |
| `manifestVersion` (oben) | ja | immer `"1.0"` |
| `storeListing.distributionCountries` | ja | Ländercodes nach ISO, z. B. `["US"]` |
| `default` | laut Doku | `"DEFAULT"` |
| `name.value` | ja | höchstens 30 Zeichen |
| `name.spokenForm` | nein | `{ "format": "ipa", "value": "…" }` für die Aussprache |
| `shortDescription` | ja | höchstens 123 Zeichen |
| `fullDescription` | ja | höchstens 4000 Zeichen |
| `examplePhrases` | ja | 3 bis 4 Stück, je höchstens 200 Zeichen (die Functional Requirements sagen „mindestens 3“; das Schema begrenzt auf 4) |
| `privacyAndCompliance.privacyPolicyUrl`, `termsOfUseUrl` | ja | gültige HTTPS-URL |
| `mediaAssets.icons.light` | ja | alle sechs Größen: 72, 64, 88, 126, 180, 241 (quadratisch, z. B. `72x72`) |
| `mediaAssets.icons.dark` | nein | wenn vorhanden, dann alle sechs Größen |
| `mediaAssets.carouselImages` | ja | mindestens eins, `600x900`, `altText` höchstens 250 Zeichen |
| `mediaAssets.bannerImages` | nein | `1200x600`, `altText` höchstens 250 Zeichen |
| `integrations[].type` (oben) | ja | `"MCP"` |
| `integrations[].config.endpoints.default` (oben) | ja | `{ "type": "HTTPS", "uri": "<MCP-URL>" }` |

Alle Bild-URIs: HTTPS, Format PNG, JPG, JPEG oder WEBP, öffentlich erreichbar (eigener Server, CDN, Bucket).

## Texte ableiten

Aus `tools/list`, als Vorschlag für den Menschen:

- `shortDescription`: was der Dienst tut, ein Satz.
- `fullDescription`: die Fähigkeiten nach Werkzeugen gruppiert, ohne Namen der Werkzeuge.
- `examplePhrases`: natürliche Sätze, die je ein echtes Werkzeug treffen, ohne vorangestelltes „Alexa, …“ (so wie im Beispiel der Doku). Sprache der Sätze = Locale.

## Bilder erzeugen

Aus einem quadratischen Ausgangsbild (z. B. 1024 px) und einem Bild im Hochformat, etwa mit ImageMagick:

```bash
for s in 64 72 88 126 180 241; do magick icon-master.png -resize ${s}x${s} icon-${s}x${s}.png; done
magick carousel-master.png -resize 600x900^ -gravity center -extent 600x900 carousel-1.png
```

Mit `--fetch` lädt `validate_addon.py` jedes Bild und vergleicht die echten Maße mit `size`.
