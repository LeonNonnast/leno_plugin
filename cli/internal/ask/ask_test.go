package ask

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func example(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/example.json")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// base ist ein kleiner gültiger Fragebogen; mutate ändert ihn für einen Fehlerfall.
func base() map[string]any {
	return map[string]any{
		"schema":   "leno.ask/1",
		"title":    "Test",
		"glossary": []any{map[string]any{"term": "ADR", "definition": "Entscheidung"}},
		"steps": []any{
			map[string]any{"id": "s1", "title": "Eins", "questions": []any{
				map[string]any{"id": "a", "kind": "single", "label": "A?", "allow_other": true,
					"context": map[string]any{"why": "weil", "terms": []any{"adr"}},
					"options": []any{
						map[string]any{"value": "x", "label": "X"},
						map[string]any{"value": "y", "label": "Y"},
					}},
				map[string]any{"id": "b", "kind": "confirm", "label": "B?", "context": map[string]any{"why": "weil"},
					"show_if": map[string]any{"question": "a", "equals": []any{"x", "other"}}},
				map[string]any{"id": "c", "kind": "scale", "label": "C?", "min": 1, "max": 5,
					"labels": []any{"schlecht", "", "mittel"}, "context": map[string]any{"why": "weil"},
					"show_if": map[string]any{"question": "b", "equals": false}},
			}},
			map[string]any{"id": "s2", "questions": []any{
				map[string]any{"id": "d", "kind": "text", "label": "D?", "help": "kurz", "allow_note": true,
					"context": map[string]any{"why": "weil"}, "show_if": map[string]any{"question": "c", "equals": 3}},
			}},
		},
	}
}

func q(m map[string]any, step, i int) map[string]any {
	return m["steps"].([]any)[step].(map[string]any)["questions"].([]any)[i].(map[string]any)
}

func encode(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestCheckValid(t *testing.T) {
	f, findings := Parse(example(t))
	if findings != nil {
		t.Fatalf("example.json: %v", findings)
	}
	if f.Title == "" || f.Steps != 4 || len(f.Questions) != 8 {
		t.Errorf("title=%q steps=%d questions=%d", f.Title, f.Steps, len(f.Questions))
	}
	if got := Check(encode(t, base())); got != nil {
		t.Errorf("base: %v", got)
	}
}

func TestCheckFindings(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(m map[string]any)
		want   string
	}{
		{"schema", func(m map[string]any) { m["schema"] = "leno.ask/2" }, `schema muss "leno.ask/1" sein`},
		{"title", func(m map[string]any) { delete(m, "title") }, "title fehlt"},
		{"no steps", func(m map[string]any) { m["steps"] = []any{} }, "steps ist leer"},
		{"steps missing", func(m map[string]any) { delete(m, "steps") }, "steps fehlt"},
		{"no questions", func(m map[string]any) {
			m["steps"].([]any)[1].(map[string]any)["questions"] = []any{}
		}, "steps[1].questions ist leer"},
		{"why", func(m map[string]any) { delete(q(m, 0, 1)["context"].(map[string]any), "why") }, "steps[0].questions[1].context.why fehlt"},
		{"context", func(m map[string]any) { delete(q(m, 0, 1), "context") }, "steps[0].questions[1].context.why fehlt"},
		{"kind", func(m map[string]any) { q(m, 1, 0)["kind"] = "date" }, `steps[1].questions[0].kind unbekannte Art "date"`},
		{"dup question", func(m map[string]any) { q(m, 1, 0)["id"] = "a" }, `steps[1].questions[0].id Kennung "a" kommt doppelt vor (auch steps[0].questions[0])`},
		{"dup step", func(m map[string]any) { m["steps"].([]any)[1].(map[string]any)["id"] = "s1" }, `steps[1].id Kennung "s1" kommt doppelt vor`},
		{"one option", func(m map[string]any) {
			q(m, 0, 0)["options"] = q(m, 0, 0)["options"].([]any)[:1]
		}, "steps[0].questions[0].options braucht mindestens zwei Antworten"},
		{"no options", func(m map[string]any) { delete(q(m, 0, 0), "options") }, "steps[0].questions[0].options fehlt"},
		{"dup value", func(m map[string]any) {
			q(m, 0, 0)["options"].([]any)[1].(map[string]any)["value"] = "x"
		}, `steps[0].questions[0].options[1].value Wert "x" kommt doppelt vor`},
		{"options on text", func(m map[string]any) { q(m, 1, 0)["options"] = []any{} }, "steps[1].questions[0].options gibt es nur bei single und multi"},
		{"show_if unknown", func(m map[string]any) {
			q(m, 0, 1)["show_if"] = map[string]any{"question": "zz", "equals": "x"}
		}, `steps[0].questions[1].show_if.question verweist auf die unbekannte Frage "zz"`},
		{"show_if later", func(m map[string]any) {
			q(m, 0, 1)["show_if"] = map[string]any{"question": "d", "equals": "x"}
		}, `show_if.question verweist auf "d" (steps[1].questions[0]); nur frühere Fragen`},
		{"show_if self", func(m map[string]any) {
			q(m, 0, 1)["show_if"] = map[string]any{"question": "b", "equals": true}
		}, "verweist auf die Frage selbst"},
		{"show_if value", func(m map[string]any) {
			q(m, 0, 1)["show_if"] = map[string]any{"question": "a", "equals": "z"}
		}, `steps[0].questions[1].show_if.equals "z" ist keine Antwort von "a" (möglich: x, y, other)`},
		{"show_if other without allow_other", func(m map[string]any) {
			delete(q(m, 0, 0), "allow_other")
		}, `show_if.equals[1] "other" ist keine Antwort von "a"`},
		{"show_if confirm", func(m map[string]any) {
			q(m, 0, 2)["show_if"] = map[string]any{"question": "b", "equals": "nein"}
		}, "steps[0].questions[2].show_if.equals muss true oder false sein"},
		{"show_if scale", func(m map[string]any) {
			q(m, 1, 0)["show_if"] = map[string]any{"question": "c", "equals": 9}
		}, "muss eine ganze Zahl von 1 bis 5 sein"},
		{"term", func(m map[string]any) {
			q(m, 0, 0)["context"].(map[string]any)["terms"] = []any{"TRD"}
		}, `steps[0].questions[0].context.terms[0] Begriff "TRD" steht nicht im glossary`},
		{"scale bounds", func(m map[string]any) { q(m, 0, 2)["max"] = 1 }, "steps[0].questions[2].max muss größer als min (1) sein"},
		{"scale missing", func(m map[string]any) { delete(q(m, 0, 2), "min") }, "steps[0].questions[2].min fehlt"},
		{"scale labels list", func(m map[string]any) {
			q(m, 0, 2)["labels"] = []any{"1", "2", "3", "4", "5", "6"}
		}, "labels hat 6 Einträge"},
		{"scale labels key", func(m map[string]any) {
			q(m, 0, 2)["labels"] = map[string]any{"7": "zu hoch"}
		}, `labels Schlüssel "7" muss eine ganze Zahl von 1 bis 5 sein`},
		{"scale labels type", func(m map[string]any) { q(m, 0, 2)["labels"] = "x" }, "labels muss ein Objekt"},
		{"help type", func(m map[string]any) { q(m, 1, 0)["help"] = 1 }, "steps[1].questions[0].help muss Text sein"},
		{"other value", func(m map[string]any) {
			q(m, 0, 0)["options"].([]any)[1].(map[string]any)["value"] = "other"
		}, `options[1].value "other" steht bei allow_other`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := base()
			c.mutate(m)
			got := Check(encode(t, m))
			var lines []string
			for _, f := range got {
				lines = append(lines, f.String())
			}
			all := strings.Join(lines, "\n")
			if !strings.Contains(all, c.want) {
				t.Errorf("want %q in\n%s", c.want, all)
			}
		})
	}
}

