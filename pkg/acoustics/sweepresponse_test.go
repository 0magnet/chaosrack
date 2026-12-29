package acoustics

import (
	"errors"
	"math"
	"math/rand"
	"testing"
)

const responseRate = 48000

// sweepPlayed is a recording of s through system, delay seconds late.
func sweepPlayed(s LogSweep, rate int, delay float64, system func(x []float64) []float64) []float32 {
	x := make([]float64, int((s.Seconds+SweepTailSeconds)*float64(rate)))
	for i := range x {
		x[i] = s.At(float64(i)/float64(rate) - delay)
	}
	if system != nil {
		x = system(x)
	}
	out := make([]float32, len(x))
	for i := range x {
		out[i] = float32(x[i])
	}
	return out
}

func responseTest(t *testing.T, rec []float32, rate int, s LogSweep) *SweepResponse {
	t.Helper()
	r, err := SweepResponseOf(rec, rate, s, func() {})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// curveOff is the most a curve is off want between two frequencies, in dB and degrees.
func curveOff(c *ResponseCurve, lo, hi float64, want func(f float64) (db, degrees float64)) (db, degrees float64) {
	for i := range c.DB {
		f := ResponseHz(i)
		if f < lo || f > hi {
			continue
		}
		d, p := want(f)
		db = max(db, math.Abs(float64(c.DB[i])-d))
		degrees = max(degrees, math.Abs(degreesWrapped(float64(c.Degrees[i])-p)))
	}
	return db, degrees
}

func flat(float64) (db, degrees float64) { return 0, 0 }

func TestSweepThroughAWire(t *testing.T) {
	for _, rate := range []int{24000, 44100, 48000, 96000} {
		s := LogSweepFor(-20, rate, 48000)
		for _, delay := range []float64{0.0123456, 1.1} {
			r := responseTest(t, sweepPlayed(s, rate, delay, nil), rate, s)
			db, degrees := curveOff(&r.Curve, 25, s.High*0.97, flat)
			edge, _ := curveOff(&r.Curve, 20, s.High, flat)
			late := (r.DelaySeconds - delay) * float64(rate)
			t.Logf("%d Hz, %g s: off by %.3f dB and %.2f degrees, %.3f dB at the ends, %.4f samples, noise %.0f dB, RT %.2f", rate, delay, db, degrees, edge, late, r.NoiseDB, r.ReverbSeconds)
			if db > 0.12 || degrees > 1 || edge > 0.25 || math.Abs(late) > 0.05 {
				t.Errorf("a wire at %d Hz with %g s is not flat", rate, delay)
			}
			if r.ReverbSeconds != 0 {
				t.Errorf("a wire has a reverberation of %g s", r.ReverbSeconds)
			}
		}
	}
}

// lowPass is a pole at f and its response.
func lowPass(f float64, rate int) (run func([]float64) []float64, response func(float64) (db, degrees float64)) {
	a := math.Exp(-2 * math.Pi * f / float64(rate))
	run = func(x []float64) []float64 {
		y, v := make([]float64, len(x)), 0.0
		for i := range x {
			v = (1-a)*x[i] + a*v
			y[i] = v
		}
		return y
	}
	response = func(g float64) (db, degrees float64) {
		w := 2 * math.Pi * g / float64(rate)
		re, im := 1-a*math.Cos(w), a*math.Sin(w)
		return 20 * math.Log10((1-a)/math.Hypot(re, im)), -math.Atan2(im, re) * 180 / math.Pi
	}
	return run, response
}

func TestSweepThroughAFilter(t *testing.T) {
	s := LogSweepFor(-20, responseRate)
	run, response := lowPass(1000, responseRate)
	r := responseTest(t, sweepPlayed(s, responseRate, 0.25, run), responseRate, s)
	// The phase still has the arrival's own fraction of a sample, taken off as a delay.
	left := (r.DelaySeconds - 0.25) * 360
	db, degrees := curveOff(&r.Curve, 25, 19000, func(f float64) (float64, float64) {
		d, p := response(f)
		return d, p + left*f
	})
	t.Logf("a pole at 1 kHz: off by %.3f dB and %.2f degrees, delay %.6f", db, degrees, r.DelaySeconds)
	if db > 0.15 || degrees > 2 {
		t.Error("the filter's response is not found")
	}
}

func TestSweepThroughDistortion(t *testing.T) {
	s := LogSweepFor(-6, responseRate)
	r := responseTest(t, sweepPlayed(s, responseRate, 0.1, func(x []float64) []float64 {
		for i, v := range x {
			x[i] = v + 0.1*v*v + 0.05*v*v*v
		}
		return x
	}), responseRate, s)
	// The cube puts 3/4 of its square into the tone itself.
	gain := 20 * math.Log10(1+0.75*0.05*s.Level*s.Level)
	db, _ := curveOff(&r.Curve, 30, 18000, func(float64) (float64, float64) { return gain, 0 })
	t.Logf("with harmonics of 2 and 3: off by %.3f dB, noise %.0f dB", db, r.NoiseDB)
	if db > 0.2 {
		t.Error("the harmonics are in the response")
	}
}

// decayed is noise that falls 60 dB in seconds, after a direct sound of 1.
func decayed(rate int, seconds float64, seed int64) []float64 {
	rng := rand.New(rand.NewSource(seed)) //nolint:gosec // a test's noise
	h := make([]float64, int(math.Min(1.3*seconds, 4)*float64(rate)))
	for i := range h {
		h[i] = 0.05 * rng.NormFloat64() * math.Pow(10, -3*float64(i)/float64(rate)/seconds)
	}
	h[0] = 1
	return h
}

// convolved is x through h, by the spectrum.
func convolved(x, h []float64) []float64 {
	z := make([]complex128, powerOfTwoFrom(len(x)+len(h)))
	for i, v := range x {
		z[i] = complex(v, 0)
	}
	for i, v := range h {
		z[i] += complex(0, v)
	}
	fftPausing(z, false, func() {})
	out := make([]complex128, len(z))
	for k := 0; k <= len(z)/2; k++ {
		a, b := spectraOfPair(z, k)
		spectrumPairPut(out, k, a*b, 0)
	}
	fftPausing(out, true, func() {})
	y := make([]float64, len(x))
	for i := range y {
		y[i] = real(out[i])
	}
	return y
}

func noiseAdded(rec []float32, level float64, seed int64) []float32 {
	rng := rand.New(rand.NewSource(seed)) //nolint:gosec // a test's noise
	for i := range rec {
		rec[i] += float32(level * rng.NormFloat64())
	}
	return rec
}

func TestSweepInARoom(t *testing.T) {
	s := LogSweepFor(-20, responseRate)
	shown := 0
	for _, seconds := range []float64{0.2, 0.8, 3} {
		for _, noise := range []float64{0, 0.003, 0.03, 0.1} {
			rec := peakSet(sweepPlayed(s, responseRate, 0.3, func(x []float64) []float64 { return convolved(x, decayed(responseRate, seconds, 1)) }), 0.5)
			r, err := SweepResponseOf(noiseAdded(rec, noise, 10), responseRate, s, func() {})
			if err != nil {
				if noise < 0.1 {
					t.Errorf("a room of %g s with noise of %g: %v", seconds, noise, err)
				}
				continue
			}
			t.Logf("%g s, noise %g: %.3f s, arrival %.4f s, noise %.0f dB", seconds, noise, r.ReverbSeconds, r.DelaySeconds, r.NoiseDB)
			if math.Abs(r.DelaySeconds-0.3) > 0.0001 {
				t.Errorf("the arrival is at %g s", r.DelaySeconds)
			}
			if r.ReverbSeconds == 0 {
				if noise <= 0.003 {
					t.Errorf("no reverberation for %g s with noise of %g", seconds, noise)
				}
				continue
			}
			shown++
			if math.Abs(r.ReverbSeconds/seconds-1) > 0.1 {
				t.Errorf("%g s with noise of %g is measured as %.3f s", seconds, noise, r.ReverbSeconds)
			}
		}
	}
	if shown < 7 {
		t.Errorf("only %d of the rooms have a reverberation", shown)
	}
}

func TestReverbTimeOverNoiseOfNoDecay(t *testing.T) {
	rng := rand.New(rand.NewSource(3)) //nolint:gosec // a test's noise
	steady := make([]float64, 2*responseRate)
	for i := range steady {
		steady[i] = rng.NormFloat64()
	}
	if s, ok := ReverbTimeOverNoise(steady, responseRate); ok {
		t.Errorf("steady noise has a reverberation of %g s", s)
	}
	if s, ok := ReverbTimeOverNoise(make([]float64, 2*responseRate), responseRate); ok {
		t.Errorf("silence has a reverberation of %g s", s)
	}
	// Two rooms after one another, which no one line fits.
	two := decayed(responseRate, 0.15, 1)
	two = append(two, make([]float64, responseRate)...)
	for i, v := range decayed(responseRate, 3, 2) {
		if i > 0 && i < len(two) {
			two[i] += v / 30
		}
	}
	if s, ok := ReverbTimeOverNoise(two, responseRate); ok {
		t.Logf("two decays: %g s", s)
	}
}

func TestSweepRecordingsRefused(t *testing.T) {
	s := LogSweepFor(-6, responseRate)
	rng := rand.New(rand.NewSource(5)) //nolint:gosec // a test's noise
	long := int((s.Seconds + SweepTailSeconds) * responseRate)
	noise := make([]float32, long)
	for i := range noise {
		noise[i] = float32(0.01 * rng.NormFloat64())
	}
	quiet := sweepPlayed(s, responseRate, 0.2, func(x []float64) []float64 {
		for i := range x {
			x[i] = 0.0004*x[i] + 0.05*rng.NormFloat64()
		}
		return x
	})
	loud := sweepPlayed(s, responseRate, 0.2, func(x []float64) []float64 {
		for i := range x {
			x[i] = min(max(3*x[i], -1), 1)
		}
		return x
	})
	for name, c := range map[string]struct {
		rec  []float32
		want error
	}{
		"silence":     {make([]float32, long), ErrSweepSilent},
		"noise alone": {noise, ErrSweepQuiet},
		"far too low": {quiet, ErrSweepQuiet},
		"clipped":     {loud, ErrSweepClipped},
		"cut short":   {noise[:responseRate], ErrSweepShort},
	} {
		if _, err := SweepResponseOf(c.rec, responseRate, s, func() {}); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, not %v", name, err, c.want)
		}
	}
}

