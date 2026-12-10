package check

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

func TestFnmatchAndMatches(t *testing.T) {
	cases := []struct {
		path, pat string
		want      bool
	}{
		{"a/b/c_test.go", "**/*_test.*", true},
		{"c_test.go", "**/*_test.*", true},
		{"tests/x/y.py", "tests/**", true},
		{"src/tests/y.py", "tests/**", false},
		{"docs/manual/a.md", "docs/manual/*.md", true},
		{"docs/manual/sub/a.md", "docs/manual/*.md", true}, // * passt wie in Python auch auf „/“
		{"README.md", "**/*.md", true},
		{"go.mod", "**/go.mod", true},
		{"a.txt", "[!a]*", false},
		{"b.txt", "[!a]*", true},
		{"[x", "[x", true},
		{"a.py", "?.py", true},
		{"A.MD", "**/*.md", false},
	}
	for _, c := range cases {
		if got := matches(c.path, []string{c.pat}); got != c.want {
			t.Errorf("matches(%q, %q) = %v", c.path, c.pat, got)
		}
	}
	if !fnmatch("release/1.0", "release/*") || fnmatch("feature/x", "release/*") {
		t.Error("fnmatch exempt_branches")
	}
}

func TestBranchIntent(t *testing.T) {
	cases := map[string]string{
		"feature/I-0012-x": "I-0012", "I-7": "I-7", "fix/AI-12": "", "fix/AI-1-I-3": "I-3",
		"main": "", "docs/I-0001_handbuch": "I-0001",
	}
	for b, want := range cases {
		if got := BranchIntent(b); got != want {
			t.Errorf("%q: %q, erwartet %q", b, got, want)
		}
	}
}

func TestCleanMessageAndTrailers(t *testing.T) {
	msg := CleanMessage("feat: x  \n# Kommentar\n\nTask: I-0001/T1\ntask: I-0001/T2\nLeno-Exempt: test – nur Doku\nLeno-Exempt: trd\n" +
		"# ------------------------ >8 ------------------------\nTask: I-0001/T9\n")
	if strings.Contains(msg, "Kommentar") || strings.Contains(msg, "T9") || !strings.HasPrefix(msg, "feat: x\n") {
		t.Fatalf("%q", msg)
	}
	if refs := tasksIn(msg); len(refs) != 2 || refs[0].Task != "T1" || refs[1].Task != "T2" {
		t.Fatalf("%v", refs)
	}
	ex, bad := exemptsIn(msg)
	if !ex.has("test") || len(bad) != 1 || bad[0] != "Leno-Exempt: trd" {
		t.Fatalf("%v %v", ex, bad)
	}
	if !isExempt("adr:ADR-1", exemptions{keys: map[string]string{"adr": "x"}}) || isExempt("adr", exemptions{keys: map[string]string{}}) {
		t.Fatal("isExempt")
	}
	for _, sep := range []string{"-", "—", "–"} {
		if ex, _ := exemptsIn("Leno-Exempt: scope " + sep + " Grund"); !ex.has("scope") {
			t.Errorf("Trenner %q", sep)
		}
	}
}

func TestParseRange(t *testing.T) {
	cases := []struct {
		args           []string
		base, head, br string
		bad            bool
	}{
		{[]string{"main..HEAD"}, "main", "HEAD", "", false},
		{[]string{"origin/main..", "--branch", "f/I-1"}, "origin/main", "HEAD", "f/I-1", false},
		{[]string{"main", "abc", "--branch=x"}, "main", "abc", "x", false},
		{[]string{"main"}, "main", "HEAD", "", false},
		{[]string{}, "", "", "", true},
		{[]string{"..HEAD"}, "", "", "", true},
		{[]string{"main", "--branch"}, "", "", "", true},
		{[]string{"a", "b", "c"}, "", "", "", true},
	}
	for _, c := range cases {
		b, h, br, err := ParseRange(c.args)
		if (err != nil) != c.bad || (!c.bad && (b != c.base || h != c.head || br != c.br)) {
			t.Errorf("%v: %q %q %q %v", c.args, b, h, br, err)
		}
	}
}

