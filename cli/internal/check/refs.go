package check

import (
	"fmt"
	"sort"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/objects/feature"
	objintent "github.com/LeonNonnast/leno_plugin/cli/internal/objects/intent"
)

// references prüft die Bezüge des Intents auf sein Feature (feature:) und
// dessen Akzeptanzkriterien (covers:) im Stand des Commits – Regel L7
// (Feature intent-workflow, AC-03). Meldungen wie `leno validate`, mit Datei
// und Zeile. Gesucht werden Features in <features_dir>/ nach Kennung
// (F-0003, aus Kopf oder Dateiname), vor der Umstellung nach Namen.
func references(path, text string, snap *Snapshot, cfg *intent.Config) []Finding {
	o, _ := objintent.ReadText(path, text)
	if o == nil {
		return nil
	}
	f, ok := o.Fields.(objintent.Fields)
	if !ok {
		return nil
	}
	var out []Finding
	for _, p := range f.RefProblems() {
		out = append(out, Finding{"L7", fmt.Sprintf("%s:%d: %s", path, p.Line, p.Message),
			"Nach der Vorlage korrigieren (leno template intent): feature: eine Kennung wie F-0003, covers: Kennungen wie AC-01 oder F-0005/AC-01."})
	}
	if f.FeatureBad() {
		return out
	}
	cat := catalog(snap, cfg.FeaturesDir)
	criteriaOf := func(r feature.Ref) map[string]bool {
		ftext, _ := snap.Read(r.Path)
		m := map[string]bool{}
		for _, id := range feature.CriteriaIn(ftext) {
			m[id] = true
		}
		return m
	}
	var own *feature.Ref
	if f.Feature != nil {
		r, msg := cat.resolve(*f.Feature)
		if msg != "" {
			out = append(out, Finding{"L7", fmt.Sprintf("%s:%d: %s Gesucht in: %s/.", path, f.FeatureLine(), msg, cfg.FeaturesDir),
				fmt.Sprintf("feature: korrigieren (Kennung der Datei in %s/; Liste: 'leno objects --type feature') oder die Angabe leeren.", cfg.FeaturesDir)})
		}
		own = r
	}
	for _, c := range f.Covers() {
		fid, ac := intent.SplitCriterion(c.Criterion)
		r := own
		switch {
		case fid != "":
			r = cat.byID[fid]
			if r == nil {
				out = append(out, Finding{"L7", fmt.Sprintf("%s:%d: Task %s nennt %s; das Feature %s gibt es nicht.", path, c.Line, c.Task, c.Criterion, fid),
					"Kennung in covers: korrigieren (Liste: 'leno objects --type feature')."})
				continue
			}
		case f.Feature == nil:
			out = append(out, Finding{"L7", fmt.Sprintf("%s:%d: %s", path, c.Line, objintent.NoFeatureMessage(c)),
				"Im Intent feature: setzen oder covers: am Task entfernen."})
			continue
		case r == nil:
			continue // schon gemeldet: Feature fehlt
		}
		if !criteriaOf(*r)[ac] {
			out = append(out, Finding{"L7", fmt.Sprintf("%s:%d: %s", path, c.Line, objintent.MissingCriterionMessage(c, r.ID)),
				fmt.Sprintf("Kennung in covers: korrigieren oder das Kriterium in %s ergänzen.", r.Path)})
		}
	}
	return out
}

// features sind die Features eines Commits nach Kennung und Namen.
type features struct {
	byID, bySlug map[string]*feature.Ref
	migrated     bool
}

// catalog liest die Features direkt in dir aus dem Stand des Commits.
func catalog(snap *Snapshot, dir string) features {
	c := features{byID: map[string]*feature.Ref{}, bySlug: map[string]*feature.Ref{}}
	var paths []string
	for p := range snap.Files {
		if strings.HasPrefix(p, dir+"/") && !strings.Contains(p[len(dir)+1:], "/") && strings.HasSuffix(p, ".md") {
			paths = append(paths, p)
		}
	}
	sort.Strings(paths)
	for _, p := range paths {
		text, _ := snap.Read(p)
		r := feature.Identify(p, text)
		if _, dup := c.byID[r.ID]; !dup {
			c.byID[r.ID] = &r
		}
		if _, dup := c.bySlug[r.Slug]; !dup {
			c.bySlug[r.Slug] = &r
		}
		if r.HasID {
			c.migrated = true
		}
	}
	return c
}

// resolve wie objintent.FeatureSet.Resolve, auf den Dateien des Commits.
func (c features) resolve(ref string) (*feature.Ref, string) {
	if c.migrated && !intent.IsFeatureID(ref) {
		r := c.byID[ref]
		if r == nil {
			r = c.bySlug[ref]
		}
		if r != nil {
			return r, objintent.OldNameMessage(ref, r.ID)
		}
		return nil, objintent.MissingFeatureMessage(ref)
	}
	if r := c.byID[ref]; r != nil {
		return r, ""
	}
	return nil, objintent.MissingFeatureMessage(ref)
}
