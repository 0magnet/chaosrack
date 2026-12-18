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
