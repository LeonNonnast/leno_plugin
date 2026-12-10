# leno – Marketplace-CLI

Ein Werkzeug, das den Marketplace einrichtet und die Funktionen seiner Plugins bereitstellt; Ziel und Richtung stehen in [CONCEPT.md](CONCEPT.md).

## Bauen

Go ab 1.23, nur Standardbibliothek. Aus diesem Ordner:

```bash
go build -buildvcs=false -o leno ./cmd/leno
```

`-buildvcs=false` ist nötig, solange das Repo nicht unter Git steht. Die Version setzt `-ldflags "-X main.version=<version>"`, sonst `dev`. Das gebaute Programm nicht einchecken.

Der Modulpfad `github.com/LeonNonnast/my-plugins/cli` ist vorläufig, bis das Repo auf GitHub liegt.

## Aufruf

```bash
leno help      # Hilfe
leno version   # Version
```

Ein unbekannter Befehl gibt die Hilfe auf stderr aus und endet mit Exit-Code 2.

## Prüfen

```bash
test -z "$(gofmt -l .)" && go vet ./... && go test ./...
```

## Dokumentation

- Entscheidungen: [docs/adr/](docs/adr/)
- Features: [docs/features/](docs/features/)
