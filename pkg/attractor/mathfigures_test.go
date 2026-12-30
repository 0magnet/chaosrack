package attractor

import (
	"math"
	"testing"
)

// The Math models draw the same picture on the page and natively: these tests
// run in both builds, against one table.
func TestMathFiguresAgreeAcrossBuilds(t *testing.T) {
	for _, c := range []struct {
		key      string
		solid    bool
		vertices int
		sum      float64
	}{
		{"padic", false, 6060, 24932.32},
		{"padic", true, 6074, 28871.62},
		{"bands", false, 2214, 9145.44},
		{"bands", true, 1850, 6539.13},
		{"unitdist", false, 11632, 39603.68},
		{"unitdist", true, 8328, 37302.12},
	} {
		fig := NewSoundFigure(c.key).(SoundSurface)
		for _, k := range ModelOf(c.key).Knobs {
			if !fig.Set(k.ID, k.Def) {
				t.Errorf("%s has no use for its knob %s", c.key, k.ID)
			}
		}
		dim := float32(0)
		if c.solid {
			dim = 1
		}
		fig.Set(c.key+"-dim", dim)
		sum := 0.0
		s := fig.SurfaceNext(0)
		for range 90 {
			s = fig.SurfaceNext(1.0 / 60)
		}
		for _, v := range s.Verts {
			sum += math.Abs(float64(v))
		}
		if n := len(s.Verts) / 5; n != c.vertices || math.Abs(sum-c.sum) > 1e-5*sum {
			t.Errorf("{%q, %v, %d, %.2f},", c.key, c.solid, n, sum)
		}
	}
}

// The Math models that are only a beam's path draw the same one on the page and
// natively, at their defaults.
func TestMathPathsAgreeAcrossBuilds(t *testing.T) {
	for _, c := range []struct {
		key      string
		vertices int
		sum      float64
	}{
		{"chair", 4030, 13442.95},
		{"zeta", 2486, 5880.64},
		{"elliptic", 438, 1577.61},
		{"foldless", 1919, 6975.10},
		{"billiard", 442, 1825.16},
		{"billiard3", 915, 3933.14},
		{"flatchord", 3278, 7162.47},
		{"dcover", 496, 1854.33},
		{"mandelbrot", 7836, 21455.22},
		{"hopf", 3550, 10748.36},
		{"hilbert", 1168, 4322.73},
		{"vibration", 4479, 14863.06},
		{"basins", 708, 1762.46},
		{"lyapunovmap", 242, 750.79},
		{"knobmap", 3405, 15682.06},
		{"buddhabrot", 1286, 3363.96},
		{"mandelbulb", 722, 3213.06},
		{"mandelbox", 322, 1254.79},
		{"quatjulia", 582, 1877.22},
		{"kleinian", 22317, 76171.73},
		{"dla", 11383, 23539.45},
		{"remainder", 823, 3728.94},
		{"curlicue", 4001, 10296.10},
		{"fractalcurve", 3073, 11145.25},
		{"roughwave", 4097, 9875.94},
		{"whitney", 892, 2732.52},
		{"fractaltree", 1532, 4840.88},
		{"circlepacking", 7952, 27519.80},
	} {
		fig := NewSoundFigure(c.key)
		FigureSettle(fig)
		for _, k := range ModelOf(c.key).Knobs {
			if !fig.Set(k.ID, k.Def) {
				t.Errorf("%s has no use for its knob %s", c.key, k.ID)
			}
		}
		f := fig.FigureNext(1.0 / 60)
		sum := 0.0
		for i, p := range f.Points {
			sum += math.Abs(p[0]) + math.Abs(p[1]) + math.Abs(p[2]) + float64(f.Lights[i])
		}
		if n := len(f.Points); n != c.vertices || math.Abs(sum-c.sum) > 1e-5*sum {
			t.Errorf("{%q, %d, %.2f},", c.key, n, sum)
		}
	}
}

// Every figure with a waveform of its own has one that Model Out plays at SPD's
// rate and the Keys take as an outline, and a singular curve has none.
func TestMathCycles(t *testing.T) {
	for _, key := range SoundFigures {
		cycled, own := NewSoundFigure(key).(CycledFigure)
		if !own {
			continue
		}
		defaults := map[string]float64{}
		for _, k := range ModelOf(key).Knobs {
			defaults[k.ID] = float64(k.Def)
		}
		knob := func(id string) float64 { return defaults[id] }
		c, err := ModelOutline(key, knob, "")
		if err != nil || c == nil {
			t.Errorf("%s has no outline: %v", key, err)
		}
		cycle := cycled.Cycle()
		if again := cycled.Cycle(); len(cycle.Places) > 0 && &again.Places[0] != &cycle.Places[0] {
			t.Errorf("%s makes its waveform anew at every look, and so has it measured", key)
		}
		const rate, speed = 48000, 0.25
		period := rate / (cycle.Hz * speed)
		var out [3][]float32
		for i := range out {
			out[i] = make([]float32, int(2*period)+2)
		}
		CyclePlay(&out, cycle, 0, speed, 0.5, rate)
		high := float32(0)
		for i := range int(period) {
			high = max(high, out[0][i], out[1][i])
			if d := math.Abs(float64(out[0][i] - out[0][i+int(math.Round(period))])); d > 0.06 {
				t.Errorf("%s: sample %d and one %v later differ by %v", key, i, period, d)
				break
			}
		}
		least := float32(0.4)
		switch key {
		case "flatchord": // quieter, for the plain chord beside it to have room
			least = 0.13
		case "mandelbrot": // as loud as the loop is wide
			least = 0.3
		}
		if high < least*float32(cycleLevel(cycle)) || high > 0.5001 {
			t.Errorf("%s at half level reaches %v", key, high)
		}
	}
	singular := map[string]float64{"elliptic-a": -3, "elliptic-b": 2, "elliptic-point": 0.3}
	if _, err := ModelOutline("elliptic", func(id string) float64 { return singular[id] }, ""); err == nil {
		t.Error("a singular curve has an outline")
	}
}
