package objects

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/LeonNonnast/my-plugins/cli/internal/yamlsubset"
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
	if strings.TrimSpace(title) == "" || strings.ContainsAny(title, "\r\n") {
		return "", errors.New("--title muss eine nichtleere einzelne Zeile sein.")
	}
	slug := o.Slug
	if slug == "" {
		slug = Slugify(title)
	}
	if !slugRE.MatchString(slug) {
		return "", errors.New("--slug darf nur Kleinbuchstaben, Ziffern und Bindestriche enthalten.")
	}

	dir := ""
	if spec.DirKey != "" {
		dir = ConfigPath(ctx.Config, spec.DirKey)
	} else {
		dir = path.Dir(ConfigPath(ctx.Config, spec.FileKey))
	}
	if o.Dir != "" {
		d, ok := cleanRel(filepath.ToSlash(o.Dir))
		if !ok {
			return "", errors.New("--dir muss ein Ordner im Repo sein (relativ, ohne ..).")
		}
		dir = d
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
		if taken := idTaken(ctx.Root, dir, id); taken != "" {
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
	tb, _ := json.Marshal(title)
	for k, v := range map[string]string{"title": title, "title_yaml": string(tb), "id": id, "slug": slug, "type": intentType} {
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
	values := map[string]string{"project": filepath.Base(ctx.Root), "date": today.Format("2006-01-02")}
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

// idTaken liefert eine Datei im Ordner, die die Kennung schon trägt.
func idTaken(root, dir, id string) string {
	entries, _ := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
	for _, e := range entries {
		if e.Name() == id+".md" || strings.HasPrefix(e.Name(), id+"-") {
			return path.Join(dir, e.Name())
		}
	}
	return ""
}
