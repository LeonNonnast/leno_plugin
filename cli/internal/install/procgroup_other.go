//go:build !unix

package install

import "os/exec"

// killGroup: ohne Unix beendet der Abbruch nur den Client selbst.
func killGroup(cmd *exec.Cmd) {}
