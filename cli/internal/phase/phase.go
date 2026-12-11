// Package phase leitet ab, in welcher Phase nach Design Thinking ein
// Vorhaben steht (`leno phase`, Feature design-phases AC-07, ADR-0008),
// ohne sie zu speichern: aus Erkundung, Feature, ADR und Intent. Jede Zeile
// nennt den Grund. Die Ausgabe folgt dem Vertrag leno.phase/1
// (smr/contract/README.md) und hängt nur von den Dateien ab.
package phase

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"

	lenointent "github.com/LeonNonnast/my-plugins/cli/internal/intent"
	"github.com/LeonNonnast/my-plugins/cli/internal/objects"
	"github.com/LeonNonnast/my-plugins/cli/internal/objects/discovery"
	"github.com/LeonNonnast/my-plugins/cli/internal/textsafe"
)

// Format ist die Kennung des Vertrags.
const Format = "leno.phase/1"

// Phasen in ihrer Reihenfolge; done heißt: nichts mehr offen.
const (
	Discover  = "discover"
	Define    = "define"
	Ideate    = "ideate"
	Prototype = "prototype"
	Test      = "test"
	Done      = "done"
)

// Order sind die Phasen in ihrer Reihenfolge.
var Order = []string{Discover, Define, Ideate, Prototype, Test, Done}

func rank(p string) int {
	for i, x := range Order {
		if x == p {
			return i
		}
	}
	return len(Order)
}

// Item ist die Phase eines Vorhabens: eines Features oder einer Erkundung.
type Item struct {
	Type   string `json:"type"` // feature oder discovery
	ID     string `json:"id"`
	Title  string `json:"title"`
	Path   string `json:"path"`
	Line   int    `json:"line"`
	Phase  string `json:"phase"`
	Reason string `json:"reason"`
}

// Result ist die Antwort von `leno phase`.
type Result struct {
	Format string `json:"format"`
	// Query ist die erfragte Kennung, großgeschrieben; null ohne Kennung.
	Query *string `json:"query"`
	// Found ist false, wenn es die erfragte Kennung nicht gibt.
	Found   bool   `json:"found"`
	Message string `json:"message"`
	Items   []Item `json:"items"`
}

var (
	featureRE   = regexp.MustCompile(`^[Ff]-[0-9]{4,}$`)
	discoveryRE = regexp.MustCompile(`^[Dd]-[0-9]{4,}$`)
	codeRE      = regexp.MustCompile("`[^`]*`")
)

// Read scannt das Repo unter root. Ohne Kennung (id leer) liefert es je
// offener Erkundung und je offenem Feature eine Zeile (Phase nicht done),
// sonst genau das erfragte Vorhaben.
func Read(root, id string) Result {
	return Of(objects.Scan(root), id)
}

// Of leitet die Phasen aus einem Index ab.
func Of(ix *objects.Index, id string) Result {
	r := Result{Format: Format, Found: true, Items: []Item{}}
	if id == "" {
		for _, o := range ix.Objects {
			if o.Type != discovery.Type && o.Type != "feature" {
				continue
			}
			if it := of(ix, o); it.Phase != Done {
				r.Items = append(r.Items, it)
			}
		}
		if len(r.Items) == 0 {
			r.Message = "Keine offenen Vorhaben: Jede Erkundung und jedes Feature ist erledigt."
		}
		return r
	}
	q := strings.TrimSpace(id)
	var o *objects.Object
	switch {
	case featureRE.MatchString(q):
		q = strings.ToUpper(q)
		o = ix.Get("feature", q)
	case discoveryRE.MatchString(q):
		q = strings.ToUpper(q)
		o = ix.Get(discovery.Type, q)
	default:
		// Repo ohne Feature-Kennungen: Name des Features.
		o = ix.Get("feature", q)
		if o == nil {
			r.Query, r.Found = &q, false
			r.Message = fmt.Sprintf("„%s“ ist keine Kennung eines Features (F-0001) oder einer Erkundung (D-0001).", q)
			return r
		}
	}
	r.Query = &q
	if o == nil {
		r.Found = false
		r.Message = fmt.Sprintf("%s gibt es nicht.", q)
		return r
	}
	r.Items = append(r.Items, of(ix, o))
	return r
}

