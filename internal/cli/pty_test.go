//go:build darwin || linux

package cli

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// A process of its own, with a pseudo-terminal, is asked and answers.
func TestDecideAtATerminal(t *testing.T) {
	e := newEnv(t)
	e.now = time.Now().Add(-time.Hour)
	e.init()
	e.draft("search-web", "Do it.", c1)
	e.retract(c1, "2026-12-01T10:00:00Z", "It has a cursor now.")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	master, tty, err := openPTY()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = master.Close() }()
	cmd := exec.Command(exe, "decide", "search-web/v1", "--workspace", e.root)
	cmd.Env = append(os.Environ(), "TECHNES_TEST_TOOL=1")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = tty, tty, tty
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	_ = tty.Close()
	timer := time.AfterFunc(20*time.Second, func() { _ = cmd.Process.Kill() })
	defer timer.Stop()

	var screen strings.Builder
	answered := false
	buf := make([]byte, 4096)
	for {
		n, err := master.Read(buf)
		screen.Write(buf[:n])
		if !answered && strings.Contains(screen.String(), "press return to write nothing: ") {
			answered = true
			if _, err := master.WriteString("standing\n"); err != nil {
				t.Fatal(err)
			}
		}
		if err != nil { // the tool has gone
			break
		}
	}
	if err := cmd.Wait(); err != nil {
		t.Errorf("%v:\n%s", err, screen.String())
	}
	inOrder(t, screen.String(), "The only reason for search-web/v1 was withdrawn", "What is the standing of search-web/v1?", "is now standing, by your own act")
	e.now = time.Now()
	has(t, e.inOK("show", "search-web"), ada+" approved it on")
	e.clean()
}

// A device that isn't a terminal isn't one, though /dev/null is a character
// device too.
func TestDecideWithoutATerminal(t *testing.T) {
	e := newEnv(t)
	e.now = time.Now().Add(-time.Hour)
	e.init()
	e.draft("search-web", "Do it.")
	before := snapshot(t, e.root)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	master, tty, err := openPTY()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = master.Close(), tty.Close() }()
	null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = null.Close() }()
	for _, std := range [][2]*os.File{{null, null}, {tty, null}, {null, tty}} {
		cmd := exec.Command(exe, "decide", "search-web/v1", "--workspace", e.root)
		cmd.Env = append(os.Environ(), "TECHNES_TEST_TOOL=1")
		cmd.Stdin, cmd.Stdout = std[0], std[1]
		var errs strings.Builder
		cmd.Stderr = &errs
		_ = cmd.Run()
		if cmd.ProcessState.ExitCode() != 2 || !strings.Contains(errs.String(), "there is none here") {
			t.Errorf("exit %d: %s", cmd.ProcessState.ExitCode(), errs.String())
		}
	}
	same(t, before, snapshot(t, e.root))
}
