// Package objects erkennt, liest und prüft die Objekte eines Repos
// (Feature object-model). Jeder Objekttyp ist ein Adapter in einem eigenen
// Unterordner (objects/<typ>/) und trägt sich mit Register ein; welche
// Adapter gebaut werden, steht in objects/all.
//
// Ein Scan baut daraus den Index mit Beziehungen. Die Ausgabe folgt dem
// Vertrag leno.objects/2 (smr/contract/README.md) und ist deterministisch:
// gleiche Dateien ergeben Zeichen für Zeichen dieselbe Ausgabe.
package objects

import (
	"fmt"
	"sort"
	"sync"

	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
)

// Format ist die Kennung des Vertrags.
const Format = "leno.objects/2"

// Kinds der Prüfmeldungen.
const (
	Error = "error" // Angabe nicht eindeutig auslesbar oder widersprüchlich
	Hint  = "hint"  // auslesbar, aber unvollständig oder außerhalb des Schemas
)

// Finding ist eine Prüfmeldung. Line ist 0, wenn es keine Zeile gibt.
type Finding struct {
	Path    string
	Line    int
	Kind    string
	Message string
	// typ ist der Typ, dessen Adapter die Meldung selbst gefunden hat
	// (Discover); leer, wenn sie der Datei folgt. Steht nicht im JSON.
	typ string
}

// Object ist ein ausgelesenes Objekt. Fields hält die Angaben des Typs; es
// wird als JSON-Objekt hinter die gemeinsamen Felder geschrieben.
type Object struct {
	Type   string
	ID     string
	Title  string
	Path   string
	Line   int
	Status string // leer, wenn der Typ keinen Status kennt
	Fields any    // Struktur des Adapters (JSON-Objekt) oder nil
}

// Key ist die eindeutige Adresse eines Objekts: <typ>:<id>.
func (o *Object) Key() string { return o.Type + ":" + o.ID }

// Relation ist eine Beziehung zwischen zwei Objekten oder ihren Teilen
// (<typ>:<id>, Teil hinter „#“, z. B. intent:I-0004#T1 → feature:x#AC-01).
type Relation struct {
	Kind string `json:"kind"`
	From string `json:"from"`
	To   string `json:"to"`
}

// Relation-Arten.
const (
	Implements = "implements" // Intent setzt ein Feature um (feature: im Intent)
	Covers     = "covers"     // Task deckt ein Akzeptanzkriterium ab (covers: im Task)
	References = "references" // Link in einer Datei auf ein anderes Objekt
	Uses       = "uses"       // Komponente nutzt eine andere (Manifest oder uses: im Konzept)
)

// File ist eine Datei, die ein Adapter auslesen soll.
type File struct {
	Path string // relativ zum Repo, mit „/“
	Text string // ohne BOM, Zeilenenden als \n
}

// NewSpec beschreibt das Erzeugen (`leno new <typ>`).
type NewSpec struct {
	// Template ist die eingebettete Vorlage; {{name}} wird ersetzt.
	Template string
	// DirKey ist der Pfadschlüssel in leno.yaml (features_dir …); bei
	// FileKey ist es eine einzelne Datei (concept).
	DirKey  string
	FileKey string
	// Prefix der ID (ADR, I, F); leer: keine ID.
	Prefix string
	// NeedsTitle: --title ist Pflicht.
	NeedsTitle bool
	// NextID liefert die nächste freie ID; nil: aus den Dateien des Ordners.
	NextID func(root string, cfg *intent.Config) (string, error)
	// Finish (optional) ergänzt den erzeugten Text, z. B. die Kennung im
	// Kopf, wenn eine eigene Vorlage keinen hat.
	Finish func(text, id string) string
	// Check prüft den erzeugten Text; ein Fehler bricht ohne Datei ab.
	Check func(text string) error
	// CheckDir (optional) prüft den Ordner aus --dir (relativ zum Repo);
	// ein Fehler bricht ohne Datei ab.
	CheckDir func(root, dir string) error
}

