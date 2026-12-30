//go:build windows

package office

import "os/exec"

// alive: Hier begrenzen nur Zeitgrenze und Sitzungsende den Weck-Hook.
func alive(int) bool { return true }

// detach: Ohne eigene Sitzung wird Codex hier nicht geweckt.
func detach(*exec.Cmd) bool { return false }
