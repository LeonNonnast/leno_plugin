package install

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// Die Tests spielen Claude Code und Codex in Go nach; kein echter Client
// wird aufgerufen, HOME ist immer ein temporärer Ordner.

// writeFile legt eine Datei samt Ordnern an.
func writeFile(t *testing.T, p, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// marketplace legt einen Marketplace mit einem Mod und einem Plugin an.
func marketplace(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".claude-plugin", "marketplace.json"), `{
  "name": "my-plugins",
  "plugins": [
    {"name": "project-overview", "source": "./mod"},
    {"name": "guide", "source": "./guide"}
  ]
}`)
	writeFile(t, filepath.Join(dir, "mod", ".claude-plugin", "plugin.json"), `{"name": "project-overview", "version": "0.1.0"}`)
	writeFile(t, filepath.Join(dir, "mod", "hooks", "hooks.json"), `{"modules": ["./register.tsx"]}`)
	writeFile(t, filepath.Join(dir, "guide", ".claude-plugin", "plugin.json"), `{"name": "guide", "version": "1.0.0"}`)
	return dir
}

func setVersion(t *testing.T, dir, plugin, version string) {
	t.Helper()
	writeFile(t, filepath.Join(dir, plugin, ".claude-plugin", "plugin.json"), fmt.Sprintf(`{"name": %q, "version": %q}`, plugin, version))
}

// fake spielt einen Client mit seinen Befehlen nach.
type fake struct {
	id      string
	markets map[string]string // Name → Ort
	plugins map[string]string // Kennung → Version
	fail    map[string]int    // Befehl → wie oft er noch scheitert
	blind   bool              // nach einer Änderung scheitert jedes Lesen
	hang    string            // dieser Aufruf antwortet nicht (Zeitgrenze)
	calls   []string          // ändernde Aufrufe
}

func newFake(id string) *fake {
	return &fake{id: id, markets: map[string]string{}, plugins: map[string]string{}, fail: map[string]int{}}
}

func (f *fake) run(args []string) (string, error) {
	line := strings.Join(args, " ")
	key := strings.Join(args[:min(3, len(args))], " ")
	verb := strings.Join(args[:min(2, len(args))], " ")
	if !strings.Contains(line, "list") {
		f.calls = append(f.calls, line)
	}
	if line == f.hang {
		return "", &TimeoutError{Cmd: f.id + " " + line, After: DefaultTimeout}
	}
	if f.blind && len(f.calls) > 0 && strings.Contains(line, "list") {
		return "", errors.New("Lesen gescheitert")
	}
	if f.fail[key] > 0 {
		f.fail[key]--
		return "", errors.New("Fehler beim Schreiben")
	}
	switch {
	case line == "plugin marketplace list --json":
		names := keys(f.markets)
		if f.id == "claude" {
			var l []map[string]any
			for _, n := range names {
				l = append(l, map[string]any{"name": n, "source": "directory", "path": f.markets[n]})
			}
			return toJSON(l), nil
		}
		var l []map[string]any
		for _, n := range names {
			l = append(l, map[string]any{"name": n, "root": f.markets[n], "marketplaceSource": map[string]any{"sourceType": "local", "source": f.markets[n]}})
		}
		return toJSON(map[string]any{"marketplaces": l}), nil
	case line == "plugin list --json":
		var l []map[string]any
		for _, id := range keys(f.plugins) {
			if f.id == "claude" {
				l = append(l, map[string]any{"id": id, "version": f.plugins[id], "enabled": true, "scope": "user"})
			} else {
				l = append(l, map[string]any{"pluginId": id, "version": f.plugins[id], "installed": true, "enabled": true})
			}
		}
		if f.id == "claude" {
			// Claude Code nennt auch eingebaute Plugins.
			l = append(l, map[string]any{"id": "x@builtin", "version": "unknown", "enabled": true})
			return toJSON(l), nil
		}
		return toJSON(map[string]any{"installed": l, "available": []any{}}), nil
	case key == "plugin marketplace add":
		mp, err := ReadMarketplace(args[3], "")
		if err != nil {
			return "", err
		}
		f.markets[mp.Name] = args[3]
	case key == "plugin marketplace remove":
		delete(f.markets, args[3])
	case verb == "plugin install" || verb == "plugin add" || verb == "plugin update":
		name, market, _ := strings.Cut(args[2], "@")
		dir, ok := f.markets[market]
		if !ok {
			return "", errors.New("unbekannter Marketplace")
		}
		mp, _ := ReadMarketplace(dir, "")
		for _, p := range mp.Plugins {
			if p.Name == name {
				f.plugins[args[2]] = p.Version
			}
		}
	case verb == "plugin uninstall" || verb == "plugin remove":
		delete(f.plugins, args[2])
	default:
		return "", fmt.Errorf("unbekannter Aufruf %q", line)
	}
	return "{}", nil
}