// Adapter ist ein Objekttyp. Nicht gesetzte Funktionen kann der Typ nicht:
// Ohne Read erscheint er nicht in der Ausgabe, ohne New gibt es kein
// `leno new <typ>`.
type Adapter struct {
	Type  string // englisch, klein (feature)
	Label string // Überschrift der lesbaren Liste (Features)
	// Configured: Die Datei liegt dort, wo leno.yaml diesen Typ ablegt.
	Configured func(cfg *intent.Config, path string) bool
	// Convention: Die Datei folgt der Ablage-Konvention dieses Typs.
	Convention func(path string) bool
	// ConfigKeys: Schlüssel in leno.yaml, die auf Ordner oder Dateien dieses
	// Typs zeigen; fehlt das Ziel, gibt es eine Meldung.
	ConfigKeys []string
	// Read liest eine Datei dieses Typs.
	Read func(ctx *Context, f File) (*Object, []Finding)
	// Unreadable (optional) liefert einen Eintrag für eine Datei dieses
	// Typs, die nicht lesbar ist (erkannt nur über leno.yaml oder die
	// Konvention, weil der Kopf fehlt). Ohne Unreadable entfällt das Objekt;
	// die Meldung „Datei nicht lesbar.“ gibt es in beiden Fällen.
	Unreadable func(ctx *Context, path string) *Object
	// Discover findet Objekte, die keine einzelne Markdown-Datei sind (z. B.
	// Ordner mit Manifest), samt ihren Beziehungen. Läuft nach dem Lesen der
	// Dateien und vor Link; die Objekte zählen nicht für Links auf Dateien.
	Discover func(ctx *Context) ([]*Object, []Relation, []Finding)
	// Link prüft und verknüpft, wenn alle Objekte gelesen sind.
	Link func(ix *Index) ([]Relation, []Finding)
	// Derive ergänzt Angaben, die erst feststehen, wenn alle Bezüge
	// geknüpft sind (z. B. der Fortschritt eines Features).
	Derive func(ix *Index)
	// New beschreibt das Erzeugen.
	New *NewSpec
}

// Reads meldet, ob der Typ Objekte ausliest (aus Dateien oder selbst gefunden).
func (a *Adapter) Reads() bool { return a.Read != nil || a.Discover != nil }

var (
	mu       sync.Mutex
	adapters = map[string]*Adapter{}
)

// Register trägt einen Adapter ein (aus init() des Adapter-Pakets).
func Register(a *Adapter) {
	mu.Lock()
	defer mu.Unlock()
	if a.Type == "" {
		panic("objects: Adapter ohne Typ")
	}
	if _, dup := adapters[a.Type]; dup {
		panic(fmt.Sprintf("objects: Typ %q doppelt eingetragen", a.Type))
	}
	adapters[a.Type] = a
}

// Lookup liefert den Adapter eines Typs.
func Lookup(t string) (*Adapter, bool) {
	mu.Lock()
	defer mu.Unlock()
	a, ok := adapters[t]
	return a, ok
}

// Adapters liefert alle Adapter, nach Typ sortiert.
func Adapters() []*Adapter {
	mu.Lock()
	defer mu.Unlock()
	out := make([]*Adapter, 0, len(adapters))
	for _, a := range adapters {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Type < out[j].Type })
	return out
}

// Readable liefert die Adapter, die Objekte auslesen (erscheinen in der Ausgabe).
func Readable() []*Adapter {
	var out []*Adapter
	for _, a := range Adapters() {
		if a.Reads() {
			out = append(out, a)
		}
	}
	return out
}

// Creatable liefert die Typen, für die es `leno new` gibt.
func Creatable() []string {
	var out []string
	for _, a := range Adapters() {
		if a.New != nil {
			out = append(out, a.Type)
		}
	}
	return out
}

// CriteriaHolder liefert die Kennungen der Akzeptanzkriterien eines Objekts
// (Fields eines Features); so verknüpfen andere Typen ohne Abhängigkeit.
type CriteriaHolder interface {
	CriterionIDs() []string
}

// TaskHolder liefert den Status eines Tasks (Fields eines Intents); so
// wertet ein anderer Typ Tasks aus, ohne vom Intent-Paket abzuhängen.
type TaskHolder interface {
	TaskStatus(id string) string
}
