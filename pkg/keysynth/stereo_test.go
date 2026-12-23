package keysynth

import (
	"math"
	"slices"
	"testing"
)

const stereoRate = 48000

// stereoRun puts mid and side through s at p in blocks that are no whole
// number of anything.
func stereoRun(s *StereoSound, p Stereo, mid, side []float32) {
	for i := 0; i < len(mid); i += 500 {
		j := min(i+500, len(mid))
		s.Run(p, mid[i:j], side[i:j])
	}
}

func stereoSine(hz float64, n int) []float32 {
	out := make([]float32, n)
	for i := range out {
		out[i] = float32(0.5 * math.Sin(2*math.Pi*hz*float64(i)/stereoRate))
	}
	return out
}

func stereoPower(x []float32) float64 {
	sum := 0.0
	for _, y := range x {
		sum += float64(y) * float64(y)
	}
	return sum / float64(len(x))
}

func decibels(power, against float64) float64 { return 10 * math.Log10(power/against) }

func TestStereoAtRestTouchesNothing(t *testing.T) {
	x := stereoSine(440, 5000)
	mid, side := slices.Clone(x), slices.Clone(x)
	stereoRun(NewStereoSound(stereoRate), Stereo{ChorusRate: 1, PanRate: 1, Fan: 1}, mid, side)
	if !slices.Equal(mid, x) || !slices.Equal(side, x) {
		t.Error("the sound is changed with the chorus and the pan at 0")
	}
}

// Every partial keeps its level, left and right together and played as one,
// at every moment of the chorus and the pan: no notch passes over it.
func TestStereoKeepsTheLevelOfEveryPartial(t *testing.T) {
	const n, window = 6 * stereoRate, stereoRate / 10
	for _, p := range []Stereo{
		{Chorus: 1, ChorusRate: 0.4}, {Chorus: 1, ChorusRate: 3}, {Pan: 1, PanRate: 1},
		{Chorus: 1, ChorusRate: 0.4, Pan: 1, PanRate: 1},
	} {
		for _, hz := range []float64{60, 130, 261.6, 1000, 5000, 12000} {
			dry := stereoSine(hz, n)
			mid, side := slices.Clone(dry), make([]float32, n)
			stereoRun(NewStereoSound(stereoRate), p, mid, side)
			widest := 0.0
			for i := stereoRate; i+window <= n; i += window {
				d, m, s := stereoPower(dry[i:i+window]), stereoPower(mid[i:i+window]), stereoPower(side[i:i+window])
				widest = max(widest, s/m)
				if x := decibels(m+s, d); math.Abs(x) > 1 {
					t.Errorf("%+v: %g Hz is %.2f dB off", p, hz, x)
				}
				if p.Chorus > 0 && p.Pan > 0 {
					continue // the pan brings some of the chorus to the middle
				}
				if x := decibels(m, d); math.Abs(x) > 1 {
					t.Errorf("%+v: %g Hz is %.2f dB off with left and right as one", p, hz, x)
				}
			}
			if widest < 0.15 {
				t.Errorf("%+v: %g Hz has a side only %.3f of its middle", p, hz, widest)
			}
		}
	}
}

// The chorus's copy is the note itself, late by what it should be: nothing
// is added by reading between the samples.
func TestTheChorusCopyIsClean(t *testing.T) {
	p := Stereo{Chorus: 1, ChorusRate: 1}
	for _, hz := range []float64{100, 1000, 5000, 10000, 15000} {
		const n = 3 * stereoRate
		mid, side := stereoSine(hz, n), make([]float32, n)
		stereoRun(NewStereoSound(stereoRate), p, mid, side)
		off, size := 0.0, 0.0
		gain := StereoChorusWet / math.Sqrt(math.Sqrt(1+StereoChorusWet*StereoChorusWet))
		for i := stereoRate; i < n; i++ {
			at := float64(i) / stereoRate
			late := StereoChorusSeconds + p.ChorusDrift()*math.Sin(2*math.Pi*p.ChorusRate*at)
			want := gain * 0.5 * math.Sin(2*math.Pi*hz*(at-late))
			off += (float64(side[i]) - want) * (float64(side[i]) - want)
			size += want * want
		}
		if x := decibels(off, size); x > -70 {
			t.Errorf("%g Hz: what is not the note is at %.1f dB", hz, x)
		}
	}
}

