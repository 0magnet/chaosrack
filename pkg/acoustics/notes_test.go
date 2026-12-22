package acoustics

import (
	"math"
	"slices"
	"testing"
)

// noteTone is a sum of sines at MIDI keys, each of amplitude amp.
func noteTone(rate, n int, amp float64, keys ...float64) []float32 {
	x := make([]float32, n)
	for _, k := range keys {
		hz := 440 * math.Pow(2, (k-69)/12)
		for i := range x {
			x[i] += float32(amp * math.Sin(2*math.Pi*hz*float64(i)/float64(rate)))
		}
	}
	return x
}

func noteBin(key int) int { return (key - NoteLow) * NoteSteps }

// A sine on a note reads its own level there at every rate and in every
// octave, and next to nothing three semitones away.
func TestANoteReadsItsLevel(t *testing.T) {
	for _, rate := range []int{24000, 44100, 48000} {
		a := NewNoteAnalyzer(rate)
		out := make([]float64, NoteBins)
		for key := NoteLow; key < NoteLow+12*NoteOctaves; key += 5 {
			a.Reset()
			a.Push(noteTone(rate, rate, 0.5, float64(key)))
			a.Levels(out)
			b := noteBin(key)
			if d := out[b] + 6.02; math.Abs(d) > 0.3 {
				t.Errorf("%d Hz, key %d: reads %.2f dB off", rate, key, d)
			}
			// Below about C2 the window is capped, and a note is wider.
			if key >= 36 {
				for _, o := range []int{-3, 3} {
					if j := b + o*NoteSteps; j >= 0 && j < NoteBins && out[j] > out[b]-30 {
						t.Errorf("%d Hz, key %d: %+d semitones is only %.1f dB down", rate, key, o, out[b]-out[j])
					}
				}
			}
		}
	}
}

// The three notes of a chord are three peaks, in every octave from C2, and
// how the signal was cut into blocks makes no difference.
func TestAChordIsItsNotes(t *testing.T) {
	const rate = 48000
	for _, root := range []int{36, 48, 60, 72, 84} {
		x := noteTone(rate, rate, 0.2, float64(root), float64(root+4), float64(root+7))
		whole, parts := NewNoteAnalyzer(rate), NewNoteAnalyzer(rate)
		whole.Push(x)
		for i := 0; i < len(x); i += 777 {
			parts.Push(x[i:min(i+777, len(x))])
		}
		a, b := make([]float64, NoteBins), make([]float64, NoteBins)
		whole.Levels(a)
		parts.Levels(b)
		if !slices.Equal(a, b) {
			t.Errorf("root %d: the blocks changed the reading", root)
		}
		want := []int{noteBin(root), noteBin(root + 4), noteBin(root + 7)}
		if got := NotePeaks(nil, a, 20, 8); !slices.Equal(got, want) {
			t.Errorf("root %d: peaks at %v, want %v", root, got, want)
		}
		if got := NotePeaks(nil, a, 20, 2); len(got) != 2 {
			t.Errorf("root %d: %d peaks where 2 were asked for", root, len(got))
		}
	}
}

// Silence reads the floor and has no notes, and a tone above the top octave
// does not fold down into it.
func TestNothingToHear(t *testing.T) {
	a := NewNoteAnalyzer(48000)
	out := make([]float64, NoteBins)
	a.Levels(out)
	if slices.Max(out) != NoteFloorDB || len(NotePeaks(nil, out, 60, 8)) != 0 {
		t.Errorf("silence reads %.1f dB", slices.Max(out))
	}
	x := make([]float32, 48000)
	for i := range x {
		x[i] = float32(math.Sin(2 * math.Pi * 15000 * float64(i) / 48000))
	}
	a.Push(x)
	a.Levels(out)
	if m := slices.Max(out); m > -55 {
		t.Errorf("15 kHz reads %.1f dB somewhere on the scale", m)
	}
}

func BenchmarkNoteLevels(b *testing.B) {
	a := NewNoteAnalyzer(48000)
	out := make([]float64, NoteBins)
	for b.Loop() {
		a.Levels(out)
	}
}

func BenchmarkNotePush(b *testing.B) {
	a := NewNoteAnalyzer(48000)
	x := make([]float32, 800) // a frame's worth
	for b.Loop() {
		a.Push(x)
	}
}
