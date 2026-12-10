package textsafe

import "testing"

func TestClean(t *testing.T) {
	cases := map[string]string{
		"Ärger mit Umlauten": "Ärger mit Umlauten",
		"a\x1b[31mb":         "a [31mb",
		"a\nb\tc\x7f":        "a b c ",
		"x‮y z":              "x y z",
		"\u0085":             " ",
	}
	for in, want := range cases {
		if got := Clean(in); got != want {
			t.Errorf("Clean(%q) = %q, erwartet %q", in, got, want)
		}
	}
}
