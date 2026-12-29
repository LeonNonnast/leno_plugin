package check

// Nacharbeit an erledigten Intents (Feature intent-workflow, AC-12): Die
// Prüfung lehnt weiter ab, nennt aber den Folge-Intent als nächsten Schritt.

import (
	"strings"
	"testing"

	"github.com/LeonNonnast/leno_plugin/cli/internal/intent"
)

func followupSnap(status, msg string, changed ...string) *Snapshot {
	done := "---\nid: I-0015\ntype: feature\ntitle: X\nstatus: " + status + "\ntasks:\n  - id: T4\n    title: A\n    duties: []\n    status: done\n---\n"
	other := "---\nid: I-0017\ntype: bugfix\ntitle: Y\nstatus: in_progress\ntasks:\n  - id: T1\n    title: B\n    duties: []\n    status: open\n---\n"
	files := map[string]string{"docs/intents/I-0015-x.md": done, "docs/intents/I-0017-y.md": other, "src/a.go": "x"}
	set := map[string]bool{}
	for f := range files {
		set[f] = true
	}
	ch := map[string]bool{}
	for _, c := range changed {
		ch[c] = true
	}
	read := func(p string) (string, bool) { s, ok := files[p]; return s, ok }
	return &Snapshot{Changed: ch, Read: read, ReadPrev: read, Files: set, Message: msg}
}

func TestFollowupHint(t *testing.T) {
	cfg, err := intent.ParseConfig(intent.DefaultConfigText)
	if err != nil {
		t.Fatal(err)
	}
	want := "leno intent new --followup I-0015"
	cases := []struct {
		name, branch, status, rule string
	}{
		{"Branch des erledigten Intents", "feature/I-0015-x", "done", "L1"},
		{"abgebrochen", "feature/I-0015-x", "cancelled", "L1"},
		{"Basis mit Task-Zeile zum erledigten Intent", "main", "done", "L1"},
		{"Branch eines anderen Intents", "fix/I-0017-y", "done", "L2"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f, _ := Check(followupSnap(c.status, "fix: x\n\nTask: I-0015/T4", "src/a.go"), c.branch, cfg)
			found := false
			for _, x := range f {
				if x.Rule == c.rule && strings.Contains(x.Hint, want) && strings.Contains(x.Hint, "Leno-Exempt: all") {
					found = true
				}
			}
			if !found {
				t.Errorf("kein Hinweis auf den Folge-Intent: %+v", f)
			}
		})
	}
	// Noch laufender Intent: kein Folge-Intent im Hinweis.
	f, _ := Check(followupSnap("in_progress", "fix: x\n\nTask: I-0015/T4", "src/a.go"), "main", cfg)
	if len(f) != 1 || strings.Contains(f[0].Hint, "--followup") {
		t.Errorf("%+v", f)
	}
}

func TestCommitAmends(t *testing.T) {
	cases := []struct {
		args       string
		amend, isC bool
	}{
		{"commit --amend", true, true},
		{"commit -q --amend -m x", true, true},
		{"commit --amen", true, true},
		{"commit --am", true, true},
		{"commit --a", false, true},
		{"commit -m --amend", false, true},
		{"commit -q -m x", false, true},
		{"commit -- --amend", false, true},
		{"-c user.name=x commit --amend", true, true},
		{"-C /repo commit --amend", true, true},
		{"commit --amend --no-amend", false, true},
		{"commit --no-amend --amend", true, true},
		{"commit --amend -- --no-amend", true, true},
		{"--config-env core.editor=ED commit --amend", true, true},
		{"--config-env=core.editor=ED commit --amend", true, true},
		{"status --amend", false, false},
		{"", false, false},
	}
	for _, c := range cases {
		var args []string
		if c.args != "" {
			args = strings.Split(c.args, " ")
		}
		if a, ok := commitAmends(args); a != c.amend || ok != c.isC {
			t.Errorf("%q: amend=%v commit=%v", c.args, a, ok)
		}
	}
}

func TestAmendUnknownNamesWayOut(t *testing.T) {
	cfg, _ := intent.ParseConfig(intent.DefaultConfigText)
	snap := followupSnap("in_progress", "x\n\nTask: I-0017/T1")
	text := "---\nid: I-0017\ntype: bugfix\ntitle: Y\nstatus: in_progress\ntasks:\n  - id: T1\n    title: B\n    duties: [test]\n    status: done\n---\n"
	read := snap.Read
	snap.Read = func(p string) (string, bool) {
		if p == "docs/intents/I-0017-y.md" {
			return text, true
		}
		return read(p)
	}
	snap.Changed = map[string]bool{"docs/intents/I-0017-y.md": true}
	// Den Ausweg nennt die Meldung nur, wenn Amend unbekannt ist und HEAD die Pflicht erfüllt hätte.
	for _, c := range []struct {
		unknown bool
		head    map[string]bool
		want    bool
	}{
		{false, nil, false},
		{true, map[string]bool{"src/a_test.go": true}, true},
		{true, map[string]bool{"src/a.go": true}, false},
		{true, nil, false},
	} {
		snap.AmendUnknown, snap.HeadFiles = c.unknown, c.head
		f, _ := Check(snap, "fix/I-0017-y", cfg)
		if len(f) != 1 || f[0].Rule != "L3" || strings.Contains(f[0].Hint, "--amend") != c.want {
			t.Errorf("%+v: %+v", c, f)
		}
	}
}
