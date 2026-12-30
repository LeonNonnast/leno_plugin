package main

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/files"
)

func init() {
	register(command{name: "files", order: 45, run: runFiles, help: []string{
		"leno files [--limit <n>] [--json]\tgeänderte Dateien des Repos aus git status",
	}})
}

func runFiles(dir string, args []string, stdout, stderr io.Writer) int {
	asJSON, limit := false, -1
	setLimit := func(v string) bool {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return false
		}
		limit = n
		return true
	}
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--json":
			asJSON = true
		case a == "--limit" && i+1 < len(args):
			if !setLimit(args[i+1]) {
				return usageError(stderr, fmt.Sprintf("--limit braucht eine Zahl ab 0, nicht %q", args[i+1]))
			}
			i++
		case a == "--limit":
			return usageError(stderr, "--limit braucht eine Zahl ab 0")
		case strings.HasPrefix(a, "--limit="):
			if !setLimit(a[8:]) {
				return usageError(stderr, fmt.Sprintf("--limit braucht eine Zahl ab 0, nicht %q", a[8:]))
			}
		default:
			return usageError(stderr, fmt.Sprintf("unbekannte Option %q", a))
		}
	}
	list, err := files.Read(dir)
	if err != nil {
		return abort(stderr, err)
	}
	list = list.Limit(limit)
	if asJSON {
		if err := list.JSON(stdout); err != nil {
			return abort(stderr, err)
		}
		return 0
	}
	list.Text(stdout)
	return 0
}
