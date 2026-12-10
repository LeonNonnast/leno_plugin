package main

import (
	"fmt"
	"io"
	"os"

	"github.com/LeonNonnast/my-plugins/cli/internal/check"
)

func init() {
	register(command{name: "check", order: 20, run: runCheck, help: []string{
		"leno check commit-msg <datei>\tGit-Hook: prüft den entstehenden Commit",
		"leno check range <basis>..<kopf>\tCI: prüft alle Commits eines PRs",
		"(auch: <basis> [<kopf>]; --branch <name>, sonst aus der CI-Umgebung)",
	}})
}

func runCheck(dir string, args []string, _, stderr io.Writer) int {
	if len(args) == 0 {
		return usageError(stderr, "check braucht commit-msg oder range")
	}
	switch args[0] {
	case "commit-msg":
		if len(args) != 2 {
			return usageError(stderr, "Aufruf: leno check commit-msg <datei>")
		}
		return check.CommitMsg(dir, args[1], stderr)
	case "range":
		base, head, branch, err := check.ParseRange(args[1:])
		if err != nil {
			return usageError(stderr, err.Error())
		}
		return check.Range(dir, base, head, branch, os.Getenv, stderr)
	default:
		return usageError(stderr, fmt.Sprintf("unbekannte Prüfung %q", args[0]))
	}
}