func keys[V any](m map[string]V) []string {
	l := make([]string, 0, len(m))
	for k := range m {
		l = append(l, k)
	}
	sort.Strings(l)
	return l
}

func toJSON(v any) string {
	b, _ := json.Marshal(v)
	if string(b) == "null" {
		return "[]"
	}
	return string(b)
}

// world ist eine Umgebung mit gespielten Clients und temporärem HOME.
type world struct {
	home     string
	clients  map[string]*fake
	readOnly map[string]bool
}

func newWorld(t *testing.T, ids ...string) *world {
	w := &world{home: t.TempDir(), clients: map[string]*fake{}, readOnly: map[string]bool{}}
	for _, id := range ids {
		w.clients[id] = newFake(id)
	}
	return w
}

func (w *world) env() Env {
	return Env{
		Getenv: func(k string) string {
			if k == "HOME" {
				return w.home
			}
			return ""
		},
		LookPath: func(p string) (string, error) {
			if _, ok := w.clients[p]; ok {
				return "/fake/" + p, nil
			}
			return "", errors.New("not found")
		},
		Run: func(prog string, args ...string) (string, error) {
			f, ok := w.clients[filepath.Base(prog)]
			if !ok {
				return "", errors.New("kein Client " + prog)
			}
			return f.run(args)
		},
		Writable: func(dir string) error {
			if w.readOnly[dir] {
				return errors.New("keine Schreibrechte")
			}
			return nil
		},
	}
}

func (w *world) calls() int {
	n := 0
	for _, f := range w.clients {
		n += len(f.calls)
	}
	return n
}

