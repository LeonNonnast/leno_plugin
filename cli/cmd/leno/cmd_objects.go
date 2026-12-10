package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/LeonNonnast/my-plugins/cli/internal/objects"
	"github.com/LeonNonnast/my-plugins/cli/internal/report"
)

func init() {
	register(command{name: "objects", order: 40, run: runObjects, help: []string{
		"leno objects [--type <typ>] [--json]\tObjekte des Repos mit Beziehungen und Prüfmeldungen",
	}})
}

func runObjects(dir string, args []string, stdout, stderr io.Writer) int {
	asJSON, typ := false, ""
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--json":
			asJSON = true
		case a == "--type" && i+1 < len(args):
			typ = args[i+1]
			i++
		case strings.HasPrefix(a, "--type="):
			typ = a[7:]
		default:
			return usageError(stderr, fmt.Sprintf("unbekannte Option %q", a))
		}
	}
	if typ != "" {
		if a, ok := objects.Lookup(typ); !ok || a.Read == nil {
			fmt.Fprintf(stderr, "leno: Objekttyp „%s“ wird nicht ausgelesen; möglich: %s.\n", typ, strings.Join(readableTypes(), ", "))
			return 2
		}
	}
	root, err := repoRoot(dir)
	if err != nil {
		return report.Abort(stderr, err)
	}
	ix := objects.Scan(root)
	if typ != "" {
		ix = ix.Filter(typ)
	}
	if asJSON {
		if err := ix.JSON(stdout); err != nil {
			return report.Abort(stderr, err)
		}
		return 0
	}
	ix.Text(stdout)
	return 0
}

func readableTypes() []string {
	var out []string
	for _, a := range objects.Readable() {
		out = append(out, a.Type)
	}
	return out
}
