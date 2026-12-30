package workflow

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/check"
	"github.com/LeonNonnast/leno_plugin/cli/internal/gitx"
	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects"
	objintent "github.com/LeonNonnast/leno_plugin/cli/internal/objects/intent"
)

// NewFormat ist die Kennung der JSON-Ausgabe von `leno intent new`.
const NewFormat = "leno.intent-new/1"

// NewOptions sind die Angaben für `leno intent new`.
type NewOptions struct {
	Title    string
	Type     string // feature (Standard), bugfix, refactoring, docs, patch
	Feature  string // Kennung (F-0003) oder Name des Features; leer: keines
	Slug     string
	NoBranch bool // nur die Datei anlegen, Branch vorschlagen
	// Followup ist die Kennung eines erledigten oder abgebrochenen Intents,
	// an dem der neue nacharbeitet (Feature intent-workflow, AC-13).
	Followup string
}

// Created ist das Ergebnis von `leno intent new`.
type Created struct {
	Format  string  `json:"format"`
	OK      bool    `json:"ok"`
	ID      string  `json:"id"`
	File    string  `json:"file"`
	Branch  string  `json:"branch"`
	Feature *string `json:"feature"`
	// Followup ist der erledigte Intent, an dem der neue nacharbeitet, sonst null.
	Followup *string `json:"followup"`
	// BranchCreated: Der Branch wurde angelegt und ausgecheckt; sonst ist
	// Branch nur ein Vorschlag.
	BranchCreated bool `json:"branchCreated"`
	// From ist der Branch, von dem abgezweigt wurde ("" bei losgelöstem Stand).
	From    string `json:"from"`
	Message string `json:"message"`
	Next    string `json:"next"`
}

// Problem ist eine Ablehnung mit nächstem Schritt; angelegt wurde nichts.
type Problem struct{ Text, Next string }

func (p *Problem) Error() string { return p.Text }

// BranchPrefix ist der Anfang des Branchnamens je Art (Skill leno-intent).
var BranchPrefix = map[string]string{
	"feature": "feature", "bugfix": "fix", "refactoring": "refactor", "docs": "docs", "patch": "patch",
}

var (
	plainName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	idRE      = regexp.MustCompile(`^I-[0-9]+`)
)

