// Package officetest ist ein nachgebautes Büro nach der Schnittstelle v1 des
// Servers, nur für Tests. Mit Old verhält es sich wie ein älteres
// Büro ohne /me/peers, /me/messages und /me/rules.
package officetest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Key ist der Büro-Schlüssel des Fake.
const Key = "office-key-for-tests"

// Request ist ein empfangener Aufruf.
type Request struct {
	Method, Path, Query, Body, Session string
}

// Session ist eine angemeldete Sitzung.
type Session struct {
	ID, ExternalID, Token, ProjectID, Agent, Environment, Name string
	Kinds                                                      []string
	WaitingFor                                                 string            // zuletzt gemeldeter Grund des Wartens
	Helpers                                                    map[string]string // Kennung → Art
	Messages                                                   []map[string]any
	Tasks                                                      []*Task
}

// Task ist eine zugeteilte Aufgabe.
type Task struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Text   string `json:"text"`
	Status string `json:"status"`
}

// Project ist ein Projekt.
type Project struct{ ID, Name, Status string }

// Question ist eine Rückfrage.
type Question struct {
	ID, SessionID, Format, Title, Status string
	Document                             map[string]any
	Result                               map[string]any
	fetched                              bool
}

// Server ist das Büro.
type Server struct {
	*httptest.Server
	mu         sync.Mutex
	Projects   []*Project
	Mapping    map[string]string // repoKey → Projekt
	Sessions   map[string]*Session
	Questions  []*Question
	Requests   []Request
	Old        bool     // ohne peers, messages, rules und Aufgaben
	NoLetters  bool     // Büro ohne Briefe an den Menschen
	Letters    []string // Briefe an den Menschen
	NoProjects bool     // Büro, das nur das eigene Projekt nennt
	NoLinks    bool     // Büro, das Links verwirft
	NoDetails  bool     // ohne Büro-Katalog
	Brief      bool     // Projekt nimmt nur Kurzfassungen
	tokens     int
}

// New startet ein leeres Büro.
func New() *Server {
	s := &Server{Mapping: map[string]string{}, Sessions: map[string]*Session{}}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	return s
}

// Do ändert den Stand unter der Sperre.
func (s *Server) Do(change func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	change()
}

// AddProject legt ein Projekt an; repoKey darf leer sein.
func (s *Server) AddProject(id, name, repoKey string) {
	s.Do(func() {
		s.Projects = append(s.Projects, &Project{ID: id, Name: name, Status: "active"})
		if repoKey != "" {
			s.Mapping[repoKey] = id
		}
	})
}

// Deliver legt jeder Sitzung eine Nachricht hin.
func (s *Server) Deliver(text string) {
	s.Do(func() {
		for _, x := range s.Sessions {
			x.Messages = append(x.Messages, map[string]any{"id": "m" + strconv.Itoa(len(x.Messages)+1),
				"from": "user", "text": text, "createdAt": "2026-01-01T10:00:00Z", "readAt": nil})
		}
	})
}

// Assign teilt jeder Sitzung eine Aufgabe zu.
func (s *Server) Assign(id, title, text string) {
	s.Do(func() {
		for _, x := range s.Sessions {
			x.Tasks = append(x.Tasks, &Task{ID: id, Title: title, Text: text, Status: "open"})
		}
	})
}

func (x *Session) open() (n int) {
	for _, t := range x.Tasks {
		if t.Status == "open" {
			n++
		}
	}
	return n
}

// Answer beantwortet alle offenen Fragen.
func (s *Server) Answer(result map[string]any) {
	s.Do(func() {
		for _, q := range s.Questions {
			if q.Status == "open" {
				q.Status, q.Result = "answered", result
			}
		}
	})
}

// Log liefert die Aufrufe als „METHODE /pfad“.
func (s *Server) Log() []string {
	var out []string
	s.Do(func() {
		for _, r := range s.Requests {
			out = append(out, r.Method+" "+r.Path)
		}
	})
	return out
}

// Kinds liefert alle gemeldeten Arten.
func (s *Server) Kinds() []string {
	var out []string
	s.Do(func() {
		for _, x := range s.Sessions {
			out = append(out, x.Kinds...)
		}
	})
	return out
}