func run(t *testing.T, w *world, command, from string, apply bool) *Report {
	t.Helper()
	r, err := Run(Options{Command: command, From: from, Apply: apply}, w.env())
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func client(r *Report, id string) ClientReport {
	for _, c := range r.Clients {
		if c.Client == id {
			return c
		}
	}
	return ClientReport{}
}

func plugin(c ClientReport, name string) PluginReport {
	for _, p := range c.Plugins {
		if p.Name == name {
			return p
		}
	}
	return PluginReport{}
}

// Ohne --yes ändert leno nichts, sondern zeigt die Schritte.
func TestPreviewChangesNothing(t *testing.T) {
	w, mp := newWorld(t, "claude", "codex"), marketplace(t)
	r := run(t, w, Install, mp, false)
	if w.calls() != 0 {
		t.Fatalf("Vorschau hat geändert: %v %v", w.clients["claude"].calls, w.clients["codex"].calls)
	}
	// Der nächste Schritt wiederholt --from, sonst fände er den Marketplace nicht.
	if r.Applied || !r.OK || client(r, "claude").State != Changes || r.Next != "leno install --from "+shellQuote(mp)+" --yes" {
		t.Fatalf("Vorschau: %+v", r)
	}
	if got := plugin(client(r, "claude"), "guide").Action; got != DoInstall {
		t.Fatalf("guide: %s", got)
	}
	text := r.Text()
	for _, want := range []string{"Marketplace: wird eingetragen", "guide: wird installiert (1.0.0)", "Vorschau – nichts geändert.", "→ Weiter: leno install --from " + shellQuote(mp) + " --yes"} {
		if !strings.Contains(text, want) {
			t.Errorf("Text ohne %q:\n%s", want, text)
		}
	}
}

// AC-01: Ein Aufruf richtet alle Plugins in jedem Client ein; ein Mod nur in
// Claude Code.
func TestInstallAllClients(t *testing.T) {
	w, mp := newWorld(t, "claude", "codex"), marketplace(t)
	r := run(t, w, Install, mp, true)
	if !r.OK || !r.Applied {
		t.Fatalf("nicht ok: %s", r.Message)
	}
	cl, cx := w.clients["claude"], w.clients["codex"]
	if cl.plugins["guide@my-plugins"] != "1.0.0" || cl.plugins["project-overview@my-plugins"] != "0.1.0" {
		t.Fatalf("Claude Code: %v", cl.plugins)
	}
	if cx.plugins["guide@my-plugins"] != "1.0.0" || cx.plugins["project-overview@my-plugins"] != "" {
		t.Fatalf("Codex: %v", cx.plugins)
	}
	if p := plugin(client(r, "codex"), "project-overview"); p.Action != DoSkip || !strings.Contains(p.Note, "nur für Claude Code") {
		t.Fatalf("Mod in Codex: %+v", p)
	}
	if p := plugin(client(r, "claude"), "guide"); !p.Done || p.Installed != "1.0.0" {
		t.Fatalf("guide: %+v", p)
	}
	if !strings.Contains(r.Message, "Claude Code: Marketplace eingetragen, 2 Plugins installiert.") || !strings.HasSuffix(r.Message, "Fertig.") {
		t.Fatalf("Meldung: %s", r.Message)
	}
}

// AC-02: Derselbe Befehl bringt eine bestehende Installation auf den Stand.
func TestUpdate(t *testing.T) {
	w, mp := newWorld(t, "claude", "codex"), marketplace(t)
	run(t, w, Install, mp, true)
	setVersion(t, mp, "guide", "1.1.0")
	r := run(t, w, Install, mp, true)
	for _, id := range []string{"claude", "codex"} {
		if v := w.clients[id].plugins["guide@my-plugins"]; v != "1.1.0" {
			t.Errorf("%s: guide %s", id, v)
		}
		p := plugin(client(r, id), "guide")
		if p.Action != DoUpdate || !p.Done || p.Before != "1.0.0" || p.Installed != "1.1.0" {
			t.Errorf("%s: %+v", id, p)
		}
	}
	if got := w.clients["codex"].calls[len(w.clients["codex"].calls)-1]; got != "plugin add guide@my-plugins --json" {
		t.Errorf("Codex aktualisiert über plugin add, war: %s", got)
	}
	if got := w.clients["claude"].calls[len(w.clients["claude"].calls)-1]; got != "plugin update guide@my-plugins --json" {
		t.Errorf("Claude Code aktualisiert über plugin update, war: %s", got)
	}
	if !strings.Contains(r.Text(), "guide: von 1.0.0 auf 1.1.0 aktualisiert") {
		t.Errorf("Text:\n%s", r.Text())
	}
}

// AC-03: Ist alles aktuell, ändert ein weiterer Aufruf nichts.
func TestRepeatChangesNothing(t *testing.T) {
	w, mp := newWorld(t, "claude", "codex"), marketplace(t)
	run(t, w, Install, mp, true)
	before := w.calls()
	r := run(t, w, Install, mp, true)
	if w.calls() != before {
		t.Fatalf("zweiter Aufruf hat geändert: %v", w.clients["claude"].calls[before:])
	}
	if !r.OK || !strings.HasSuffix(r.Message, "Alles aktuell, nichts geändert.") || r.Next != "" {
		t.Fatalf("%s / %s", r.Message, r.Next)
	}
}

// Grenzfall: von Hand installiert wird übernommen, nicht doppelt installiert.
func TestHandInstalledIsKept(t *testing.T) {
	w, mp := newWorld(t, "claude"), marketplace(t)
	w.clients["claude"].markets["my-plugins"] = mp
	w.clients["claude"].plugins["guide@my-plugins"] = "1.0.0"
	r := run(t, w, Install, mp, true)
	for _, c := range w.clients["claude"].calls {
		if strings.Contains(c, "guide") || strings.Contains(c, "marketplace add") {
			t.Fatalf("doppelt eingerichtet: %v", w.clients["claude"].calls)
		}
	}
	if p := plugin(client(r, "claude"), "guide"); p.Action != DoKeep {
		t.Fatalf("%+v", p)
	}
}

// AC-04: doctor zeigt je Client installierte und verfügbare Versionen.
func TestDoctor(t *testing.T) {
	w, mp := newWorld(t, "claude", "codex"), marketplace(t)
	run(t, w, Install, mp, true)
	setVersion(t, mp, "guide", "2.0.0")
	before := w.calls()
	r := run(t, w, Doctor, mp, true) // doctor ändert auch mit Apply nichts
	if w.calls() != before || r.Applied {
		t.Fatal("doctor hat geändert")
	}
	text := r.Text()
	for _, want := range []string{
		"Claude Code · " + filepath.Join(w.home, ".claude"),
		"project-overview: 0.1.0 installiert, aktuell",
		"guide: 1.0.0 installiert, verfügbar: 2.0.0",
		"Codex · " + filepath.Join(w.home, ".codex"),
		"project-overview: übersprungen: Mod, gibt es nur für Claude Code",
		"Nicht alles ist aktuell.",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("Text ohne %q:\n%s", want, text)
		}
	}
}

