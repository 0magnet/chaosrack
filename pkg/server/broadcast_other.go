//go:build !linux && !js

package server

import "os/exec"

// Elsewhere the browser is only stopped on a normal exit: no process group
// of its own and no death signal, which are Linux's.
func browserGroupOwn(*exec.Cmd) {}

func browserGroupStop(cmd *exec.Cmd) {
	_ = cmd.Process.Kill() //nolint:errcheck // gone already is fine
}

func browserGroupKill(cmd *exec.Cmd) {
	_ = cmd.Process.Kill() //nolint:errcheck // gone already is fine
}
