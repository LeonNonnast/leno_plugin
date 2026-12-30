package office

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/LeonNonnast/leno_plugin/cli/internal/textsafe"
)

// Counts sind die Zähler, die jede Antwort an eine Sitzung trägt.
type Counts struct {
	Inbox   *int `json:"inbox,omitempty"`
	Answers *int `json:"answers,omitempty"`
	Tasks   *int `json:"tasks,omitempty"` // offene zugeteilte Aufgaben
}

func (c Counts) counts() Counts { return c }

type counted interface{ counts() Counts }

// Project ist ein Projekt im Büro.
type Project struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Color  string `json:"color,omitempty"`
	Status string `json:"status,omitempty"`
	// Sessions ist je nach Weg die Anzahl (/projects) oder die Liste (who).
	Sessions any  `json:"sessions,omitempty"`
	Own      bool `json:"own,omitempty"` // das Projekt der eigenen Sitzung
}

// SessionRequest ist der Körper von POST /sessions.
type SessionRequest struct {
	Agent        string      `json:"agent"`
	Environment  string      `json:"environment"`
	ExternalID   string      `json:"externalId"`
	ProjectID    string      `json:"projectId,omitempty"`
	NewProject   *NewProject `json:"newProject,omitempty"`
	AllowSimilar bool        `json:"allowSimilar,omitempty"`
	RepoKey      string      `json:"repoKey,omitempty"`
	RepoName     string      `json:"repoName,omitempty"`
}

// NewProject ist der Wunsch nach einem neuen Projekt.
type NewProject struct {
	Name string `json:"name"`
}

// SessionResponse ist die Antwort auf POST /sessions und GET /me.
type SessionResponse struct {
	SessionID    string  `json:"sessionId"`
	SessionToken string  `json:"sessionToken,omitempty"`
	Name         string  `json:"name"`
	Status       string  `json:"status"`
	Project      Project `json:"project"`
	Counts
}

// APIError ist ein Fehler, den das Büro selbst meldet.
type APIError struct {
	Status      int
	Code        string
	Message     string
	Suggestions []string
}

func (e *APIError) Error() string {
	msg := e.Message
	if msg == "" {
		msg = e.Code
	}
	if msg == "" {
		msg = http.StatusText(e.Status)
	}
	return fmt.Sprintf("das Büro lehnt ab (%d): %s", e.Status, msg)
}

// ErrUnreachable nennt bewusst weder Adresse noch Ursache.
var ErrUnreachable = errors.New("das Büro ist nicht erreichbar")

func isStatus(err error, status int) bool {
	var a *APIError
	return errors.As(err, &a) && a.Status == status
}

func isCode(err error, code string) bool {
	var a *APIError
	return errors.As(err, &a) && a.Code == code
}

const maxBody = 4 << 20

// httpClient folgt keiner Weiterleitung: Sonst gingen Schlüssel oder
// Sitzungs-Token an eine andere Adresse.
var httpClient = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// request führt einen Aufruf aus; out darf nil sein.
func (c Config) request(ctx context.Context, method, path, token string, body, out any) error {
	var r io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.Base+path, r)
	if err != nil {
		return ErrUnreachable
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Key != "" {
		req.Header.Set("Authorization", "Bearer "+c.Key)
	}
	if token != "" {
		req.Header.Set("Office-Session", token)
	}
	res, err := httpClient.Do(req)
	if err != nil {
		return ErrUnreachable
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxBody))
	if err != nil {
		return ErrUnreachable
	}
	if res.StatusCode >= 300 && res.StatusCode < 400 || res.StatusCode >= 500 {
		return ErrUnreachable
	}
	if res.StatusCode >= 400 {
		return c.apiError(res.StatusCode, raw, token)
	}
	if out == nil || len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	if json.Unmarshal(raw, out) != nil {
		return ErrUnreachable
	}
	return nil
}

func (c Config) apiError(status int, raw []byte, token string) *APIError {
	var body struct {
		Error struct {
			Code        string `json:"code"`
			Message     string `json:"message"`
			Suggestions []any  `json:"suggestions"`
		} `json:"error"`
		Suggestions []any `json:"suggestions"`
	}
	_ = json.Unmarshal(raw, &body)
	e := &APIError{Status: status, Code: c.clean(body.Error.Code, token), Message: c.clean(body.Error.Message, token)}
	for _, s := range append(body.Error.Suggestions, body.Suggestions...) {
		switch v := s.(type) {
		case string:
			e.Suggestions = append(e.Suggestions, c.clean(v, token))
		case map[string]any:
			if name, ok := v["name"].(string); ok {
				e.Suggestions = append(e.Suggestions, c.clean(name, token))
			}
		}
	}
	return e
}

// clean macht Text vom Server unschädlich und streicht Geheimnisse.
func (c Config) clean(s, token string) string {
	for _, secret := range []string{c.Key, token} {
		if secret != "" {
			s = strings.ReplaceAll(s, secret, "***")
		}
	}
	s = textsafe.Clean(s)
	if r := []rune(s); len(r) > 500 {
		s = string(r[:500]) + "…"
	}
	return s
}
