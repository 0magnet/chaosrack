package rackhost

import (
	"errors"
	"math"
	"strconv"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// viewOf is the scene's camera: how large it shows a figure of size 1, and what
// it looks at.
func viewOf(o *Offline) (scale float64, mid [3]float64) {
	scale = o.CameraScale()
	o.r.scene.mu.Lock()
	defer o.r.scene.mu.Unlock()
	if len(o.r.scene.framed) > 0 {
		mid = attractor.BoundsMid(o.r.scene.framed)
	}
	return scale, mid
}

// parameterKnobs are the ids of model key's parameter knobs with their ranges.
func parameterKnobs(o *Offline, key string) (out []attractor.GridParam) {
	seen := map[string]bool{}
	add := func(id string, low, high float64) {
		if _, ok := o.r.byID[id]; ok && !seen[id] && high > low {
			seen[id] = true
			out = append(out, attractor.GridParam{ID: id, Min: float32(low), Max: float32(high)})
		}
	}
	for _, k := range attractor.ModelOf(key).Knobs {
		add(k.ID, float64(k.Min), float64(k.Max))
	}
	for _, c := range dynamics.Constants(key) {
		add(c.ID, float64(c.Min), float64(c.Max))
	}
	add("trail-slider", 1000, 20000)
	return out
}

// No knob of any model moves the camera or changes its scale, turned through the
// whole of its range, in the opening view.
func TestNoKnobMovesTheView(t *testing.T) { knobsKeepTheView(t, true) }

// Nor in a link's. It is a test of its own as both take long, and CI runs tests in parts.
func TestNoKnobMovesTheViewOfALink(t *testing.T) { knobsKeepTheView(t, false) }

func knobsKeepTheView(t *testing.T, opening bool) {
	o, err := offlineNew(20, false)
	if err != nil {
		t.Fatal(err)
	}
	models := o.Models()
	for _, key := range models {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			o, err := offlineNew(20, false)
			if err != nil {
				t.Fatal(err)
			}
			link := key
			if opening {
				o.OpeningSet()
			} else {
				link += "&" + attractor.LinkOpening + "=0"
			}
			if _, _, _, err := o.LinkLoad(link, false); err != nil {
				t.Fatal(err)
			}
			frame := func() bool {
				_, _, _, err := o.Frame(96, 54, nil, nil)
				if errors.Is(err, ErrBrowserOnly) {
					return false
				}
				return err == nil
			}
			for range 3 {
				if !frame() {
					t.Skip("the rack does not draw it here")
				}
			}
			scale, mid := viewOf(o)
			for _, k := range parameterKnobs(o, key) {
				if k.ID == "rutt-src" {
					continue // another source is another picture
				}
				was := o.r.value(k.ID)
				for _, share := range []float32{0, 0.3, 1} {
					v := strconv.FormatFloat(float64(k.Min+(k.Max-k.Min)*share), 'g', 5, 32)
					if err := o.Set(k.ID, v); err != nil {
						t.Fatal(err)
					}
					frame()
					now, at := viewOf(o)
					if math.Abs(now-scale) > 1e-9*scale || at != mid {
						t.Errorf("%s at %s moved the view from %.4g at %.3g to %.4g at %.3g", k.ID, v, scale, mid, now, at)
						scale, mid = now, at
					}
				}
				if err := o.Set(k.ID, was); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
