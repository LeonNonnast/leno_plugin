//go:build unix

package install

import (
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

// killGroup startet den Client in einer eigenen Prozessgruppe und beendet
// beim Abbruch die ganze Gruppe, damit kein hängender Kindprozess (etwa
// hinter einem Startskript) zurückbleibt.
func killGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}

// raise beendet leno mit dem Signal; kommt es nicht an, verhindert die
// Grenze ein Hängen. Variable nur für den Test.
var raise = func(s syscall.Signal) {
	_ = syscall.Kill(os.Getpid(), s)
	time.Sleep(time.Second)
}

// onInterrupt: In der eigenen Prozessgruppe erreicht Strg+C den Client
// nicht mehr. Wird leno abgebrochen, während der Client läuft, beendet es
// darum erst dessen Gruppe und dann sich selbst mit demselben Signal.
// Der Rückgabewert beendet die Überwachung, sobald der Client fertig ist;
// läuft schon ein Abbruch, wartet er auf dessen Ende: Sonst könnte leno nach
// dem Tod des Clients weiterlaufen, bevor es das Signal selbst erreicht.
func onInterrupt(cmd *exec.Cmd) (stop func()) {
	ch := make(chan os.Signal, 1)
	for _, s := range []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP} {
		if !signal.Ignored(s) { // z. B. SIGHUP unter nohup bleibt ignoriert
			signal.Notify(ch, s)
		}
	}
	done, finished := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(finished)
		select {
		case s := <-ch:
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			signal.Reset(s)
			raise(s.(syscall.Signal))
		case <-done:
		}
	}()
	return func() {
		signal.Stop(ch)
		close(done)
		<-finished
	}
}
