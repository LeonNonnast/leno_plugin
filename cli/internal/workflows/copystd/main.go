// Command copystd legt die Kopie der Standard-Abläufe an, die leno einbettet
// (ADR-0007): alle .md-Dateien aus leno-guide/workflows nach std/. Aufruf
// über `go generate ./...` im Ordner cli; Arbeitsordner ist das Paket
// internal/workflows.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	src := filepath.Join("..", "..", "..", "leno-guide", "workflows")
	dst := "std"
	if err := run(src, dst); err != nil {
		fmt.Fprintln(os.Stderr, "copystd:", err)
		os.Exit(1)
	}
}

func run(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(src, e.Name()))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dst, e.Name()), b, 0o644); err != nil {
			return err
		}
	}
	return nil
}
