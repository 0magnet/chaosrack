package audiosrc

import (
	"testing"
	"time"
)

var _ Source = (*Silence)(nil)

func TestSilenceDeliversZerosByTheClock(t *testing.T) {
	t0 := time.Unix(100, 0)
	now := t0
	s := &Silence{Rate: 1000, Now: func() time.Time { return now }}
	l, r := make([]float32, 64), make([]float32, 64)
	for i := range l {
		l[i], r[i] = 1, 1
	}
	if n := s.DrainStereo(l, r); n != 0 {
		t.Fatalf("first drain = %d, want 0", n)
	}
	now = t0.Add(20 * time.Millisecond)
	if n := s.DrainStereo(l, r); n != 20 {
		t.Fatalf("drain after 20ms at 1 kHz = %d, want 20", n)
	}
	if l[0] != 0 || r[19] != 0 || l[20] != 1 {
		t.Fatalf("drained samples not zeroed in place: %v %v %v", l[0], r[19], l[20])
	}
	now = t0.Add(time.Second)
	if n := s.DrainStereo(l, r); n != 64 {
		t.Fatalf("drain after a long gap = %d, want the slice, 64", n)
	}
	if !s.Ready() || s.Err() != nil || s.SampleRate() != 1000 {
		t.Fatal("silence should be ready, without error, at its rate")
	}
}