func of(ix *objects.Index, o *objects.Object) Item {
	it := Item{Type: o.Type, ID: o.ID, Title: o.Title, Path: o.Path, Line: o.Line}
	if o.Type == discovery.Type {
		it.Phase, it.Reason = ofDiscovery(ix, o)
	} else {
		it.Phase, it.Reason = ofFeature(ix, o)
	}
	return it
}

// ofDiscovery: Nennt kein Konzept und kein Feature die Erkundung → discover;
// nennt sie nur ein Konzept → define; sonst die früheste Phase der Features,
// die auf ihr beruhen.
func ofDiscovery(ix *objects.Index, o *objects.Object) (string, string) {
	var concepts, features []*objects.Object
	for _, b := range discovery.BasedOn(ix, o) {
		if b.Type == "feature" {
			features = append(features, b)
		} else {
			concepts = append(concepts, b)
		}
	}
	if len(features) == 0 && len(concepts) == 0 {
		return Discover, "Kein Konzept und kein Feature nennt die Erkundung."
	}
	if len(features) == 0 {
		return Define, fmt.Sprintf("%s nennt die Erkundung, aber noch kein Feature.", conceptNames(concepts))
	}
	phase, reason, by := "", "", ""
	for _, f := range features {
		p, why := ofFeature(ix, f)
		if phase == "" || rank(p) < rank(phase) {
			phase, reason, by = p, why, f.ID
		}
	}
	var ids []string
	for _, f := range features {
		ids = append(ids, f.ID)
	}
	return phase, fmt.Sprintf("Darauf beruht %s; %s: %s", strings.Join(ids, ", "), by, reason)
}

func conceptNames(cs []*objects.Object) string {
	var out []string
	for _, c := range cs {
		out = append(out, "Konzept "+c.Path)
	}
	return strings.Join(out, ", ")
}

// ofFeature wendet die Regeln aus ADR-0008 der Reihe nach an; die erste
// passende gilt.
func ofFeature(ix *objects.Index, o *objects.Object) (string, string) {
	criteria := []string{}
	if c, ok := o.Fields.(objects.CriteriaHolder); ok {
		criteria = c.CriterionIDs()
	}
	// 1. Ohne Akzeptanzkriterien ist das Problem nicht festgelegt.
	if len(criteria) == 0 {
		return Define, "Das Feature hat keine Akzeptanzkriterien."
	}
	intents := map[string]*objects.Object{} // nicht abgebrochene Intents zum Feature
	for _, r := range ix.Relations {
		if r.Kind != objects.Implements || r.To != o.Key() {
			continue
		}
		typ, id, _ := strings.Cut(r.From, ":")
		if i := ix.Get(typ, id); i != nil && i.Status != "cancelled" {
			intents[i.ID] = i
		}
	}
	adrs := decisions(ix, o)
	// 2. Weder Lösung entschieden noch Umsetzung begonnen.
	if len(intents) == 0 && len(adrs) == 0 {
		return Ideate, "Weder ein ADR noch ein Intent nennt das Feature."
	}
	var open, review []string
	for _, id := range sortedKeys(intents) {
		switch intents[id].Status {
		case "done":
		case "review":
			review = append(review, id)
		default: // planned, in_progress oder unbekannt: noch in Arbeit
			open = append(open, id+" ("+lenointent.StatusWord(intents[id].Status)+")")
		}
	}
	// 3. Umsetzung offen; auch: Lösung entschieden, aber noch kein Intent.
	if len(open) > 0 {
		return Prototype, fmt.Sprintf("Offener Intent: %s.", strings.Join(open, ", "))
	}
	if len(intents) == 0 {
		return Prototype, fmt.Sprintf("%s nennt das Feature, aber noch kein Intent setzt es um.", strings.Join(adrs, ", "))
	}
	// 4. Zu prüfen: Intent in Prüfung oder Kriterien ohne Task.
	if len(review) > 0 {
		return Test, fmt.Sprintf("Intent in Prüfung: %s.", strings.Join(review, ", "))
	}
	if missing := uncovered(ix, o, criteria); len(missing) > 0 {
		return Test, fmt.Sprintf("Kein Task deckt %s ab.", strings.Join(missing, ", "))
	}
	// 5. Nichts mehr offen.
	return Done, "Alle Intents sind erledigt, jedes Kriterium deckt ein Task ab."
}

