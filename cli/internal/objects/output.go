package objects

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/textsafe"
)

// encode schreibt v als JSON ohne HTML-Ersetzungen und ohne Zeilenende.
func encode(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}

// field ist ein Schlüssel/Wert-Paar in fester Reihenfolge.
type field struct {
	k string
	v any
}

func object(fields ...field) ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, f := range fields {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, _ := encode(f.k)
		vb, err := encode(f.v)
		if err != nil {
			return nil, err
		}
		b.Write(kb)
		b.WriteByte(':')
		b.Write(vb)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// MarshalJSON schreibt die gemeinsamen Felder, dann die Felder des Typs.
func (o *Object) MarshalJSON() ([]byte, error) {
	fs := []field{{"type", o.Type}, {"id", o.ID}, {"title", o.Title}, {"path", o.Path}, {"line", o.Line}}
	if o.Status != "" {
		fs = append(fs, field{"status", o.Status})
	}
	head, err := object(fs...)
	if err != nil || o.Fields == nil {
		return head, err
	}
	extra, err := encode(o.Fields)
	if err != nil {
		return nil, err
	}
	if len(extra) <= 2 || extra[0] != '{' {
		return head, nil
	}
	return append(append(head[:len(head)-1], ','), extra[1:]...), nil
}

// MarshalJSON schreibt eine Meldung; line ist null, wenn es keine Zeile gibt.
func (f Finding) MarshalJSON() ([]byte, error) {
	var line any
	if f.Line > 0 {
		line = f.Line
	}
	return object(field{"path", f.Path}, field{"line", line}, field{"kind", f.Kind}, field{"message", f.Message})
}

// Filter liefert einen Index nur mit Objekten eines Typs und deren Beziehungen.
func (ix *Index) Filter(typ string) *Index {
	out := *ix
	out.Objects = ix.OfType(typ)
	keep := map[string]bool{}
	for _, o := range out.Objects {
		keep[o.Key()] = true
	}
	out.Relations = nil
	for _, r := range ix.Relations {
		if keep[base(r.From)] {
			out.Relations = append(out.Relations, r)
		}
	}
	// Meldungen folgen der Zuordnung der Datei, nicht dem Objekt: Auch eine
	// Datei, die sich nicht auslesen ließ, behält ihre Meldungen. Meldungen,
	// die ein Adapter selbst gefunden hat (Discover), folgen seinem Typ.
	out.Findings = nil
	for _, f := range ix.Findings {
		if f.typ != "" {
			if f.typ == typ {
				out.Findings = append(out.Findings, f)
			}
			continue
		}
		for _, t := range ix.claimed[f.Path] {
			if t == typ {
				out.Findings = append(out.Findings, f)
				break
			}
		}
	}
	out.Types = []string{typ}
	return &out
}

func base(key string) string {
	if i := strings.IndexByte(key, '#'); i >= 0 {
		return key[:i]
	}
	return key
}

// JSON schreibt den Index im Vertrag leno.objects/2.
func (ix *Index) JSON(w io.Writer) error {
	counts := make([]field, 0, len(ix.Types)+1)
	for _, t := range ix.Types {
		counts = append(counts, field{t, len(ix.OfType(t))})
	}
	counts = append(counts, field{"findings", len(ix.Findings)})
	cb, err := object(counts...)
	if err != nil {
		return err
	}
	objs := ix.Objects
	if objs == nil {
		objs = []*Object{}
	}
	rels := ix.Relations
	if rels == nil {
		rels = []Relation{}
	}
	finds := ix.Findings
	if finds == nil {
		finds = []Finding{}
	}
	types := ix.Types
	if types == nil {
		types = []string{}
	}
	doc, err := object(
		field{"format", Format},
		field{"types", types},
		field{"counts", json.RawMessage(cb)},
		field{"objects", objs},
		field{"relations", rels},
		field{"findings", finds},
	)
	if err != nil {
		return err
	}
	var b bytes.Buffer
	if err := json.Indent(&b, doc, "", "  "); err != nil {
		return err
	}
	b.WriteByte('\n')
	_, err = w.Write(b.Bytes())
	return err
}

// Text schreibt eine lesbare Liste: je Typ die Objekte, dann die Meldungen.
func (ix *Index) Text(w io.Writer) {
	for i, t := range ix.Types {
		a, _ := Lookup(t)
		objs := ix.OfType(t)
		if i > 0 {
			fmt.Fprintln(w)
		}
		fmt.Fprintf(w, "%s (%d)\n", a.Label, len(objs))
		if len(objs) == 0 {
			fmt.Fprintln(w, "  keine")
		}
		for _, o := range objs {
			status := ""
			if o.Status != "" {
				status = "  [" + textsafe.Clean(o.Status) + "]"
			}
			fmt.Fprintf(w, "  %s  %s%s  %s\n", textsafe.Clean(o.ID), textsafe.Clean(o.Title), status, textsafe.Clean(o.Path))
		}
	}
	if len(ix.Findings) > 0 {
		fmt.Fprintf(w, "\nPrüfmeldungen (%d)\n", len(ix.Findings))
		for _, f := range ix.Findings {
			fmt.Fprintf(w, "  %s\n", f.String())
		}
	}
}

// String ist die Zeile für `leno validate`: Datei:Zeile: Meldung, ohne
// Steuerzeichen aus Repo-Dateien.
func (f Finding) String() string {
	if f.Line > 0 {
		return fmt.Sprintf("%s:%d: %s", textsafe.Clean(f.Path), f.Line, textsafe.Clean(f.Message))
	}
	return fmt.Sprintf("%s: %s", textsafe.Clean(f.Path), textsafe.Clean(f.Message))
}

// Clean ist textsafe.Clean für Pakete, die schon objects nutzen (lesbare
// Ausgabe von Text aus Repo-Dateien).
func Clean(s string) string { return textsafe.Clean(s) }
