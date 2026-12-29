package concept_test

// Objekttyp Konzept (Feature overview-start): Titelregel (AC-08),
// Ordnertiefe, Idee (AC-03) und Prüfmeldungen (AC-06). Den Gesamtfall hält
// die Golden-Datei testdata/repo.golden.json fest.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	_ "github.com/LeonNonnast/leno_plugin/cli/internal/objects/all"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects/concept"
)

func TestTitle(t *testing.T) {
	for _, c := range []struct{ heading, folder, repo, want string }{
		{"leno – Marketplace-CLI – Konzept", "cli", "r", "leno – Marketplace-CLI"},
		{"Gesamtvorhaben – Konzept", ".", "r", "Gesamtvorhaben"},
		{"Client Mod - Konzept", "smr/claude-mod", "r", "Client Mod"},
		{"Konzept", ".", "my_plugins", "my_plugins"},
		{"Konzept", "smr/vscode", "r", "vscode"},
		{"", "app", "r", "app"},
		{"Ohne Zusatz", "app", "r", "Ohne Zusatz"},
		{"Marketing-Konzept", "app", "r", "Marketing-Konzept"},
		{"Rahmen–Konzept", "app", "r", "Rahmen–Konzept"},
		{"– Konzept", "app", "r", "app"},
	} {
		if got := concept.Title(c.heading, c.folder, c.repo); got != c.want {
			t.Errorf("Title(%q, %q): %q, erwartet %q", c.heading, c.folder, got, c.want)
		}
	}
}

func TestDepth(t *testing.T) {
	for folder, want := range map[string]int{".": 0, "cli": 1, "smr/claude-mod": 2} {
		if got := concept.Depth(folder); got != want {
			t.Errorf("%s: %d, erwartet %d", folder, got, want)
		}
	}
}

func TestFirstSentence(t *testing.T) {
	for in, want := range map[string]string{
		"Ein Satz. Noch einer.":                      "Ein Satz.",
		"Das gilt z. B. hier. Danach":                "Das gilt z. B. hier.",
		"Wir prüfen bzw. Melden. Weiter":             "Wir prüfen bzw. Melden.",
		"Version 1.2 kommt. Dann":                    "Version 1.2 kommt.",
		"Kein Ende":                                  "Kein Ende",
		"Fragen? Antworten.":                         "Fragen?",
		"Klein danach. kein neuer Satz. Großer Satz": "Klein danach. kein neuer Satz.",
	} {
		if got := concept.FirstSentence(in); got != want {
			t.Errorf("%q: %q, erwartet %q", in, got, want)
		}
	}
}

func TestIdea(t *testing.T) {
	long := strings.Repeat("sehr ", 60) + "lang."
	for _, c := range []struct{ text, want, problem, goal string }{
		{"## Problem\n- **Kern.** Mehr dazu.\n\n## Ziel\nEin Ziel. Zweiter Satz.\n", "Kern. → Ein Ziel.", "Kern.", "Ein Ziel."},
		{"## Problem\nNiemand sieht es. Mehr.\n", "Niemand sieht es.", "Niemand sieht es.", ""},
		{"## Ziel\nNur [Ziel](x.md) mit `Code`.\n", "Nur Ziel mit Code.", "", "Nur Ziel mit Code."},
		{"## Vision\nNichts.\n", "", "", ""},
		// Mehrzeilige Kommentare, Code-Blöcke und Platzhalter der Vorlage zählen nicht.
		{"## Problem\n<!-- Hinweis:\n- Beispielpunkt aus dem Kommentar. Mehr.\n-->\n- **Echter Punkt.**\n\n## Ziel\n<!-- Mehrzeiliger\nKommentar steht hier. Mehr. -->\nEchtes Ziel.\n",
			"Echter Punkt. → Echtes Ziel.", "Echter Punkt.", "Echtes Ziel."},
		{"## Problem\n```\n- Punkt im Code.\n```\n- Punkt danach.\n", "Punkt danach.", "Punkt danach.", ""},
		{"## Problem\n[Welches Problem besteht heute?]\n\n## Ziel\n[Welche Veränderung?]\n", "", "", ""},
		{"## Ziel\n[Link](x.md) als Ziel.\n", "Link als Ziel.", "", "Link als Ziel."},
	} {
		i := concept.IdeaOf(objects.ParseDoc("# X\n\n" + c.text))
		if i.Text != c.want || i.Problem != c.problem || i.Goal != c.goal {
			t.Errorf("%q: %+v", c.text, i)
		}
	}
	i := concept.IdeaOf(objects.ParseDoc("## Ziel\n" + long + "\n"))
	if n := len([]rune(i.Goal)); n != concept.MaxIdeaPart || !strings.HasSuffix(i.Goal, "…") {
		t.Errorf("lange Idee nicht gekürzt (%d): %q", n, i.Goal)
	}
}