func TestSweepRests(t *testing.T) {
	s := LogSweepFor(-20, 24000)
	rests := 0
	if _, err := SweepResponseOf(sweepPlayed(s, 24000, 0, nil), 24000, s, func() { rests++ }); err != nil {
		t.Fatal(err)
	}
	if rests < 1000 {
		t.Errorf("only %d rests", rests)
	}
}

func TestLogSweepEnds(t *testing.T) {
	s := LogSweepFor(-20, 24000)
	x := s.Samples(48000)
	peak := 0.0
	for _, v := range x {
		peak = max(peak, math.Abs(float64(v)))
	}
	if math.Abs(peak-0.1) > 0.001 {
		t.Errorf("-20 dBFS peaks at %g", peak)
	}
	if x[0] != 0 || math.Abs(float64(x[len(x)-1])) > 1e-4 || s.High != 10800 {
		t.Errorf("ends at %g and %g, and %g Hz", x[0], x[len(x)-1], s.High)
	}
}

func TestResponseCurveStored(t *testing.T) {
	s := LogSweepFor(-20, 24000)
	run, _ := lowPass(500, 24000)
	r := responseTest(t, sweepPlayed(s, 24000, 0.1, run), 24000, s)
	back, err := ResponseCurveParse(r.Curve.String())
	if err != nil {
		t.Fatal(err)
	}
	for i := range back.DB {
		if math.Abs(float64(back.DB[i]-r.Curve.DB[i])) > 0.006 || math.Abs(float64(back.Degrees[i]-r.Curve.Degrees[i])) > 0.06 || math.Abs(float64(back.Trust[i]-r.Curve.Trust[i])) > 0.003 {
			t.Fatalf("point %d came back as %g dB, %g degrees, %g", i, back.DB[i], back.Degrees[i], back.Trust[i])
		}
	}
	for _, junk := range []string{"", "!!", "AAAA"} {
		if _, err := ResponseCurveParse(junk); err == nil {
			t.Errorf("%q is taken for a curve", junk)
		}
	}
	for _, b := range RTAFractions {
		bands := RTABands(b)
		got := r.Curve.Banded(bands)
		for i, band := range bands {
			// 24 kHz has no sweep over 10.8 kHz.
			if (got.Coherence[i] > 0.9) != (band.Lo < 10700) {
				t.Errorf("1/%d octave at %g Hz has a trust of %g", b, band.Center, got.Coherence[i])
			}
		}
	}
}

// peakSet is rec with its peak at peak.
func peakSet(rec []float32, peak float32) []float32 {
	most := float32(0)
	for _, v := range rec {
		most = max(most, v, -v)
	}
	for i := range rec {
		rec[i] *= peak / most
	}
	return rec
}
