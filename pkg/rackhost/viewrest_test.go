package rackhost

import (
	"math"
	"testing"
)

// At rest a model's view is framed once and holds, however long the figure
// runs on.
func TestTheViewHoldsAtRest(t *testing.T) {
	const fps, seconds = 4, 15
	for _, key := range []string{"hopalong", "graphicartist", "lissajou", "poincare", "ikeda", "bouali", "hyperrossler"} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			o, err := NewOffline(fps)
			if err != nil {
				t.Fatal(err)
			}
			o.OpeningSet()
			if _, _, _, err := o.LinkLoad(key, false); err != nil {
				t.Fatal(err)
			}
			low, high := math.Inf(1), 0.0
			for range fps * seconds {
				if _, _, _, err := o.Frame(96, 54, nil, nil); err != nil {
					t.Fatal(err)
				}
				low, high = min(low, o.CameraScale()), max(high, o.CameraScale())
			}
			if high > 1.01*low {
				t.Errorf("the view's scale went between %.4g and %.4g", low, high)
			}
		})
	}
}