func TestReadInRepo(t *testing.T) {
	ix := objects.Scan(filepath.Join("..", "testdata", "repo"))
	var got []string
	for _, o := range ix.OfType("concept") {
		f := o.Fields.(concept.Fields)
		got = append(got, o.Path+"="+o.Title)
		if o.Path == "app/CONCEPT.md" {
			if f.Kind == nil || *f.Kind != "cli" || strings.Join(f.Uses, ",") != "app/web" || f.Depth != 1 {
				t.Errorf("Kopf von app: %+v", f)
			}
			for _, s := range f.Sections {
				if s.Name == "Mission" && s.Text != "Wir bauen z. B. eine App für alle." {
					t.Errorf("Mission ohne Kommentar und Link erwartet: %q", s.Text)
				}
			}
		}
	}
	// templates/concept.md ist kein Konzept; notes/vision.md per Kopf.
	if want := "CONCEPT.md=Beispiel app/CONCEPT.md=app app/web/CONCEPT.md=Web-Oberfläche notes/vision.md=Notizen"; strings.Join(got, " ") != want {
		t.Errorf("Konzepte: %v", got)
	}
	var msgs []string
	for _, f := range ix.Findings {
		msgs = append(msgs, f.String())
	}
	all := strings.Join(msgs, "\n")
	for _, want := range []string{
		"app/CONCEPT.md:31: Abschnitt „Strategie“ steht doppelt (zuerst in Zeile 27).",
		"app/CONCEPT.md:34: Abschnitt „Notizen“ gehört nicht zum Schema der Vorlage.",
		"app/web/CONCEPT.md: Abschnitt „Ziel“ fehlt.",
		"app/web/CONCEPT.md:6: Abschnitt „Vision“ ist leer.",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("Meldung fehlt: %q\n%s", want, all)
		}
	}
	if strings.Contains(all, "templates/") {
		t.Errorf("Vorlage gemeldet:\n%s", all)
	}
}

// Ein Abschnitt nur mit mehrzeiligem Kommentar oder mit dem Platzhalter der
// Vorlage gilt als leer (AC-06): Hinweis, leerer Text, keine Idee.
func TestEmptySections(t *testing.T) {
	root := t.TempDir()
	a, _ := objects.Lookup(concept.Type)
	tpl := strings.ReplaceAll(a.New.Template, "{{title}}", "Neu")
	os.WriteFile(filepath.Join(root, "CONCEPT.md"), []byte(tpl), 0o644)
	os.MkdirAll(filepath.Join(root, "b"), 0o755)
	os.WriteFile(filepath.Join(root, "b", "CONCEPT.md"), []byte("# B – Konzept\n\n## Vision\n<!--\nnur Kommentar\n-->\n"), 0o644)
	ix := objects.Scan(root)
	var msgs []string
	for _, f := range ix.Findings {
		msgs = append(msgs, f.String())
	}
	all := strings.Join(msgs, "\n")
	for _, want := range []string{
		"b/CONCEPT.md:3: Abschnitt „Vision“ ist leer.",
		"CONCEPT.md:9: Abschnitt „Vision“ ist leer.",
		"CONCEPT.md:15: Abschnitt „Problem“ ist leer.",
		"CONCEPT.md:27: Abschnitt „Strategie“ ist leer.",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("Meldung fehlt: %q\n%s", want, all)
		}
	}
	for _, o := range ix.OfType("concept") {
		f := o.Fields.(concept.Fields)
		if f.Idea.Text != "" || f.Idea.Line != 0 {
			t.Errorf("%s: Idee aus Platzhaltern/Kommentar: %+v", o.Path, f.Idea)
		}
		for _, s := range f.Sections {
			if s.Text != "" {
				t.Errorf("%s: Abschnitt %s nicht leer: %q", o.Path, s.Name, s.Text)
			}
		}
	}
}

// Grenzfall „Konzept nicht lesbar“: Eintrag mit Meldung, übrige erscheinen.
func TestUnreadable(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "a"), 0o755)
	os.WriteFile(filepath.Join(root, "CONCEPT.md"), []byte("# Stamm – Konzept\n"), 0o644)
	p := filepath.Join(root, "a", "CONCEPT.md")
	os.WriteFile(p, []byte("# A – Konzept\n"), 0o644)
	os.Chmod(p, 0)
	defer os.Chmod(p, 0o644)
	if _, err := os.ReadFile(p); err == nil {
		t.Skip("Datei bleibt lesbar (z. B. als root)")
	}
	ix := objects.Scan(root)
	var got []string
	for _, o := range ix.OfType("concept") {
		f := o.Fields.(concept.Fields)
		got = append(got, o.Path+"="+o.Title+"|"+f.Message)
	}
	if want := "CONCEPT.md=Stamm| a/CONCEPT.md=a|" + concept.Unlesbar; strings.Join(got, " ") != want {
		t.Errorf("Konzepte: %v", got)
	}
}