func TestCheckNotJSON(t *testing.T) {
	for _, in := range []string{"", "{", `{"schema":"leno.ask/1"} x`, `[]`} {
		if got := Check([]byte(in)); len(got) == 0 {
			t.Errorf("%q: keine Befunde", in)
		}
	}
}

func TestRender(t *testing.T) {
	m := base()
	m["title"] = "TITEL"
	// json.Marshal maskiert selbst; der Fragebogen eines Agenten tut das nicht.
	raw := strings.Replace(string(encode(t, m)), "TITEL", `Böse </script><script>alert(1)</script> & co`, 1)
	f, findings := Parse([]byte(raw))
	if findings != nil {
		t.Fatal(findings)
	}
	out, err := Render(f, "abc_DEF-123")
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, p := range []string{keyPlaceholder, schemaPlaceholder} {
		if strings.Contains(s, p) {
			t.Errorf("Platzhalter %s nicht ersetzt", p)
		}
	}
	for _, c := range []struct {
		text string
		want bool
	}{{"</script><script>alert", false}, {`\u003c/script\u003e\u003cscript\u003ealert`, true}, {`\u0026 co`, true}} {
		if strings.Contains(s, c.text) != c.want {
			t.Errorf("%s: enthalten=%v", c.text, !c.want)
		}
	}
	if !strings.Contains(s, "var KEY = 'abc_DEF-123';") {
		t.Error("Schlüssel nicht eingesetzt")
	}
	// Text im Fragebogen, der wie der Schlüssel-Platzhalter aussieht, bleibt.
	m["title"] = keyPlaceholder
	f, _ = Parse(encode(t, m))
	out, err = Render(f, "k")
	if err != nil || !strings.Contains(string(out), `"title":"`+keyPlaceholder+`"`) {
		t.Errorf("Platzhalter im Fragebogen verändert: %v", err)
	}
	if _, err := Render(f, "a b"); err == nil {
		t.Error("ungültiger Schlüssel angenommen")
	}
}