// AC-05: Fehlt ein Client, wird der andere trotzdem eingerichtet.
func TestMissingClient(t *testing.T) {
	w, mp := newWorld(t, "claude"), marketplace(t)
	r := run(t, w, Install, mp, true)
	cx := client(r, "codex")
	if cx.Present || cx.State != Missing || !strings.Contains(cx.Message, "Codex ist auf diesem Rechner nicht installiert") {
		t.Fatalf("Codex: %+v", cx)
	}
	if !r.OK || w.clients["claude"].plugins["guide@my-plugins"] != "1.0.0" {
		t.Fatalf("Claude Code nicht eingerichtet: %s", r.Message)
	}
}

// Grenzfall: kein Client – verständliche Meldung, nichts verändert.
func TestNoClient(t *testing.T) {
	w, mp := newWorld(t), marketplace(t)
	r := run(t, w, Install, mp, true)
	if r.OK || !strings.Contains(r.Message, "Kein Client gefunden (Claude Code, Codex) – nichts verändert.") {
		t.Fatalf("%+v", r)
	}
}

// Grenzfall: keine Schreibrechte – Meldung mit Ordner, übrige Clients weiter.
func TestReadOnlyConfig(t *testing.T) {
	w, mp := newWorld(t, "claude", "codex"), marketplace(t)
	dir := filepath.Join(w.home, ".codex")
	w.readOnly[dir] = true
	r := run(t, w, Install, mp, true)
	cx := client(r, "codex")
	if cx.State != Blocked || !strings.Contains(cx.Message, dir) || len(w.clients["codex"].calls) != 0 {
		t.Fatalf("Codex: %+v", cx)
	}
	if w.clients["claude"].plugins["guide@my-plugins"] == "" || r.OK {
		t.Fatalf("Claude Code muss eingerichtet sein, ok falsch: %+v", r)
	}
}

// Grenzfall: Abbruch mittendrin – ein erneuter Aufruf setzt fort.
func TestFailureThenResume(t *testing.T) {
	w, mp := newWorld(t, "claude"), marketplace(t)
	w.clients["claude"].fail["plugin install guide@my-plugins"] = 1
	r := run(t, w, Install, mp, true)
	cl := client(r, "claude")
	if r.OK || cl.State != Failed || plugin(cl, "guide").Error == "" || !plugin(cl, "project-overview").Done {
		t.Fatalf("erster Lauf: %+v", cl)
	}
	r = run(t, w, Install, mp, true)
	if !r.OK || w.clients["claude"].plugins["guide@my-plugins"] != "1.0.0" {
		t.Fatalf("zweiter Lauf: %s", r.Message)
	}
	if p := plugin(client(r, "claude"), "project-overview"); p.Action != DoKeep {
		t.Fatalf("schon installiertes Plugin erneut angefasst: %+v", p)
	}
}

// Scheitert das Eintragen, versucht leno die Plugins nicht.
func TestMarketplaceFailureSkipsPlugins(t *testing.T) {
	w, mp := newWorld(t, "claude"), marketplace(t)
	w.clients["claude"].fail["plugin marketplace add"] = 1
	r := run(t, w, Install, mp, true)
	cl := client(r, "claude")
	if cl.State != Failed || cl.Marketplace.Error == "" || len(w.clients["claude"].calls) != 1 {
		t.Fatalf("%+v / %v", cl, w.clients["claude"].calls)
	}
	if !strings.Contains(r.Text(), "Marketplace: nicht eingetragen: Fehler beim Schreiben") {
		t.Fatalf("Text:\n%s", r.Text())
	}
}

// Grenzfall: Marketplace gleichen Namens aus anderem Ort bleibt unverändert.
func TestConflict(t *testing.T) {
	w, mp := newWorld(t, "claude"), marketplace(t)
	other := marketplace(t)
	w.clients["claude"].markets["my-plugins"] = other
	r := run(t, w, Install, mp, true)
	cl := client(r, "claude")
	if cl.State != Conflict || len(w.clients["claude"].calls) != 0 || r.OK {
		t.Fatalf("%+v", cl)
	}
	if !strings.Contains(cl.Message, other) || !strings.HasPrefix(r.Next, "leno install --from '"+other+"' --yes") {
		t.Fatalf("%s / %s", cl.Message, r.Next)
	}
}