func (s *Server) project(id string) *Project {
	for _, p := range s.Projects {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func (s *Server) counts(x *Session) (inbox, answers int) {
	for _, q := range s.Questions {
		if q.SessionID == x.ID && q.Status == "answered" && !q.fetched {
			answers++
		}
	}
	return len(x.Messages), answers
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if body != nil {
		_ = json.NewEncoder(w).Encode(body)
	}
}

func fail(w http.ResponseWriter, status int, code string) {
	reply(w, status, map[string]any{"error": map[string]any{"code": code, "message": "Meldung " + code}})
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	path := strings.TrimPrefix(r.URL.Path, "/api/v1")
	s.mu.Lock()
	s.Requests = append(s.Requests, Request{r.Method, path, r.URL.RawQuery, string(raw), r.Header.Get("Office-Session")})
	s.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer "+Key {
		fail(w, 401, "unauthorized")
		return
	}
	wait, _ := strconv.Atoi(r.URL.Query().Get("wait"))
	// Langes Warten auf Neues: nachsehen, bis etwas da ist oder die Zeit um ist.
	for until := time.Now().Add(min(time.Duration(wait)*time.Second, 200*time.Millisecond)); wait > 0 && time.Now().Before(until); {
		s.mu.Lock()
		news := false
		for _, x := range s.Sessions {
			if x.Token == r.Header.Get("Office-Session") {
				inbox, answers := s.counts(x)
				news = inbox+answers+x.open() > 0
			}
		}
		s.mu.Unlock()
		if news {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	str := func(k string) string { v, _ := body[k].(string); return v }

	switch {
	case r.Method == "GET" && path == "/projects":
		list := []map[string]any{}
		for _, p := range s.Projects {
			n := 0
			for _, x := range s.Sessions {
				if x.ProjectID == p.ID {
					n++
				}
			}
			list = append(list, map[string]any{"id": p.ID, "name": p.Name, "color": "#000000", "status": p.Status, "sessions": n})
		}
		reply(w, 200, map[string]any{"projects": list})
		return
	case r.Method == "GET" && path == "/mapping":
		var out any
		if p := s.project(s.Mapping[r.URL.Query().Get("repoKey")]); p != nil {
			out = map[string]any{"id": p.ID, "name": p.Name, "status": p.Status}
		}
		reply(w, 200, map[string]any{"project": out})
		return
	case r.Method == "POST" && path == "/sessions":
		s.register(w, body, str)
		return
	}

	var x *Session
	for _, c := range s.Sessions {
		if c.Token == r.Header.Get("Office-Session") {
			x = c
		}
	}
	if x == nil || !strings.HasPrefix(path, "/me") {
		if strings.HasPrefix(path, "/me") {
			fail(w, 401, "unauthorized")
		} else {
			fail(w, 404, "not_found")
		}
		return
	}
	p := s.project(x.ProjectID)
	inbox, answers := s.counts(x)
	with := func(m map[string]any) map[string]any {
		m["inbox"], m["answers"] = inbox, answers
		if _, list := m["tasks"]; !list && !s.Old {
			m["tasks"] = x.open()
		}
		return m
	}
	switch {
	case r.Method == "GET" && path == "/me":
		reply(w, 200, with(map[string]any{"sessionId": x.ID, "name": x.Name, "status": p.Status,
			"project": map[string]any{"id": p.ID, "name": p.Name}}))
	case r.Method == "DELETE" && path == "/me":
		delete(s.Sessions, x.ExternalID)
		w.WriteHeader(204)
	case r.Method == "POST" && path == "/me/events":
		if p.Status == "pending" {
			fail(w, 409, "project_pending")
			return
		}
		x.Kinds = append(x.Kinds, str("kind"))
		x.WaitingFor = str("waitingFor")
		reply(w, 200, with(map[string]any{}))
	case !s.Old && r.Method == "POST" && path == "/me/helpers":
		if p.Status == "pending" {
			fail(w, 409, "project_pending")
			return
		}
		var in struct {
			Running *[]struct{ ID, Type string }
			Started []struct{ ID, Type string }
			Ended   []string
		}
		_ = json.Unmarshal(raw, &in)
		if x.Helpers == nil {
			x.Helpers = map[string]string{}
		}
		if in.Running != nil {
			x.Helpers = map[string]string{}
			in.Started = *in.Running
		}
		for _, h := range in.Started {
			x.Helpers[h.ID] = h.Type
		}
		for _, id := range in.Ended {
			delete(x.Helpers, id)
		}
		reply(w, 200, with(map[string]any{}))
	case r.Method == "POST" && path == "/me/questions":
		if p.Status == "pending" {
			fail(w, 409, "project_pending")
			return
		}
		doc, _ := body["document"].(map[string]any)
		if str("format") != "a2ui/1.0" || str("title") == "" || len([]rune(str("title"))) > 200 || doc == nil {
			fail(w, 400, "bad_request")
			return
		}
		if s.Brief && officeCatalog(doc) {
			fail(w, 409, "brief_only")
			return
		}
		q := &Question{ID: "q_" + strconv.Itoa(len(s.Questions)+1), SessionID: x.ID, Format: str("format"),
			Title: str("title"), Document: doc, Status: "open"}
		s.Questions = append(s.Questions, q)
		reply(w, 201, with(s.detailed(s.linked(map[string]any{"questionId": q.ID}, str("link")), doc)))
	case r.Method == "GET" && strings.HasPrefix(path, "/me/questions/"):
		for _, q := range s.Questions {
			if q.ID == strings.TrimPrefix(path, "/me/questions/") && q.SessionID == x.ID {
				if q.Status == "answered" {
					q.fetched = true
				}
				inbox, answers = s.counts(x)
				reply(w, 200, with(map[string]any{"status": q.Status, "result": q.Result}))
				return
			}
		}
		fail(w, 404, "not_found")
	case r.Method == "GET" && path == "/me/inbox":
		messages := x.Messages
		if messages == nil {
			messages = []map[string]any{}
		}
		x.Messages = nil
		inbox = 0
		reply(w, 200, with(map[string]any{"messages": messages}))
	case !s.Old && r.Method == "GET" && path == "/me/peers":
		list := []map[string]any{}
		for _, c := range s.Sessions {
			if c != x && c.ProjectID == x.ProjectID {
				list = append(list, map[string]any{"id": c.ID, "name": c.Name, "presence": "active", "activity": "working"})
			}
		}
		body := map[string]any{"sessions": list}
		if !s.NoProjects {
			groups := []map[string]any{}
			for _, project := range s.Projects {
				members := []map[string]any{}
				for _, c := range s.Sessions {
					if c != x && c.ProjectID == project.ID {
						members = append(members, map[string]any{"id": c.ID, "name": c.Name, "presence": "active", "activity": "working"})
					}
				}
				groups = append(groups, map[string]any{"id": project.ID, "name": project.Name, "own": project.ID == x.ProjectID, "sessions": members})
			}
			body["projects"] = groups
		}
		reply(w, 200, with(body))
	case !s.Old && r.Method == "POST" && path == "/me/messages":
		if str("to") == "human" && !s.NoLetters {
			doc, _ := body["document"].(map[string]any)
			if s.Brief && doc != nil {
				fail(w, 409, "brief_only")
				return
			}
			s.Letters = append(s.Letters, str("text"))
			reply(w, 201, with(s.detailed(s.linked(map[string]any{"id": "l_1"}, str("link")), doc)))
			return
		}
		for _, c := range s.Sessions {
			to, from, own := str("to"), x.Name, s.project(x.ProjectID).Name
			if c.ProjectID != x.ProjectID {
				from = own + "/" + x.Name
			}
			if c != x && (c.ID == to || c.Name == to && c.ProjectID == x.ProjectID || s.project(c.ProjectID).Name+"/"+c.Name == to) {
				c.Messages = append(c.Messages, map[string]any{"id": "m", "from": from, "fromProject": own, "text": str("text"), "createdAt": "2026-01-01T10:00:00Z"})
				reply(w, 201, with(s.linked(map[string]any{}, str("link"))))
				return
			}
		}
		fail(w, 404, "unknown_recipient")
	case !s.Old && r.Method == "GET" && path == "/me/rules":
		reply(w, 200, with(map[string]any{"rules": []map[string]any{{"id": "r1", "text": "Erst fragen, dann löschen.", "scope": "all"}}}))
	case !s.Old && r.Method == "GET" && path == "/me/tasks":
		reply(w, 200, with(map[string]any{"tasks": append([]*Task{}, x.Tasks...)}))
	case !s.Old && r.Method == "POST" && path == "/me/tasks/next":
		for _, t := range x.Tasks {
			if t.Status == "open" {
				t.Status = "taken"
				reply(w, 200, with(map[string]any{"task": map[string]any{"id": t.ID, "title": t.Title, "text": t.Text}}))
				return
			}
		}
		reply(w, 200, with(map[string]any{"task": nil}))
	case !s.Old && r.Method == "POST" && strings.HasPrefix(path, "/me/tasks/") && strings.HasSuffix(path, "/done"):
		for _, t := range x.Tasks {
			if "/me/tasks/"+t.ID+"/done" == path {
				t.Status = "done"
				reply(w, 200, with(map[string]any{}))
				return
			}
		}
		fail(w, 404, "unknown_task")
	default:
		fail(w, 404, "not_found")
	}
}

func officeCatalog(doc map[string]any) bool {
	surface, _ := doc["createSurface"].(map[string]any)
	id, _ := surface["catalogId"].(string)
	return strings.Contains(id, "/catalogs/office/")
}

// detailed bestätigt die Fläche des Büro-Katalogs; NoDetails steht für ein
// älteres Büro.
func (s *Server) detailed(body map[string]any, doc map[string]any) map[string]any {
	if officeCatalog(doc) && !s.NoDetails {
		body["details"] = true
	}
	return body
}

// linked bestätigt den Link wie das Büro; NoLinks steht für ein älteres.
func (s *Server) linked(body map[string]any, link string) map[string]any {
	if link != "" && !s.NoLinks {
		body["link"] = link
	}
	return body
}

func (s *Server) register(w http.ResponseWriter, body map[string]any, str func(string) string) {
	project := str("projectId")
	wish, _ := body["newProject"].(map[string]any)
	switch {
	case str("externalId") == "" || project != "" && wish != nil:
		fail(w, 400, "bad_request")
		return
	case wish != nil:
		name, _ := wish["name"].(string)
		for _, p := range s.Projects {
			if strings.EqualFold(p.Name, name+"s") || strings.EqualFold(p.Name, name) {
				if body["allowSimilar"] != true {
					reply(w, 409, map[string]any{"error": map[string]any{"code": "similar_project", "message": "ähnlich"},
						"suggestions": []any{map[string]any{"id": p.ID, "name": p.Name}}})
					return
				}
			}
		}
		project = "p_new" + strconv.Itoa(len(s.Projects))
		s.Projects = append(s.Projects, &Project{ID: project, Name: name, Status: "pending"})
	case project == "":
		if project = s.Mapping[str("repoKey")]; project == "" {
			fail(w, 400, "bad_request")
			return
		}
	}
	p := s.project(project)
	if p == nil {
		fail(w, 404, "not_found")
		return
	}
	if str("repoKey") != "" && p.Status == "active" {
		s.Mapping[str("repoKey")] = p.ID
	}
	s.tokens++
	status := 200
	x := s.Sessions[str("externalId")]
	if x == nil {
		status = 201
		x = &Session{ID: "s_" + strconv.Itoa(s.tokens), ExternalID: str("externalId"), Name: fmt.Sprintf("CLI %d", len(s.Sessions)+1)}
		s.Sessions[x.ExternalID] = x
	}
	x.ProjectID, x.Agent, x.Environment = p.ID, str("agent"), str("environment")
	x.Token = "session-token-" + strconv.Itoa(s.tokens)
	inbox, answers := s.counts(x)
	out := map[string]any{"sessionId": x.ID, "sessionToken": x.Token, "name": x.Name, "status": p.Status,
		"project": map[string]any{"id": p.ID, "name": p.Name}, "inbox": inbox, "answers": answers}
	if !s.Old {
		out["tasks"] = x.open()
	}
	reply(w, status, out)
}
