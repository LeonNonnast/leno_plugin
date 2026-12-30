package objects

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
	"github.com/LeonNonnast/leno_plugin/cli/internal/yamlsubset"
)

// NewOptions sind die Angaben für `leno new`.
type NewOptions struct {
	Title string
	Slug  string
	ID    string
	Type  string // Art des Intents (feature, bugfix …)
	Dir   string // anderer Zielordner im Repo
	Set   map[string]string
	Today time.Time
}

var (
	tokenRE = regexp.MustCompile(`{{\s*([A-Za-z_][A-Za-z0-9_]*)\s*}}`)
	slugRE  = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	nameRE  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// lineBreaks sind alle Zeichen, an denen yamlsubset und Python (splitlines)
// eine Zeile trennen; Werte für den Kopf dürfen keines enthalten.
const lineBreaks = "\n\r\v\f\x1c\x1d\x1e\u0085\u2028\u2029"

var fold = strings.NewReplacer(
	"ä", "ae", "ö", "oe", "ü", "ue", "Ä", "ae", "Ö", "oe", "Ü", "ue", "ß", "ss",
	"á", "a", "à", "a", "â", "a", "é", "e", "è", "e", "ê", "e", "í", "i", "ì", "i", "î", "i",
	"ó", "o", "ò", "o", "ô", "o", "ú", "u", "ù", "u", "û", "u", "ç", "c", "ñ", "n",
)

// Slugify bildet einen Dateinamen aus einem Titel: klein, ASCII, Bindestriche.
func Slugify(title string) string {
	s := strings.ToLower(fold.Replace(title))
	var b strings.Builder
	dash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}

// New legt ein Objekt aus der Vorlage seines Typs an und liefert den Pfad
// relativ zum Repo. Eine vorhandene Datei wird nie überschrieben.
func New(ctx *Context, typ string, o NewOptions) (string, error) {
	a, ok := Lookup(typ)
	if !ok || a.New == nil {
		return "", fmt.Errorf("Für „%s“ gibt es keine Vorlage; keine Datei angelegt. Möglich: %s.", typ, strings.Join(Creatable(), ", "))
	}
	spec := a.New
	title := o.Title
	if title == "" && spec.NeedsTitle {
		return "", fmt.Errorf("Für „%s“ ist --title nötig.", typ)
	}
	if title == "" {
		title = filepath.Base(ctx.Root)
	}
	if strings.TrimSpace(title) == "" || strings.ContainsAny(title, lineBreaks) {
		return "", errors.New("--title muss eine nichtleere einzelne Zeile sein.")
	}
	slug := o.Slug
	if slug == "" {
		slug = Slugify(title)
	}
	if !slugRE.MatchString(slug) {
		return "", errors.New("--slug darf nur Kleinbuchstaben, Ziffern und Bindestriche enthalten.")
	}

	for _, k := range []string{spec.DirKey, spec.FileKey} {
		if prob := ctx.Config.PathProblems[k]; k != "" && prob != "" {
			return "", errors.New("leno.yaml: " + prob)
		}
	}
	dir := ""
	if spec.DirKey != "" {
		dir = ConfigPath(ctx.Config, spec.DirKey)
	} else {
		dir = path.Dir(ConfigPath(ctx.Config, spec.FileKey))
	}
	if o.Dir != "" && spec.DirKey != "" {
		// Ein Objekt mit eigenem Ablageordner wird dort erkannt und gezählt;
		// außerhalb fände leno es nicht, und Kennungen könnten doppelt vergeben werden.
		return "", fmt.Errorf("--dir gilt nur für concept und architecture; „%s“ liegt immer in %s (leno.yaml: %s).", typ, dir, spec.DirKey)
	}
	if o.Dir != "" {
		d, ok := cleanRel(filepath.ToSlash(o.Dir))
		if !ok {
			return "", errors.New("--dir muss ein Ordner im Repo sein (relativ, ohne ..).")
		}
		for _, seg := range strings.Split(d, "/") {
			if strings.HasPrefix(seg, ".") {
				return "", errors.New("--dir darf nicht in einen versteckten Ordner wie .git zeigen.")
			}
		}
		if !InsideRoot(ctx.Root, d) {
			return "", errors.New("--dir zeigt über einen Link aus dem Repo hinaus.")
		}
		if spec.CheckDir != nil {
			if err := spec.CheckDir(ctx.Root, d); err != nil {
				return "", err
			}
		}
		dir = d
	}
	if o.Type != "" && typ != "intent" {
		return "", fmt.Errorf("--type gilt nur für Intents, nicht für „%s“.", typ)
	}
	if o.Type != "" && !contains(intent.Types, o.Type) {
		return "", fmt.Errorf("--type „%s“ ist ungültig; erlaubt: %s.", o.Type, strings.Join(intent.Types, ", "))
	}
	for k, v := range o.Set {
		if strings.ContainsAny(v, lineBreaks) {
			return "", fmt.Errorf("--set %s: der Wert muss eine einzelne Zeile sein.", k)
		}
	}

	id := o.ID
	if spec.Prefix == "" && id != "" {
		return "", fmt.Errorf("--id gilt nicht für „%s“.", typ)
	}
	if spec.Prefix != "" {
		if id == "" {
			var err error = errors.New("")
			if spec.NextID != nil {
				// z. B. über alle Branches; ohne Git zählt nur der Ordner.
				id, err = spec.NextID(ctx.Root, ctx.Config)
			}
			if err != nil {
				if id, err = nextInDir(ctx.Root, dir, spec.Prefix); err != nil {
					return "", err
				}
			}
		}
		if !regexp.MustCompile(`^` + spec.Prefix + `-[0-9]{4,}$`).MatchString(id) {
			return "", fmt.Errorf("--id braucht die Form %s-0001.", spec.Prefix)
		}
		if taken := idTaken(ctx.Root, dir, spec.Prefix, id); taken != "" {
			return "", fmt.Errorf("Kennung %s gibt es schon: %s.", id, taken)
		}
	}

	var rel string
	switch {
	case spec.FileKey != "":
		rel = path.Join(dir, path.Base(ConfigPath(ctx.Config, spec.FileKey)))
	case spec.Prefix != "":
		rel = path.Join(dir, id+"-"+slug+".md")
	default:
		rel = path.Join(dir, slug+".md")
	}

	tpl, _, err := ctx.Template(typ)
	if err != nil {
		return "", err
	}
	values, err := templateValues(ctx, typ, o)
	if err != nil {
		return "", err
	}
	intentType := o.Type
	if intentType == "" {
		intentType = "feature"
	}
	titleYAML, err := yamlQuote(title)
	if err != nil {
		return "", err
	}
	for k, v := range map[string]string{"title": title, "title_yaml": titleYAML, "id": id, "slug": slug, "type": intentType} {
		values[k] = v // Identität kommt nur aus den Argumenten
	}
	var missing []string
	text := tokenRE.ReplaceAllStringFunc(tpl, func(m string) string {
		k := tokenRE.FindStringSubmatch(m)[1]
		v, ok := values[k]
		if !ok {
			missing = append(missing, k)
		}
		return v
	})
	if len(missing) > 0 {
		return "", fmt.Errorf("Werte für die Vorlage fehlen: %s; mit --set name=wert ergänzen.", strings.Join(missing, ", "))
	}
	if spec.Finish != nil {
		text = spec.Finish(text, id)
	}
	if spec.Check != nil {
		if err := spec.Check(text); err != nil {
			return "", err
		}
	}

	target := filepath.Join(ctx.Root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return "", err
	}
	f, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		return "", fmt.Errorf("%s gibt es schon; die vorhandene Datei bearbeiten.", rel)
	}
	if err != nil {
		return "", err
	}
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		os.Remove(target)
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(target)
		return "", err
	}
	return rel, nil
}

