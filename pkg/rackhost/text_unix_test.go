//go:build unix

package rackhost

import (
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// A pipe nobody writes to is refused, and the rack answers meanwhile: it was
// read with the rack held, and froze it for good.
func TestAPipeForAnSTLFileDoesNotHoldTheRack(t *testing.T) {
	r, _ := idleRack(t, "stlfile")
	pipe := filepath.Join(t.TempDir(), "pipe.stl")
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Skip(err)
	}
	done := make(chan error, 1)
	go func() {
		err := r.Set(stlPath, pipe)
		_, _ = r.Controls() //nolint:errcheck // that it answers is what is asked
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Error("a pipe was read as an STL file")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the rack is held by the pipe")
	}
}
