//go:build js && wasm && !canvasonly

package attractor

import (
	"slices"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/glctx"
)

// The render loop for every discrete map. One loop for all of them, the way
// generateClassic is one loop for every classic flow: each map contributes
// only its parameters and its step function (in mapdata.go).
//
// Points, not a line strip. Successive iterates of a chaotic map are far
// apart, so joining them would draw a hairball across the attractor and hide
// the structure the map exists to show — the filaments of Hénon, the islands
// of the standard map.
//
// State persists across frames like the flows', so the cloud keeps filling in
// rather than restarting every frame. The orbit state itself, its seeding and
// the escape guard are dynamics.Orbits, untagged so they can be tested off the
// browser.

// mapPosed is the mode whose entry pose has been applied.
var mapPosed string

// mapOrbits is where the map on screen has got to.
//
// One instance because there is one screen, but it is a value the render loop
// owns rather than state the maps package keeps on everyone's behalf: a second
// rack, or a test running a map with no browser, makes its own and the two do
// not collide. The zero value seeds itself on first use.
var mapOrbits dynamics.Orbits

// generateMap iterates the mode's map and uploads the iterates as points.
// It serves the Custom mode's iterate flavor too — a typed map is a map, and
// the transient, the points upload and the escape guard below are exactly what
// it needs.
func generateMap(mode string) {
	m, ok := dynamics.MapFor(mode)
	if !ok {
		return
	}
	if density.on {
		generateDensity(mode, m)
		return
	}
	orbits := m.Count()
	mapOrbits.Ensure(mode, m)

	// The cloud is a ring of iterates: each frame adds what the budget allows
	// in place of the oldest, so a parameter a route moves every frame is
	// followed at once, and a long trail is built over a few frames rather
	// than iterated whole every frame, which a long trail on Clifford with two
	// routes and the keys playing had brought to 4 frames a second.
	n := max(sim.steps, 2)
	r := &mapCloudNow
	if r.key != mode || r.n != n || r.seededFor != mapOrbits.Seeds() {
		*r = mapCloud{key: mode, n: n, seededFor: mapOrbits.Seeds(), points: slices.Grow(r.points[:0], n*4)[:n*4]}
	}
	vertices := r.points
	invN := float32(1) / float32(n-1)
	start := perfNowMS()
	for added := range n {
		if added%mapBudgetCheck == 0 && added > 0 && r.filled == n && perfNowMS()-start > mapBudgetMS {
			break
		}
		o := r.orbit
		r.orbit = (r.orbit + 1) % orbits
		p := mapOrbits.At(o)
		nx, ny, nz := m.Step(p[0], p[1], p[2])
		if !dynamics.Bounded(nx, ny, nz) {
			// A parameter edit can push a map out of its bounded regime;
			// restart this orbit rather than uploading NaNs, which would
			// blank the whole figure.
			p = m.Start(o, orbits)
			nx, ny, nz = p[0], p[1], p[2]
		}
		mapOrbits.Set(o, [3]float64{nx, ny, nz})
		j := r.at * 4
		vertices[j] = float32(nx)
		vertices[j+1] = float32(ny)
		vertices[j+2] = float32(nz)
		vertices[j+3] = float32(r.at) * invN
		r.at = (r.at + 1) % n
		r.filled = min(r.filled+1, n)
	}
	// A copy: the upload moves what it is given to the center, and the points
	// kept for the next frame must not move again.
	drawn := sim.vertBuf[:copy(sim.vertBuf, vertices[:r.filled*4])]
	gpu.uploadVerticesOnly(drawn, glctx.Types.Points, r.filled)
	// Density just switched off: back to the points' own fit.
	if density.refit && !centerWarm.on {
		density.refit = false
		view.autoFitCamera()
	}
}

// mapDrawMode is the draw mode for a model that may be a map: points for one
// (built-in or typed), and otherwise whatever the user's points/line switch
// says. The uploads below already pass Points, but the PAUSED redraw in
// render.go re-issues drawArrays with the global mode — so pausing a map used
// to join its iterates into a line strip, which is exactly the hairball across
// the attractor that maps are drawn as points to avoid. The typed iterate
// flavor is included by its flavor flag rather than by IsMap, so that a parse
// error (which withdraws the map) still redraws the last cloud as a cloud.
func mapDrawMode(mode string) js.Value {
	if dynamics.IsMap(mode) || (mode == dynamics.CustomKey && custom.iterate) {
		return glctx.Types.Points
	}
	return gpu.drawMode
}

// mapInvalidate forces a reseed — called when the parameters change, since a
// map's orbit is only meaningful for the parameters that produced it.
func mapInvalidate() { mapOrbits.Invalidate(); densityInvalidate() }

// mapLeave forgets the entry pose so re-entering a map re-poses it. Without
// this, leaving a map and coming back would keep whatever angle the previous
// model left behind.
func mapLeave() { mapPosed = "" }

func init() {
	for _, k := range dynamics.MapKeys() {
		registerGenerate(k, func() { generateMap(k) })
	}

	// The knobs are in pkg/dynamics (params.go). Every map reseeds on a
	// parameter edit (mapInvalidate through the panel's change path): an
	// orbit is only meaningful for the parameters that produced it, and a
	// half-changed cloud is a picture of neither.
}

// syncMapExtras runs on every panel rebuild, beside the other mode-scoped
// syncs. Leaving a map forgets its entry pose, so coming back re-poses it
// face-on — otherwise a spin picked up from whatever model was visited in
// between would still be running, and a plane figure seen edge-on is a line.
func syncMapExtras(mode string) {
	if !dynamics.IsMap(mode) {
		mapLeave()
		return
	}
	// Face-on and still on entry. These figures are plane sets — the third
	// coordinate is zero for every point — so a spin carries them edge-on twice
	// a turn, where a plane is a line. The standard map's phase portrait, which
	// is a square, rendered as a 126-pixel-wide vertical smear because the spin
	// from the previous model was still running.
	//
	// Here rather than in the render loop, and guarded by mapPosed rather than
	// by the seeding: this hook fires at a defined point in a mode change, and
	// re-posing the camera because a parameter knob moved would yank the view
	// out from under whoever was turning it.
	if mapPosed != mode {
		mapPosed = mode
		normalizeOrientation()
	}
}

// mapCloud is where the map's ring of iterates has got to: the slot written
// next, how many hold a point, and the orbit stepped next.
type mapCloud struct {
	key       string
	n         int
	points    []float32 // the ring: x, y, z and age of n points
	seededFor int       // the Orbits seeding the ring's points came from
	at        int
	filled    int
	orbit     int
}

// mapCloudNow is the map on screen's cloud.
var mapCloudNow mapCloud

// The time a frame gives a map's new iterates once its cloud is full, and
// how many iterates go between looks at the clock.
const (
	mapBudgetMS    = 6
	mapBudgetCheck = 1024
)
