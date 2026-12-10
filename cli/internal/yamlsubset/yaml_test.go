package yamlsubset

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func js(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

var cases = []struct{ name, in, want string }{
	{"comments_and_block_lists", "a: x  # Kommentar\nb:\n  - eins\n  - \"zwei # kein Kommentar\"\nc: []\n",
		`{"a":"x","b":["eins","zwei # kein Kommentar"],"c":[]}`},
	{"flow_with_quotes", "d: [trd:TRD-0001, \"docs:docs/*.md\", 'a, b']\n", `{"d":["trd:TRD-0001","docs:docs/*.md","a, b"]}`},
	{"nulls", "a:\nb: ~\nc: null\nd: ''\n", `{"a":null,"b":null,"c":null,"d":""}`},
	{"list_of_maps", "tasks:\n  - id: T1\n    duties: [test]\n    status: open\n  - id: T2\n", `{"tasks":[{"id":"T1","duties":["test"],"status":"open"},{"id":"T2"}]}`},
	{"same_indent_list", "tasks:\n- id: T1\n- x\n", `{"tasks":[{"id":"T1"},"x"]}`},
	{"nested_map", "a:\n  b:\n    c: 1\n  d: 2\n", `{"a":{"b":{"c":"1"},"d":"2"}}`},
	{"hash_without_space", "a: x#y\n", `{"a":"x#y"}`},
	{"empty_item_block", "a:\n  -\n    - x\n", `{"a":[["x"]]}`},
	{"empty", "# nur Kommentar\n\n", `{}`},
	{"top_list", "- a\n- b\n", `["a","b"]`},
	{"bom", "\ufeffa: 1\n", `{"a":"1"}`},
	{"unicode_space", "a:\u00a0x\u00a0 # k\nb: [ \u3000y\u3000, z ]\n", `{"a":"x","b":["y","z"]}`},
	{"line_separators", "a: 1\u2028b: 2\x0cc: 3\r\nd: 4\re: 5\n", `{"a":"1","b":"2","c":"3","d":"4","e":"5"}`},
}

var errCases = []struct{ name, in, want string }{
	{"tab", "a:\n\t- x\n", "Tabulator in der Einrückung; bitte Leerzeichen verwenden."},
	{"unreadable", "a b\n", "Zeile nicht lesbar: „a b“."},
	{"indent", "a: 1\n  b: 2\n", "Unerwartete Einrückung bei „b: 2“."},
}

func TestParse(t *testing.T) {
	for _, c := range cases {
		got, err := Parse(c.in)
		if err != nil || js(t, got) != c.want {
			t.Errorf("%s: %s %v, erwartet %s", c.name, js(t, got), err, c.want)
		}
	}
	for _, c := range errCases {
		if _, err := Parse(c.in); err == nil || err.Error() != c.want {
			t.Errorf("%s: %v, erwartet %s", c.name, err, c.want)
		}
	}
}

func TestFrontmatter(t *testing.T) {
	fm, err := Frontmatter("---\nid: I-0001\ntasks:\n  - id: T1\n    duties: [trd:TRD-0001, \"docs:docs/*.md\"]\n---\n\nText\n")
	if err != nil || js(t, fm) != `{"id":"I-0001","tasks":[{"id":"T1","duties":["trd:TRD-0001","docs:docs/*.md"]}]}` {
		t.Fatalf("%s %v", js(t, fm), err)
	}
	if _, err := Frontmatter("kein Kopf"); err == nil || !strings.Contains(err.Error(), "Kein YAML-Frontmatter") {
		t.Errorf("%v", err)
	}
	if _, err := Frontmatter("---\n- a\n---\n"); err == nil || !strings.Contains(err.Error(), "Schlüssel/Wert-Paaren") {
		t.Errorf("%v", err)
	}
	if _, err := Frontmatter("---\r\na: 1\r\n---\r\n"); err != nil {
		t.Errorf("CRLF: %v", err)
	}
}

// TestSameAsPython vergleicht Parse mit parse_yaml aus leno_common.py.
func TestSameAsPython(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 fehlt")
	}
	dir, _ := filepath.Abs(filepath.Join("..", "..", "..", "leno-guide", "skills", "leno-guide", "scripts"))
	if _, err := os.Stat(filepath.Join(dir, "leno_common.py")); err != nil {
		t.Skip("leno_common.py nicht gefunden")
	}
	all := append([]struct{ name, in, want string }{}, cases...)
	for _, c := range errCases {
		all = append(all, struct{ name, in, want string }{c.name, c.in, ""})
	}
	for _, c := range all {
		script := "import sys, json\nsys.dont_write_bytecode = True\nsys.path.insert(0, sys.argv[1])\nimport leno_common\n" +
			"try:\n  print(json.dumps(leno_common.parse_yaml(sys.stdin.read()), ensure_ascii=False, separators=(',', ':')))\n" +
			"except ValueError as e:\n  print('ERR ' + str(e))\n"
		cmd := exec.Command("python3", "-I", "-c", script, dir)
		cmd.Stdin = strings.NewReader(c.in)
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		py := strings.TrimSpace(string(out))
		v, perr := Parse(c.in)
		goStr := ""
		if perr != nil {
			goStr = "ERR " + perr.Error()
		} else {
			goStr = js(t, v)
		}
		if goStr != py {
			t.Errorf("%s: Go %s, Python %s", c.name, goStr, py)
		}
	}
}
