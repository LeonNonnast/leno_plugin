package main

import (
	"fmt"
	"io"
	"os"

	"github.com/LeonNonnast/leno_plugin/cli/internal/check"
)

func init() {
	register(command{name: "check", order: 20, run: runCheck, help: []string{
		"leno check commit-msg <datei> [--json]\tGit-Hook: prüft den entstehenden Commit",
		"leno check range <basis>..<kopf> [--json]\tCI: prüft alle Commits eines PRs",
		"(auch: <basis> [<kopf>]; --branch <name>, sonst aus der CI-Umgebung)",
	}})
}

func runCheck(dir string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return usageError(stderr, "check braucht commit-msg oder range")
	}
	var res *check.Result
	rest := args[:0:0]
	for _, a := range args[1:] {
		if a == "--json" {
			res = check.NewResult()
			continue
		}
		rest = append(rest, a)
	}
	code := 0
	switch args[0] {
	case "commit-msg":
		if len(rest) != 1 {
			return usageError(stderr, "Aufruf: leno check commit-msg <datei> [--json]")
		}
		code = check.CommitMsg(dir, rest[0], res, stderr)
	case "range":
		base, head, branch, err := check.ParseRange(rest)
		if err != nil {
			return usageError(stderr, err.Error())
		}
		code = check.Range(dir, base, head, branch, os.Getenv, res, stderr)
	default:
		return usageError(stderr, fmt.Sprintf("unbekannte Prüfung %q", args[0]))
	}
	if res != nil {
		if code != 0 && res.OK {
			res.OK, res.Aborted = false, true
		}
		if err := writeJSONTo(stdout, res); err != nil {
			return abort(stderr, err)
		}
	}
	return code
}
