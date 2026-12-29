package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	"github.com/LeonNonnast/leno_plugin/cli/internal/report"
)

func init() {
	register(command{name: "template", order: 43, run: runTemplate, help: []string{
		"leno template <typ>\tVorlage eines Typs ausgeben (Projektvorlage geht vor)",
	}})
}

func runTemplate(dir string, args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		return usageError(stderr, "template braucht einen Typ: "+strings.Join(objects.Creatable(), ", "))
	}
	root, err := repoRoot(dir)
	if err != nil {
		return report.Abort(stderr, err)
	}
	ctx, findings := objects.Open(root)
	if len(findings) > 0 {
		fmt.Fprintf(stderr, "leno template: %s\n", findings[0].Message)
		return 1
	}
	text, _, err := ctx.Template(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "leno template: %s\n", err)
		return 1
	}
	fmt.Fprint(stdout, text)
	return 0
}
