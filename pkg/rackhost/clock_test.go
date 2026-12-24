package rackhost

import (
	"math"
	"testing"
)

// strikesHeard has the Keys tell when each note is struck, in seconds.
func strikesHeard(s *sound) *[]float64 {
	var out []float64
	heard := s.keys.struck
	s.keys.struck = func(midi, at int, vel float64, dur int) {
		out = append(out, float64(at)/sampleRate)
		if heard != nil {
			heard(midi, at, vel, dur)
		}
	}
	return &out
}

// TestTheClockDoesNotDrift runs the arpeggiator and the LFO on CLOCK, with the
// Matrix stopped, for four minutes, and has them where the tempo says.
func TestTheClockDoesNotDrift(t *testing.T) {
	const bpm, minutes = 97, 4
	r := newRack(t)
	set(t, r, "tm-run", "0", "tm-clock", "1", "tm-tempo", "97", "syn-lfon", "4", "syn-lfod", "0.2", "syn-arp", "up", "syn-arpr", "8")
	s := r.sound
	struck := strikesHeard(s)
	from := s.keys.clock
	s.keys.down(60, 0)
	first := s.mat.clockNow().Beats
	l, rt := make([]float32, sampleRate/10), make([]float32, sampleRate/10)
	for range minutes * 600 {
		s.render(l, rt)
	}
	beat := 60.0 / bpm
	start := float64(from)/sampleRate - first*beat
	worst := 0.0
	for _, at := range *struck {
		n := (at - start) / (beat / 2)
		worst = math.Max(worst, math.Abs(n-math.Round(n))*beat/2)
	}
	if n := len(*struck); n < 2*bpm*minutes-2 || worst > 1.0/sampleRate {
		t.Errorf("%d notes, the worst %.3f ms off the beat", n, worst*1000)
	}
	c := s.mat.clockNow()
	if off := math.Abs(s.keys.p.LFO.Late(c, s.keys.lfoPh)); off > 1e-3 {
		t.Errorf("the LFO is %v of a swing off after %d minutes", off, minutes)
	}
	t.Logf("%d notes, worst %.4f ms; clock at %.3f beats, want %.3f", len(*struck), worst*1000, c.Beats-first, float64(s.keys.clock-from)/sampleRate/beat)
}

// TestDuckTurnsTheRestDown plays a steady note under a bass drum on each beat.
func TestDuckTurnsTheRestDown(t *testing.T) {
	level := func(amount string) (near, far float64) {
		r := newRack(t)
		set(t, r, "syn-preset", "organ", "tm-tempo", "60", "tm-duckr", "0.2", "tm-duck", amount, "rhythm-lvl", "0")
		s := r.sound
		s.mat.clear()
		for b := range 16 {
			s.mat.drum[4*b][0] = true
		}
		s.mat.armed = true
		s.keys.down(57, 0)
		x := loopRun(s, 3)
		// Around the beat at 2 s, and half way to the next.
		return rmsOf(x[2*sampleRate+300 : 2*sampleRate+1200]), rmsOf(x[2*sampleRate+sampleRate/2 : 2*sampleRate+sampleRate/2+4800])
	}
	_, flat := level("0")
	near, far := level("1")
	if near > flat/4 || math.Abs(far/flat-1) > 0.02 {
		t.Errorf("ducked: %v at the hit and %v after, of %v", near, far, flat)
	}
	near, far = level("-1")
	if far > flat/50 || near < flat*0.7 {
		t.Errorf("gated: %v at the hit and %v after, of %v", near, far, flat)
	}
}

func rmsOf(x []float32) float64 {
	sum := 0.0
	for _, v := range x {
		sum += float64(v) * float64(v)
	}
	return math.Sqrt(sum / float64(len(x)))
}
