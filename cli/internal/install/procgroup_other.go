//go:build !unix

package install

import "os/exec"

// killGroup: ohne Unix beendet der Abbruch nur den Client selbst.
func killGroup(cmd *exec.Cmd) {}

// onInterrupt: ohne eigene Prozessgruppe erreicht ein Abbruch den Client
// auf dem üblichen Weg.
func onInterrupt(cmd *exec.Cmd) (stop func()) { return func() {} }