// templateValues: Standardwerte, dann files.values, files.<typ>.values, --set.
func templateValues(ctx *Context, typ string, o NewOptions) (map[string]string, error) {
	today := o.Today
	if today.IsZero() {
		today = time.Now()
	}
	// feature: leer, solange ein Intent kein Feature nennt (--set feature=…).
	values := map[string]string{"project": filepath.Base(ctx.Root), "date": today.Format("2006-01-02"), "feature": ""}
	files, err := ctx.Files()
	if err != nil {
		return nil, err
	}
	if files != nil {
		for _, k := range files.Keys() {
			if _, ok := Lookup(k); !ok && k != "values" {
				return nil, fmt.Errorf("leno.yaml: unbekannter Typ files.%s.", k)
			}
		}
		add := func(v any, label string) error {
			if v == nil {
				return nil
			}
			m, ok := v.(*yamlsubset.Map)
			if !ok {
				return fmt.Errorf("leno.yaml: %s muss aus Schlüssel/Wert-Paaren bestehen.", label)
			}
			for _, k := range m.Keys() {
				s, ok := m.Get(k).(string)
				if !ok {
					return fmt.Errorf("leno.yaml: %s.%s muss ein einfacher Wert sein.", label, k)
				}
				values[k] = s
			}
			return nil
		}
		if err := add(files.Get("values"), "files.values"); err != nil {
			return nil, err
		}
		if spec, ok := files.Get(typ).(*yamlsubset.Map); ok {
			for _, k := range spec.Keys() {
				if k != "template" && k != "values" {
					return nil, fmt.Errorf("leno.yaml: files.%s erlaubt nur template und values.", typ)
				}
			}
			if err := add(spec.Get("values"), "files."+typ+".values"); err != nil {
				return nil, err
			}
		}
	}
	for k, v := range o.Set {
		if !nameRE.MatchString(k) {
			return nil, errors.New("--set erwartet name=wert.")
		}
		values[k] = v
	}
	return values, nil
}

