package office

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/LeonNonnast/leno_plugin/cli/internal/textsafe"
)

// Office verbindet Zugang und gespeicherte Sitzungen.
type Office struct {
	Config  Config
	Store   Store
	Timeout time.Duration // je Aufruf
}

// Open liest den Zugang und öffnet den Speicher.
func Open(getenv func(string) string, timeout time.Duration, dirs ...string) (*Office, error) {
	cfg, err := LoadConfig(getenv, dirs...)
	if err != nil {
		return nil, err
	}
	store, err := NewStore(getenv("HOME"))
	if err != nil {
		return nil, err
	}
	return &Office{Config: cfg, Store: store, Timeout: timeout}, nil
}

// Identity beschreibt die Sitzung des Assistenten.
type Identity struct {
	ExternalID  string
	Agent       string // claude-code, codex, other
	Environment string // local, cloud, unknown
}

// Identify bestimmt Sitzung, Assistent und Umgebung. id und agent kommen aus
// den Hooks; bei Befehlen von Hand liefern sie die Variablen der Clients.
func Identify(getenv func(string) string, id, agent, fallback string) Identity {
	codex, claude := getenv("CODEX_THREAD_ID"), getenv("CLAUDE_CODE_SESSION_ID")
	if id == "" {
		for _, v := range []string{getenv("LENO_OFFICE_SESSION"), codex, claude, fallback} {
			if v != "" {
				id = v
				break
			}
		}
	}
	if agent == "" {
		switch {
		case codex != "":
			agent = "codex"
		case claude != "" || getenv("CLAUDECODE") != "":
			agent = "claude-code"
		default:
			agent = "other"
		}
	}
	env := "unknown"
	switch {
	case getenv("CLAUDE_CODE_REMOTE") == "true":
		env = "cloud"
	case agent == "claude-code":
		env = "local"
	}
	return Identity{ExternalID: id, Agent: agent, Environment: env}
}

func (o *Office) ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), o.Timeout)
}

func (o *Office) direct(method, path, token string, body, out any) error {
	ctx, cancel := o.ctx()
	defer cancel()
	return o.Config.request(ctx, method, path, token, body, out)
}

// Load liefert die Sitzung, wenn sie zu diesem Büro gehört.
func (o *Office) Load(id string) (*State, bool) {
	st, ok := o.Store.Load(id)
	if !ok || st.Office != o.Config.Base {
		return nil, false
	}
	return st, true
}

// Projects listet die Projekte.
func (o *Office) Projects() ([]Project, error) {
	var out struct {
		Projects []Project `json:"projects"`
	}
	if err := o.direct("GET", "/projects", "", nil, &out); err != nil {
		return nil, err
	}
	for i := range out.Projects {
		out.Projects[i] = o.cleanProject(out.Projects[i])
	}
	return out.Projects, nil
}

// Mapping liefert das Projekt zu einem Repo oder nil. Gesendet wird nur der Hash.
func (o *Office) Mapping(repoKey string) (*Project, error) {
	var out struct {
		Project *Project `json:"project"`
	}
	if err := o.direct("GET", "/mapping?repoKey="+url.QueryEscape(repoKey), "", nil, &out); err != nil {
		return nil, err
	}
	return out.Project, nil
}

func (o *Office) cleanProject(p Project) Project {
	p.ID, p.Name = o.Config.clean(p.ID, ""), o.Config.clean(p.Name, "")
	p.Color, p.Status = o.Config.clean(p.Color, ""), o.Config.clean(p.Status, "")
	return p
}

