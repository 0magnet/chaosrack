package attractor

import (
	"math"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/acoustics"
)

// heardSpiral is a spiral that has heard keys, each amp at the fundamental
// with harmonics falling as 1/k.
func heardSpiral(amp float64, keys ...float64) *PitchSpiral {
	const rate = 48000
	x := make([]float32, rate)
	for _, k := range keys {
		for i, v := range noteWave(k, rate, rate, 1) {
			x[i] += v * float32(amp/0.3)
		}
	}
	p := NewPitchSpiral()
	p.Push(x, rate)
	for range 200 {
		p.Advance(1)
	}
	return p
}

// A note an octave up is straight above, and a note's place is round the
// spine by its pitch class.
func TestOctavesLineUp(t *testing.T) {
	p := NewPitchSpiral()
	for i := range acoustics.NoteBins - spiralTurn {
		x, y, z := p.at(i, 1)
		x2, y2, z2 := p.at(i+spiralTurn, 1)
		if math.Hypot(float64(x-x2), float64(z-z2)) > 1e-5 || math.Abs(float64(y2-y)-0.22) > 1e-5 {
			t.Fatalf("the octave over level %d is at %f %f %f", i, x2-x, y2-y, z2-z)
		}
	}
	if x, _, z := p.at(0, 1); x != 0 || z != 1 {
		t.Errorf("C is at %f, %f, not toward the viewer", x, z)
	}
}

// The notes joined are the chord's, without their overtones, and a chord in
// another key is the same figure turned.
func TestTheChordIsJoined(t *testing.T) {
	var shape []int
	for _, root := range []float64{48, 53, 57} {
		p := heardSpiral(0.2, root, root+4, root+7)
		got := slices.Clone(p.linked())
		want := []int{}
		for _, k := range []float64{0, 4, 7} {
			want = append(want, int(root+k-acoustics.NoteLow)*acoustics.NoteSteps)
		}
		if !slices.Equal(got, want) {
			t.Errorf("root %v: joined %v, want %v", root, got, want)
			continue
		}
		steps := []int{got[1] - got[0], got[2] - got[1]}
		if shape != nil && !slices.Equal(shape, steps) {
			t.Errorf("root %v is another shape", root)
		}
		shape = steps
	}
	p := heardSpiral(0.2, 60, 64, 67)
	p.Set("pitchspiral-link", 0)
	if len(p.linked()) != 0 {
		t.Error("LINK at 0 joins notes")
	}
}

// Silence is the bare helix, and nothing leaves the sphere it is framed to.
func TestTheSpiralStaysInItsFrame(t *testing.T) {
	quiet := NewPitchSpiral().Figure()
	if want := 2 * (acoustics.NoteBins - 1); len(quiet.Points) != want {
		t.Errorf("silence is %d points, want the helix's %d", len(quiet.Points), want)
	}
	for _, rise := range []float32{0, 0.22, 0.5} {
		p := heardSpiral(1, 40, 60, 76)
		p.Set("pitchspiral-rise", rise)
		f := p.Figure()
		if len(f.Points) <= len(quiet.Points) || len(f.Points) != len(f.Ages) || len(f.Edges)%2 != 0 {
			t.Fatalf("%d points, %d ages, %d ends", len(f.Points), len(f.Ages), len(f.Edges))
		}
		for _, q := range f.Points {
			if math.Sqrt(q[0]*q[0]+q[1]*q[1]+q[2]*q[2]) > p.Reach()+1e-6 {
				t.Fatalf("rise %v: %v is outside %f", rise, q, p.Reach())
			}
		}
	}
}

func BenchmarkPitchSpiral(b *testing.B) {
	p := heardSpiral(0.2, 48, 52, 55)
	x := make([]float32, 800)
	n := 0
	for b.Loop() {
		p.Push(x, 48000)
		p.Advance(1)
		p.eachSegment(func(_, _, _, _ float32) { n++ })
	}
}
