// Package userconfig liest die Nutzereinstellung außerhalb der Repos:
// LENO_CONFIG oder ~/.leno/config.yaml (Vorschlag, offen). Sie gilt für alle
// Repos, z. B. privat oder geschäftlich (Feature workflow-builder) und der Ort
// des Marketplace-Repos (Feature inbox).
package userconfig

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/yamlsubset"
)

// Path ist der Ort der Nutzereinstellung: LENO_CONFIG oder
// ~/.leno/config.yaml; leer, wenn es weder das eine noch HOME gibt.
func Path(getenv func(string) string) string {
	if p := getenv("LENO_CONFIG"); p != "" {
		return p
	}
	if h := getenv("HOME"); h != "" {
		return filepath.Join(h, ".leno", "config.yaml")
	}
	return ""
}

// Read liest die Nutzereinstellung; nil, wenn es sie nicht gibt oder sie
// nicht aus Schlüssel/Wert-Paaren besteht.
func Read(getenv func(string) string) *yamlsubset.Map {
	p := Path(getenv)
	if p == "" {
		return nil
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	data, err := yamlsubset.Parse(string(raw))
	if err != nil {
		return nil
	}
	m, _ := data.(*yamlsubset.Map)
	return m
}

// ExpandHome ersetzt ein führendes ~ durch HOME.
func ExpandHome(p, home string) string {
	if home != "" && (p == "~" || strings.HasPrefix(p, "~/")) {
		return filepath.ToSlash(home) + p[1:]
	}
	return p
}
