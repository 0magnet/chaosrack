//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/scope"

	"github.com/go-gl/mathgl/mgl32"
)

// The hands of a known time land where a clock's do ON SCREEN: through the
// pose a plane figure enters at (faceFlatModel), the page's camera and a
// projection, with +x right and +y up as WebGL's clip space has them. The
// page drew 19:21:09 a quarter turn off and then backwards, because the
// clock kept the spin of the model before it.
func TestTheClockHandsPointWhereTheTimeSaysOnScreen(t *testing.T) {
	if !isFlatScope("scopeclock") {
		t.Fatal("the Scope Clock is not a plane figure, so it would keep another model's view")
	}
	cam := newCamera() // the pose normalizeOrientation sets: no angles, no drag
	cam.rebuildModelMatrix()
	cam.updateViewMatrix()
	const aspect = 16.0 / 9 // the screen's width over its height
	proj := mgl32.Perspective(mgl32.DegToRad(45), aspect, 0.1, 1500)
	mvp := proj.Mul4(cam.viewMat).Mul4(cam.modelMat)
	// onScreen is the direction of a point from the dial's center, in
	// degrees clockwise from twelve as a person reads a clock.
	onScreen := func(pt scope.ClockPt) float64 {
		o := mvp.Mul4x1(mgl32.Vec4{0, 0, 0, 1})
		p := mvp.Mul4x1(mgl32.Vec4{float32(pt.X), float32(pt.Y), 0, 1})
		dx := float64(p[0]/p[3]-o[0]/o[3]) * aspect // in the pixels of a screen that shape
		dy := float64(p[1]/p[3] - o[1]/o[3])
		return math.Mod(math.Atan2(dx, dy)*180/math.Pi+360, 360)
	}
	for _, c := range []struct {
		h, m, s              int
		hour, minute, second float64 // degrees clockwise from twelve
	}{
		{19, 21, 9, 220.575, 126.9, 54},
		{3, 0, 0, 90, 0, 0},
		{9, 45, 30, 292.75, 273, 180},
	} {
		// The tour ends: rim closed on the second hand's tip, the center, the
		// minute hand's tip, the center, the hour hand's tip.
		p := scope.ClockPolyline(time.Date(2026, 12, 17, c.h, c.m, c.s, 0, time.UTC))
		for _, h := range []struct {
			name string
			tip  scope.ClockPt
			deg  float64
		}{
			{"hour", p[len(p)-1], c.hour},
			{"minute", p[len(p)-3], c.minute},
			{"second", p[len(p)-5], c.second},
		} {
			if got := onScreen(h.tip); math.Abs(math.Remainder(got-h.deg, 360)) > 0.5 {
				t.Errorf("%02d:%02d:%02d: the %s hand points %.1f° on screen, want %.1f°", c.h, c.m, c.s, h.name, got, h.deg)
			}
		}
	}
}
