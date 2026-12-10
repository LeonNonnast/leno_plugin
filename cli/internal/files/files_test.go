package files

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestParseKinds(t *testing.T) {
	out := strings.Join([]string{
		"?? neu/datei.md",
		" M geaendert.go",
		"MM gestaged-und-weiter.go",
		"A  angelegt.txt",
		"AM angelegt-und-weiter.txt",
		"AD angelegt-und-weg.txt",
		" D weg.md",
		"D  weg-gestaged.md",
		"R  neuer-name.md", "alter-name.md",
		"RM umbenannt-und-geaendert.md", "vorher.md",
		"C  kopie.md", "original.md",
		"UU konflikt.go",
		"!! ignoriert.log",
		" T typ.sh",
		"?? Ümlaut mit Leerzeichen.md",
		" A vorgemerkt.txt",
		"?? verschachtelt/",
	}, "\x00") + "\x00"
	got := Parse([]byte(out))
	want := []File{
		{Path: "angelegt-und-weiter.txt", Change: Added},
		{Path: "angelegt.txt", Change: Added},
		{Path: "geaendert.go", Change: Modified},
		{Path: "gestaged-und-weiter.go", Change: Modified},
		{Path: "konflikt.go", Change: Modified},
		{Path: "kopie.md", Change: Added},
		{Path: "neu/datei.md", Change: Added},
		{Path: "neuer-name.md", Change: Renamed, From: "alter-name.md"},
		{Path: "typ.sh", Change: Modified},
		{Path: "umbenannt-und-geaendert.md", Change: Renamed, From: "vorher.md"},
		{Path: "verschachtelt/", Change: Added},
		{Path: "vorgemerkt.txt", Change: Added},
		{Path: "weg-gestaged.md", Change: Deleted},
		{Path: "weg.md", Change: Deleted},
		{Path: "Ümlaut mit Leerzeichen.md", Change: Added},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("\n got %+v\nwant %+v", got, want)
	}
}

func TestParseOncePerPath(t *testing.T) {
	// Nach `git rm --cached a` meldet git `D  a` und `?? a`; nach `git mv b c`
	// und neuem b meldet `RD c b` den alten Pfad als gelöscht und `?? b` neu.
	out := "D  a\x00?? a\x00RD c\x00b\x00?? b\x00 M d\x00 M d\x00"
	got := Parse([]byte(out))
	want := []File{{Path: "a", Change: Modified}, {Path: "b", Change: Modified}, {Path: "d", Change: Modified}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("\n got %+v\nwant %+v", got, want)
	}
}

func TestParseManyEntriesLinear(t *testing.T) {
	// Ein node_modules ohne .gitignore bringt leicht 100.000 neue Dateien.
	// Mit quadratischem Zusammenfassen dauerte das Sekunden bis Minuten und
	// riss die Zeitgrenze des Mods (10 s); linear sind es Millisekunden.
	const n = 100000
	var b strings.Builder
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "?? f%d\x00", i)
	}
	b.WriteString(" M f7\x00")
	start := time.Now()
	got := Parse([]byte(b.String()))
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("Parse brauchte %v für %d Einträge", d, n)
	}
	if len(got) != n {
		t.Fatalf("%d Einträge, erwartet %d", len(got), n)
	}
	for _, f := range got {
		if f.Path == "f7" && f.Change != Modified {
			t.Fatalf("f7: %+v", f)
		}
	}
}

func TestStatusWithoutOptionalLocks(t *testing.T) {
	// Ohne diese Option legt git status kurz .git/index.lock an und lässt
	// gleichzeitige git-Befehle des Agenten scheitern.
	if len(statusArgs) < 2 || statusArgs[0] != "--no-optional-locks" || statusArgs[1] != "status" {
		t.Fatalf("%v", statusArgs)
	}
}

func TestParseEmpty(t *testing.T) {
	if got := Parse(nil); len(got) != 0 {
		t.Fatalf("%+v", got)
	}
}

func TestLimitKeepsCount(t *testing.T) {
	l := List{Format: Format, IsRepo: true, Count: 3, Files: []File{{"a", Added, ""}, {"b", Added, ""}, {"c", Added, ""}}}
	got := l.Limit(1)
	if got.Count != 3 || len(got.Files) != 1 || len(l.Files) != 3 {
		t.Fatalf("%+v", got)
	}
	if got := l.Limit(-1); len(got.Files) != 3 {
		t.Fatalf("%+v", got)
	}
}

func TestJSONShape(t *testing.T) {
	var b bytes.Buffer
	l := List{Format: Format, IsRepo: true, Count: 2, Files: []File{{"a.md", Renamed, "b.md"}, {"c<&>.md", Modified, ""}}}
	if err := l.JSON(&b); err != nil {
		t.Fatal(err)
	}
	want := `{
  "format": "leno.files/1",
  "isRepo": true,
  "count": 2,
  "files": [
    {
      "path": "a.md",
      "change": "renamed",
      "from": "b.md"
    },
    {
      "path": "c<&>.md",
      "change": "modified"
    }
  ]
}
`
	if b.String() != want {
		t.Fatalf("%s", b.String())
	}
	b.Reset()
	_ = List{Format: Format}.JSON(&b)
	if !strings.Contains(b.String(), `"files": []`) {
		t.Fatalf("leere Liste als []: %s", b.String())
	}
}

func TestText(t *testing.T) {
	var b bytes.Buffer
	List{Format: Format, IsRepo: true, Count: 3, Files: []File{{"a.md", Added, ""}, {"n.md", Renamed, "o.md"}}}.Text(&b)
	want := "Geänderte Dateien (3)\n  + a.md\n  R o.md → n.md\n  … und 1 weitere\n"
	if b.String() != want {
		t.Fatalf("%q", b.String())
	}
	b.Reset()
	List{Format: Format, IsRepo: true}.Text(&b)
	if b.String() != "Geänderte Dateien (0)\n  keine Änderungen\n" {
		t.Fatalf("%q", b.String())
	}
	b.Reset()
	List{Format: Format}.Text(&b)
	if !strings.HasPrefix(b.String(), "Kein Git-Repo") {
		t.Fatalf("%q", b.String())
	}
}
