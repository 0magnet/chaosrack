package attractor

import (
	"math"
	"testing"
)

func TestSoundLevelStated(t *testing.T) {
	for link, want := range map[string]bool{
		"takens":                       false,
		"takens&rot=1,2,3":             false,
		"recurrence&z=20":              true,
		"recurrence&z=20&op=1":         false, // made from a view that was leveled
		"takens&p.gain=20":             false,
		"recurrence&p.rec-eps=0.2":     true,
		"recurrence&p.rec-win=200&s=2": false,
	} {
		if got := SoundLevelStated(link); got != want {
			t.Errorf("SoundLevelStated(%q) = %v, want %v", link, got, want)
		}
	}
}

// The first sound is given its room at once and the frame holds from there, for
// a note, whose stroke is much louder than the rest, and for any sound within it.
// One that stays outside is given room once.
func TestSoundFrameHolds(t *testing.T) {
	stroke := func(i int, top, fade float64) float32 { return float32(0.03 + top*math.Pow(fade, float64(i))) }
	for _, top := range []float64{0.28, 0.6} { // a key, and a chord
		var f SoundFrame
		for range 100 { // the rack is quiet as it opens
			f.Take(0, 1)
		}
		first := f.Take(stroke(0, top, 1), 1)
		if want := max(soundFrameStart, stroke(0, top, 1)); first*soundFrameEdge < want {
			t.Errorf("a first note at %v is framed for %v", want, first)
		}
		for _, fade := range []float64{0.9, 0.9, 0.9, 0.985} { // three taps and a held key
			for i := range 200 {
				if got := f.Take(stroke(i, top, fade), 1); got != first {
					t.Fatalf("a note moved the frame from %v to %v", first, got)
				}
			}
		}
	}
	var f SoundFrame
	for range 60 {
		f.Take(0.05, 1)
	}
	moves, last := 0, f.Take(0, 1)
	for i := range 6000 {
		peak := float32(0.4)
		if i%30 > 20 {
			peak = 0.05
		}
		if got := f.Take(peak, 1); got != last {
			moves, last = moves+1, got
		}
	}
	if moves != 1 || math.Abs(float64(last)-0.48) > 1e-3 {
		t.Errorf("music at 0.4 moved the frame %d times, to %v", moves, last)
	}
	for range 6000 {
		f.Take(0.01, 1)
	}
	if f.level != last {
		t.Errorf("the frame closed in to %v on a quiet sound", f.level)
	}
}

// With no signal the beam is blanked, or a spot, and a figure that sounds is left
// as it is.
func TestTheBeamAtRest(t *testing.T) {
	still := Figure{Kind: FigurePath, Points: make([][3]float64, 100)}
	if got := still.BeamRested(0, false); len(got.Points) != 0 {
		t.Errorf("blanked, the beam is drawn with %d points", len(got.Points))
	}
	if got := still.BeamRested(0, true); got.Kind != FigurePoints || len(got.Points) != 1 {
		t.Errorf("shown, the beam is %d points of kind %v, want a spot", len(got.Points), got.Kind)
	}
	if got := still.BeamRested(0.01, false); len(got.Points) != 100 {
		t.Errorf("of a quiet sound's figure %d points are left", len(got.Points))
	}
}

// The opening view shows the same stretch of time whatever sounds, and no more
// than there is.
func TestSpectroOpenedIsAStretchOfTime(t *testing.T) {
	NewSpectroControls().Apply()
	const sr = 48000
	perSecond := float64(sr) / float64(SpectroStep())
	if got, want := SpectroOpened(1<<20, sr), spectroSeconds*perSecond/(1<<20); math.Abs(got-want) > 1e-9 {
		t.Errorf("it shows %v of the picture, want %v", got, want)
	}
	if got := SpectroOpened(16, sr); got != 1 {
		t.Errorf("of a short picture it shows %v", got)
	}
}

// With its threshold a share of the sound's own swing, a quiet sound has the
// plot of a loud one.
func TestRecurrenceLeveledIsTheSameAtAnyVolume(t *testing.T) {
	plot := func(volume float64, leveled bool) (float64, []byte) {
		x := make([]float32, 9600)
		for i := range x {
			s := float64(i) / 48000 * 2 * math.Pi
			x[i] = float32(volume * (math.Sin(220*s) + math.Sin(277*s)) / 2)
		}
		r := NewRecurrence()
		r.Leveled = leveled
		if !r.FromAudio(x, len(x), 48000, 8) {
			t.Fatal("no plot")
		}
		res, _ := r.MeasureRQA()
		return res.RR, append([]byte(nil), r.Matrix()...)
	}
	loud, m := plot(0.5, true)
	quiet, n := plot(0.01, true)
	if loud < 0.02 || loud > 0.2 {
		t.Errorf("%.0f%% of the plot is lit", 100*loud)
	}
	if math.Abs(loud-quiet) > 0.002 || len(m) != len(n) {
		t.Errorf("%.3f of a loud plot is lit and %.3f of a quiet one", loud, quiet)
	}
	if full, _ := plot(0.01, false); full < 0.95 {
		t.Errorf("against full scale %.2f of a quiet plot is lit: it was a white square", full)
	}
}
