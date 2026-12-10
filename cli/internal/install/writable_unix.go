//go:build unix

package install

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

// writable prüft, ob leno im Ordner schreiben darf; fehlt er, zählt der
// nächste vorhandene übergeordnete Ordner, in dem der Client ihn anlegt.
func writable(dir string) error {
	for d := dir; ; {
		if _, err := os.Stat(d); err == nil {
			if syscall.Access(d, 2 /* W_OK */) != nil {
				return errors.New("keine Schreibrechte")
			}
			return nil
		}
		parent := filepath.Dir(d)
		if parent == d {
			return nil
		}
		d = parent
	}
}
