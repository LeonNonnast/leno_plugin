package ask

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// opener ist ein Weg, eine Adresse im Browser zu öffnen.
type opener struct {
	name string
	args []string
	// ignoreExit: der Exit-Code sagt nichts (explorer.exe endet mit 1, auch
	// wenn es geklappt hat); zählt nur, dass das Programm startet.
	ignoreExit bool
}

// openers liefert die Wege in der Reihenfolge, in der sie versucht werden:
// BROWSER, unter WSL wslview, cmd.exe, explorer.exe, sonst je System
// xdg-open, open oder rundll32.
//
// BROWSER ist wie üblich eine Liste (Trenner wie in PATH); ein Eintrag ist
// ein Befehl mit Argumenten, %s steht für die Adresse, sonst kommt sie ans
// Ende. Ist ein Eintrag als Ganzes eine Datei, ist er das Programm, auch
// mit Leerzeichen im Pfad.
func openers(url, goos, browserEnv string, wsl bool, have, isFile func(string) bool) []opener {
	var out []opener
	for _, entry := range strings.Split(browserEnv, string(os.PathListSeparator)) {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		var fields []string
		if isFile(entry) {
			out = append(out, opener{name: entry, args: []string{url}})
			continue
		}
		if strings.Contains(entry, "%s") {
			fields = strings.Fields(strings.ReplaceAll(entry, "%s", url))
		} else {
			fields = append(strings.Fields(entry), url)
		}
		out = append(out, opener{name: fields[0], args: fields[1:]})
	}
	switch {
	case wsl:
		if have("wslview") {
			out = append(out, opener{name: "wslview", args: []string{url}})
		}
		out = append(out,
			opener{name: "cmd.exe", args: []string{"/c", "start", "", url}},
			opener{name: "explorer.exe", args: []string{url}, ignoreExit: true})
	case goos == "darwin":
		out = append(out, opener{name: "open", args: []string{url}})
	case goos == "windows":
		out = append(out, opener{name: "rundll32", args: []string{"url.dll,FileProtocolHandler", url}})
	default:
		out = append(out, opener{name: "xdg-open", args: []string{url}})
	}
	return out
}

// IsWSL erkennt das Windows-Subsystem für Linux.
func IsWSL() bool {
	if runtime.GOOS != "linux" {
		return false
	}
	if os.Getenv("WSL_DISTRO_NAME") != "" {
		return true
	}
	b, err := os.ReadFile("/proc/version")
	return err == nil && strings.Contains(strings.ToLower(string(b)), "microsoft")
}

// OpenBrowser öffnet die Adresse im Browser. Es versucht die Wege der
// Reihe nach; ein Weg gilt als gescheitert, wenn das Programm fehlt oder
// binnen weniger Sekunden mit Fehler endet. Ausgaben der Programme werden
// verworfen, damit stdout nur die Antworten trägt.
func OpenBrowser(url string) error {
	have := func(name string) bool { _, err := exec.LookPath(name); return err == nil }
	var errs []string
	isFile := func(p string) bool { fi, err := os.Stat(p); return err == nil && !fi.IsDir() }
	for _, o := range openers(url, runtime.GOOS, os.Getenv("BROWSER"), IsWSL(), have, isFile) {
		err := o.run()
		if err == nil {
			return nil
		}
		errs = append(errs, fmt.Sprintf("%s: %v", o.name, err))
	}
	if len(errs) == 0 {
		return errors.New("kein Weg bekannt")
	}
	return errors.New(strings.Join(errs, "; "))
}

func (o opener) run() error {
	cmd := exec.Command(o.name, o.args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if o.ignoreExit {
			return nil
		}
		return err
	case <-time.After(5 * time.Second):
		return nil // läuft noch, etwa ein Browser im Vordergrund: gilt als geöffnet
	}
}
