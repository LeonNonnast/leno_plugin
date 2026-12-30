package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	"github.com/LeonNonnast/leno_plugin/cli/internal/skills"
	"github.com/LeonNonnast/leno_plugin/cli/internal/textsafe"
	"github.com/LeonNonnast/leno_plugin/cli/internal/workflows"
)

func init() {
	register(command{name: "workflows", order: 46, run: runWorkflows, help: []string{
		"leno workflows [--json]\tAbläufe für Prompts: Standard aus dem Leno Guide und eigene des Repos",
	}})
	register(command{name: "workflow", order: 47, run: runWorkflow, help: []string{
		"leno workflow render <name> [--set feld=wert …] [--json]\tfertigen Prompt eines Ablaufs ausgeben",
		"(--skills a,b und --objects datei,… ersetzen die Vorauswahl; leer: keine)",
	}})
	register(command{name: "skills", order: 48, run: runSkills, help: []string{
		"leno skills [--json]\tverfügbare Skills aus .agents/skills, Plugins im Repo und installierten Plugins",
	}})
}

// getenv ist austauschbar, damit Tests HOME und LENO_CONFIG setzen.
var getenv = os.Getenv

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// openWorkflows liest Objekte und Abläufe eines Repos.
func openWorkflows(dir string) (*objects.Context, *objects.Index, *workflows.List, error) {
	root, err := repoRoot(dir)
	if err != nil {
		return nil, nil, nil, err
	}
	ctx, _ := objects.Open(root)
	ix := objects.Scan(root)
	l := workflows.Load(ctx)
	workflows.Options(l, ix)
	return ctx, ix, l, nil
}

func onlyJSONFlag(args []string, stderr io.Writer) (bool, int) {
	asJSON := false
	for _, a := range args {
		if a != "--json" {
			return false, usageError(stderr, fmt.Sprintf("unbekannte Option %q", a))
		}
		asJSON = true
	}
	return asJSON, -1
}

func runWorkflows(dir string, args []string, stdout, stderr io.Writer) int {
	asJSON, code := onlyJSONFlag(args, stderr)
	if code >= 0 {
		return code
	}
	_, _, l, err := openWorkflows(dir)
	if err != nil {
		return abort(stderr, err)
	}
	if asJSON {
		if err := writeJSON(stdout, l); err != nil {
			return abort(stderr, err)
		}
		return 0
	}
	for _, w := range l.Workflows {
		// Titel, Beschreibung und Pfad eigener Abläufe kommen aus dem Repo.
		from := "Leno Guide"
		if w.Origin == workflows.OriginRepo {
			from = "Repo: " + textsafe.Clean(w.Path)
		}
		fmt.Fprintf(stdout, "%-12s %s (%s)\n", w.Name, textsafe.Clean(w.Title), from)
		fmt.Fprintf(stdout, "%-12s %s\n", "", textsafe.Clean(w.Description))
	}
	for _, f := range l.Findings {
		fmt.Fprintf(stdout, "%s:%d: %s\n", textsafe.Clean(f.Path), f.Line, textsafe.Clean(f.Message))
	}
	return 0
}

// splitList teilt „a,b“; ein leerer Wert ist eine leere Liste (keine Vorauswahl).
func splitList(v string) []string {
	out := []string{}
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func runWorkflow(dir string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "render" {
		return usageError(stderr, "workflow braucht „render <name>“")
	}
	args = args[1:]
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return usageError(stderr, "workflow render braucht den Namen eines Ablaufs (leno workflows)")
	}
	name, args := args[0], args[1:]
	in := workflows.Input{Set: map[string]string{}}
	asJSON := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--json" {
			asJSON = true
			continue
		}
		opt, val, hasVal := strings.Cut(a, "=")
		if !hasVal {
			if opt != "--set" && opt != "--skills" && opt != "--objects" {
				return usageError(stderr, fmt.Sprintf("unbekannte Option %q", a))
			}
			if i+1 >= len(args) {
				return usageError(stderr, fmt.Sprintf("%s braucht einen Wert", opt))
			}
			val = args[i+1]
			i++
		}
		switch opt {
		case "--set":
			k, v, ok := strings.Cut(val, "=")
			if !ok || strings.TrimSpace(k) == "" {
				return usageError(stderr, "--set erwartet feld=wert")
			}
			if _, dup := in.Set[k]; dup {
				fmt.Fprintf(stderr, "leno workflow render: Feld „%s“ ist doppelt gesetzt; es entsteht kein Prompt.\n", k)
				return 1
			}
			in.Set[k] = v
		case "--skills":
			in.Skills = splitList(val)
		case "--objects":
			in.Objects = splitList(val)
		default:
			return usageError(stderr, fmt.Sprintf("unbekannte Option %q", opt))
		}
	}
	ctx, ix, l, err := openWorkflows(dir)
	if err != nil {
		return abort(stderr, err)
	}
	env := workflows.NewEnv(ctx, ix, skills.Find(ctx.Root, getenv).Names(), getenv)
	res, err := workflows.Render(l, env, name, in)
	if err != nil {
		fmt.Fprintf(stderr, "leno workflow render: %s Es entsteht kein Prompt.\n", err)
		return 1
	}
	if asJSON {
		if err := writeJSON(stdout, res); err != nil {
			return abort(stderr, err)
		}
		return 0
	}
	fmt.Fprint(stdout, res.Prompt)
	for _, n := range res.Notes {
		fmt.Fprintf(stderr, "Hinweis: %s\n", textsafe.Clean(n))
	}
	return 0
}

func runSkills(dir string, args []string, stdout, stderr io.Writer) int {
	asJSON, code := onlyJSONFlag(args, stderr)
	if code >= 0 {
		return code
	}
	root, err := repoRoot(dir)
	if err != nil {
		return abort(stderr, err)
	}
	l := skills.Find(root, getenv)
	if asJSON {
		if err := writeJSON(stdout, l); err != nil {
			return abort(stderr, err)
		}
		return 0
	}
	for _, s := range l.Skills {
		from := s.Origin
		if s.Plugin != "" {
			from += " " + s.Plugin
		}
		fmt.Fprintf(stdout, "%s (%s): %s\n", textsafe.Clean(s.Name), textsafe.Clean(from), textsafe.Clean(s.Description))
	}
	return 0
}
