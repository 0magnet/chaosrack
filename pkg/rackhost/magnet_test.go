package rackhost

import (
	"bytes"
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// magnetControls gives r the Magnet's controls while the catalog is from before them.
func magnetControls(r *Rack) {
	for id, def := range map[string]string{
		attractor.MagnetStrength: "0", attractor.MagnetX: "0", attractor.MagnetY: "0",
		"vfx-mag-dist": "30", "vfx-mag-tilt": "0", "vfx-mag-turn": "0",
	} {
		if _, ok := r.byID[id]; !ok {
			r.byID[id] = len(r.ctls)
			r.ctls = append(r.ctls, racktui.Control{ControlInfo: controlspec.ControlInfo{ID: id, Min: -180, Max: 180, Step: 1}, Value: def})
		}
	}
}

func TestTheMagnetBendsWhatReadsTheCamera(t *testing.T) {
	r, v := pictureTurned(t)
	magnetControls(r)
	if f := r.pictureNow(); f != v.frame {
		t.Error("with no strength the picture is not the one that came")
	}
	set(t, r, attractor.MagnetStrength, "60")
	bent := bytes.Clone(r.pictureNow().Pix)
	if bytes.Equal(bent, v.frame.Pix) {
		t.Error("the magnet does nothing")
	}
	set(t, r, attractor.MagnetStrength, "-60")
	if bytes.Equal(r.pictureNow().Pix, bent) {
		t.Error("the south pole does what the north pole does")
	}
	set(t, r, attractor.MagnetStrength, "0")
	if f := r.pictureNow(); f != v.frame {
		t.Error("with the magnet away the picture is not the one that came")
	}
}

// The Rutt-Etra's relief of a model is bent as its picture is: with the magnet's pole
// beside it, the middle of the globe is elsewhere.
func TestTheMagnetBendsTheReliefWithThePicture(t *testing.T) {
	r := insideRack(t, "globe", "mode-select", "ruttetra")
	magnetControls(r)
	set(t, r, attractor.RuttThresh, "0")
	insidePicture(t, r)
	// The middle of what stands out.
	middle := func() (x, y float64) {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.ctls[r.byID[attractor.RuttHeight]].Value = "2"
		r.pictureSync()
		r.videoIn.inside.draw(r, 0.05)
		fig, _ := r.ruttFigure()
		sum := 0.0
		for _, p := range fig.Points {
			if k := math.Abs(p[2]); k > 0.05 {
				x, y, sum = x+k*p[0], y+k*p[1], sum+k
			}
		}
		return x / sum, y / sum
	}
	wasX, wasY := middle()
	set(t, r, attractor.MagnetStrength, "40", attractor.MagnetY, "90")
	x, y := middle()
	if math.Hypot(x-wasX, y-wasY) < 0.1 {
		t.Errorf("the relief stands at %.2f, %.2f and stood at %.2f, %.2f", x, y, wasX, wasY)
	}
}