// The pan turns the figure left against right and leaves its shape: every
// point keeps its distance from the middle, and from every other at the
// moment it is drawn.
func TestThePanKeepsTheShape(t *testing.T) {
	const n = 3 * stereoRate
	a, b := stereoSine(200, n), stereoSine(300, n)
	mid, side := slices.Clone(a), slices.Clone(b)
	stereoRun(NewStereoSound(stereoRate), Stereo{Pan: 1, PanRate: 0.5}, mid, side)
	turned := 0.0
	for i := range mid {
		was, is := math.Hypot(float64(a[i]), float64(b[i])), math.Hypot(float64(mid[i]), float64(side[i]))
		if math.Abs(was-is) > 1e-6 {
			t.Fatalf("sample %d is %g from the middle, was %g", i, is, was)
		}
		if was > 0.1 {
			d := math.Atan2(float64(side[i]), float64(mid[i])) - math.Atan2(float64(b[i]), float64(a[i]))
			turned = max(turned, math.Abs(math.Remainder(d, 2*math.Pi)))
		}
	}
	if math.Abs(turned-StereoPanAngle) > 0.01 {
		t.Errorf("the pan turns it %.3f either way, want %.3f", turned, StereoPanAngle)
	}
}

func TestThePanStaysBetweenTheSpeakers(t *testing.T) {
	for fan := 0.0; fan <= 1; fan += 0.25 {
		p := Stereo{Pan: 1, Fan: fan}
		if a := p.PanSwing() + fan*StereoFanAngle; a > math.Pi/4+1e-12 || p.PanSwing() <= 0.3 {
			t.Errorf("fan %g: swings %.3f, to %.3f", fan, p.PanSwing(), a)
		}
	}
}

// A knob thrown from one end to the other makes no step a slow sine does not
// have.
func TestStereoKnobsDoNotClick(t *testing.T) {
	const hz, n = 100.0, 8 * stereoRate
	s := NewStereoSound(stereoRate)
	mid, side := stereoSine(hz, n), make([]float32, n)
	settings := []Stereo{
		{ChorusRate: 0.4, PanRate: 0.1}, {Chorus: 1, ChorusRate: 0.4, PanRate: 0.1}, {Chorus: 1, ChorusRate: 3, PanRate: 0.1},
		{Chorus: 1, ChorusRate: 0.05, Pan: 1, PanRate: 1}, {ChorusRate: 0.05, Pan: 1, PanRate: 0.02},
		{ChorusRate: 0.4, PanRate: 1}, {Chorus: 0.5, ChorusRate: 1}, {},
	}
	for i := 0; i < n; i += 480 {
		p := settings[i/(stereoRate/3)%len(settings)]
		s.Run(p, mid[i:i+480], side[i:i+480])
	}
	// The second difference: a sine's is w squared of its peak, a click's its
	// whole height.
	w := 2 * math.Pi * hz / stereoRate
	for _, out := range [][]float32{mid, side} {
		for i := 2; i < n; i++ {
			d := math.Abs(float64(out[i]) - 2*float64(out[i-1]) + float64(out[i-2]))
			if d > 8*0.5*w*w {
				t.Fatalf("a click of %g at %.4f s", d, float64(i)/stereoRate)
			}
		}
	}
}

func TestFanPlaces(t *testing.T) {
	for _, c := range []struct {
		midis []int
		want  []float64
	}{
		{nil, []float64{}}, {[]int{60}, []float64{0}}, {[]int{60, 60}, []float64{0, 0}},
		{[]int{67, 60, 64}, []float64{-1, 1, 0}}, {[]int{60, 72, 60}, []float64{1, -1, 1}},
	} {
		if got := FanPlaces(c.midis); !slices.Equal(got, c.want) {
			t.Errorf("%v stand at %v, want %v", c.midis, got, c.want)
		}
	}
}

// Whatever the drift, the copy's pitch bends no more than it may.
func TestTheChorusBendsLittle(t *testing.T) {
	for _, rate := range []float64{0.05, 0.4, 3} {
		speed := 2 * math.Pi * rate * Stereo{ChorusRate: rate}.ChorusDrift()
		if cents := 1200 * math.Log2(1+speed); cents > StereoChorusCentsMax+1e-9 {
			t.Errorf("at %g a second it bends %.1f cents", rate, cents)
		}
	}
}