// Register meldet die Sitzung an (oder erneut, mit neuem Token).
func (o *Office) Register(req SessionRequest) (*State, error) {
	var res SessionResponse
	if err := o.direct("POST", "/sessions", "", req, &res); err != nil {
		return nil, err
	}
	if res.SessionToken == "" {
		return nil, ErrUnreachable
	}
	defer o.Store.lock(req.ExternalID)()
	st := &State{}
	if old, ok := o.Load(req.ExternalID); ok {
		st = old
		if old.SessionID != res.SessionID {
			st = &State{}
		}
	}
	st.Office, st.ExternalID = o.Config.Base, req.ExternalID
	st.SessionID, st.Token = o.Config.clean(res.SessionID, ""), res.SessionToken
	st.Name, st.Status = o.Config.clean(res.Name, res.SessionToken), o.Config.clean(res.Status, "")
	st.Project = o.cleanProject(res.Project)
	st.Agent, st.Environment = req.Agent, req.Environment
	st.RepoKey, st.RepoName = req.RepoKey, req.RepoName
	st.apply(res.Counts)
	if err := o.Store.Save(st); err != nil {
		return nil, err
	}
	return st, nil
}

// sendPath: Ein session_ended meint hier den Empfänger, nicht die eigene
// Sitzung.
const sendPath = "/me/messages"

// Call ruft einen Weg unter /me auf. Gilt das Token nicht mehr, meldet er
// die Sitzung einmal neu an; ist sie beendet, vergisst er sie.
func (o *Office) Call(st *State, method, path string, body, out any) error {
	err := o.direct(method, path, st.Token, body, out)
	if isStatus(err, 401) && st.Project.ID != "" {
		var again *State
		again, err = o.Register(SessionRequest{Agent: st.Agent, Environment: st.Environment, ExternalID: st.ExternalID,
			ProjectID: st.Project.ID, RepoKey: st.RepoKey, RepoName: st.RepoName})
		if err == nil {
			*st = *again
			err = o.direct(method, path, st.Token, body, out)
		}
	}
	if isCode(err, "session_ended") && path != sendPath {
		o.Store.Delete(st.ExternalID)
		return err
	}
	if isCode(err, "project_pending") {
		o.Store.Update(st.ExternalID, func(s *State) { s.Status = "pending" })
		st.Status = "pending"
	}
	if err != nil {
		return err
	}
	if c, ok := out.(counted); ok {
		st.apply(c.counts())
		o.Store.Update(st.ExternalID, func(s *State) { s.apply(c.counts()) })
	}
	return nil
}

// Refresh holt Name, Status, Projekt und Zähler (GET /me).
func (o *Office) Refresh(st *State) error {
	var res SessionResponse
	if err := o.Call(st, "GET", "/me", nil, &res); err != nil {
		return err
	}
	status, project := o.Config.clean(res.Status, st.Token), o.cleanProject(res.Project)
	change := func(s *State) {
		if status != "" {
			s.Status = status
		}
		if project.ID != "" {
			s.Project = project
		}
	}
	change(st)
	o.Store.Update(st.ExternalID, change)
	return nil
}

// Report meldet die Art der Tätigkeit.
func (o *Office) Report(st *State, kind string) error {
	return o.report(st, kind, false)
}

// ReportOwn meldet aus einem Befehl der Sitzung. Er läuft, ihre eigene Abfrage
// nach Erlaubnis ist also beantwortet; die eines Helfers bleibt stehen.
func (o *Office) ReportOwn(st *State, kind string) error {
	if now, ok := o.Load(st.ExternalID); ok { // die Hooks liefen nebenher
		st.Permission, st.Asker = now.Permission, now.Asker
	}
	if st.Permission && st.Asker != "" && st.Asker != askerMain {
		return o.ReportPermission(st)
	}
	return o.Report(st, kind)
}

// ReportPermission meldet, dass die Sitzung im Terminal auf eine Freigabe
// wartet. Das Büro zeigt nur den Hinweis; freigeben lässt sich dort nichts.
func (o *Office) ReportPermission(st *State) error {
	return o.report(st, KindWaiting, true)
}

func (o *Office) report(st *State, kind string, permission bool) error {
	body := map[string]string{"kind": kind}
	if permission {
		body["waitingFor"] = "permission"
	}
	var res Counts
	if err := o.Call(st, "POST", "/me/events", body, &res); err != nil {
		return err
	}
	asker := st.Asker
	change := func(s *State) {
		// Wer inzwischen neu gefragt hat, bleibt stehen.
		if s.Permission && !permission && s.Asker == asker {
			s.Asker = "" // beantwortet
		}
		s.Kind, s.KindAt, s.Permission = kind, time.Now(), permission
	}
	change(st)
	o.Store.Update(st.ExternalID, change)
	return nil
}

