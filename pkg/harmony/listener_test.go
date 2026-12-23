package harmony

import (
	"math"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/acoustics"
)

// piano is n samples from sample from of keys sounding with six overtones.
func piano(from, n int, amp float64, keys ...int) []float32 {
	x := make([]float32, n)
	for _, k := range keys {
		hz := 440 * math.Pow(2, float64(k-69)/12)
		for i := range x {
			for h := 1.0; h <= 6; h++ {
				x[i] += float32(amp / math.Pow(h, 1.2) * math.Sin(2*math.Pi*hz*h*float64(from+i)/48000+h))
			}
		}
	}
	return x
}

// listen has l hear secs of keys, and answers how many chords settled.
func listen(l *Listener, secs, amp float64, keys ...int) (chords int) {
	for f := range int(secs * 60) {
		l.Hear(piano(f*800, 800, amp, keys...), 48000)
		if l.Advance(1.0 / 60) {
			chords++
		}
	}
	return chords
}

func classes(keys ...int) (out [Classes]bool) {
	for _, k := range keys {
		out[k%12] = true
	}
	return out
}

func TestChordsAreMadeOut(t *testing.T) {
	for name, keys := range map[string][]int{
		"note": {60}, "low note": {45}, "fifth": {60, 67}, "major": {60, 64, 67}, "minor": {57, 60, 64},
		"seventh": {55, 59, 62, 65}, "diminished": {59, 62, 65}, "first inversion": {64, 67, 72}, "wide": {48, 64, 67, 76},
	} {
		for _, amp := range []float64{0.2, 0.01} {
			l := NewListener()
			listen(l, 0.6, amp, keys...)
			if got, want := l.Chord(), classes(keys...); got != want {
				t.Errorf("%s at %v is heard as %v, want %v (levels %.2f)", name, amp, got, want, l.Level)
			}
			if l.Lowest != keys[0]%12 {
				t.Errorf("%s's lowest note is heard as %d, want %d", name, l.Lowest, keys[0]%12)
			}
		}
	}
}

func TestAHeldChordSettlesOnceAndIsForgottenInSilence(t *testing.T) {
	l := NewListener()
	if n := listen(l, 2, 0.2, 60, 64, 67); n != 1 {
		t.Errorf("a held chord settled %d times", n)
	}
	for range 120 { // no samples at all
		l.Advance(1.0 / 60)
	}
	if l.Chord() != ([Classes]bool{}) || l.Level != ([Classes]float64{}) {
		t.Errorf("2 s later it still hears %v at %.3f", l.Chord(), l.Level)
	}
	if n := listen(l, 1, 0.2, 60, 64, 67); n != 1 {
		t.Errorf("struck again it settled %d times", n)
	}
}

func TestSilenceHasNoNotes(t *testing.T) {
	l := NewListener()
	l.Hear(make([]float32, 48000), 48000)
	if l.Advance(1) || l.Level != ([Classes]float64{}) || l.Lowest != -1 {
		t.Errorf("silence is heard as %v", l.Level)
	}
}

// The keys are told apart by octave, and none is lit that is not played.
func TestKeysAreToldApart(t *testing.T) {
	for _, keys := range [][]int{{60}, {72}, {60, 64, 67}, {48, 64, 71}} {
		l := NewListener()
		listen(l, 0.6, 0.2, keys...)
		for k, level := range l.Keys {
			if played := slices.Contains(keys, k+acoustics.NoteLow); played != (level > 0.5) {
				t.Errorf("%v: key %d is at %.2f", keys, k+acoustics.NoteLow, level)
			}
		}
	}
}