func TestNewKey(t *testing.T) {
	a, _ := NewKey()
	b, _ := NewKey()
	if a == b || len(a) != 43 || !keyPattern.MatchString(a) {
		t.Errorf("a=%q b=%q", a, b)
	}
}

func TestOpeners(t *testing.T) {
	have := func(string) bool { return true }
	no := func(string) bool { return false }
	url := "http://127.0.0.1:1/k/"
	names := func(os []opener) (n []string) {
		for _, o := range os {
			n = append(n, o.name)
		}
		return
	}
	if got := strings.Join(names(openers(url, "linux", "", true, have, no)), " "); got != "wslview cmd.exe explorer.exe" {
		t.Errorf("wsl: %s", got)
	}
	if got := strings.Join(names(openers(url, "linux", "", true, no, no)), " "); got != "cmd.exe explorer.exe" {
		t.Errorf("wsl ohne wslview: %s", got)
	}
	if got := strings.Join(names(openers(url, "linux", "", false, have, no)), " "); got != "xdg-open" {
		t.Errorf("linux: %s", got)
	}
	if got := strings.Join(names(openers(url, "darwin", "", false, have, no)), " "); got != "open" {
		t.Errorf("darwin: %s", got)
	}
	o := openers(url, "windows", "", false, have, no)
	if o[0].name != "rundll32" || o[0].args[1] != url {
		t.Errorf("windows: %+v", o)
	}
	o = openers(url, "linux", "firefox --new-tab %s"+string(os.PathListSeparator)+"lynx", false, have, no)
	if o[0].name != "firefox" || strings.Join(o[0].args, " ") != "--new-tab "+url || o[1].name != "lynx" || o[1].args[0] != url || o[2].name != "xdg-open" {
		t.Errorf("BROWSER: %+v", o)
	}
	spaced := "/opt/My Browser/browser"
	o = openers(url, "linux", spaced, false, have, func(p string) bool { return p == spaced })
	if o[0].name != spaced || len(o[0].args) != 1 || o[0].args[0] != url {
		t.Errorf("BROWSER mit Leerzeichen: %+v", o)
	}
}

// start startet eine Sitzung mit dem Beispiel.
func start(t *testing.T) (*Session, *Form) {
	t.Helper()
	f, findings := Parse(example(t))
	if findings != nil {
		t.Fatal(findings)
	}
	s, err := Start(f)
	if err != nil {
		t.Skipf("kein lokaler Port: %v", err)
	}
	t.Cleanup(s.Close)
	return s, f
}

