//go:build unix

package ffmpeg

import (
	"os/exec"
	"syscall"
)

// OwnGroup puts cmd in a process group of its own, so the terminal's Ctrl+C,
// which goes to the whole foreground group, reaches chaosrack and not ffmpeg,
// which is still needed to finish the video.
func OwnGroup(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

// yield has cmd, just started, give way to the window that draws what it encodes.
func yield(cmd *exec.Cmd) {
	_ = syscall.Setpriority(syscall.PRIO_PGRP, cmd.Process.Pid, 10) //nolint:errcheck // it encodes as well without
}
