package office

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Rückfragen in A2UI v1.0: nur die Bausteine, die der Schreibtisch zeigt.
const (
	QuestionFormat = "a2ui/1.0"
	basicCatalog   = "https://a2ui.org/specification/v1_0/catalogs/basic/catalog.json"
	maxDocument    = 32 << 10
	maxTitle       = 200
	// officeCatalog bringt Kontext zum Entscheiden mit (Summary, OptionCards …).
	// Felder und Grenzen prüft das Büro und nennt den Grund.
	officeCatalog = "https://office.nonnast.dev/a2ui/catalogs/office/v1/catalog.json"
)

var officeComponents = map[string]bool{
	"Summary": true, "OptionCards": true, "Comparison": true, "Checklist": true, "Code": true, "Links": true,
}

// Ein Brief zeigt nur an.
var inputComponents = map[string]bool{
	"ChoicePicker": true, "CheckBox": true, "TextField": true, "Slider": true, "DateTimeInput": true,
	"Button": true, "OptionCards": true,
}

var allowedComponents = map[string]bool{
	"Text": true, "Column": true, "Row": true, "List": true, "Card": true, "Divider": true, "Tabs": true,
	"ChoicePicker": true, "CheckBox": true, "TextField": true, "Slider": true, "DateTimeInput": true, "Button": true,
}

var allowedCalls = map[string]bool{
	"required": true, "length": true, "numeric": true, "email": true, "and": true, "or": true, "not": true,
	"formatString": true,
}

// Question ist eine Rückfrage für POST /me/questions.
type Question struct {
	Format   string          `json:"format"`
	Title    string          `json:"title"`
	Document json.RawMessage `json:"document"`
	// Link ist ein freiwilliger Verweis, etwa zu einem Fragebogen bei ask.nonnast.dev.
	Link string `json:"link,omitempty"`
}

type obj = map[string]any

func title(question string) (short string, cut bool) {
	r := []rune(strings.Join(strings.Fields(question), " "))
	if len(r) <= maxTitle {
		return string(r), false
	}
	return string(r[:maxTitle-1]) + "…", true
}

// NewQuestion baut aus Fragetext und Möglichkeiten eine Fläche: ohne
// Möglichkeiten ein Textfeld, sonst eine Auswahl.
func NewQuestion(text string, options []string, multi bool) (Question, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return Question{}, errors.New("die Frage ist leer")
	}
	if multi && len(options) == 0 {
		return Question{}, errors.New("--multi braucht --option")
	}
	short, cut := title(text)
	children := []string{}
	components := []obj{}
	if cut {
		children = append(children, "question")
		components = append(components, obj{"id": "question", "component": "Text", "text": text})
	}
	var input obj
	data := obj{}
	if len(options) == 0 {
		input = obj{"id": "text", "component": "TextField", "label": "Antwort", "variant": "longText", "value": obj{"@path": "/text"}}
		data["text"] = ""
	} else {
		seen := map[string]bool{}
		list := []obj{}
		for _, o := range options {
			o = strings.TrimSpace(o)
			if o == "" || seen[o] {
				return Question{}, errors.New("Möglichkeiten dürfen weder leer noch doppelt sein")
			}
			seen[o] = true
			list = append(list, obj{"label": o, "value": o})
		}
		variant := "mutuallyExclusive"
		if multi {
			variant = "multipleSelection"
		}
		input = obj{"id": "pick", "component": "ChoicePicker", "label": "Auswahl", "variant": variant, "options": list, "value": obj{"@path": "/pick"}}
		data["pick"] = []string{}
	}
	children = append(children, input["id"].(string), "send")
	components = append([]obj{{"id": "root", "component": "Column", "children": children}}, components...)
	components = append(components, input,
		obj{"id": "send", "component": "Button", "child": "sendText", "action": obj{"event": obj{"name": "submit"}}},
		obj{"id": "sendText", "component": "Text", "text": "Antworten"})
	doc, err := json.Marshal(obj{"version": "1.0", "createSurface": obj{
		"surfaceId": "q", "catalogId": basicCatalog, "components": components, "dataModel": data}})
	if err != nil {
		return Question{}, err
	}
	return document(short, doc)
}

// FormQuestion übernimmt eine selbst geschriebene Fläche (--form).
func FormQuestion(text string, raw []byte) (Question, error) {
	short, _ := title(text)
	if short == "" {
		return Question{}, errors.New("die Frage ist leer")
	}
	if err := checkDocument(raw); err != nil {
		return Question{}, fmt.Errorf("Fläche ungültig: %w", err)
	}
	return document(short, raw)
}