// nextInDir liefert die nächste freie Kennung <prefix>-0001 aus den Dateien eines Ordners.
func nextInDir(root, dir, prefix string) (string, error) {
	entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	re := regexp.MustCompile(`^` + prefix + `-([0-9]+)`)
	max := 0
	for _, e := range entries {
		if m := re.FindStringSubmatch(e.Name()); m != nil {
			if n, err := strconv.Atoi(m[1]); err == nil && n > max {
				max = n
			}
		}
	}
	return fmt.Sprintf("%s-%04d", prefix, max+1), nil
}

// idTaken liefert eine Datei im Ordner, die dieselbe Nummer trägt
// (ADR-00001 und ADR-0001 sind dieselbe Kennung).
func idTaken(root, dir, prefix, id string) string {
	want, err := strconv.Atoi(strings.TrimPrefix(id, prefix+"-"))
	if err != nil {
		return ""
	}
	re := regexp.MustCompile(`^` + prefix + `-([0-9]+)(?:-|\.md$)`)
	entries, _ := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
	for _, e := range entries {
		if m := re.FindStringSubmatch(e.Name()); m != nil {
			if n, err := strconv.Atoi(m[1]); err == nil && n == want {
				return path.Join(dir, e.Name())
			}
		}
	}
	return ""
}

// yamlQuote setzt den Titel für den YAML-Kopf in Anführungszeichen (QuoteYAML).
func yamlQuote(title string) (string, error) {
	if c, ok := QuoteYAML(title); ok {
		return c, nil
	}
	return "", errors.New(`--title lässt sich so nicht im Kopf speichern: ' zusammen mit " oder \ geht nicht; eines davon weglassen.`)
}

// QuoteYAML setzt einen einzeiligen Wert für einen YAML-Kopf in
// Anführungszeichen, und zwar so, dass er gültiges YAML ist und yamlsubset
// (wie leno_common.py) ihn unverändert zurückliest. Die Teilmenge kennt keine
// Escapes; deshalb wird die passende Art der Anführungszeichen gewählt statt
// maskiert. ok ist false, wenn das nicht geht (' zusammen mit " oder \).
func QuoteYAML(v string) (string, bool) {
	for _, q := range []string{`'`, `"`} {
		if strings.Contains(v, q) || (q == `"` && strings.Contains(v, `\`)) {
			continue
		}
		c := q + v + q
		data, err := yamlsubset.Parse("v: " + c + "\n")
		if err != nil {
			continue
		}
		if m, ok := data.(*yamlsubset.Map); ok && m.Get("v") == v {
			return c, true
		}
	}
	return "", false
}

// InsideRoot meldet, ob der Ordner dir (relativ) auch nach dem Auflösen von
// Links unter root liegt. Geprüft wird der tiefste vorhandene Teil.
func InsideRoot(root, dir string) bool {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return false
	}
	p := filepath.Join(root, filepath.FromSlash(dir))
	for {
		if _, err := os.Lstat(p); err == nil {
			break
		}
		parent := filepath.Dir(p)
		if parent == p {
			return false
		}
		p = parent
	}
	real, err := filepath.EvalSymlinks(p)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(realRoot, real)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
