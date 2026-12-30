package rackhost

import (
	"image/gif"
	"os"
	"strings"
	"testing"
	"time"
)

// RECORD takes the scene and STOP writes it out as a GIF in the working
// directory; the counter runs while it records and the log says what it came
// out as.
func TestRecordWritesATake(t *testing.T) {
	t.Chdir(t.TempDir())
	r, c := idleRack(t, "lorenz")
	set(t, r, recordGIFSwitch, "1")
	r.mu.Lock()
	r.press("btn rec-btn")
	r.mu.Unlock()
	for range 24 { // at its own speed: a take behind drops frames, and the test draws faster than that
		watch(t, r, c, 0.05)
		time.Sleep(50 * time.Millisecond)
	}
	r.mu.Lock()
	counter := ledText(r, "rec-status")
	r.press("btn rec-stop-btn")
	r.mu.Unlock()
	if counter != "00:00:01" {
		t.Errorf("after a second the counter reads %q", counter)
	}
	deadline := time.Now().Add(10 * time.Second)
	saved := ""
	for saved == "" && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
		r.mu.Lock()
		saved = r.recSaved
		r.mu.Unlock()
	}
	if saved == "" {
		t.Fatal("the take was never written")
	}
	f, err := os.Open(saved)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close() //nolint:errcheck // read-only
	g, err := gif.DecodeAll(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Image) < 8 || g.Config.Width != recordWideLeast {
		t.Errorf("the take is %d frames %d wide, want a second's at %d", len(g.Image), g.Config.Width, recordWideLeast)
	}
	r.mu.Lock()
	log := ledText(r, "rec-log")
	r.mu.Unlock()
	if !strings.HasPrefix(log, "GIF  00:00:01  ") {
		t.Errorf("the log reads %q", log)
	}
}
