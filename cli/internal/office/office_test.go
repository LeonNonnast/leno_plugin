package office

import "testing"

func TestNormalizeRemote(t *testing.T) {
	for in, want := range map[string]string{
		"git@github.com:Owner/Name.git":                    "github.com/owner/name",
		"https://user:token@github.com/Owner/Name.git/":    "github.com/owner/name",
		"ssh://git@host.example:22/Owner/Name":             "host.example/owner/name",
		"https://dev.example/org/project/_git/repo":        "dev.example/org/project/_git/repo",
		"http://local_proxy@127.0.0.1:1234/git/owner/name": "github.com/owner/name",
		"/home/x/repo.git":                                 "",
		"file:///home/x/repo.git":                          "",
		`C:\repos\x`:                                       "",
	} {
		got, ok := normalizeRemote(in)
		if got != want || ok != (want != "") {
			t.Errorf("%s: %q, %v", in, got, ok)
		}
	}
}

func TestBaseURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://office.example":         "https://office.example/api/v1",
		"https://office.example/api/v1/": "https://office.example/api/v1",
		"http://localhost:8080":          "http://localhost:8080/api/v1",
		"http://office.example":          "",
		"https://u:p@office.example":     "",
		"office.example":                 "",
	} {
		got, err := baseURL(in)
		if got != want || (err == nil) != (want != "") {
			t.Errorf("%s: %q, %v", in, got, err)
		}
	}
}

// Die Standardadresse gilt nur mit Schlüssel; Umgebung und Nutzerkonfiguration
// gehen vor.
func TestDefaultURL(t *testing.T) {
	env := map[string]string{"HOME": t.TempDir()}
	get := func(k string) string { return env[k] }
	if _, err := LoadConfig(get); err != ErrNotConfigured {
		t.Fatalf("ohne Schlüssel: %v", err)
	}
	env["OFFICE_KEY"] = "k"
	if c, err := LoadConfig(get); err != nil || c.Base != DefaultURL+"/api/v1" {
		t.Fatalf("mit Schlüssel: %+v, %v", c, err)
	}
	env["OFFICE_URL"] = "http://localhost:1"
	if c, _ := LoadConfig(get); c.Base != "http://localhost:1/api/v1" {
		t.Fatalf("eigene Adresse: %s", c.Base)
	}
}

func TestKindFor(t *testing.T) {
	for _, c := range []struct{ tool, file, want string }{
		{"Read", "/r/main.go", KindWorking},
		{"Read", "/r/AGENTS.md", KindReading},
		{"Edit", "/r/docs/adr/a.txt", KindDocumenting},
		{"Edit", "/r/main.go", KindWorking},
		{"Skill", "", KindReading},
		{"ExitPlanMode", "", KindWaiting},
		{"mcp__tracker__list_tasks", "", KindFetchingTask},
		{"mcp__tracker__update_task", "", KindWorking},
		{"Bash", "", KindWorking},
	} {
		if got := KindFor(c.tool, c.file); got != c.want {
			t.Errorf("%s %s: %s", c.tool, c.file, got)
		}
	}
}
