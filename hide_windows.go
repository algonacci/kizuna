package main

import (
	"os/exec"
	"syscall"
	"time"
)

const createNoWindow = 0x08000000

// hideConsole keeps git from flashing a console window on every refresh:
// Kizuna is a GUI app with no console for git to inherit.
func hideConsole(cmd *exec.Cmd) *exec.Cmd {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	return cmd
}

// stopGently bounds the wait for a cancelled Git: Windows has no signal
// that would let it end by itself.
func stopGently(cmd *exec.Cmd) { cmd.WaitDelay = 5 * time.Second }