func TestCIBranch(t *testing.T) {
	env := map[string]string{"GITHUB_REF_NAME": "x", "BUILD_SOURCEBRANCH": "refs/heads/feature/I-1"}
	if got := CIBranch(func(k string) string { return env[k] }); got != "x" {
		t.Fatal(got)
	}
	delete(env, "GITHUB_REF_NAME")
	if got := CIBranch(func(k string) string { return env[k] }); got != "feature/I-1" {
		t.Fatal(got)
	}
}

// fnmatchCases enthält auch ungültige Bereiche; keiner darf abbrechen.
var fnmatchCases = []struct{ name, pat string }{
	{"b", "[z-a]"}, {"z", "[z-a]"}, {"a", "[a-]"}, {"-", "[a-]"}, {"b", "[a-]"},
	{`\`, `[\]`}, {"x", `[\]`}, {"a", "[!]"}, {"!", "[!]"}, {"]", "[]]"}, {"a", "[]a]"},
	{"c", "[a-c-e]"}, {"d", "[a-c-e]"}, {"-", "[a-c-e]"}, {"-", "[--0]"}, {".", "[--0]"},
	{"q", "[!a-c]"}, {"b", "[!a-c]"}, {"^", "[^]"}, {"[", "[[]"}, {"&", "[&&]"}, {"~", "[~~]"},
	{"x", "[a-z-a]"}, {"ä", "[ä-ü]"}, {"b", "[b-b]"}, {"x", "[x"}, {"[x", "[x"},
	{"docs/a.md", "docs/*.md"}, {"a/b", "a?b"}, {"a.b", "a.b"}, {"axb", "a.b"}, {"(x)", "(x)"},
	{"a", "[!-a]"}, {"-", "[!-a]"}, {"b", "[!-a]"},
}

func TestFnmatchInvalidRangesDoNotPanic(t *testing.T) {
	for _, c := range fnmatchCases {
		fnmatch(c.name, c.pat)
		matches(c.name, []string{c.pat})
	}
	if fnmatch("b", "[z-a]") || !fnmatch("-", "[a-]") || !fnmatch(`\`, `[\]`) {
		t.Fatal("Bereiche")
	}
}

// TestFnmatchSameAsPython vergleicht mit fnmatch.fnmatch aus der Python-Standardbibliothek.
func TestFnmatchSameAsPython(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 fehlt")
	}
	var in []string
	for _, c := range fnmatchCases {
		in = append(in, c.name, c.pat)
	}
	b, _ := json.Marshal(in)
	script := `import fnmatch, json, sys
a = json.load(sys.stdin)
out = []
for n, p in zip(a[::2], a[1::2]):
    try:
        out.append(fnmatch.fnmatch(n, p))
    except Exception as e:
        out.append(None)
print(json.dumps(out))`
	cmd := exec.Command("python3", "-I", "-c", script)
	cmd.Stdin = bytes.NewReader(b)
	raw, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var py []*bool
	if err := json.Unmarshal(raw, &py); err != nil {
		t.Fatal(err, string(raw))
	}
	for k, c := range fnmatchCases {
		got := fnmatch(c.name, c.pat)
		if py[k] == nil {
			t.Logf("Python bricht bei %q ab (Go: %v, bewusste Abweichung: kein Abbruch)", c.pat, got)
			continue
		}
		if got != *py[k] {
			t.Errorf("fnmatch(%q, %q): Go %v, Python %v", c.name, c.pat, got, *py[k])
		}
	}
}

func TestUnicodeWhitespaceAndLines(t *testing.T) {
	// Geschütztes Leerzeichen (U+00A0) und Zeilentrenner (U+2028) wie in Python.
	ex, bad := exemptsIn("Leno-Exempt: test – Grund Task:　I-0001/T1 ")
	if !ex.has("test") || len(bad) != 0 {
		t.Fatalf("%v %v", ex, bad)
	}
	if refs := tasksIn("feat Task:　I-0001/T1 "); len(refs) != 1 {
		t.Fatalf("%v", refs)
	}
	if got := CleanMessage("feat: x \r\n# k\rTask: I-1/T1\x0c"); got != "feat: x\nTask: I-1/T1" {
		t.Fatalf("%q", got)
	}
}
