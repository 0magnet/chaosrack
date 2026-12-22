//go:build unix && !js

package subcmds

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/0magnet/chaosrack/pkg/rackhost"
)

// smallRender is a 32 by 24 render with an ffmpeg that only keeps what it
// is sent, in a directory of its own that is the temporary one too.
func smallRender(t *testing.T) (o *rackhost.Offline, dir string) {
	t.Helper()
	dir = t.TempDir()
	script := "#!/bin/sh\nfor out; do :; done\ncat > \"$out\"\n"
	if err := os.WriteFile(filepath.Join(dir, "ffmpeg"), []byte(script), 0o700); err != nil { //nolint:gosec // it has to run
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("TMPDIR", dir)
	w, h, fps, out, vout, ctx := renderW, renderH, renderFPS, renderOut, renderVideoOut, runCtx
	t.Cleanup(func() { renderW, renderH, renderFPS, renderOut, renderVideoOut, runCtx = w, h, fps, out, vout, ctx })
	renderW, renderH, renderFPS, renderOut, renderVideoOut = 32, 24, 30, "", ""
	o, err := rackhost.NewOffline(renderFPS)
	if err != nil {
		t.Fatal(err)
	}
	if err := o.SelectModel("lorenz"); err != nil {
		t.Fatal(err)
	}
	return o, dir
}

func silence(n int) (l, r []float32, ok bool) { return make([]float32, n), make([]float32, n), true }

func TestAVideoRefusedLeavesNothing(t *testing.T) {
	o, dir := smallRender(t)
	renderOut, renderVideoOut = filepath.Join(dir, "a.mp4"), filepath.Join(dir, "none", "x.y4m")
	if err := drawRack(o, 2, silence, nil); err == nil {
		t.Fatal("--video-out into a directory that is not there was taken")
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "chaosrack-*")); len(left) > 0 { //nolint:errcheck // the pattern is good
		t.Errorf("left behind: %v", left)
	}
}
