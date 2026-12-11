package ask

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Answers prüft die Antworten aus dem Browser gegen den Fragebogen und
// liefert das Ergebnis (leno.ask.answers/1, status submitted) eingerückt,
// mit den Antworten in der Reihenfolge des Fragebogens. Den Titel nimmt es
// aus dem Fragebogen, nicht aus der Anfrage.
func (f *Form) Answers(body []byte) ([]byte, error) {
	v, err := decode(body)
	if err != nil {
		return nil, fmt.Errorf("kein gültiges JSON: %v", err)
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("Antworten müssen ein JSON-Objekt sein")
	}
	if s, _ := m["schema"].(string); s != AnswersSchema {
		return nil, fmt.Errorf("schema muss %q sein", AnswersSchema)
	}
	if s, _ := m["status"].(string); s != StatusSubmitted {
		return nil, fmt.Errorf("status muss %q sein", StatusSubmitted)
	}
	var top struct {
		Answers map[string]json.RawMessage `json:"answers"`
	}
	if err := json.Unmarshal(body, &top); err != nil || top.Answers == nil {
		return nil, fmt.Errorf("answers fehlt oder ist kein Objekt")
	}
	for id, raw := range top.Answers {
		q := f.question(id)
		if q == nil {
			return nil, fmt.Errorf("answers.%s: unbekannte Frage", id)
		}
		if err := q.checkAnswer(raw); err != nil {
			return nil, fmt.Errorf("answers.%s: %v", id, err)
		}
	}

	var b bytes.Buffer
	b.WriteString(`{"schema":`)
	writeJSON(&b, AnswersSchema)
	b.WriteString(`,"title":`)
	writeJSON(&b, f.Title)
	b.WriteString(`,"status":`)
	writeJSON(&b, StatusSubmitted)
	b.WriteString(`,"answers":{`)
	first := true
	for _, q := range f.Questions {
		raw, ok := top.Answers[q.ID]
		if !ok {
			continue
		}
		if !first {
			b.WriteByte(',')
		}
		first = false
		writeJSON(&b, q.ID)
		b.WriteByte(':')
		b.Write(raw)
	}
	b.WriteString("}}")
	var out bytes.Buffer
	if err := json.Indent(&out, b.Bytes(), "", "  "); err != nil {
		return nil, err
	}
	out.WriteByte('\n')
	return out.Bytes(), nil
}

// Closed liefert das Ergebnis ohne Antworten für cancelled und timeout.
func (f *Form) Closed(status string) []byte {
	out, _ := json.MarshalIndent(struct {
		Schema string `json:"schema"`
		Title  string `json:"title"`
		Status string `json:"status"`
	}{AnswersSchema, f.Title, status}, "", "  ")
	return append(out, '\n')
}

func writeJSON(b *bytes.Buffer, v any) {
	enc := json.NewEncoder(b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
	b.Truncate(b.Len() - 1) // Zeilenende von Encode
}

// checkAnswer prüft eine Antwort nach ihrer Art (ADR-0009, „Antwort“).
func (q *Question) checkAnswer(raw json.RawMessage) error {
	v, err := decode(raw)
	if err != nil {
		return err
	}
	m, ok := v.(map[string]any)
	if !ok {
		return fmt.Errorf("muss ein Objekt sein")
	}
	if n, ok := m["note"]; ok && n != nil {
		if _, ok := n.(string); !ok {
			return fmt.Errorf("note muss Text sein")
		}
	}
	if o, ok := m["other"]; ok && o != nil {
		if _, ok := o.(string); !ok {
			return fmt.Errorf("other muss Text sein")
		}
		if !q.AllowOther {
			return fmt.Errorf("other gibt es nur bei allow_other")
		}
	}
	val, present := m["value"]
	if !present {
		return fmt.Errorf("value fehlt")
	}
	if val == nil {
		return nil
	}
	switch q.Kind {
	case "single":
		s, ok := val.(string)
		if !ok || !q.hasOption(s) {
			return fmt.Errorf("value ist keine Antwort dieser Frage")
		}
	case "multi":
		l, ok := val.([]any)
		if !ok {
			return fmt.Errorf("value muss eine Liste sein")
		}
		for _, x := range l {
			s, ok := x.(string)
			if !ok || !q.hasOption(s) {
				return fmt.Errorf("value enthält eine unbekannte Antwort")
			}
		}
	case "line", "text":
		if _, ok := val.(string); !ok {
			return fmt.Errorf("value muss Text sein")
		}
	case "confirm":
		if _, ok := val.(bool); !ok {
			return fmt.Errorf("value muss true oder false sein")
		}
	case "scale":
		n, ok := integer(val)
		if !ok || n < q.Min || n > q.Max {
			return fmt.Errorf("value muss eine ganze Zahl von %d bis %d sein", q.Min, q.Max)
		}
	}
	return nil
}

func (q *Question) hasOption(s string) bool {
	for _, o := range q.Options {
		if o == s {
			return true
		}
	}
	return false
}