// AC-06: uninstall entfernt Plugins und Marketplace aus allen Clients.
func TestUninstall(t *testing.T) {
	w, mp := newWorld(t, "claude", "codex"), marketplace(t)
	run(t, w, Install, mp, true)
	before := w.calls()
	r := run(t, w, Uninstall, mp, false)
	if w.calls() != before || r.Next != "leno uninstall --from "+shellQuote(mp)+" --yes" {
		t.Fatalf("Vorschau hat geändert oder falscher Schritt: %s", r.Next)
	}
	r = run(t, w, Uninstall, mp, true)
	for id, f := range w.clients {
		if len(f.plugins) != 0 || len(f.markets) != 0 {
			t.Errorf("%s: %v %v", id, f.plugins, f.markets)
		}
	}
	if !r.OK || !strings.Contains(r.Message, "Claude Code: Marketplace ausgetragen, 2 Plugins entfernt.") {
		t.Fatalf("%s", r.Message)
	}
	r = run(t, w, Uninstall, mp, true)
	if !strings.HasSuffix(r.Message, "Nichts zu entfernen, nichts geändert.") {
		t.Fatalf("%s", r.Message)
	}
}

// AC-07: JSON mit fester Fassung, Meldung in Alltagssprache.
func TestJSON(t *testing.T) {
	w, mp := newWorld(t, "claude"), marketplace(t)
	r := run(t, w, Install, mp, true)
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"format", "command", "applied", "ok", "marketplace", "clients", "message", "next"} {
		if _, ok := m[k]; !ok {
			t.Errorf("Feld %s fehlt", k)
		}
	}
	if m["format"] != Format || strings.Contains(string(b), `"end"`) {
		t.Fatalf("%s", b)
	}
}

func TestClientFilter(t *testing.T) {
	w, mp := newWorld(t, "claude", "codex"), marketplace(t)
	r, err := Run(Options{Command: Install, From: mp, Clients: []string{"codex"}, Apply: true}, w.env())
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Clients) != 1 || len(w.clients["claude"].calls) != 0 {
		t.Fatalf("%+v", r.Clients)
	}
}

// Herkunft des Marketplace: --from, Nutzereinstellung, Repo; sonst Abbruch.
func TestFindMarketplace(t *testing.T) {
	mp, home := marketplace(t), t.TempDir()
	env := map[string]string{"HOME": home}
	getenv := func(k string) string { return env[k] }
	if _, err := FindMarketplace("", t.TempDir(), getenv); err == nil {
		t.Fatal("ohne Angabe erwartet Abbruch")
	} else if p := (*Problem)(nil); !errors.As(err, &p) || !strings.Contains(p.Next, "--from") {
		t.Fatalf("%v", err)
	}
	m, err := FindMarketplace("", mp, getenv)
	if err != nil || m.From != "repo" || m.Name != "my-plugins" || len(m.Plugins) != 2 {
		t.Fatalf("Repo: %+v %v", m, err)
	}
	writeFile(t, filepath.Join(home, ".leno", "config.yaml"), "marketplace: "+mp+"\n")
	m, err = FindMarketplace("", t.TempDir(), getenv)
	if err != nil || m.From != "config" || m.Path != mp {
		t.Fatalf("Nutzereinstellung: %+v %v", m, err)
	}
	if _, err := FindMarketplace(t.TempDir(), mp, getenv); err == nil || !strings.Contains(err.Error(), "kein Marketplace") {
		t.Fatalf("--from geht vor: %v", err)
	}
	if !m.Plugins[1].Mod || m.Plugins[0].Mod || m.Plugins[0].Name != "guide" {
		t.Fatalf("Mod: %+v", m.Plugins)
	}
}

// Eine Quelle außerhalb des Marketplace wird nicht gelesen und übersprungen.
func TestPluginOutside(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".claude-plugin", "marketplace.json"), `{"name": "m", "plugins": [{"name": "x", "source": "../x"}]}`)
	w := newWorld(t, "claude")
	r := run(t, w, Install, dir, true)
	if p := plugin(client(r, "claude"), "x"); p.Action != DoSkip || !strings.Contains(p.Note, "außerhalb") {
		t.Fatalf("%+v", p)
	}
}

