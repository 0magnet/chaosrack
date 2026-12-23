package canvasrack

import (
	"context"
	"testing"
	"time"
)

// A key held on the Keys comes out of AudioOut as sound, and nothing comes
// out before it.
func TestAKeyComesOutOfAudioOut(t *testing.T) {
	r, err := New(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go r.outRun(ctx)
	frames := make([]float32, 2*1024)
	peak := func() float32 {
		var p float32
		for _, v := range frames {
			p = max(p, v, -v)
		}
		return p
	}
	r.AudioOut(frames)
	if p := peak(); p != 0 {
		t.Fatalf("sound before a key: peak %v", p)
	}
	if !r.Rack().KeyPlay("z", true) {
		t.Fatal("z played nothing")
	}
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		// The panel looking is what tells the speaker there is sound.
		if _, err := r.Rack().PictureChanges(0); err != nil {
			t.Fatal(err)
		}
		if r.AudioOut(frames) > 0 && peak() > 0 {
			return
		}
	}
	t.Fatal("no sound out while z is held")
}

// An audio model draws the Keys the rack plays while the page hands in no
// audio, and only what it hands in once it does.
func TestTheModelsHearTheKeys(t *testing.T) {
	r, err := New(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go r.outRun(ctx)
	go r.audioRun(ctx)
	if err := r.Rack().ModelSelect("xy"); err != nil {
		t.Fatal(err)
	}
	r.Rack().KeyPlay("z", true)
	frames := make([]float32, 2*1024)
	lit := func() bool {
		if _, err := r.Rack().PictureChanges(0); err != nil {
			t.Fatal(err)
		}
		r.AudioOut(frames)
		m, err := r.Rack().Scene(200, 200, 1)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for i := 0; i < len(m.Px); i += 3 {
			if max(m.Px[i], m.Px[i+1], m.Px[i+2]) > 60 {
				n++
			}
		}
		return n > 50
	}
	until := func(want bool, what string) {
		t.Helper()
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
			if lit() == want {
				return
			}
			if !want {
				r.AudioIn(make([]float32, 960))
			}
		}
		t.Error(what)
	}
	until(true, "a held key draws nothing on the XY")
	until(false, "the XY draws the Keys over the silence the page hands in")
}
