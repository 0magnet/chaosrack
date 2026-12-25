package soundtube

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/quad"
)

const rate = 48000

// hear has t hear secs of keys, all in one signal or one in each, and answers
// its last frame's points.
func hear(t *Tube, secs, amp float64, spread bool, keys ...int) []float32 {
	var verts []float32
	for f := range int(secs * 60) {
		var in [quad.Channels][]float32
		for c := range in {
			in[c] = make([]float32, rate/60)
		}
		for v, k := range keys {
			hz := 440 * math.Pow(2, float64(k-69)/12)
			c := 0
			if spread {
				c = v % quad.Channels
			}
			for i := range in[c] {
				in[c][i] += float32(amp * math.Sin(2*math.Pi*hz*float64(f*rate/60+i)/rate))
			}
		}
		t.Hear(in, rate)
		verts = t.Next(1.0 / 60).Verts
	}
	return verts
}

func sound(t *testing.T, name string, tube *Tube, verts []float32) {
	t.Helper()
	if len(verts) == 0 || len(verts)%5 != 0 {
		t.Fatalf("%s: %d floats", name, len(verts))
	}
	for i := 0; i < len(verts); i += 5 {
		x, y, z := float64(verts[i]), float64(verts[i+1]), float64(verts[i+2])
		if r := math.Hypot(math.Hypot(x, y), z); !(r <= tube.Reach()+1e-3) {
			t.Fatalf("%s: a point %v out, past the reach of %v", name, r, tube.Reach())
		}
		if u, v := verts[i+3], verts[i+4]; !(u >= 0 && u <= 1 && v >= 0 && v <= 1) {
			t.Fatalf("%s: texture place %v, %v", name, u, v)
		}
	}
	for _, f := range tube.faces {
		if 5*int(f) >= len(verts) {
			t.Fatalf("%s: a triangle of a point there is not", name)
		}
	}
}

// radius is how thick the tube is half way along.
func radius(verts []float32) float64 {
	ring := len(verts) / 5 / (sides + 1) / 2 * (sides + 1) * 5
	a, b := verts[ring:], verts[ring+5*sides/2:]
	return math.Hypot(math.Hypot(float64(a[0]-b[0]), float64(a[1]-b[1])), float64(a[2]-b[2])) / 2
}

func TestTubeHoldsTogether(t *testing.T) {
	tube := New()
	sound(t, "never heard", tube, tube.Next(1.0/60).Verts)
	sound(t, "silence", tube, hear(tube, 1, 0, false))
	v := tube.verts
	for i := 0; i < len(v); i += 5 {
		if r := math.Hypot(math.Hypot(float64(v[i]), float64(v[i+1])), float64(v[i+2])); r > 1e-3 {
			t.Fatalf("in silence a point is %v out", r)
		}
	}
	sound(t, "a note", tube, hear(tube, 1, 0.2, false, 60))
	sound(t, "a chord", tube, hear(tube, 1, 0.1, false, 60, 64, 67))
	sound(t, "a chord spread", tube, hear(tube, 1, 0.1, true, 60, 64, 67))
	in := [quad.Channels][]float32{{float32(math.NaN()), float32(math.Inf(1)), 1}}
	tube.Hear(in, rate)
	sound(t, "not numbers", tube, tube.Next(1.0/60).Verts)
}

// A louder note is a thicker tube of the same figure, unless LOUD is off.
func TestTubeThicknessIsLoudness(t *testing.T) {
	loud, soft := New(), New()
	a, b := radius(hear(loud, 1, 0.25, false, 60)), radius(hear(soft, 1, 0.01, false, 60))
	if a < 1.7*b {
		t.Errorf("28 dB louder is %v thick to %v", a, b)
	}
	loud.Loud, soft.Loud = 0, 0
	a, b = radius(hear(loud, 0.2, 0.25, false, 60)), radius(hear(soft, 0.2, 0.01, false, 60))
	if math.Abs(a-b) > 0.07 {
		t.Errorf("with LOUD off, %v and %v thick", a, b)
	}
}

func BenchmarkTube(b *testing.B) {
	tube := New()
	hear(tube, 1, 0.1, true, 60, 64, 67)
	for b.Loop() {
		tube.Next(1.0 / 60)
	}
}

// Turns that run into one another are one surface, and have one color there.
func TestTubeOneColorWhereItMeets(t *testing.T) {
	for name, keys := range map[string][]int{"note": {45}, "chord": {45, 52, 57, 61}} {
		tube := New()
		v := hear(tube, 0.5, 0.2, false, keys...)
		ring := 5 * (sides + 1)
		met := 0
		least, most := 1.0, 0.0
		for i := 0; i < len(v); i += 15 {
			least, most = min(least, float64(v[i+3])), max(most, float64(v[i+3]))
			for j := i + 40*ring; j < len(v); j += 15 {
				far := math.Hypot(math.Hypot(float64(v[i]-v[j]), float64(v[i+1]-v[j+1])), float64(v[i+2]-v[j+2]))
				if far > 0.2 {
					continue
				}
				met++
				if d := math.Abs(float64(v[i+3] - v[j+3])); d > 0.03 {
					t.Fatalf("%s: two turns %.2f apart are %.2f of the colors apart", name, far, d)
				}
			}
		}
		if met == 0 {
			t.Errorf("%s: no turns meet, so nothing was tried", name)
		}
		if most-least < 0.5 {
			t.Errorf("%s: only %.2f of the colors are used", name, most-least)
		}
	}
}