// Review: uninstall ohne Ordner des Marketplace über --name; ohne Namen nennt
// der Abbruch die eingetragenen Marketplaces.
func TestUninstallByName(t *testing.T) {
	w, mp := newWorld(t, "claude", "codex"), marketplace(t)
	run(t, w, Install, mp, true)
	gone := filepath.Join(t.TempDir(), "weg")
	_, err := Run(Options{Command: Uninstall, From: gone, Apply: true}, w.env())
	var p *Problem
	if !errors.As(err, &p) || !strings.Contains(p.Text, "Eingetragen sind: my-plugins.") || !strings.Contains(p.Next, "--name") {
		t.Fatalf("%v", err)
	}
	r, err := Run(Options{Command: Uninstall, Name: "my-plugins", Apply: true}, w.env())
	if err != nil || !r.OK {
		t.Fatalf("%v %+v", err, r)
	}
	for id, f := range w.clients {
		if len(f.plugins) != 0 || len(f.markets) != 0 {
			t.Errorf("%s: %v %v", id, f.plugins, f.markets)
		}
	}
	if !strings.HasPrefix(r.Text(), "Marketplace my-plugins (nur der Name, ohne Ordner)") {
		t.Errorf("%s", r.Text())
	}
	if r.Next != "" {
		t.Errorf("nach dem Entfernen noch ein Schritt: %s", r.Next)
	}
	r, err = Run(Options{Command: Uninstall, Name: "my-plugins", Clients: []string{"claude"}}, w.env())
	if err != nil || r.Next != "" {
		t.Fatalf("%v %+v", err, r)
	}
	w.clients["claude"].markets["my-plugins"] = mp
	r, err = Run(Options{Command: Uninstall, Name: "my-plugins", Clients: []string{"claude"}}, w.env())
	if err != nil || r.Next != "leno uninstall --name my-plugins --client claude --yes" {
		t.Fatalf("Folgeaufruf ohne --name/--client: %v %+v", err, r)
	}
	if _, err := Run(Options{Command: Uninstall, Name: "../x"}, w.env()); err == nil {
		t.Error("unzulässiger Name angenommen")
	}
}

// Review: uninstall entfernt einen gleichnamigen Marketplace aus einem
// anderen Ort nicht still, sondern meldet den Konflikt.
func TestUninstallConflict(t *testing.T) {
	w, mp, other := newWorld(t, "claude"), marketplace(t), marketplace(t)
	w.clients["claude"].markets["my-plugins"] = other
	w.clients["claude"].plugins["guide@my-plugins"] = "1.0.0"
	r := run(t, w, Uninstall, mp, true)
	cl := client(r, "claude")
	if cl.State != Conflict || len(w.clients["claude"].calls) != 0 || r.OK || !strings.Contains(cl.Message, other) {
		t.Fatalf("%+v", cl)
	}
	if !strings.HasPrefix(r.Next, "leno uninstall --from '"+other+"' --yes") || !strings.Contains(r.Next, "--name my-plugins") {
		t.Fatalf("%s", r.Next)
	}
}

// Review: doctor schlägt bei einem Konflikt doctor vor, nicht install;
// --from nur für einen lokalen Pfad.
func TestDoctorConflict(t *testing.T) {
	w, mp, other := newWorld(t, "claude"), marketplace(t), marketplace(t)
	w.clients["claude"].markets["my-plugins"] = other
	r := run(t, w, Doctor, mp, false)
	if !strings.HasPrefix(r.Next, "leno doctor --from '"+other+"' zeigt") {
		t.Fatalf("%s", r.Next)
	}
	w.clients["claude"].markets["my-plugins"] = "LeonNonnast/my-plugins"
	r = run(t, w, Doctor, mp, false)
	if strings.Contains(r.Next, "--from") {
		t.Fatalf("--from für eine Git-Quelle: %s", r.Next)
	}
	r = run(t, w, Install, mp, false)
	if strings.Contains(r.Next, "LeonNonnast/my-plugins") || r.Next != "zuerst leno uninstall --client claude --name my-plugins --yes, dann leno install --from "+shellQuote(mp)+" --yes" {
		t.Fatalf("%s", r.Next)
	}
}

func TestShellQuote(t *testing.T) {
	if got := shellQuote("/a b/it's"); got != `'/a b/it'\''s'` {
		t.Fatalf("%s", got)
	}
}

// Review: ohne Version ist eine Aktualisierung nicht erkennbar; der Bericht sagt das.
func TestUnknownVersion(t *testing.T) {
	w := newWorld(t, "claude")
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".claude-plugin", "marketplace.json"), `{"name": "m", "plugins": [{"name": "p", "source": "./p"}]}`)
	writeFile(t, filepath.Join(dir, "p", ".claude-plugin", "plugin.json"), `{"name": "p"}`)
	run(t, w, Install, dir, true)
	r := run(t, w, Install, dir, true)
	if p := plugin(client(r, "claude"), "p"); p.Action != DoKeep || p.Note != "ohne Version – Aktualisierung nicht erkennbar" {
		t.Fatalf("%+v", p)
	}
	if !strings.Contains(r.Text(), "p: installiert (ohne Versionsangabe); ohne Version – Aktualisierung nicht erkennbar") {
		t.Fatalf("%s", r.Text())
	}
}

