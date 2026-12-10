package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/LeonNonnast/my-plugins/cli/internal/objects"
	"github.com/LeonNonnast/my-plugins/cli/internal/report"
)

func init() {
	register(command{name: "new", order: 42, run: runNew, help: []string{
		"leno new <typ> --title \"…\"\tObjekt aus der Vorlage anlegen, Pfad ausgeben",
		"(--slug <name>, --id <ID>, --type <art> für Intents, --dir <ordner>, --set name=wert)",
	}})
}

func runNew(dir string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return usageError(stderr, "new braucht einen Typ: "+strings.Join(objects.Creatable(), ", "))
	}
	typ, args := args[0], args[1:]
	o := objects.NewOptions{Set: map[string]string{}}
	for i := 0; i < len(args); i++ {
		name, val, hasVal := strings.Cut(args[i], "=")
		if !hasVal || !strings.HasPrefix(name, "--") || name == "--set" {
			name = args[i]
			if i+1 >= len(args) {
				return usageError(stderr, fmt.Sprintf("%s braucht einen Wert", name))
			}
			val = args[i+1]
			i++
		}
		switch name {
		case "--title":
			o.Title = val
		case "--slug":
			o.Slug = val
		case "--id":
			o.ID = val
		case "--type":
			o.Type = val
		case "--dir":
			o.Dir = val
		case "--set":
			k, v, ok := strings.Cut(val, "=")
			if !ok {
				return usageError(stderr, "--set erwartet name=wert")
			}
			o.Set[k] = v
		default:
			return usageError(stderr, fmt.Sprintf("unbekannte Option %q", name))
		}
	}
	root, err := repoRoot(dir)
	if err != nil {
		return report.Abort(stderr, err)
	}
	ctx, findings := objects.Open(root)
	if len(findings) > 0 {
		fmt.Fprintf(stderr, "leno new: %s\n", findings[0].Message)
		return 1
	}
	rel, err := objects.New(ctx, typ, o)
	if err != nil {
		fmt.Fprintf(stderr, "leno new: %s\n", err)
		return 1
	}
	fmt.Fprintln(stdout, rel)
	return 0
}
