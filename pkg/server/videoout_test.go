//go:build !js

package server

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/rackhost"
)

type speakerAbsent struct{}

func (speakerAbsent) Play() error { return errors.New("no sound server") }
func (speakerAbsent) Pause()      {}

// With no sound server, a video out that carries sound still gets the
// rack's sound, at its rate.
func TestSpeakerPacedFillsWithoutHost(t *testing.T) {
	r, err := rackhost.New()
	if err != nil {
		t.Fatal(err)
	}
	rackVideoSound = true
	defer func() { rackVideoSound = false }()
	var mu sync.Mutex
	samples, loud := 0, float32(0)
	r.AudioTapSet(func(left, _ []float32) {
		mu.Lock()
		defer mu.Unlock()
		samples += len(left)
		for _, v := range left {
			loud = max(loud, v)
		}
	})
	sp := speakerFor(r, speakerAbsent{})
	r.SetSpeaker(sp)
	for _, kv := range [][2]string{{"gen-x-wave", "0"}, {"gen-x-out", "1"}, {"gen-x-lvl", "50"}} {
		if err := r.Set(kv[0], kv[1]); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.SoundErr(); err != nil {
		t.Fatalf("sound error %v", err)
	}
	start := time.Now()
	time.Sleep(500 * time.Millisecond)
	mu.Lock()
	got, peak := samples, loud
	mu.Unlock()
	want := int(time.Since(start).Seconds() * float64(r.SampleRate()))
	if got < want*8/10 || got > want*12/10+r.SampleRate()/50 {
		t.Errorf("%d samples in %v, want about %d", got, time.Since(start), want)
	}
	if peak < 0.4 {
		t.Errorf("peak %v, want Gen 1 at about 0.5", peak)
	}
	if err := r.Set("gen-x-out", "0"); err != nil {
		t.Fatal(err)
	}
	if p := sp.(*speakerPaced); p.stop != nil {
		t.Error("the clock runs on after the rack went silent")
	}
}

// Stopping --video-out ends the writing and closes the output, with every
// frame that was written in it.
func TestVideoOutStops(t *testing.T) {
	out, size, fps := rackVideoOut, rackVideoSize, rackVideoFPS
	t.Cleanup(func() { rackVideoOut, rackVideoSize, rackVideoFPS = out, size, fps })
	rackVideoOut, rackVideoSize, rackVideoFPS = filepath.Join(t.TempDir(), "out.rgb"), "32x24", 30
	r, err := rackhost.New()
	if err != nil {
		t.Fatal(err)
	}
	stop, err := videoOutStart(r)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Scene(32, 24, 1); err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond)
	stop()
	st, err := os.Stat(rackVideoOut)
	if err != nil {
		t.Fatal(err)
	}
	if n := st.Size(); n == 0 || n%(3*32*24) != 0 {
		t.Errorf("%d bytes were written, not whole frames", n)
	}
	time.Sleep(200 * time.Millisecond)
	if later, err := os.Stat(rackVideoOut); err != nil || later.Size() != st.Size() {
		t.Errorf("still written to after stop: %v, %v", later, err)
	}
	stop() // a second stop is nothing
}