func send(t *testing.T, method, url, key, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if key != "" {
		req.Header.Set("X-Leno-Key", key)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

const submitted = `{"schema":"leno.ask.answers/1","title":"egal","status":"submitted","answers":{
 "timeout":{"value":"30m","label":"30 Minuten","note":""},
 "adr_0009":{"value":null,"label":"Andere Antwort","other":"so nicht","note":"</script>"},
 "codex_fallback":{"value":true,"label":"Ja"},
 "kinds_first":{"value":["single","text"],"label":["Einzelauswahl","Freitext"]},
 "wizard_rating":{"value":4,"label":"4","note":""},
 "remarks":{"value":null}}}`

func TestServerSubmit(t *testing.T) {
	s, f := start(t)
	url := s.URL()
	if !strings.HasPrefix(url, "http://127.0.0.1:") || !strings.HasSuffix(url, "/"+s.Key()+"/") {
		t.Fatalf("url=%s", url)
	}
	code, body := send(t, "GET", url, "", "")
	if code != 200 || !strings.Contains(body, `<script id="leno-ask" type="application/json">{"schema":"leno.ask/1"`) {
		t.Fatalf("GET Seite: %d", code)
	}
	root := strings.TrimSuffix(url, s.Key()+"/")
	for _, c := range []struct {
		method, path, key string
		want              int
	}{
		{"GET", root, "", 404},
		{"GET", root + "falsch/", "", 404},
		{"POST", root + "falsch/answer", s.Key(), 404},
		{"POST", url + "answer", "", 403},
		{"POST", url + "answer", "falsch", 403},
		{"POST", url + "cancel", "falsch", 403},
		{"GET", url + "answer", s.Key(), 405},
		{"POST", url, s.Key(), 405},
	} {
		if code, _ := send(t, c.method, c.path, c.key, submitted); code != c.want {
			t.Errorf("%s %s key=%q: %d, want %d", c.method, c.path, c.key, code, c.want)
		}
	}
	// ungültige Antworten werden abgelehnt und beenden nichts
	for _, bad := range []string{
		`{}`,
		`{"schema":"leno.ask.answers/1","status":"submitted","answers":{"gibtsnicht":{"value":null}}}`,
		`{"schema":"leno.ask.answers/1","status":"submitted","answers":{"timeout":{"value":"99m"}}}`,
		`{"schema":"leno.ask.answers/1","status":"submitted","answers":{"wizard_rating":{"value":9}}}`,
		`{"schema":"leno.ask.answers/1","status":"cancelled"}`,
		strings.Repeat(" ", maxBody+1),
	} {
		if code, _ := send(t, "POST", url+"answer", s.Key(), bad); code != 400 && code != 413 {
			t.Errorf("ungültig %.60q: %d", bad, code)
		}
	}

	if code, body := send(t, "POST", url+"answer", s.Key(), submitted); code != 204 {
		t.Fatalf("Absenden: %d %s", code, body)
	}
	if code, _ := send(t, "POST", url+"answer", s.Key(), submitted); code != 409 {
		t.Errorf("zweites Absenden: %d, want 409", code)
	}
	if code, _ := send(t, "POST", url+"cancel", s.Key(), "{}"); code != 409 {
		t.Errorf("Abbruch nach Absenden: %d, want 409", code)
	}
	r := s.Wait(context.Background(), time.Minute)
	if r.Status != StatusSubmitted {
		t.Fatalf("status=%q", r.Status)
	}
	var out struct {
		Schema, Title, Status string
		Answers               json.RawMessage
	}
	if err := json.Unmarshal(r.Output, &out); err != nil {
		t.Fatal(err)
	}
	if out.Schema != AnswersSchema || out.Title != f.Title || out.Status != StatusSubmitted {
		t.Errorf("out=%+v", out)
	}
	// Reihenfolge des Fragebogens, nicht der Anfrage
	ia, it := bytes.Index(out.Answers, []byte(`"adr_0009"`)), bytes.Index(out.Answers, []byte(`"timeout"`))
	if ia < 0 || it < 0 || ia > it {
		t.Errorf("Reihenfolge: %s", out.Answers)
	}
	if !bytes.Contains(r.Output, []byte(`"other": "so nicht"`)) {
		t.Errorf("Ausgabe: %s", r.Output)
	}
	// nach dem Ende ist der Server weg
	if _, err := http.Get(url); err == nil {
		t.Error("Server läuft nach dem Absenden weiter")
	}
}

func TestServerCancel(t *testing.T) {
	s, _ := start(t)
	if code, _ := send(t, "POST", s.URL()+"cancel", s.Key(), `{"schema":"leno.ask.answers/1","status":"cancelled"}`); code != 204 {
		t.Fatalf("cancel: %d", code)
	}
	if code, _ := send(t, "POST", s.URL()+"answer", s.Key(), submitted); code != 409 {
		t.Errorf("Absenden nach Abbruch: %d, want 409", code)
	}
	r := s.Wait(context.Background(), time.Minute)
	if r.Status != StatusCancelled || !bytes.Contains(r.Output, []byte(`"status": "cancelled"`)) || bytes.Contains(r.Output, []byte(`"answers":`)) {
		t.Errorf("r=%q %s", r.Status, r.Output)
	}
}

func TestServerTimeoutAndInterrupt(t *testing.T) {
	s, _ := start(t)
	begin := time.Now()
	r := s.Wait(context.Background(), 50*time.Millisecond)
	if r.Status != StatusTimeout || !bytes.Contains(r.Output, []byte(`"status": "timeout"`)) || time.Since(begin) > 5*time.Second {
		t.Errorf("timeout: %q %s", r.Status, r.Output)
	}
	s2, _ := start(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if r := s2.Wait(ctx, time.Minute); r.Status != StatusCancelled {
		t.Errorf("Strg+C: %q", r.Status)
	}
}

func TestServerHost(t *testing.T) {
	s, _ := start(t)
	req, _ := http.NewRequest("GET", s.URL(), nil)
	req.Host = "evil.example:80"
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Errorf("fremder Host: %d", resp.StatusCode)
	}
}

func TestAnswersStrict(t *testing.T) {
	f, findings := Parse(example(t))
	if findings != nil {
		t.Fatal(findings)
	}
	// full baut gültige Antworten auf example.json; change ersetzt oder entfernt (nil) Einträge.
	full := func(change map[string]any) string {
		a := map[string]any{
			"adr_0009":       map[string]any{"value": "accept", "label": "falsch", "note": ""},
			"codex_fallback": map[string]any{"value": true, "label": "Ja"},
			"timeout":        map[string]any{"value": "30m", "label": "30 Minuten", "note": ""},
			"kinds_first":    map[string]any{"value": nil},
			"wizard_rating":  map[string]any{"value": nil, "note": ""},
			"remarks":        map[string]any{"value": nil},
		}
		for k, v := range change {
			if v == nil {
				delete(a, k)
			} else {
				a[k] = v
			}
		}
		b, _ := json.Marshal(map[string]any{"schema": AnswersSchema, "title": "x", "status": "submitted", "answers": a})
		return string(b)
	}
	ok := []struct {
		name   string
		body   string
		wants  []string
		absent []string
	}{
		{"gültig, Beschriftung aus dem Fragebogen", full(nil), []string{`"label": "Annehmen"`, `"kinds_first": {
      "value": null
    }`}, []string{"falsch", "adr_0009_change"}},
		{"bedingte Frage gezeigt", full(map[string]any{
			"adr_0009":        map[string]any{"value": "revise", "note": ""},
			"adr_0009_change": map[string]any{"value": "mehr Beispiele"},
		}), []string{`"adr_0009_change": {
      "value": "mehr Beispiele"
    }`}, nil},
		{"confirm false zeigt Folgefrage", full(map[string]any{
			"codex_fallback":         map[string]any{"value": false},
			"codex_fallback_instead": map[string]any{"value": "fragen"},
		}), []string{`"label": "Nein"`, `"codex_fallback_instead"`}, nil},
		{"multi nur andere", full(map[string]any{"kinds_first": map[string]any{"value": []any{}, "label": []any{}, "other": " Tabellen "}}),
			[]string{`"value": [],`, `"other": "Tabellen"`}, nil},
		{"Skala mit und ohne Beschriftung", full(map[string]any{"wizard_rating": map[string]any{"value": 3, "note": "gut"}}),
			[]string{`"label": "geht so"`, `"note": "gut"`}, nil},
		{"Skala ohne Beschriftung", full(map[string]any{"wizard_rating": map[string]any{"value": 2, "note": ""}}),
			[]string{`"label": "2"`}, nil},
		{"andere Antwort", full(map[string]any{"adr_0009": map[string]any{"value": nil, "label": "Andere Antwort", "other": "so", "note": ""}}),
			[]string{`"label": "Andere Antwort"`, `"other": "so"`}, nil},
	}
	for _, c := range ok {
		out, err := f.Answers([]byte(c.body))
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		for _, w := range c.wants {
			if !strings.Contains(string(out), w) {
				t.Errorf("%s: %q fehlt in\n%s", c.name, w, out)
			}
		}
		for _, w := range c.absent {
			if strings.Contains(string(out), w) {
				t.Errorf("%s: %q unerwartet in\n%s", c.name, w, out)
			}
		}
	}
	bad := []struct {
		name, body, want string
	}{
		{"Pflichtfrage leer", full(map[string]any{"adr_0009": map[string]any{"value": nil, "note": ""}}), "adr_0009: Pflichtfrage ohne Antwort"},
		{"gezeigte Frage fehlt", full(map[string]any{"remarks": nil}), "answers.remarks fehlt"},
		{"bedingte Pflichtfrage fehlt", full(map[string]any{"adr_0009": map[string]any{"value": "revise", "note": ""}}), "answers.adr_0009_change fehlt"},
		{"unsichtbare bedingte Frage", full(map[string]any{"adr_0009_change": map[string]any{"value": "x"}}), "adr_0009_change: Frage wird nach den übrigen Antworten nicht gezeigt"},
		{"fremdes Feld oben", strings.Replace(full(nil), `"schema"`, `"extra":1,"schema"`, 1), `unbekanntes Feld "extra"`},
		{"fremdes Feld in Antwort", full(map[string]any{"remarks": map[string]any{"value": nil, "x": 1}}), `remarks: unbekanntes Feld "x"`},
		{"note ohne allow_note", full(map[string]any{"remarks": map[string]any{"value": nil, "note": ""}}), "note gibt es nur bei allow_note"},
		{"other ohne allow_other", full(map[string]any{"timeout": map[string]any{"value": nil, "other": "x", "note": ""}}), "other gibt es nur bei allow_other"},
		{"value und other", full(map[string]any{"adr_0009": map[string]any{"value": "accept", "other": "x", "note": ""}}), "value und other zugleich"},
		{"multi doppelt", full(map[string]any{"kinds_first": map[string]any{"value": []any{"single", "single"}}}), `"single" doppelt`},
		{"multi leer", full(map[string]any{"kinds_first": map[string]any{"value": []any{}, "label": []any{}}}), "value ist leer"},
		{"multi unbekannt", full(map[string]any{"kinds_first": map[string]any{"value": []any{"zz"}}}), "unbekannte Antwort"},
		{"text leer", full(map[string]any{"remarks": map[string]any{"value": "  "}}), "value ist leer"},
		{"Skala außerhalb", full(map[string]any{"wizard_rating": map[string]any{"value": 6, "note": ""}}), "von 1 bis 5"},
		{"value fehlt", full(map[string]any{"remarks": map[string]any{}}), "value fehlt"},
		{"status", strings.Replace(full(nil), `"submitted"`, `"cancelled"`, 1), "status muss"},
	}
	for _, c := range bad {
		_, err := f.Answers([]byte(c.body))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err=%v, want %q", c.name, err, c.want)
		}
	}
}

func TestServerInterrupted(t *testing.T) {
	s, _ := start(t)
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(ErrTerminated)
	if r := s.Wait(ctx, time.Minute); r.Status != StatusInterrupted || !bytes.Contains(r.Output, []byte(`"status": "interrupted"`)) {
		t.Errorf("SIGTERM: %q %s", r.Status, r.Output)
	}
}
