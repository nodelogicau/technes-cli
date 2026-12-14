//go:build !darwin && !linux && !windows

package cli

import "os"

// isTerminal says no where it can't tell, so decide refuses.
func isTerminal(*os.File) bool { return false }
