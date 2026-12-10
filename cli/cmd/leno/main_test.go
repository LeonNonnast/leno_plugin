package main

import (
	"bytes"
	"strings"
	"testing"
)

func call(args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestHelp(t *testing.T) {
	for _, args := range [][]string{nil, {"help"}, {"--help"}, {"-h"}} {
		code, out, errOut := call(args...)
		if code != 0 || !strings.Contains(out, "leno help") || errOut != "" {
			t.Errorf("%v: code=%d out=%q err=%q", args, code, out, errOut)
		}
	}
}

func TestVersion(t *testing.T) {
	old := version
	defer func() { version = old }()
	version = "1.2.3"
	code, out, errOut := call("version")
	if code != 0 || out != "leno 1.2.3\n" || errOut != "" {
		t.Errorf("code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestUnknownCommand(t *testing.T) {
	code, out, errOut := call("gibtsnicht")
	if code != 2 || out != "" {
		t.Errorf("code=%d out=%q", code, out)
	}
	if !strings.Contains(errOut, `unbekannter Befehl "gibtsnicht"`) || !strings.Contains(errOut, "leno help") {
		t.Errorf("stderr=%q", errOut)
	}
}
