package listen

import (
	"math"
	"slices"
	"testing"
)

const testRate = 48000

// silent is a capture of n seconds of nothing, starting at clock time start.
func silent(secs, start float64) Capture {
	n := int(secs * testRate)
	return Capture{Rate: testRate, Start: start, L: make([]float32, n), R: make([]float32, n)}
}

// pluck adds, at clock time at, a tone of the keys given, held secs with a
// 2 ms attack and an exponential fall, each with three harmonics.
func pluck(c Capture, at, secs, level float64, keys ...int) {
	from := int(math.Round((at - c.Start) * testRate))
	for i := 0; i < int(secs*testRate) && from+i < len(c.L); i++ {
		t := float64(i) / testRate
		env := min(t/0.002, 1) * math.Exp(-t*3)
		var v float64
		for _, k := range keys {
			f := keyHz(float64(k))
			v += math.Sin(2*math.Pi*f*t) + 0.5*math.Sin(4*math.Pi*f*t) + 0.25*math.Sin(6*math.Pi*f*t)
		}
		v *= level * env / float64(len(keys))
		c.L[from+i] += float32(v)
		c.R[from+i] += float32(v)
	}
}

// hit adds, at clock time at, a burst of noise falling away in 40 ms, as a
// drum is.
func hit(c Capture, at float64) {
	from := int(math.Round((at - c.Start) * testRate))
	seed := uint32(12345 + from) //nolint:gosec // a test's noise seed
	for i := 0; i < testRate/5 && from+i < len(c.L); i++ {
		seed = seed*1664525 + 1013904223
		v := (float64(seed>>8)/float64(1<<24)*2 - 1) * 0.5 * math.Exp(-float64(i)/testRate/0.04)
		c.L[from+i] += float32(v)
		c.R[from+i] += float32(v)
	}
}

func TestOnsetsAreWhereTheHitsAre(t *testing.T) {
	c := silent(3, 10)
	want := []float64{10.25, 10.6, 11.1, 11.5, 12.05, 12.4}
	for _, at := range want {
		hit(c, at)
	}
	rep := Hear(c, nil)
	if len(rep.Onsets) != len(want) {
		t.Fatalf("heard %d onsets, %v; want %d", len(rep.Onsets), rep.Onsets, len(want))
	}
	for i, o := range rep.Onsets {
		if d := math.Abs(o.At - want[i]); d > 0.002 {
			t.Errorf("onset %d at %.4f, want %.4f (%.1f ms off)", i, o.At, want[i], d*1000)
		}
		if o.Strength <= 0.3 || o.Strength > 1 {
			t.Errorf("onset %d strength %.2f", i, o.Strength)
		}
	}
}

func TestATuneIsHeardAsItsNotes(t *testing.T) {
	c := silent(2.5, 0)
	keys := []int{60, 64, 67, 72, 45}
	for i, k := range keys {
		pluck(c, 0.1+0.45*float64(i), 0.44, 0.4, k)
	}
	rep := Hear(c, nil)
	if len(rep.Onsets) != len(keys) {
		t.Fatalf("heard %d onsets %v", len(rep.Onsets), rep.Onsets)
	}
	var heard []int
	for _, n := range rep.Notes {
		if n.Salience == 1 {
			heard = append(heard, n.Key)
		}
	}
	if !slices.Equal(heard, keys) {
		t.Errorf("heard %v, played %v (%+v)", heard, keys, rep.Notes)
	}
}

func TestAChordIsNamed(t *testing.T) {
	for _, c := range []struct {
		keys []int
		name string
	}{
		{[]int{60, 64, 67}, "C"},
		{[]int{57, 60, 64}, "Am"},
		{[]int{55, 59, 62, 65}, "G7"},
		{[]int{69}, "A"},
	} {
		s := silent(1, 0)
		pluck(s, 0.05, 0.9, 0.5, c.keys...)
		rep := Hear(s, nil)
		if rep.Chord != c.name {
			t.Errorf("%v: chord %q, want %q (chroma %.2f)", c.keys, rep.Chord, c.name, rep.Chroma)
		}
		var found []int
		for _, n := range rep.Notes {
			found = append(found, n.Key)
		}
		slices.Sort(found)
		if !slices.Equal(found, c.keys) {
			t.Errorf("%v: notes %v, onsets %v", c.keys, found, rep.Onsets)
		}
	}
}

func TestTempoIsTheHitsRate(t *testing.T) {
	for _, bpm := range []float64{90, 120, 150, 174} {
		c := silent(8, 0)
		for at := 0.2; at < 7.8; at += 60 / bpm {
			hit(c, at)
		}
		if got := Hear(c, nil).TempoBPM; math.Abs(got-bpm) > 2 {
			t.Errorf("%g bpm heard as %g", bpm, got)
		}
	}
	if got := Hear(silent(2, 0), nil).TempoBPM; got != 0 {
		t.Errorf("silence has a tempo of %g", got)
	}
}

