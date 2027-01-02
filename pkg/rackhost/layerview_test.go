package rackhost

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// On the layer inside the View's cells turn, place and zoom the model inside and say how it
// stands, and the view keeps still. Back on the outer one they are the view's as it was.
func TestTheViewHasTheLayerThatIsChosen(t *testing.T) {
	r := sourcedRack(t, "video", "globe")
	set(t, r, "pan-x", "2")
	r.AngleTurn("rotation-controls-x", 40*degree)
	says := func(own string) string {
		bankLook(t, r)
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.pic.Items[r.reads[own].item].Text
	}
	angle := func(axis int) float64 { return *r.pic.Items[r.ptrs[rotationKnobs[axis]].item].Angle }
	outerPan, outerAngle := says("pan-x"), angle(0)
	view := func() [4]float64 {
		return [4]float64{r.scene.angle[0], r.knob("pan-x"), r.knob("camera-zoom"), r.knob(rotationKnobs[0])}
	}
	was, pic := view(), bankLook(t, r).Ctls["pan-x"]

	innerLayer(t, r)
	set(t, r, attractor.InsideX, "0", attractor.InsideY, "0", attractor.InsideZ, "0")
	bankLook(t, r)
	if _, own := r.pic.Ctls["pan-x"]; own || r.pic.Ctls["pan-x"+layerFaceMark] != pic {
		t.Fatal("the cell of pan-x is not of the layer inside")
	}
	if says("pan-x") == outerPan || math.Abs(angle(0)) > 0.1 {
		t.Errorf("with the model inside square and in the middle the View says %s and points to %v°", says("pan-x"), angle(0))
	}
	set(t, r, "pan-x"+layerFaceMark, "4", "camera-zoom"+layerFaceMark, "95", rotationKnobs[0]+layerFaceMark, "0.5")
	for id, want := range map[string]float64{attractor.InsidePosX: 100, attractor.InsideSize: 400, attractor.InsideRateX: 0.5} {
		if got := r.knob(id); math.Abs(got-want) > 0.1 {
			t.Errorf("%s is at %v, want %v", id, got, want)
		}
	}
	if got, _ := strconv.ParseFloat(strings.TrimSpace(says("pan-x")), 64); math.Abs(got-90) > 0.1 { //nolint:errcheck // zero is an error too
		t.Errorf("half the way to the end the display says %q, want 90", says("pan-x"))
	}
	if err := r.AngleGrab(rotationKnobs[0] + layerFaceMark); err != nil {
		t.Fatal(err)
	}
	r.AngleTurn(rotationKnobs[0]+layerFaceMark, 30*degree)
	if got := r.knob(attractor.InsideX); math.Abs(got-30) > 0.1 || r.knob(attractor.InsideRateX) != 0 {
		t.Errorf("the ring turned 30° puts X at %v with the speed at %v", got, r.knob(attractor.InsideRateX))
	}
	bankLook(t, r)
	if math.Abs(angle(0)-30) > 0.1 {
		t.Errorf("the ring points to %v°, want 30", angle(0))
	}
	r.mu.Lock()
	r.poseSquare(1, false)
	err := r.reset(&r.ctls[r.byID["pan-x"+layerFaceMark]])
	r.mu.Unlock()
	if x := r.knob(attractor.InsideX); err != nil || math.Abs(x-90) > 0.1 || r.knob(attractor.InsidePosX) != 0 {
		t.Errorf("+ of Y and the ↺ of X leave it at %v°, %v (%v)", x, r.knob(attractor.InsidePosX), err)
	}
	if now := view(); now != was {
		t.Errorf("the view went from %v to %v", was, now)
	}

	set(t, r, attractor.InsideLayer, attractor.InsideLayerOuter)
	if got := says("pan-x"); got != outerPan || math.Abs(angle(0)-outerAngle) > 0.1 || r.pic.Ctls["pan-x"] != pic {
		t.Errorf("back on the outer layer the View says %s at %v°, and said %s at %v°", got, angle(0), outerPan, outerAngle)
	}
	all, err := r.Controls()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range all {
		if layerFaceAt(c.ID) != nil {
			t.Errorf("the list of controls has %s", c.ID)
		}
	}
}