// Review: Namen werden beim Einlesen geprüft.
func TestInvalidNames(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".claude-plugin", "marketplace.json"), `{"name": "m", "plugins": [{"name": "bad name", "source": "./p"}, {"name": "-x", "source": "./q"}, {"name": "ok.1_a-b", "source": "./r"}]}`)
	w := newWorld(t, "claude")
	r := run(t, w, Install, dir, true)
	for _, n := range []string{"bad name", "-x"} {
		if p := plugin(client(r, "claude"), n); p.Action != DoSkip || !strings.Contains(p.Note, "nicht zulässig") {
			t.Errorf("%s: %+v", n, p)
		}
	}
	for _, c := range w.clients["claude"].calls {
		if strings.Contains(c, "bad") || strings.Contains(c, "-x@") {
			t.Errorf("unzulässiger Name weitergereicht: %s", c)
		}
	}
	if p := plugin(client(r, "claude"), "ok.1_a-b"); p.Action != DoInstall {
		t.Errorf("%+v", p)
	}
	writeFile(t, filepath.Join(dir, ".claude-plugin", "marketplace.json"), `{"name": "a/b", "plugins": []}`)
	if _, err := ReadMarketplace(dir, ""); err == nil || !strings.Contains(err.Error(), "nicht zulässig") {
		t.Fatalf("%v", err)
	}
}

// Review: Ist der Stand nach dem Ausführen nicht lesbar, gilt der Client als
// gescheitert statt still erledigt.
func TestUnverified(t *testing.T) {
	w, mp := newWorld(t, "claude"), marketplace(t)
	w.clients["claude"].blind = true
	r := run(t, w, Install, mp, true)
	cl := client(r, "claude")
	if cl.State != Failed || cl.Unverified == "" || r.OK || !strings.Contains(cl.Message, "Stand danach ist nicht prüfbar") {
		t.Fatalf("%+v", cl)
	}
	if !strings.Contains(r.Text(), "Stand danach nicht prüfbar: Installierte Plugins nicht lesbar") && !strings.Contains(r.Text(), "Stand danach nicht prüfbar: Eingetragene Marketplaces nicht lesbar") {
		t.Fatalf("%s", r.Text())
	}
}

// AC-09: Hängt codex plugin list, gilt Codex als gescheitert mit einer
// Meldung, die den Aufruf und die Befehle zum Einrichten von Hand nennt;
// Claude Code wird trotzdem eingerichtet.
func TestHangingClient(t *testing.T) {
	w, mp := newWorld(t, "claude", "codex"), marketplace(t)
	w.clients["codex"].hang = "plugin list --json"
	for _, command := range []string{Doctor, Install} {
		r := run(t, w, command, mp, command == Install)
		cx := client(r, "codex")
		want := "Codex antwortet nicht auf `codex plugin list` (nach 20 s abgebrochen) – Stand nicht lesbar; Einrichten von Hand: `codex plugin marketplace add " + shellQuote(mp) + "` und `codex plugin add guide@my-plugins`."
		if r.OK || cx.State != Failed || cx.Message != want {
			t.Fatalf("%s: ok=%v state=%s\n%s\nerwartet\n%s", command, r.OK, cx.State, cx.Message, want)
		}
		if strings.Join(cx.Manual, "|") != "codex plugin marketplace add "+shellQuote(mp)+"|codex plugin add guide@my-plugins" {
			t.Fatalf("%s: manual %q", command, cx.Manual)
		}
		if !strings.Contains(r.Text(), want) {
			t.Fatalf("%s: Text ohne Meldung:\n%s", command, r.Text())
		}
	}
	if len(w.clients["codex"].calls) != 0 {
		t.Fatalf("Codex wurde trotz unlesbarem Stand geändert: %v", w.clients["codex"].calls)
	}
	// Ist sonst alles aktuell, nennt der nächste Schritt den Weg von Hand.
	if r := run(t, w, Doctor, mp, false); client(r, "claude").State != Ready || r.Next != "Codex von Hand einrichten (Befehle oben); länger warten: LENO_CLIENT_TIMEOUT=60 leno doctor --from "+shellQuote(mp) {
		t.Fatalf("doctor: %s\n%s", client(r, "claude").State, r.Text())
	}
	// Entfernen nennt die Befehle zum Entfernen von Hand; den Marketplace
	// nur, wenn er eingetragen ist.
	w.clients["codex"].markets["my-plugins"] = mp
	r := run(t, w, Uninstall, mp, false)

	if got := strings.Join(client(r, "codex").Manual, "|"); got != "codex plugin remove guide@my-plugins|codex plugin marketplace remove my-plugins" || !strings.Contains(client(r, "codex").Message, "Entfernen von Hand") {
		t.Fatalf("uninstall: %q %s", got, client(r, "codex").Message)
	}
}

