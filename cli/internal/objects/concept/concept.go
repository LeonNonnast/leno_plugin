// Package concept ist der Objekttyp Konzept (`concept`). Bisher nur
// Erzeugen; Erkennen und Auslesen folgen mit I-0005 (Feature overview-start).
// Bis dahin fehlt der Typ in der Ausgabe.
package concept

import (
	_ "embed"

	"github.com/LeonNonnast/my-plugins/cli/internal/objects"
)

//go:embed template.md
var template string

func init() {
	objects.Register(&objects.Adapter{
		Type:  "concept",
		Label: "Vorhaben", // Anzeigename, siehe Feature overview-start
		New:   &objects.NewSpec{Template: template, FileKey: "concept"},
	})
}
