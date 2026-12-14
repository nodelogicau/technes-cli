package cli

import (
	"os"

	"golang.org/x/sys/unix"
)

// isTerminal asks the device for its terminal settings. That it is a character
// device isn't enough, since /dev/null is one.
func isTerminal(f *os.File) bool {
	_, err := unix.IoctlGetTermios(int(f.Fd()), unix.TIOCGETA)
	return err == nil
}
