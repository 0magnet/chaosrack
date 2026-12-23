package attractor

import (
	"math"
	"testing"
)

func TestSoundFitStated(t *testing.T) {
	for link, want := range map[string]bool{
		"takens":                       false,
		"takens&rot=1,2,3":             false,
		"takens&z=20":                  true,
		"takens&z=20&op=1":             false, // made from a view that was fitted
		"takens&p.gain=20":             true,
		"takens&p.takens-gain=20":      true,
		"takens&p.win=40":              false,
		"stereo&p.vg=2":                true,
		"recurrence&p.rec-eps=0.2":     true,
		"recurrence&p.rec-win=200&s=2": false,
	} {
		if got := SoundFitStated(link); got != want {
			t.Errorf("SoundFitStated(%q) = %v, want %v", link, got, want)
		}
	}
}

// A louder sound gets its room within a few frames, a beat does not move the
// view, and a sound that has become quieter is closed in on after a while.
func TestSoundFitFollowsTheLoudness(t *testing.T) {
	var f SoundFit
	if got := f.Follow(0, 1); got != 0 {
		t.Fatalf("with no sound yet the room is %v", got)
	}
	for range 300 {
		f.Follow(0.1, 1)
	}
	if got := f.Follow(0.1, 1); math.Abs(got-0.1) > 1e-6 {
		t.Fatalf("a steady 0.1 has room %v", got)
	}
	for range 12 {
		f.Follow(0.25, 1)
	}
	if got := f.Follow(0.25, 1); got < 0.24 {
		t.Errorf("a fifth of a second after a louder sound its room is %v of 0.25", got)
	}
	// A beat twice a second, with a tenth of its loudness between.
	low, high := math.Inf(1), 0.0
	for i := range 600 {
		now := 0.025
		if i%30 < 4 {
			now = 0.25
		}
		got := f.Follow(now, 1)
		low, high = min(low, got), max(high, got)
	}
	if high/low > 1.05 {
		t.Errorf("the view pumps with the beat, between %v and %v", low, high)
	}
	for range 180 {
		f.Follow(0.025, 1)
	}
	if got := f.Follow(0.025, 1); got > 0.05 {
		t.Errorf("three seconds after the last beat the room is %v for 0.025", got)
	}
	if held := f.room; f.Follow(0, 60) != held || f.Follow(0.02, 0) != held {
		t.Error("silence or a paused rack moved the view")
	}
}

// The first stroke of a note is much louder than the rest, which is what is to
// fill the view.
func TestSoundFitForgetsTheFirstStroke(t *testing.T) {
	var f SoundFit
	for i := range 72 {
		f.Follow(0.1+0.9*math.Pow(0.7, float64(i)), 1)
	}
	if got := f.room; got > 0.13 {
		t.Errorf("a second into a note of 0.1 its room is %v", got)
	}
}

func TestSpectroViewShowsWhatSounds(t *testing.T) {
	ctl := NewSpectroControls()
	ctl.Apply()
	const width, rows, sr = 2048, 512, 48000
	var s SpectroView
	column := func(lit int) []byte {
		col := make([]byte, 4*rows)
		for i := range lit {
			col[4*i] = 255
		}
		return col
	}
	for range 100 {
		s.Column(column(0), [3]byte{})
	}
	s.Column(column(rows), [3]byte{}) // a click some time before
	for range 200 {
		s.Column(column(0), [3]byte{})
	}
	s.Column(column(rows), [3]byte{}) // a stroke
	for range 400 {
		s.Column(column(100), [3]byte{})
	}
	wide, high := s.Part(ctl, width, rows, sr, 1)
	if want := 401.0 / width; math.Abs(wide-want) > 1e-9 {
		t.Errorf("it shows %v of the time, want the %v since the sound began", wide, want)
	}
	if want := 115.0 / rows; math.Abs(high-want) > 1e-9 {
		t.Errorf("it shows %v of the frequencies, want %v", high, want)
	}
	for range width {
		s.Column(column(0), [3]byte{})
	}
	s.Part(ctl, width, rows, sr, 1)
	s.Column(column(100), [3]byte{})
	perSecond := float64(sr) / float64(SpectroStep())
	if wide, _ = s.Part(ctl, width, rows, sr, 1); math.Abs(wide-spectroSecondsLeast*perSecond/width) > 1e-9 {
		t.Errorf("a new sound after a silence is shown in %v of the time", wide)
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