// Der echte Aufruf bricht nach der Zeitgrenze ab, auch wenn ein Kindprozess
// die Ausgabe offen hält, und meldet einen TimeoutError.
func TestRunnerTimeout(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh fehlt")
	}
	start := time.Now()
	_, err = runner(200*time.Millisecond)(sh, "-c", "sleep 30; echo fertig")
	var te *TimeoutError
	if !errors.As(err, &te) || te.Cmd != "sh -c sleep 30; echo fertig" {
		t.Fatalf("err=%v", err)
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Fatalf("Abbruch dauerte %s", d)
	}
	if err.Error() != "keine Antwort auf sh -c sleep 30; echo fertig nach 0,2 s, abgebrochen" {
		t.Fatalf("Text: %s", err)
	}
	// stdin ist leer: ein Client, der liest, bekommt sofort das Ende.
	if out, err := runner(5*time.Second)(sh, "-c", "cat; echo ok"); err != nil || strings.TrimSpace(out) != "ok" {
		t.Fatalf("stdin: out=%q err=%v", out, err)
	}
}

func TestClientTimeout(t *testing.T) {
	for v, want := range map[string]time.Duration{"": DefaultTimeout, "45": 45 * time.Second, "1.5": 1500 * time.Millisecond, "2m": 2 * time.Minute, "0": DefaultTimeout, "-3s": DefaultTimeout, "bald": DefaultTimeout} {
		if got := clientTimeout(func(string) string { return v }); got != want {
			t.Errorf("%q: %s, erwartet %s", v, got, want)
		}
	}
}

// Grenzfälle eines hängenden Clients: Konflikt, uninstall --name, Hängen
// schon bei der Liste der Marketplaces, nächster Schritt nach --yes.
func TestHangingClientEdges(t *testing.T) {
	mp := marketplace(t)
	// Marketplace aus einem anderen Ort: keine Befehle von Hand.
	w := newWorld(t, "codex")
	w.clients["codex"].hang = "plugin list --json"
	w.clients["codex"].markets["my-plugins"] = t.TempDir()
	cx := client(run(t, w, Install, mp, false), "codex")
	if cx.State != Conflict || len(cx.Manual) != 0 || !strings.Contains(cx.Message, "bleibt unverändert") {
		t.Fatalf("Konflikt: %+v", cx)
	}
	// uninstall --name, Marketplace nicht eingetragen: nachsehen.
	w = newWorld(t, "codex")
	w.clients["codex"].hang = "plugin list --json"
	r, err := Run(Options{Command: Uninstall, Name: "my-plugins"}, w.env())
	if err != nil {
		t.Fatal(err)
	}
	cx = client(r, "codex")
	if strings.Join(cx.Manual, "|") != "codex plugin list" || !strings.Contains(cx.Message, "nachsehen, ob noch Plugins aus my-plugins installiert sind: `codex plugin list`.") {
		t.Fatalf("--name: %+v", cx)
	}
	// Hängt schon die Liste der Marketplaces, gehört das Eintragen dazu.
	w = newWorld(t, "codex")
	w.clients["codex"].hang = "plugin marketplace list --json"
	cx = client(run(t, w, Doctor, mp, false), "codex")
	if !strings.HasPrefix(strings.Join(cx.Manual, "|"), "codex plugin marketplace add ") || !strings.Contains(cx.Message, "`codex plugin marketplace list`") {
		t.Fatalf("Marketplace-Liste: %+v", cx)
	}
	// Hat Claude Code Änderungen offen, steht der Weg von Hand für Codex
	// trotzdem im nächsten Schritt.
	w = newWorld(t, "claude", "codex")
	w.clients["codex"].hang = "plugin list --json"
	r = run(t, w, Install, mp, false)
	if want := "leno install --from " + shellQuote(mp) + " --yes, dann Codex von Hand einrichten (Befehle oben); länger warten: LENO_CLIENT_TIMEOUT=60 leno install --from " + shellQuote(mp); r.Next != want {
		t.Fatalf("Weiter: %s\nerwartet %s", r.Next, want)
	}
	// Nach install --yes wiederholt der nächste Schritt --yes.
	w = newWorld(t, "codex")
	w.clients["codex"].hang = "plugin list --json"
	r = run(t, w, Install, mp, true)
	if !strings.HasSuffix(r.Next, "LENO_CLIENT_TIMEOUT=60 leno install --from "+shellQuote(mp)+" --yes") {
		t.Fatalf("Weiter: %s", r.Next)
	}
}
