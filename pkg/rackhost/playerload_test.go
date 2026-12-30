package rackhost

import (
	"path/filepath"
	"testing"
)

// LOAD on the Player asks for a file, and plays what is named.
func TestThePlayerLoadsAFile(t *testing.T) {
	r := presetRack(t, mapStore{})
	r.mu.Lock()
	r.press("btn " + playerLoad)
	r.mu.Unlock()
	if id, _, ok := r.Prompt(); !ok || id != midiPath {
		t.Fatalf("LOAD asks for %q", id)
	}
	if err := r.Set(midiPath, filepath.Join(t.TempDir(), "none.mid")); err == nil {
		t.Error("a file that is not there is loaded")
	}
}
