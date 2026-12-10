package objects_test

// Objekttyp Komponente (Feature architecture-view): Erkennen, Art, Kinder,
// Beziehungen und Prüfmeldungen an den Beispiel-Repos testdata/arch (wie
// dieses Repo, AC-08) und testdata/components (Grenzfälle).

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/LeonNonnast/my-plugins/cli/internal/objects"
	"github.com/LeonNonnast/my-plugins/cli/internal/objects/component"
)

func components(t *testing.T, ix *objects.Index) map[string]*component.Fields {
	t.Helper()
	out := map[string]*component.Fields{}
	for _, o := range ix.OfType(component.Type) {
		f, ok := o.Fields.(*component.Fields)
		if !ok {
			t.Fatalf("%s: Felder %T", o.ID, o.Fields)
		}
		out[o.ID] = f
	}
	return out
}

func uses(ix *objects.Index) []string {
	var out []string
	for _, r := range ix.Relations {
		if r.Kind == objects.Uses {
			out = append(out, r.From+" → "+r.To)
		}
	}
	sort.Strings(out)
	return out
}

func childNames(f *component.Fields) string {
	var out []string
	for _, c := range f.Children {
		out = append(out, c.Part+":"+c.Name)
	}
	return strings.Join(out, ",")
}

// AC-03: Jeder Ordner mit Konzept oder Manifest ist eine Komponente; der
// Stamm, versteckte Ordner, node_modules und Build-Ordner nicht.
func TestComponentDetection(t *testing.T) {
	ix := objects.Scan(copyTree(t, filepath.Join("testdata", "components")))
	got := components(t, ix)
	var ids []string
	for id := range got {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	want := "broken,docs-only,ext,lib,lib/sub,plug,tool,ui,web"
	if strings.Join(ids, ",") != want {
		t.Errorf("Komponenten %v, erwartet %s", ids, want)
	}
	if ix.Get(component.Type, "lib/sub").Title != "Unterteil" || ix.Get(component.Type, "docs-only").Title != "docs-only" {
		t.Error("Titel aus dem Konzept ohne „– Konzept“; nur „Konzept“ ergibt den Ordnernamen")
	}
	if ix.Get(component.Type, "ext").Path != "ext/package.json" || ix.Get(component.Type, "web").Path != "web/CONCEPT.md" {
		t.Error("Pfad: Konzept, sonst erstes Manifest")
	}
	arch := objects.Scan(copyTree(t, filepath.Join("testdata", "arch")))
	if len(arch.OfType(component.Type)) != 4 || arch.Get(component.Type, ".") != nil {
		t.Errorf("Stamm oder node_modules als Komponente: %d", len(arch.OfType(component.Type)))
	}
}

// AC-04: Art aus dem ersten Manifest, sonst aus kind:, sonst other.
func TestComponentKind(t *testing.T) {
	got := components(t, objects.Scan(copyTree(t, filepath.Join("testdata", "components"))))
	for id, want := range map[string]string{
		"tool":      "cli manifest",    // go.mod mit cmd/; kind: client widerspricht
		"plug":      "plugin manifest", // plugin.json vor package.json
		"ext":       "client manifest", // engines.vscode
		"web":       "client concept",  // package.json ohne engines.vscode, kind: client
		"ui":        "other none",      // kind: library ist unbekannt
		"broken":    "other none",
		"docs-only": "other none",
		"lib":       "other none", // go.mod ohne cmd/
	} {
		if f := got[id]; f == nil || f.Kind+" "+f.KindFrom != want {
			t.Errorf("%s: %+v, erwartet %s", id, f, want)
		}
	}
	arch := components(t, objects.Scan(copyTree(t, filepath.Join("testdata", "arch"))))
	for id, want := range map[string]string{"cli": "cli", "smr": "other", "smr/claude-mod": "client", "smr/vscode": "client"} {
		if arch[id].Kind != want {
			t.Errorf("%s: %s, erwartet %s", id, arch[id].Kind, want)
		}
	}
}

// Kinder: Unterkomponenten, Befehle einer CLI (ADR-0006), Pakete eines Go-Moduls.
func TestComponentChildren(t *testing.T) {
	got := components(t, objects.Scan(copyTree(t, filepath.Join("testdata", "components"))))
	for id, want := range map[string]string{
		"lib":  "component:Unterteil,package:lib,package:a", // b hat nur Tests, sub ist Komponente
		"tool": "program:tool",                              // cmd/tool ohne cmd_<name>.go
		"web":  "",
	} {
		if s := childNames(got[id]); s != want {
			t.Errorf("%s: %q, erwartet %q", id, s, want)
		}
	}
	if p := got["lib/sub"].Parent; p == nil || *p != "lib" {
		t.Errorf("Eltern von lib/sub: %v", p)
	}
	arch := components(t, objects.Scan(copyTree(t, filepath.Join("testdata", "arch"))))
	if s := childNames(arch["cli"]); s != "command:objects,command:validate" {
		t.Errorf("Befehle der CLI: %q", s)
	}
	if c := arch["cli"].Children[0]; c.Path != "cli/cmd/leno/cmd_objects.go" || c.Component != nil {
		t.Errorf("Befehl: %+v", c)
	}
	if s := childNames(arch["smr"]); s != "component:Mod,component:VS-Code-Ansicht" {
		t.Errorf("Kinder von smr: %q", s)
	}
}

// AC-05 und AC-06: Beziehungen aus Manifesten ohne Angabe; uses: ergänzt nur,
// was sich nicht ableiten lässt; Fehler mit Datei und Zeile. Ein Kreis wird gezeigt.
func TestComponentRelationsAndFindings(t *testing.T) {
	ix := objects.Scan(copyTree(t, filepath.Join("testdata", "components")))
	want := []string{
		"component:tool → component:lib", // go.mod require/replace
		"component:ui → component:web",   // uses:, Kreis mit web → ui
		"component:web → component:ui",   // package.json file:
	}
	if got := uses(ix); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("Beziehungen:\n%s", strings.Join(got, "\n"))
	}
	var lines []string
	for _, f := range ix.Findings {
		lines = append(lines, f.Kind+" "+f.String())
	}
	all := strings.Join(lines, "\n")
	for _, w := range []string{
		"error web/CONCEPT.md:5: uses: nennt „gibtsnicht“; eine solche Komponente gibt es nicht",
		"hint web/CONCEPT.md:4: uses: „ui“ steht schon im Manifest",
		"error tool/CONCEPT.md:2: kind: „client“ widerspricht der Art „cli“ aus go.mod",
		"error ui/CONCEPT.md:2: kind: „library“ ist keine bekannte Art",
		"hint ui/CONCEPT.md:3: uses: nennt „web“ doppelt.",
		"error broken/package.json: Manifest nicht lesbar",
		"hint ext/package.json: Client „ext“ hat kein Konzept",
	} {
		if !strings.Contains(all, w) {
			t.Errorf("Meldung fehlt: %q\n%s", w, all)
		}
	}
	if strings.Contains(all, "dist") || strings.Contains(all, "node_modules") {
		t.Errorf("ausgelassener Ordner gemeldet:\n%s", all)
	}
	// Filter: Meldungen der Komponenten bleiben bei --type component.
	if n := len(ix.Filter(component.Type).Findings); n != len(lines) {
		t.Errorf("%d von %d Meldungen nach dem Filter", n, len(lines))
	}
}

