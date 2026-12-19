//go:build !windows

package main

import (
	"os/exec"
	"syscall"
)

// ownGroup starts a command in a process group of its own, so that killGroup
// also stops whatever it left running in the background.
func ownGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func killGroup(cmd *exec.Cmd) {
	if cmd.Process != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