// Message ist eine Nachricht an die Sitzung.
type Message struct {
	ID        string `json:"id"`
	From      string `json:"from"`
	Text      string `json:"text"`
	CreatedAt string `json:"createdAt"`
	// Projekt des Absenders, wenn ein Assistent schreibt; setzt das Büro.
	FromProject string `json:"fromProject,omitempty"`
	// Nur bei einer Antwort des Menschen auf einen Brief dieser Sitzung.
	InReplyTo *LetterRef `json:"inReplyTo,omitempty"`
}

// LetterRef nennt den beantworteten Brief mit seinem Anfang.
type LetterRef struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// ToHuman ist der Empfänger für einen Brief an den Menschen (docs/api.md des Büros).
const ToHuman = "human"

// Inbox holt die Nachrichten; das Büro zählt sie damit als gelesen.
func (o *Office) Inbox(st *State) ([]Message, error) {
	var res struct {
		Messages []Message `json:"messages"`
		Counts
	}
	if err := o.Call(st, "GET", "/me/inbox", nil, &res); err != nil {
		return nil, err
	}
	for i, m := range res.Messages {
		res.Messages[i].Text = o.redact(m.Text, st.Token)
		res.Messages[i].FromProject = o.Config.clean(m.FromProject, st.Token)
		if m.InReplyTo != nil {
			res.Messages[i].InReplyTo = &LetterRef{ID: o.Config.clean(m.InReplyTo.ID, st.Token), Text: o.redact(m.InReplyTo.Text, st.Token)}
		}
		res.Messages[i].From = o.Config.clean(m.From, st.Token)
		res.Messages[i].ID = o.Config.clean(m.ID, st.Token)
		res.Messages[i].CreatedAt = o.Config.clean(m.CreatedAt, st.Token)
	}
	return res.Messages, nil
}

// redact nimmt Schlüssel und Sitzungs-Token aus einem Text.
func (o *Office) redact(text, token string) string {
	for _, secret := range []string{o.Config.Key, token} {
		if secret != "" {
			text = strings.ReplaceAll(text, secret, "***")
		}
	}
	return text
}

// Result ist die Antwort auf eine Rückfrage: Fläche mit Daten oder nur Text.
type Result struct {
	Action    any            `json:"action,omitempty"`
	DataModel map[string]any `json:"dataModel,omitempty"`
	Note      string         `json:"note,omitempty"`
	Text      string         `json:"text,omitempty"`
}

// Answer ist der Stand einer Rückfrage: open, answered oder dismissed.
type Answer struct {
	Status string  `json:"status"`
	Result *Result `json:"result,omitempty"`
	Counts
}

// ErrLinkDropped: gesendet, aber ein älteres Büro hat den Link verworfen.
var ErrLinkDropped = errors.New("dieses Büro nimmt noch keine Links an; der Link fehlt dort")

// ErrDetailsDropped: gesendet, aber ein älteres Büro zeigt die Fläche des
// Büro-Katalogs nicht.
var ErrDetailsDropped = errors.New("dieses Büro zeigt die Einzelheiten noch nicht; der Mensch sieht nur Frage oder Text")

// Ask legt eine Rückfrage auf den Schreibtisch. ErrLinkDropped und
// ErrDetailsDropped kommen zusammen mit der Kennung der angelegten Frage.
func (o *Office) Ask(st *State, q Question) (string, error) {
	var res struct {
		QuestionID string `json:"questionId"`
		Link       string `json:"link"`
		Details    bool   `json:"details"`
		Counts
	}
	if err := o.Call(st, "POST", "/me/questions", q, &res); err != nil {
		return "", err
	}
	id := o.Config.clean(res.QuestionID, st.Token)
	if id == "" {
		return "", ErrUnreachable
	}
	change := func(s *State) { s.Questions = append(s.Questions, id) }
	change(st)
	o.Store.Update(st.ExternalID, change)
	var err error
	if q.Link != "" && res.Link == "" {
		err = ErrLinkDropped
	}
	if !res.Details && usesOfficeCatalog(q.Document) {
		err = errors.Join(err, ErrDetailsDropped)
	}
	return id, err
}