// AC-08 (Daten): Clients nutzen die CLI, die CLI hat Befehle. Die Anzeige
// „Clients (VS-Code-Ansicht, Mod) → CLI (Befehle)“ prüft der Mod an der Kopie
// von arch.golden.json.
func TestArchitectureLikeThisRepo(t *testing.T) {
	ix := objects.Scan(copyTree(t, filepath.Join("testdata", "arch")))
	want := "component:smr/claude-mod → component:cli\ncomponent:smr/vscode → component:cli"
	if got := strings.Join(uses(ix), "\n"); got != want {
		t.Errorf("Beziehungen:\n%s", got)
	}
	if len(ix.Findings) != 0 {
		t.Errorf("keine Meldungen erwartet: %v", ix.Findings)
	}
}

// Das echte Repo: die drei Teile werden erkannt, egal ob die Client-Konzepte
// aus I-0005 schon da sind.
func TestComponentsOfThisRepo(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "cli", "go.mod")); err != nil {
		t.Skip("nicht im Repo")
	}
	got := components(t, objects.Scan(root))
	for id, kind := range map[string]string{"cli": "cli", "smr/claude-mod": "client", "smr/vscode": "client"} {
		if got[id] == nil || got[id].Kind != kind {
			t.Errorf("%s: %+v, erwartet Art %s", id, got[id], kind)
		}
	}
	if got["cli"] != nil && !strings.Contains(childNames(got["cli"]), "command:objects") {
		t.Errorf("Befehle der CLI: %s", childNames(got["cli"]))
	}
}

// AC-07: Die Felder stehen im JSON hinter den gemeinsamen Feldern.
func TestComponentJSON(t *testing.T) {
	var d struct {
		Objects []map[string]any `json:"objects"`
	}
	if err := json.Unmarshal(scanJSON(t, copyTree(t, filepath.Join("testdata", "arch"))), &d); err != nil {
		t.Fatal(err)
	}
	for _, o := range d.Objects {
		if o["type"] != component.Type {
			continue
		}
		for _, k := range []string{"kind", "kindFrom", "dir", "concept", "manifest", "parent", "children"} {
			if _, ok := o[k]; !ok {
				t.Errorf("%v: Feld %s fehlt", o["id"], k)
			}
		}
	}
}
