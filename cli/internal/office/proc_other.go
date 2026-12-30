//go:build windows

package office

// alive: Hier begrenzen nur Zeitgrenze und Sitzungsende den Weck-Hook.
func alive(int) bool { return true }
