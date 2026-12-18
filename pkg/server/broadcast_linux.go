package server

import (
	"os/exec"
	"syscall"
)

// browserGroupOwn puts the browser in a process group of its own, so its
// helper processes go with it, and has the kernel stop it if chaosrack dies
// without stopping it.
func browserGroupOwn(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM, Setpgid: true}
}

func browserGroupStop(cmd *exec.Cmd) {
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM) //nolint:errcheck // gone already is fine
}

func browserGroupKill(cmd *exec.Cmd) {
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) //nolint:errcheck // gone already is fine
}
