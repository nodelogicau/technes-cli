package cli

import (
	"bytes"
	"os"
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"
)

// openPTY opens a pseudo-terminal: the end a test holds, and the tool's.
func openPTY() (master, tty *os.File, err error) {
	master, err = os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		return nil, nil, err
	}
	var name [128]byte
	for _, call := range []struct {
		request uintptr
		arg     uintptr
	}{{unix.TIOCPTYGRANT, 0}, {unix.TIOCPTYUNLK, 0}, {unix.TIOCPTYGNAME, uintptr(unsafe.Pointer(&name[0]))}} {
		if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, master.Fd(), call.request, call.arg); e != 0 {
			return nil, nil, e
		}
	}
	path := string(name[:bytes.IndexByte(name[:], 0)])
	tty, err = os.OpenFile(path, os.O_RDWR|syscall.O_NOCTTY, 0)
	return master, tty, err
}