// NewIntent legt einen Intent in einem Schritt an (AC-01, AC-02): nächste
// freie ID über alle Branches, Branch <art>/<ID>-<slug> ab dem aktuellen
// Stand und die Intent-Datei aus der Vorlage, auf Wunsch mit feature:. Geht
// ein Schritt schief, bleibt nichts zurück.
func NewIntent(dir string, o NewOptions) (*Created, error) {
	if strings.TrimSpace(o.Title) == "" {
		return nil, &Problem{"Der Titel fehlt; nichts angelegt.", `leno intent new "Titel"`}
	}
	if o.Type == "" {
		o.Type = "feature"
	}
	prefix, ok := BranchPrefix[o.Type]
	if !ok {
		return nil, &Problem{fmt.Sprintf("--type „%s“ ist ungültig; nichts angelegt.", o.Type),
			"Eine Art wählen: " + strings.Join(intent.Types, ", ") + "."}
	}
	root, err := gitx.Root(dir)
	if err != nil {
		return nil, err
	}
	if root == "" && !o.NoBranch {
		return nil, &Problem{"Hier ist kein Git-Repository, ein Branch geht nur mit Git; nichts angelegt.",
			"Mit --no-branch nur die Intent-Datei anlegen."}
	}
	if root == "" {
		if root, err = filepath.Abs(dir); err != nil {
			return nil, err
		}
	}
	ctx, findings := objects.Open(root)
	if len(findings) > 0 {
		return nil, &Problem{findings[0].Message + " Nichts angelegt.", "leno.yaml korrigieren; prüfen mit leno validate leno.yaml."}
	}
	slug := o.Slug
	if slug == "" {
		slug = objects.Slugify(o.Title)
	}
	c := &Created{Format: NewFormat}
	var prior *objects.Object
	if o.Followup != "" {
		ix := objects.Scan(root)
		if prior, err = followupOf(ix, o.Followup); err != nil {
			return nil, err
		}
		c.Followup = &prior.ID
		// Ohne --feature gilt das Feature des erledigten Intents.
		if f, ok := prior.Fields.(objintent.Fields); ok && o.Feature == "" && f.Feature != nil && *f.Feature != "" {
			o.Feature = *f.Feature
		}
	}
	if o.Feature != "" {
		id, err := ResolveFeature(objects.Scan(root), ctx.Config.FeaturesDir, o.Feature)
		if err != nil {
			return nil, err
		}
		c.Feature = &id
	}
	g := gitx.Repo{Dir: root}
	id := ""
	if gitRepo, _ := gitx.Root(root); gitRepo != "" {
		if id, err = intent.NextFree(root, ctx.Config); err != nil {
			return nil, err
		}
	}

	var undo func()
	if !o.NoBranch {
		c.Branch = prefix + "/" + id + "-" + slug
		if _, ok := g.Try("check-ref-format", "--branch", c.Branch); !ok || slug == "" {
			return nil, &Problem{fmt.Sprintf("Aus dem Titel entsteht kein gültiger Branchname („%s“); nichts angelegt.", c.Branch),
				"Mit --slug <kurzname> einen Namen aus Kleinbuchstaben, Ziffern und Bindestrichen angeben."}
		}
		if _, exists := g.Try("rev-parse", "--verify", "-q", "refs/heads/"+c.Branch); exists {
			return nil, &Problem{fmt.Sprintf("Den Branch %s gibt es schon; nichts angelegt.", c.Branch),
				"Auf den Branch wechseln (git switch " + c.Branch + ") oder mit --slug einen anderen Namen wählen."}
		}
		status, err := g.Must("status", "--porcelain", "--untracked-files=no") // neue Dateien gehen beim Wechsel nicht verloren
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(status) != "" {
			return nil, &Problem{"Es gibt ungesicherte Änderungen; nichts angelegt, damit sie nicht auf dem neuen Branch landen.",
				"Erst committen oder beiseitelegen (git stash), oder mit --no-branch nur die Intent-Datei anlegen."}
		}
		c.From = check.CurrentBranch(g)
		headRef, _ := g.Try("symbolic-ref", "-q", "HEAD")
		headSHA, hasHead := g.Try("rev-parse", "--verify", "-q", "HEAD")
		if _, err := g.Must("switch", "-q", "-c", c.Branch); err != nil {
			return nil, err
		}
		c.BranchCreated = true
		undo = func() {
			switch {
			case hasHead && c.From != "":
				g.Try("switch", "-q", c.From)
			case hasHead:
				g.Try("switch", "-q", "--detach", strings.TrimSpace(headSHA))
			default:
				g.Try("symbolic-ref", "HEAD", strings.TrimSpace(headRef))
			}
			g.Try("branch", "-q", "-D", c.Branch)
		}
	}
	set := map[string]string{}
	if c.Feature != nil {
		set["feature"] = *c.Feature
	}
	rel, err := objects.New(ctx, "intent", objects.NewOptions{Title: o.Title, Slug: o.Slug, ID: id, Type: o.Type, Set: set})
	if err != nil {
		if undo != nil {
			undo()
		}
		return nil, &Problem{err.Error() + " Nichts angelegt.", "Angaben korrigieren und erneut aufrufen."}
	}
	if prior != nil {
		if err := linkFollowup(root, rel, prior); err != nil {
			_ = os.Remove(filepath.Join(root, filepath.FromSlash(rel)))
			if undo != nil {
				undo()
			}
			return nil, err
		}
	}
	c.OK, c.File = true, rel
	if c.ID = id; c.ID == "" {
		c.ID = idRE.FindString(filepath.Base(rel)) // ohne Git: ID aus dem Ordner
	}
	if o.NoBranch {
		c.Branch = prefix + "/" + c.ID + "-" + slug
	}
	c.Message = fmt.Sprintf("Intent %s angelegt: %s.", c.ID, rel)
	if prior != nil {
		c.Message = fmt.Sprintf("Intent %s angelegt: %s, Nacharbeit zu %s.", c.ID, rel, prior.ID)
	}
	switch {
	case c.BranchCreated && c.From != "":
		c.Message += fmt.Sprintf(" Branch %s ab %s angelegt und ausgecheckt.", c.Branch, c.From)
	case c.BranchCreated:
		c.Message += fmt.Sprintf(" Branch %s angelegt und ausgecheckt.", c.Branch)
	default:
		c.Message += fmt.Sprintf(" Vorschlag für den Branch: %s (git switch -c %s).", c.Branch, c.Branch)
	}
	c.Next = "Intent planen: Bezug verlinken, Tasks mit Pflichten schneiden und mit covers: an Akzeptanzkriterien knüpfen; dann status: in_progress setzen."
	return c, nil
}

