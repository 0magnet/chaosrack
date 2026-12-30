package rackhost

import (
	"slices"
	"testing"
)

// The index gives a control the parts that a look through the whole picture does.
func TestThePartIndexFindsWhatALookThroughThePictureDoes(t *testing.T) {
	r := newRack(t)
	for _, model := range []string{"lorenz", "takens", "lattice"} {
		r.useBank(model)
		for _, span := range [][2]int{{0, r.outside}, {r.outside, len(r.pic.Items)}} {
			found := 0
			for id, box := range r.pic.Ctls {
				r.parts = nil
				want := r.partsIn(box, span[0], span[1])
				r.parts = r.partIndexed(span[0], span[1])
				if got := r.partsIn(box, span[0], span[1]); !slices.Equal(got, want) {
					t.Fatalf("%s, %s: %v, want %v", model, id, got, want)
				}
				found += len(want)
			}
			if found == 0 {
				t.Errorf("%s: no control has a part in %v", model, span)
			}
		}
	}
	r.parts = nil
}
