package check

import (
	"fmt"

	"github.com/LeonNonnast/my-plugins/cli/internal/intent"
	"github.com/LeonNonnast/my-plugins/cli/internal/objects/feature"
	objintent "github.com/LeonNonnast/my-plugins/cli/internal/objects/intent"
)

// references prüft die Bezüge des Intents auf sein Feature (feature:) und
// dessen Akzeptanzkriterien (covers:) im Stand des Commits – Regel L7
// (Feature intent-workflow, AC-03). Meldungen wie `leno validate`, mit Datei
// und Zeile. Gesucht wird das Feature als <features_dir>/<name>.md.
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
			"Nach der Vorlage korrigieren (leno template intent): feature: ein Name, covers: Kennungen wie AC-01."})
	}
	if f.FeatureBad() {
		return out
	}
	var criteria map[string]bool
	featurePath := ""
	if f.Feature != nil {
		featurePath = cfg.FeaturesDir + "/" + *f.Feature + ".md"
		if !snap.Files[featurePath] {
			out = append(out, Finding{"L7", fmt.Sprintf("%s:%d: %s Gesucht: %s.", path, f.FeatureLine(), objintent.MissingFeatureMessage(*f.Feature), featurePath),
				fmt.Sprintf("Namen in feature: korrigieren (Dateiname ohne .md in %s/; Liste: 'leno objects --type feature') oder die Angabe leeren.", cfg.FeaturesDir)})
			featurePath = ""
		} else {
			ftext, _ := snap.Read(featurePath)
			criteria = map[string]bool{}
			for _, id := range feature.CriteriaIn(ftext) {
				criteria[id] = true
			}
		}
	}
	for _, c := range f.Covers() {
		switch {
		case f.Feature == nil:
			out = append(out, Finding{"L7", fmt.Sprintf("%s:%d: %s", path, c.Line, objintent.NoFeatureMessage(c)),
				"Im Intent feature: setzen oder covers: am Task entfernen."})
		case featurePath == "":
			// schon gemeldet: Feature fehlt
		case !criteria[c.Criterion]:
			out = append(out, Finding{"L7", fmt.Sprintf("%s:%d: %s", path, c.Line, objintent.MissingCriterionMessage(c, *f.Feature)),
				fmt.Sprintf("Kennung in covers: korrigieren oder das Kriterium in %s ergänzen.", featurePath)})
		}
	}
	return out
}