// Question fragt nach der Antwort und wartet serverseitig bis zu wait
// Sekunden (0 bis 50). Eine beantwortete Frage gilt danach als abgeholt.
func (o *Office) Question(st *State, id string, wait int) (Answer, error) {
	var res Answer
	long := *o
	long.Timeout = o.Timeout + time.Duration(wait)*time.Second
	err := long.Call(st, "GET", "/me/questions/"+url.PathEscape(id)+"?wait="+strconv.Itoa(wait), nil, &res)
	if err != nil && !isStatus(err, 404) {
		return res, err
	}
	if isStatus(err, 404) {
		res = Answer{Status: "dismissed"}
	}
	if res.Status != "open" {
		change := func(s *State) {
			var rest []string
			for _, q := range s.Questions {
				if q != id {
					rest = append(rest, q)
				}
			}
			s.Questions = rest
		}
		change(st)
		o.Store.Update(st.ExternalID, change)
	}
	return res, nil
}

// Peer ist eine andere Sitzung im Projekt.
type Peer struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Presence string `json:"presence,omitempty"`
	Activity string `json:"activity,omitempty"`
}

// Rule ist eine Hausregel.
type Rule struct {
	ID    string `json:"id,omitempty"`
	Text  string `json:"text"`
	Scope string `json:"scope,omitempty"`
}

// ErrNotSupported: Das Büro kennt diesen Weg nicht.
var ErrNotSupported = errors.New("dieses Büro kann das noch nicht")

// Peers listet die anderen Sitzungen: die des eigenen Projekts und, wenn das
// Büro sie nennt, alle Projekte des Raums mit ihren Sitzungen ([]Peer). Ein
// älteres Büro nennt keine Projekte.
func (o *Office) Peers(st *State) ([]Peer, []Project, error) {
	var res struct {
		Sessions []Peer `json:"sessions"`
		Peers    []Peer `json:"peers"`
		Projects []struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Own      bool   `json:"own"`
			Sessions []Peer `json:"sessions"`
		} `json:"projects"`
		Counts
	}
	if err := o.optional(st, "GET", "/me/peers", nil, &res); err != nil {
		return nil, nil, err
	}
	clean := func(peers []Peer) []Peer {
		list := []Peer{}
		for _, p := range peers {
			if p.ID != "" && p.ID == st.SessionID {
				continue
			}
			list = append(list, Peer{ID: o.Config.clean(p.ID, st.Token), Name: o.Config.clean(p.Name, st.Token),
				Presence: o.Config.clean(p.Presence, st.Token), Activity: o.Config.clean(p.Activity, st.Token)})
		}
		return list
	}
	var projects []Project
	for _, p := range res.Projects {
		projects = append(projects, Project{ID: o.Config.clean(p.ID, st.Token), Name: o.Config.clean(p.Name, st.Token),
			Own: p.Own, Sessions: clean(p.Sessions)})
	}
	return clean(append(res.Sessions, res.Peers...)), projects, nil
}

// Send legt einer anderen Sitzung des Raums eine Nachricht hin; to ist ihr
// Name, ihre Kennung oder „project/name“, ToHuman der Mensch.
// link ist freiwillig; ErrLinkDropped: die Nachricht kam ohne ihn an. document
// ist die Fläche zu einem Brief; ErrDetailsDropped: nur der Text kam an.
func (o *Office) Send(st *State, to, text, link string, document json.RawMessage) error {
	var res struct {
		Details bool   `json:"details"`
		Link    string `json:"link"`
		Counts
	}
	body := map[string]any{"to": to, "text": text}
	if link != "" {
		body["link"] = link
	}
	if document != nil {
		body["document"] = document
	}
	if err := o.optional(st, "POST", sendPath, body, &res); err != nil {
		return err
	}
	var err error
	if link != "" && res.Link == "" {
		err = ErrLinkDropped
	}
	if document != nil && !res.Details {
		err = errors.Join(err, ErrDetailsDropped)
	}
	return err
}

