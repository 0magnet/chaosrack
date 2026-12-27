package attractor

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/testpattern"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

func patternFrame(p testpattern.Pattern) *videoin.Frame {
	w, h := p.Size()
	return testpattern.Draw(p, 0.3, w, h, nil)
}

// What the two are framed to holds every point of every pattern, whatever the shape of
// the depth, while no knob spreads the colors out.
func TestThePictureCloudsStayInTheirFrame(t *testing.T) {
	for _, model := range []string{modelColorCloud.Key, modelWaveform3D.Key} {
		var most [3]float64
		for _, p := range PictureCloudOutline(model) {
			for a, v := range p {
				most[a] = max(most[a], math.Abs(v))
			}
		}
		for p := range testpattern.Count {
			for depth := range 3 {
				c := NewPictureCloud(model)
				c.Set(Waveform3DDepth, float32(depth))
				c.Take(patternFrame(p), 0.1)
				f := c.Figure()
				if len(f.Points) == 0 || len(f.Points) != len(f.Colors) {
					t.Fatalf("%s of %s: %d points and %d colors", model, p.Name(), len(f.Points), len(f.Colors))
				}
				for _, at := range f.Points {
					for a, v := range at {
						if math.Abs(v) > most[a]+0.02 {
							t.Fatalf("%s of %s: a point at %.2f, beyond %.2f", model, p.Name(), at, most)
						}
					}
				}
			}
		}
	}
}

// GAIN spreads the colors out and not the view.
func TestTheColorCloudsGainLeavesItsFrame(t *testing.T) {
	c := NewPictureCloud(modelColorCloud.Key)
	wide := func(gain float32) (most float64) {
		c.Set(ColorCloudGain, gain)
		c.Take(patternFrame(0), 0)
		f := c.Figure()
		if len(f.Outline) != len(PictureCloudOutline(modelColorCloud.Key)) {
			t.Fatal("no outline")
		}
		for i, p := range f.Outline {
			if p != PictureCloudOutline(modelColorCloud.Key)[i] {
				t.Fatalf("the frame is another at a gain of %v", gain)
			}
		}
		for _, p := range f.Points {
			most = max(most, math.Abs(p[0]))
		}
		return most
	}
	if one, two := wide(1), wide(2); math.Abs(two-2*one) > 0.05 {
		t.Errorf("%.2f wide, and %.2f at twice the gain", one, two)
	}
}

func TestTheCageIsAKnob(t *testing.T) {
	c := NewPictureCloud(modelColorCloud.Key)
	c.Take(patternFrame(0), 0)
	with := len(c.Figure().Points)
	c.Set(ColorCloudCage, 0)
	if without := len(c.Figure().Points); with-without != 12*cageDots {
		t.Errorf("%d points with the cage and %d without", with, without)
	}
}

// A vertex's color goes to the shader as one number, which it takes apart so.
func TestAPackedColorComesApart(t *testing.T) {
	for _, c := range [][3]float32{{0, 0, 0}, {1, 1, 1}, {1, 0.5, 0.25}, {0.1, 0, 0.8}, {2, -1, 0}} {
		n := float64(colorPacked(c))
		for a, per := range []float64{65536, 256, 1} {
			want := math.Round(float64(min(max(c[a], 0), 1)) * 255)
			if got := math.Mod(math.Floor(n/per), 256); got != want {
				t.Errorf("%v: %v of number %d, want %v", c, got, a, want)
			}
		}
	}
}
