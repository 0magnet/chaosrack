package attractor

import (
	"image"
	"testing"

	"github.com/0magnet/chaosrack/pkg/sstv"
)

// The receiver works only when there is something to receive for.
func TestSlowScanListens(t *testing.T) {
	for _, step := range []struct {
		send, receive string
		shown, want   bool
	}{
		{"off", "auto", false, false},
		{"", "", false, false},
		{"off", "auto", true, true},
		{"robot36", "auto", false, true},
		{"off", "free", false, true},
		{"off", "martin1", false, true},
	} {
		if got := SlowScanListens(step.send, step.receive, step.shown); got != step.want {
			t.Errorf("SEND %q, RECEIVE %q, the model on %v: %v", step.send, step.receive, step.shown, got)
		}
	}
}

func TestSlowScanCaption(t *testing.T) {
	r := &sstv.Receiver{}
	if got := SlowScanCaption(r, false); got != "standby" {
		t.Errorf("at rest it says %q", got)
	}
	if got := SlowScanCaption(r, true); got != "listening" {
		t.Errorf("before a picture it says %q", got)
	}
	s := &sstv.Sender{Take: func(w, h int) *image.RGBA { return image.NewRGBA(image.Rect(0, 0, w, h)) }}
	const rate = 48000
	out := make([]float32, rate)
	for second, want := range map[int]string{4: "Robot 8 38%", 10: "Robot 8"} {
		*r = sstv.Receiver{}
		s.Start(sstv.ModeOf("robot8"))
		for range second {
			s.Next(out, 1./rate)
			r.Hear(out, rate)
		}
		if got := SlowScanCaption(r, true); got != want {
			t.Errorf("after %d seconds it says %q, not %q", second, got, want)
		}
	}
}