// Rules liest die für die Sitzung geltenden Hausregeln.
func (o *Office) Rules(st *State) ([]Rule, error) {
	var res struct {
		Rules []Rule `json:"rules"`
		Counts
	}
	if err := o.optional(st, "GET", "/me/rules", nil, &res); err != nil {
		return nil, err
	}
	for i, r := range res.Rules {
		res.Rules[i].ID, res.Rules[i].Scope = o.Config.clean(r.ID, st.Token), o.Config.clean(r.Scope, st.Token)
	}
	return res.Rules, nil
}

// Task ist eine zugeteilte Aufgabe: open, taken oder done.
type Task struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Text   string `json:"text"`
	Status string `json:"status,omitempty"`
}

// Tasks listet die der Sitzung zugeteilten Aufgaben.
func (o *Office) Tasks(st *State) ([]Task, error) {
	var res struct {
		Tasks []Task `json:"tasks"` // hier die Liste, nicht die Zahl
		Counts
	}
	if err := o.optional(st, "GET", "/me/tasks", nil, &res); err != nil {
		return nil, err
	}
	open := 0
	for i, t := range res.Tasks {
		res.Tasks[i] = o.cleanTask(st, t)
		if res.Tasks[i].Status == "open" {
			open++
		}
	}
	change := func(s *State) { s.apply(Counts{Tasks: &open}) }
	change(st)
	o.Store.Update(st.ExternalID, change)
	return res.Tasks, nil
}

// NextTask übernimmt die nächste zugeteilte Aufgabe; nil, wenn keine wartet.
func (o *Office) NextTask(st *State) (*Task, error) {
	var res struct {
		Task *Task `json:"task"`
		Counts
	}
	if err := o.optional(st, "POST", "/me/tasks/next", nil, &res); err != nil {
		return nil, err
	}
	if res.Task == nil {
		return nil, nil
	}
	task := o.cleanTask(st, *res.Task)
	return &task, nil
}

// TaskDone meldet eine Aufgabe als fertig.
func (o *Office) TaskDone(st *State, id string) error {
	var res Counts
	return o.optional(st, "POST", "/me/tasks/"+url.PathEscape(id)+"/done", nil, &res)
}

// cleanTask: Der Text darf Zeilen haben, alles andere ist eine Zeile.
func (o *Office) cleanTask(st *State, t Task) Task {
	text := t.Text
	for _, secret := range []string{o.Config.Key, st.Token} {
		if secret != "" {
			text = strings.ReplaceAll(text, secret, "***")
		}
	}
	return Task{ID: o.Config.clean(t.ID, st.Token), Title: o.Config.clean(t.Title, st.Token),
		Text: textsafe.CleanLines(text), Status: o.Config.clean(t.Status, st.Token)}
}

// optional ruft einen Weg auf, den ein älteres Büro noch nicht kennt.
func (o *Office) optional(st *State, method, path string, body, out any) error {
	err := o.Call(st, method, path, body, out)
	var a *APIError
	// Unbekannter Empfänger und unbekannte Aufgabe sind eigene Codes; sonst
	// fehlt der Weg.
	if errors.As(err, &a) && a.Status == 404 && a.Code != "unknown_recipient" && a.Code != "unknown_task" {
		return ErrNotSupported
	}
	if errors.As(err, &a) && a.Status == 405 {
		return ErrNotSupported
	}
	// Die drei Wege antworten nur bestätigten Sitzungen: Der Stand „wartet“
	// ist dann überholt. Scheitert das Nachfragen, bleibt es beim Erfolg.
	if err == nil && st.Status == "pending" {
		_ = o.Refresh(st)
	}
	return err
}
