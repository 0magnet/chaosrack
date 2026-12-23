//go:build js && wasm && !canvasonly

package attractor

import "testing"

// The points a map keeps from one frame to the next stay where the map put
// them, though each frame's upload moves what it draws to the center.
func TestAMapsKeptPointsStayPut(t *testing.T) {
	savedMode, savedWarm, savedBeam, savedReady, savedOffset := run.selectedMode, centerWarm, beam.capturing, sim.centerReady, sim.centerOffset
	t.Cleanup(func() {
		run.selectedMode, centerWarm, beam.capturing, sim.centerReady, sim.centerOffset = savedMode, savedWarm, savedBeam, savedReady, savedOffset
		mapCloudNow = mapCloud{}
	})
	run.selectedMode, centerWarm.on = "standardmap", false
	beam.capturing = true // measured, not drawn: no GL is needed
	sim.centerReady, sim.centerOffset = true, [3]float32{3, 3, 0}
	mapCloudNow = mapCloud{}
	generateMap("standardmap")
	first := append([]float32(nil), mapCloudNow.points...)
	c := &mapCloudNow
	for i := 0; i < c.filled*4; i += 4 {
		if c.points[i] < 0 || c.points[i+1] < 0 {
			t.Fatalf("point %d is kept at (%v, %v), off the map's square", i/4, c.points[i], c.points[i+1])
		}
	}
	if got, want := gpu.verts[0], first[0]-3; got != want {
		t.Errorf("the first point is drawn at %v, want %v", got, want)
	}
}
