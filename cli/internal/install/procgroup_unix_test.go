//go:build unix

package install

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// gone wartet, bis es den Prozess nicht mehr gibt.
func gone(t *testing.T, pid int) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
			return
		}
	}
	_ = syscall.Kill(pid, syscall.SIGKILL)
	t.Fatalf("Kindprozess %d läuft weiter", pid)
}

// Nach der Zeitgrenze bleibt kein Kindprozess des Clients zurück.
func TestRunnerTimeoutKillsGroup(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh fehlt")
	}
	out, err := runner(300*time.Millisecond)(sh, "-c", "sleep 30 & echo $!; wait")
	var te *TimeoutError
	if !errors.As(err, &te) {
		t.Fatalf("err=%v", err)
	}
	pid, perr := strconv.Atoi(strings.TrimSpace(out))
	if perr != nil {
		t.Fatalf("Ausgabe %q", out)
	}
	gone(t, pid)
}

// Hilfsprozess für TestInterruptKillsGroup: ruft einen hängenden Client auf.
func TestInterruptHelper(t *testing.T) {
	pidfile := os.Getenv("LENO_TEST_INTERRUPT_PIDFILE")
	if pidfile == "" {
		t.Skip("nur als Hilfsprozess")
	}
	_, _ = runner(time.Minute)("sh", "-c", "sleep 60 & echo $! > \"$0\"; wait", pidfile)
	os.Exit(3) // nicht erreicht, wenn das Signal leno beendet
}

// Strg+C beendet leno und den Client samt Kindprozessen, obwohl der
// Client in einer eigenen Prozessgruppe läuft.
func TestInterruptKillsGroup(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh fehlt")
	}
	pidfile := filepath.Join(t.TempDir(), "pid")
	cmd := exec.Command(os.Args[0], "-test.run=^TestInterruptHelper$")
	cmd.Env = append(os.Environ(), "LENO_TEST_INTERRUPT_PIDFILE="+pidfile)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var pid int
	for end := time.Now().Add(10 * time.Second); pid == 0; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			_ = cmd.Process.Kill()
			t.Fatal("Hilfsprozess startet den Client nicht")
		}
		b, _ := os.ReadFile(pidfile)
		pid, _ = strconv.Atoi(strings.TrimSpace(string(b)))
	}
	time.Sleep(100 * time.Millisecond) // Überwachung des Signals steht
	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	err := cmd.Wait()
	var ee *exec.ExitError
	if !errors.As(err, &ee) {
		t.Fatalf("Hilfsprozess: %v", err)
	}
	if ws, ok := ee.Sys().(syscall.WaitStatus); !ok || !ws.Signaled() || ws.Signal() != syscall.SIGINT {
		t.Fatalf("Hilfsprozess endete nicht durch SIGINT: %v", err)
	}
	gone(t, pid)
}

// Läuft schon ein Abbruch, kehrt stop erst nach dessen Ende zurück; sonst
// liefe leno weiter, bevor es das Signal selbst erreicht (I-0059).
func TestStopWaitsForInterrupt(t *testing.T) {
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("sleep fehlt")
	}
	raised, release := make(chan syscall.Signal), make(chan struct{})
	old := raise
	raise = func(s syscall.Signal) { raised <- s; <-release }
	defer func() { raise = old }()

	cmd := exec.CommandContext(context.Background(), sleep, "30")
	killGroup(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	stop := onInterrupt(cmd)
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if s := <-raised; s != syscall.SIGTERM {
		t.Errorf("Signal %v", s)
	}
	_ = cmd.Wait() // der Client ist schon beendet
	stopped := make(chan struct{})
	go func() { stop(); close(stopped) }()
	select {
	case <-stopped:
		t.Error("stop kehrt zurück, obwohl der Abbruch noch läuft")
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("stop kehrt nach dem Abbruch nicht zurück")
	}
}
