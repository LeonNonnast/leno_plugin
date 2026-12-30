package office

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// State ist die angemeldete Sitzung. Sie liegt nur für den Nutzer lesbar
// unter ~/.leno/office/sessions/<externalId>.
type State struct {
	Office      string  `json:"office"` // Adresse, zu der das Token gehört
	ExternalID  string  `json:"externalId"`
	SessionID   string  `json:"sessionId"`
	Token       string  `json:"sessionToken"`
	Name        string  `json:"name"`
	Status      string  `json:"status"`
	Project     Project `json:"project"`
	Agent       string  `json:"agent"`
	Environment string  `json:"environment"`
	RepoKey     string  `json:"repoKey,omitempty"`
	RepoName    string  `json:"repoName,omitempty"`

	Inbox       int       `json:"inbox"`
	Answers     int       `json:"answers"`
	SeenInbox   int       `json:"seenInbox"`   // schon gemeldet
	SeenAnswers int       `json:"seenAnswers"` // schon gemeldet
	Tasks       int       `json:"tasks,omitempty"`
	SeenTasks   int       `json:"seenTasks,omitempty"` // schon gemeldet
	Kind        string    `json:"kind,omitempty"`
	KindAt      time.Time `json:"kindAt"`
	// Permission: Das Büro weiß, dass die Sitzung auf eine Freigabe wartet.
	Permission bool `json:"permission,omitempty"`
	// Asker: wer zuletzt um Erlaubnis bat (askerMain oder Kennung eines
	// Helfers, leer: unbekannt). Bleibt auf dem Rechner.
	Asker     string   `json:"asker,omitempty"`
	Questions []string `json:"questions,omitempty"` // offene Rückfragen
	Wakes     int      `json:"wakes,omitempty"`     // Weckrufe an Codex
	// Helpers: anonyme Kennung → Art der laufenden Helfer.
	Helpers map[string]string `json:"helpers,omitempty"`
	// HelpersStale: Eine Änderung kam nicht an; der nächste Stop schickt alles.
	HelpersStale bool `json:"helpersStale,omitempty"`
	Resting      bool `json:"resting,omitempty"` // selbst fertig
}

// news: Es wartet mehr, als schon gemeldet wurde.
func (s *State) news() bool {
	return s.Inbox > s.SeenInbox || s.Answers > s.SeenAnswers || s.Tasks > s.SeenTasks
}

// seen: Der Stand ist gemeldet.
func (s *State) seen() { s.SeenInbox, s.SeenAnswers, s.SeenTasks = s.Inbox, s.Answers, s.Tasks }

// Seen merkt den Stand als gemeldet.
func (s Store) Seen(id string) { s.Update(id, (*State).seen) }

func (s *State) apply(c Counts) {
	if c.Inbox != nil {
		s.Inbox = *c.Inbox
		s.SeenInbox = min(s.SeenInbox, s.Inbox)
	}
	if c.Answers != nil {
		s.Answers = *c.Answers
		s.SeenAnswers = min(s.SeenAnswers, s.Answers)
	}
	if c.Tasks != nil {
		s.Tasks = *c.Tasks
		s.SeenTasks = min(s.SeenTasks, s.Tasks)
	}
}

// Store verwaltet die Dateien unter ~/.leno/office.
type Store struct{ Dir string }

// NewStore liegt unter HOME; ohne HOME gibt es keinen.
func NewStore(home string) (Store, error) {
	if home == "" || !filepath.IsAbs(home) {
		return Store{}, errors.New("HOME fehlt; die Sitzung lässt sich nicht speichern")
	}
	return Store{Dir: filepath.Join(home, ".leno", "office")}, nil
}

var safeName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

func (s Store) path(id string) string {
	if !safeName.MatchString(id) {
		sum := sha256.Sum256([]byte(id))
		id = hex.EncodeToString(sum[:])
	}
	return filepath.Join(s.Dir, "sessions", id)
}

// Load liest die Sitzung.
func (s Store) Load(id string) (*State, bool) {
	raw, err := os.ReadFile(s.path(id))
	if err != nil {
		return nil, false
	}
	var st State
	if json.Unmarshal(raw, &st) != nil || st.Token == "" {
		return nil, false
	}
	return &st, true
}

// Save schreibt die Sitzung (ersetzt sie in einem Schritt).
func (s Store) Save(st *State) error {
	raw, err := json.Marshal(st)
	if err != nil {
		return err
	}
	return writeFile(s.path(st.ExternalID), raw)
}

// Update ändert eine vorhandene Sitzung unter Sperre; gibt es sie nicht mehr,
// entsteht sie nicht neu.
func (s Store) Update(id string, change func(*State)) (*State, bool) {
	defer s.lock(id)()
	st, ok := s.Load(id)
	if !ok {
		return nil, false
	}
	change(st)
	if s.Save(st) != nil {
		return st, false
	}
	return st, true
}

// Delete entfernt die Sitzung und beendet ihren Weck-Hook.
func (s Store) Delete(id string) {
	_ = os.Remove(s.path(id))
	_ = os.Remove(s.path(id) + ".watch")
}

// lock sperrt per Sperrdatei; gelingt das nicht, geht es ohne weiter.
func (s Store) lock(id string) func() {
	p := s.path(id) + ".lock"
	for i := 0; i < 100; i++ {
		f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_ = f.Close()
			return func() { _ = os.Remove(p) }
		}
		if !errors.Is(err, os.ErrExist) {
			break
		}
		if info, err := os.Stat(p); err == nil && time.Since(info.ModTime()) > 5*time.Second {
			_ = os.Remove(p)
			continue
		}
		time.Sleep(10 * time.Millisecond)
	}
	return func() {}
}

// setWatch merkt, welcher Weck-Hook gilt; watching fragt danach.
func (s Store) setWatch(id, nonce string) { _ = writeFile(s.path(id)+".watch", []byte(nonce)) }

func (s Store) watching(id, nonce string) bool {
	raw, err := os.ReadFile(s.path(id) + ".watch")
	return err == nil && strings.TrimSpace(string(raw)) == nonce
}

// Nach einem Ausfall fragen Hooks eine Weile nicht mehr nach, damit kein
// Werkzeugaufruf auf ein fehlendes Büro wartet.
const downFor = time.Minute

func (s Store) markDown() { _ = writeFile(filepath.Join(s.Dir, "down"), []byte("1")) }

func (s Store) down() bool {
	info, err := os.Stat(filepath.Join(s.Dir, "down"))
	return err == nil && time.Since(info.ModTime()) < downFor
}

func (s Store) up() { _ = os.Remove(filepath.Join(s.Dir, "down")) }

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-*") // 0600
	if err != nil {
		return err
	}
	_, werr := f.Write(data)
	cerr := f.Close()
	if err := errors.Join(werr, cerr); err != nil {
		_ = os.Remove(f.Name())
		return err
	}
	if err := os.Rename(f.Name(), path); err != nil {
		_ = os.Remove(f.Name())
		return err
	}
	return nil
}