// ResolveFeature findet ein Feature nach seiner Kennung (F-0003) oder
// seinem Namen (Dateiname ohne Kennung und .md) und liefert, was feature:
// nennt: die Kennung, vor der Umstellung des Repos den Namen.
// Ein unbekannter oder mehrdeutiger Name wird abgelehnt (AC-02); die
// Meldung nennt ähnliche Features. Angenommen wird nur ein Feature in
// featuresDir, weil die Commit-Prüfung (L7) es nur dort sucht; sonst legte
// leno einen Intent an, den die eigene Prüfung ablehnt.
func ResolveFeature(ix *objects.Index, featuresDir, name string) (string, error) {
	next := "Mit --feature genau eine vorhandene Kennung (F-0003) oder einen Namen angeben; alle Features: leno objects --type feature."
	o := ix.Get("feature", name)
	if o == nil {
		for _, f := range ix.OfType("feature") {
			if s, ok := f.Fields.(interface{ Slug() string }); ok && s.Slug() == name {
				if o != nil {
					return "", &Problem{fmt.Sprintf("Das Feature „%s“ ist mehrdeutig: %s, %s; nichts angelegt.", name, o.Path, f.Path),
						"Mit --feature die Kennung angeben."}
				}
				o = f
			}
		}
	}
	if o != nil {
		if paths := ix.Paths("feature", o.ID); len(paths) > 1 {
			return "", &Problem{fmt.Sprintf("Das Feature „%s“ ist mehrdeutig: %s; nichts angelegt.", o.ID, strings.Join(paths, ", ")),
				"Eine der Dateien umbenennen, sodass jede Kennung einmal vorkommt."}
		}
		if path.Dir(o.Path) != featuresDir {
			return "", &Problem{fmt.Sprintf("Das Feature „%s“ liegt in %s, nicht in %s/; die Commit-Prüfung (L7) fände es dort nicht. Nichts angelegt.", o.ID, o.Path, featuresDir),
				fmt.Sprintf("Die Feature-Datei nach %s/ verschieben (features_dir in leno.yaml) oder den Intent ohne --feature anlegen.", featuresDir)}
		}
		if !plainName.MatchString(o.ID) {
			return "", &Problem{fmt.Sprintf("Den Namen „%s“ kann feature: nicht aufnehmen; nichts angelegt.", o.ID),
				"Die Feature-Datei mit Kleinbuchstaben, Ziffern und Bindestrichen benennen."}
		}
		return o.ID, nil
	}
	low := strings.ToLower(name)
	var similar []string
	for _, f := range ix.OfType("feature") {
		if strings.Contains(strings.ToLower(f.ID), low) || strings.Contains(strings.ToLower(f.Title), low) {
			similar = append(similar, f.ID)
		}
	}
	sort.Strings(similar)
	msg := fmt.Sprintf("Das Feature „%s“ gibt es nicht; nichts angelegt.", name)
	switch len(similar) {
	case 0:
	case 1:
		msg += fmt.Sprintf(" Gemeint ist vielleicht „%s“.", similar[0])
	default:
		msg += fmt.Sprintf(" Passend wären mehrere: %s.", strings.Join(similar, ", "))
	}
	return "", &Problem{msg, next}
}

// followupOf findet den Intent, an dem ein Folge-Intent nacharbeitet. Nur ein
// erledigter oder abgebrochener Intent ist erlaubt; an einem laufenden wird
// auf seinem Branch weitergearbeitet (Feature intent-workflow, AC-13).
func followupOf(ix *objects.Index, id string) (*objects.Object, error) {
	o := ix.Get("intent", strings.TrimSpace(id))
	if o == nil {
		return nil, &Problem{fmt.Sprintf("Den Intent „%s“ gibt es nicht; nichts angelegt.", id),
			"Mit --followup die Kennung eines erledigten Intents angeben; alle Intents: leno intent status."}
	}
	if o.Status != "done" && o.Status != "cancelled" {
		return nil, &Problem{fmt.Sprintf("%s ist noch %s, nicht erledigt; ein Folge-Intent ist nur für erledigte oder abgebrochene Intents da. Nichts angelegt.", o.ID, o.Status),
			fmt.Sprintf("Auf dem Branch von %s weiterarbeiten (Branch, dessen Name %s nennt) und dort einen Task ergänzen.", o.ID, o.ID)}
	}
	return o, nil
}

// linkFollowup setzt in den Abschnitt „Bezug und Änderung“ der neuen
// Intent-Datei rel den Verweis auf den erledigten Intent.
func linkFollowup(root, rel string, prior *objects.Object) error {
	full := filepath.Join(root, filepath.FromSlash(rel))
	raw, err := os.ReadFile(full)
	if err != nil {
		return err
	}
	link, err := filepath.Rel(filepath.Dir(full), filepath.Join(root, filepath.FromSlash(prior.Path)))
	if err != nil {
		return err
	}
	line := fmt.Sprintf("Nacharbeit zu [%s](%s) (%s).\n\n", prior.ID, filepath.ToSlash(link), prior.Status)
	text := string(raw)
	head := "## Bezug und Änderung\n"
	if i := strings.Index(text, head); i >= 0 {
		text = text[:i+len(head)] + line + text[i+len(head):]
	} else {
		text = strings.TrimRight(text, "\n") + "\n\n" + head + line
	}
	return os.WriteFile(full, []byte(text), 0o644)
}
