//go:build !windows

package main

import "os/exec"

func hideConsole(cmd *exec.Cmd) *exec.Cmd { return cmd }