func TestLevelsClippingAndSilence(t *testing.T) {
	c := silent(2, 5)
	// A full-scale square from 0.5 s to 0.7 s, then nothing.
	for i := testRate / 2; i < testRate*7/10; i++ {
		v := float32(1)
		if (i/48)%2 == 1 {
			v = -1
		}
		c.L[i], c.R[i] = v, v
	}
	rep := Hear(c, nil)
	if len(rep.Clipping) != 1 || math.Abs(rep.Clipping[0].From-5.5) > 0.001 || math.Abs(rep.Clipping[0].To-5.7) > 0.001 {
		t.Errorf("clipping %v", rep.Clipping)
	}
	if len(rep.Silence) != 2 || math.Abs(rep.Silence[0].To-5.5) > 0.011 || math.Abs(rep.Silence[1].From-5.7) > 0.011 {
		t.Errorf("silence %v", rep.Silence)
	}
	if len(rep.Envelope.RMS) != 40 || len(rep.Envelope.Peak) != 40 {
		t.Fatalf("envelope %d, %d steps", len(rep.Envelope.RMS), len(rep.Envelope.Peak))
	}
	if rep.Envelope.Peak[11] != 1 || math.Abs(rep.Envelope.RMS[11]-1) > 1e-6 || rep.Envelope.RMS[0] != 0 {
		t.Errorf("envelope at 0.55 s: rms %g peak %g", rep.Envelope.RMS[11], rep.Envelope.Peak[11])
	}
}

func TestSentIsComparedWithHeard(t *testing.T) {
	c := silent(3, 100)
	// Sent four, of which one is heard 20 ms late, one never, and one hit
	// heard that was not sent.
	hit(c, 100.5)
	pluck(c, 101.02, 0.4, 0.4, 64)
	hit(c, 102.5)
	sent := []Sent{{At: 100.5, Key: 36, Drum: true}, {At: 101.0, Key: 64}, {At: 101.0, Key: 76}, {At: 102.0, Key: 38, Drum: true}}
	rep := Hear(c, sent)
	cmp := rep.Compared
	if cmp == nil {
		t.Fatal("no comparison")
	}
	if len(cmp.Matched) != 3 || len(cmp.Missing) != 1 || cmp.Missing[0].Key != 38 || len(cmp.Extra) != 1 || math.Abs(cmp.Extra[0].At-102.5) > 0.002 {
		t.Fatalf("compared %+v", cmp)
	}
	for _, m := range cmp.Matched {
		want := 0.0
		if m.Key != 36 {
			want = 20
		}
		if math.Abs(m.LateMS-want) > 2 {
			t.Errorf("key %d late %.1f ms, want %g", m.Key, m.LateMS, want)
		}
		if m.Key == 64 && (m.PitchHeard == nil || !*m.PitchHeard) || m.Key == 36 && m.PitchHeard != nil {
			t.Errorf("key %d pitch heard %v", m.Key, m.PitchHeard)
		}
	}
	// E5 sent with E4 shares its pitch class, so it is counted heard.
	if cmp.PitchMissed != 0 {
		t.Errorf("pitch missed %d", cmp.PitchMissed)
	}
}

func TestSpectrogramShowsATone(t *testing.T) {
	c := silent(1, 0)
	for i := range c.L {
		v := float32(0.5 * math.Sin(2*math.Pi*1000*float64(i)/testRate))
		if i >= testRate/2 {
			v = 0
		}
		c.L[i], c.R[i] = v, v
	}
	sp := SpectrogramOf(c, 0, 1, 20, 64)
	row1k := int(float64(sp.Rows) * math.Log(1000/sp.LowHz) / math.Log(sp.HighHz/sp.LowHz))
	bright, at := float32(0), 0
	for r := range sp.Rows {
		if v := sp.Level[r*sp.Cols+5]; v > bright {
			bright, at = v, r
		}
	}
	if at < row1k-1 || at > row1k+1 || bright < 0.9 {
		t.Errorf("the tone is at row %d (%.2f), want %d", at, bright, row1k)
	}
	if v := sp.Level[at*sp.Cols+15]; v > 0.05 {
		t.Errorf("silence drawn at %.2f", v)
	}
}

func TestNoteNames(t *testing.T) {
	for k, want := range map[int]string{60: "C4", 69: "A4", 21: "A0", 61: "C#4", 127: "G9"} {
		if got := NoteName(k); got != want {
			t.Errorf("%d is %s, want %s", k, got, want)
		}
	}
}
