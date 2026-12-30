//go:build !unix && (!js || canvasonly)

package ffmpeg

import "os/exec"

// OwnGroup does nothing where there are no process groups.
func OwnGroup(*exec.Cmd) {}

// yield does nothing here: there is no group to lower.
func yield(*exec.Cmd) {}
