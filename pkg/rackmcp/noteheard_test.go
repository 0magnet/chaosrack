package rackmcp

import (
	"context"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/notesched"
)

// A screenshot after notes_play waits for the first note, and no longer
// than noteHeardWaitMost for one sent far ahead.
func TestScreenshotWaitsForTheFirstNote(t *testing.T) {
	h := &noteHeard{}
	sent := time.Now()
	h.set(sent, []notesched.Note{{Start: 0.5}, {Start: 0.2}})
	h.wait(context.Background())
	if d := time.Since(sent); d < 200*time.Millisecond+noteHeardAfter || d > time.Second {
		t.Errorf("waited %v", d)
	}
	h.set(time.Now(), []notesched.Note{{Start: 60}})
	start := time.Now()
	h.wait(context.Background())
	if d := time.Since(start); d > noteHeardWaitMost+500*time.Millisecond {
		t.Errorf("waited %v for a note a minute out", d)
	}
}
