//go:build !windows

package main

import (
	"os/exec"
	"syscall"
	"time"
)

func hideConsole(cmd *exec.Cmd) *exec.Cmd { return cmd }

// stopGently has a cancelled Git end by itself first: killed outright, it
// leaves its lock files, which fail the next fetch, commit or push.
func stopGently(cmd *exec.Cmd) {
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = 5 * time.Second
}