func usesOfficeCatalog(raw []byte) bool {
	var doc struct {
		CreateSurface struct {
			CatalogID string `json:"catalogId"`
		} `json:"createSurface"`
	}
	return json.Unmarshal(raw, &doc) == nil && doc.CreateSurface.CatalogID == officeCatalog
}

func document(short string, raw []byte) (Question, error) {
	var b bytes.Buffer
	if err := json.Compact(&b, raw); err != nil {
		return Question{}, fmt.Errorf("kein gültiges JSON: %w", err)
	}
	if b.Len() > maxDocument {
		return Question{}, fmt.Errorf("die Fläche ist größer als %d KiB", maxDocument>>10)
	}
	return Question{Format: QuestionFormat, Title: short, Document: b.Bytes()}, nil
}

// LetterDocument prüft die Fläche zu einem Brief (inbox send human --form):
// Büro-Katalog ohne Eingaben und Knöpfe.
func LetterDocument(raw []byte) (json.RawMessage, error) {
	err := checkSurface(raw, true)
	if err == nil {
		var q Question
		if q, err = document("", raw); err == nil {
			return q.Document, nil
		}
	}
	return nil, fmt.Errorf("Fläche ungültig: %w", err)
}

// checkDocument lehnt ab, was die Website nicht zeigt.
func checkDocument(raw []byte) error { return checkSurface(raw, false) }

func checkSurface(raw []byte, letter bool) error {
	var doc struct {
		Version       string `json:"version"`
		CreateSurface *struct {
			SurfaceID  string `json:"surfaceId"`
			CatalogID  string `json:"catalogId"`
			Components []obj  `json:"components"`
		} `json:"createSurface"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("kein gültiges JSON: %w", err)
	}
	s := doc.CreateSurface
	if doc.Version != "1.0" || s == nil || s.SurfaceID == "" || s.CatalogID != basicCatalog && s.CatalogID != officeCatalog {
		return fmt.Errorf("erwartet version \"1.0\" und createSurface mit surfaceId und catalogId %s oder %s", basicCatalog, officeCatalog)
	}
	if letter && s.CatalogID != officeCatalog {
		return fmt.Errorf("ein Brief braucht catalogId %s", officeCatalog)
	}
	ids := map[string]bool{}
	buttons := 0
	for _, c := range s.Components {
		id, _ := c["id"].(string)
		kind, _ := c["component"].(string)
		if id == "" || ids[id] {
			return fmt.Errorf("Kennung eines Bausteins fehlt oder ist doppelt (%q)", id)
		}
		ids[id] = true
		if letter && inputComponents[kind] {
			return fmt.Errorf("Baustein %q: ein Brief zeigt nur an; Entscheidungen mit leno office ask", id)
		}
		if !allowedComponents[kind] && !(officeComponents[kind] && s.CatalogID == officeCatalog) {
			return fmt.Errorf("Baustein %q: %q ist nicht erlaubt", id, kind)
		}
		if kind == "TextField" && c["variant"] == "obscured" {
			return fmt.Errorf("Baustein %q: verdeckte Eingaben sind nicht erlaubt", id)
		}
		if kind == "Button" {
			action, _ := c["action"].(obj)
			event, _ := action["event"].(obj)
			if name, _ := event["name"].(string); name == "" {
				return fmt.Errorf("Baustein %q: ein Knopf braucht action.event.name", id)
			}
			buttons++
		}
		if err := checkCalls(c); err != nil {
			return fmt.Errorf("Baustein %q: %w", id, err)
		}
	}
	if letter {
		if !ids["root"] {
			return errors.New("es braucht den Baustein \"root\"")
		}
		return nil
	}
	if !ids["root"] || buttons == 0 {
		return errors.New("es braucht den Baustein \"root\" und einen Button zum Absenden")
	}
	return nil
}

func checkCalls(v any) error {
	switch x := v.(type) {
	case obj:
		for _, key := range []string{"call", "@call"} {
			if name, ok := x[key].(string); ok && !allowedCalls[name] {
				return fmt.Errorf("Funktion %q ist nicht erlaubt", name)
			}
		}
		if _, ok := x["functionCall"]; ok {
			return errors.New("Knöpfe lösen nur action.event aus")
		}
		for _, child := range x {
			if err := checkCalls(child); err != nil {
				return err
			}
		}
	case []any:
		for _, child := range x {
			if err := checkCalls(child); err != nil {
				return err
			}
		}
	}
	return nil
}
