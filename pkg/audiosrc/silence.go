package audiosrc

import "time"

// Silence is a capture that is ready and quiet: what the rack hears when the
// Radio's power is off. It delivers zeros at its rate by the wall clock, so
// it can stand as the bus's clock as a live capture does.
type Silence struct {
	Rate int
	// Now is the clock, time.Now when nil.
	Now  func() time.Time
	last time.Time
}

// silenceSampleRate is the rate a Silence without one delivers at.
const silenceSampleRate = 48000

func (s *Silence) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// due is how many samples have come due since the last drain, at most max.
func (s *Silence) due(maxSamples int) int {
	t := s.now()
	if s.last.IsZero() {
		s.last = t
		return 0
	}
	n := int(t.Sub(s.last).Seconds() * float64(s.SampleRate()))
	if n <= 0 {
		return 0
	}
	s.last = s.last.Add(time.Duration(float64(n) / float64(s.SampleRate()) * float64(time.Second)))
	return min(n, maxSamples)
}

// TimeDomain zeroes dst.
func (s *Silence) TimeDomain(dst []float32) []float32 { clear(dst); return dst }

// TimeDomainStereo zeroes l and r.
func (s *Silence) TimeDomainStereo(l, r []float32) { clear(l); clear(r) }

// Drain is the zeros due since the last drain.
func (s *Silence) Drain(dst []float32) int {
	n := s.due(len(dst))
	clear(dst[:n])
	return n
}

// DrainStereo is Drain into both channels.
func (s *Silence) DrainStereo(l, r []float32) int {
	n := s.due(min(len(l), len(r)))
	clear(l[:n])
	clear(r[:n])
	return n
}

// SampleRate is Rate, or 48 kHz without one.
func (s *Silence) SampleRate() int {
	if s.Rate > 0 {
		return s.Rate
	}
	return silenceSampleRate
}

// Channels is two.
func (s *Silence) Channels() int { return 2 }

// Ready is true: silence needs nothing to start.
func (s *Silence) Ready() bool { return true }

// Err is nil.
func (s *Silence) Err() error { return nil }

// Close does nothing.
func (s *Silence) Close() {}