// decisions liefert die ADRs, die das Feature nennen: per Link (references)
// oder mit der Kennung im Text (nicht in Backticks, Code-Blöcken oder
// Kommentaren).
func decisions(ix *objects.Index, o *objects.Object) []string {
	seen := map[string]bool{}
	for _, r := range ix.Relations {
		if r.Kind == objects.References && r.To == o.Key() && strings.HasPrefix(r.From, "adr:") {
			seen[strings.TrimPrefix(r.From, "adr:")] = true
		}
	}
	if lenointent.IsFeatureID(o.ID) {
		re := regexp.MustCompile(`\b` + regexp.QuoteMeta(o.ID) + `\b`)
		for _, a := range ix.OfType("adr") {
			if seen[a.ID] {
				continue
			}
			d := ix.Doc(a.Path)
			if d == nil {
				continue
			}
			var prose objects.Prose
			for i := d.Body - 1; i >= 0 && i < len(d.Lines); i++ {
				if prose.Skip(d.Lines[i]) {
					continue
				}
				if re.MatchString(codeRE.ReplaceAllString(d.Lines[i], "")) {
					seen[a.ID] = true
					break
				}
			}
		}
	}
	return sortedKeys(seen)
}

// uncovered liefert die Kriterien, die kein Task eines nicht abgebrochenen
// Intents über covers: abdeckt; abgebrochene Tasks zählen nicht.
func uncovered(ix *objects.Index, o *objects.Object, criteria []string) []string {
	covered := map[string]bool{}
	for _, r := range ix.Relations {
		if r.Kind != objects.Covers {
			continue
		}
		feat, crit, ok1 := strings.Cut(r.To, "#")
		from, task, ok2 := strings.Cut(r.From, "#")
		if !ok1 || !ok2 || feat != o.Key() {
			continue
		}
		typ, id, _ := strings.Cut(from, ":")
		i := ix.Get(typ, id)
		if i == nil || i.Status == "cancelled" {
			continue
		}
		if h, ok := i.Fields.(objects.TaskHolder); ok && h.TaskStatus(task) == "cancelled" {
			continue
		}
		covered[crit] = true
	}
	var out []string
	for _, c := range criteria {
		if !covered[c] {
			out = append(out, c)
		}
	}
	return out
}

func sortedKeys[T any](m map[string]T) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// JSON schreibt die Antwort im Vertrag leno.phase/1.
func (r Result) JSON(w io.Writer) error {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(r); err != nil {
		return err
	}
	_, err := w.Write(b.Bytes())
	return err
}

// Text schreibt je Vorhaben eine Zeile: Kennung, Phase, Titel und Grund.
func (r Result) Text(w io.Writer) {
	if r.Message != "" {
		fmt.Fprintln(w, textsafe.Clean(r.Message))
	}
	width := 0
	for _, it := range r.Items {
		if n := len([]rune(textsafe.Clean(it.ID))); n > width {
			width = n
		}
	}
	for _, it := range r.Items {
		fmt.Fprintf(w, "%-*s  %-9s  %s – %s\n", width, textsafe.Clean(it.ID), it.Phase, textsafe.Clean(it.Title), textsafe.Clean(it.Reason))
	}
}
