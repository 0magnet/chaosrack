//go:build unix && !js

package subcmds

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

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

// drawn runs draw and gives its error, failing when it does not return.
func drawn(t *testing.T, draw func() error) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- draw() }()
	select {
	case err := <-done:
		return err
	case <-time.After(10 * time.Second):
		t.Fatal("the render has not ended")
		return nil
	}
}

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

// A window tab's Ctrl+C cancels the command and leaves the process, so the
// render has to end by itself.
func TestACanceledRenderEnds(t *testing.T) {
	o, dir := smallRender(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	runCtx = ctx
	time.AfterFunc(200*time.Millisecond, cancel)
	renderVideoOut = filepath.Join(dir, "live.y4m")
	if err := drawn(t, func() error { return drawRack(o, -1, silence, nil) }); err != nil {
		t.Errorf("a live video ended with %v", err)
	}
	renderOut, renderVideoOut = filepath.Join(dir, "a.gif"), ""
	if err := drawn(t, func() error { return drawRack(o, 1000000, silence, nil) }); !errors.Is(err, context.Canceled) {
		t.Errorf("a canceled render to a file ended with %v", err)
	}
}

// Canceling a live recording ends the recording: what came in is drawn and
// the video finished, as a terminal's Ctrl+C has it.
func TestACanceledRecordingIsFinished(t *testing.T) {
	o, dir := smallRender(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	runCtx = ctx
	renderOut = filepath.Join(dir, "live.mp4")
	lc := &liveCapture{stop: func() {}}
	lc.cond = sync.NewCond(&lc.mu)
	lc.endOnInterrupt()
	lc.put(renderSampleRate / 2)
	time.AfterFunc(200*time.Millisecond, cancel)
	next := func(n int) (l, r []float32, ok bool) {
		l, r = lc.take(n)
		return l, r, len(l) > 0
	}
	if err := drawn(t, func() error { return drawRack(o, 0, next, lc) }); err != nil {
		t.Fatalf("the recording was lost: %v", err)
	}
	if st, err := os.Stat(renderOut); err != nil {
		t.Errorf("no video: %v (%v)", err, st)
	}
}
