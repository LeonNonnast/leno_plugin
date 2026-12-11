package main

// Befunde aus dem Review zu I-0004: Titel im Kopf, Eingaben von leno new,
// Filter nach Typ, Steuerzeichen, frisch eingerichtetes Repo.

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewTitleRoundTrip(t *testing.T) {
	for _, title := range []string{`A & "B"`, "A & B <x>", `Sag "hallo" C:\temp`, "It's # kein Kommentar"} {
		dir := t.TempDir()
		if code, _, errOut := call("--root", dir, "new", "intent", "--title", title, "--slug", "x"); code != 0 {
			t.Errorf("%q: %s", title, errOut)
			continue
		}
		_, out, _ := call("--root", dir, "objects", "--json")
		var d struct{ Objects []struct{ Title string } }
		if err := json.Unmarshal([]byte(out), &d); err != nil || len(d.Objects) != 1 || d.Objects[0].Title != title {
			t.Errorf("%q kommt zurück als %+v (%v)", title, d.Objects, err)
		}
	}
	for _, bad := range []string{`It's "x"`, "Zeile\u2028zwei"} {
		if code, _, errOut := call("--root", t.TempDir(), "new", "intent", "--title", bad); code != 1 || !strings.Contains(errOut, "--title") {
			t.Errorf("%q: code=%d %s", bad, code, errOut)
		}
	}
}

func TestNewRejectsUnsafeInput(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "x"), nil, 0o644)
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err != nil {
		t.Skip("keine Links möglich")
	}
	os.MkdirAll(filepath.Join(dir, "docs", "adr"), 0o755)
	os.WriteFile(filepath.Join(dir, "docs", "adr", "ADR-0001-a.md"), []byte("# ADR-0001 – A\n"), 0o644)
	for _, c := range []struct {
		args []string
		msg  string
	}{
		{[]string{"intent", "--title", "x", "--type", "feature\nfeature: y"}, "--type"},
		{[]string{"intent", "--title", "x", "--type", "anders"}, "erlaubt: feature, bugfix"},
		{[]string{"feature", "--title", "x", "--type", "bugfix"}, "nur für Intents"},
		{[]string{"intent", "--title", "x", "--set", "owner=a\nfeature: y"}, "einzelne Zeile"},
		{[]string{"adr", "--title", "b", "--id", "ADR-00001"}, "gibt es schon"},
		{[]string{"concept", "--dir", ".git/hooks"}, "versteckten Ordner"},
		{[]string{"concept", "--dir", "docs/.x"}, "versteckten Ordner"},
		{[]string{"concept", "--dir", "link/sub"}, "Link"},
	} {
		code, out, errOut := call(append([]string{"--root", dir, "new"}, c.args...)...)
		if code != 1 || out != "" || !strings.Contains(errOut, c.msg) {
			t.Errorf("%q: code=%d out=%q err=%q", c.args, code, out, errOut)
		}
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 0 {
		t.Error("Datei außerhalb des Repos angelegt")
	}
}

// --dir gilt nur für concept und architecture: Feature, Intent und ADR liegen immer in ihrem
// Ablageordner, damit leno objects, validate und der Hook sie finden und
// keine Kennung doppelt vergeben wird.
func TestNewDirOnlyForConcept(t *testing.T) {
	dir := t.TempDir()
	for _, title := range []string{"Eins", "Zwei"} {
		if code, _, errOut := call("--root", dir, "new", "intent", "--title", title); code != 0 {
			t.Fatalf("intent %s: %s", title, errOut)
		}
	}
	for _, typ := range []string{"intent", "feature", "adr"} {
		code, out, errOut := call("--root", dir, "new", typ, "--title", "Drei", "--dir", "plans")
		if code != 1 || out != "" || !strings.Contains(errOut, "--dir gilt nur für concept") {
			t.Errorf("%s: code=%d out=%q err=%q", typ, code, out, errOut)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "plans")); !os.IsNotExist(err) {
		t.Error("Ordner plans angelegt")
	}
	code, out, errOut := call("--root", dir, "new", "intent", "--title", "Drei")
	if code != 0 || out != "docs/intents/I-0003-drei.md\n" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	_, js, _ := call("--root", dir, "objects", "--json")
	if strings.Count(js, `"I-0001"`) > 1 {
		t.Errorf("I-0001 doppelt:\n%s", js)
	}
}

func TestObjectsTypeKeepsFindingsOfUnreadableFiles(t *testing.T) {
	dir := fixture(t, "repo")
	_, out, _ := call("--root", dir, "objects", "--type", "intent")
	if !strings.Contains(out, "docs/intents/I-0004-broken.md:1:") {
		t.Fatalf("Meldung zum kaputten Intent fehlt:\n%s", out)
	}
}

func TestTextOutputHidesControlChars(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "docs", "features"), 0o755)
	os.WriteFile(filepath.Join(dir, "docs", "features", "x.md"),
		[]byte("# Feature: Rot \x1b[31mgefärbt\u202e\n\n## Verhalten und Nutzen\nText.\n\n## Akzeptanzkriterien\n- AC-01: a\n\n## \x1b]8;;x\x07Böse\n"), 0o644)
	_, out, _ := call("--root", dir, "objects")
	_, vout, _ := call("--root", dir, "validate")
	for _, s := range []string{out, vout} {
		if strings.ContainsAny(s, "\x1b\x07\u202e") {
			t.Errorf("Steuerzeichen in der Ausgabe: %q", s)
		}
	}
	_, js, _ := call("--root", dir, "objects", "--json")
	if !strings.Contains(js, `\u001b[31m`) {
		t.Errorf("JSON soll den Titel unverändert (escaped) liefern:\n%s", js)
	}
}

func TestSetupThenValidate(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git fehlt")
	}
	dir := t.TempDir()
	exec.Command("git", "init", "-q", "-b", "main", dir).Run()
	var out, errOut bytes.Buffer
	if code := run([]string{"--root", dir, "setup"}, &out, &errOut); code != 0 {
		t.Fatal(errOut.String())
	}
	if code, vout, _ := call("--root", dir, "validate"); code != 0 {
		t.Fatalf("frisch eingerichtet: code=%d\n%s", code, vout)
	}
}

func TestObjectCommandsAbortWithoutHookHint(t *testing.T) {
	for _, cmd := range []string{"objects", "validate", "new"} {
		args := []string{"--root", filepath.Join(t.TempDir(), "fehlt"), cmd}
		if cmd == "new" {
			args = append(args, "feature", "--title", "x")
		}
		_, _, errOut := call(args...)
		if strings.Contains(errOut, "--no-verify") {
			t.Errorf("%s: %q", cmd, errOut)
		}
	}
}
