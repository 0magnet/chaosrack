package dynamics

import "sync/atomic"

// Orbit state for the discrete maps: where each orbit currently is, how it is
// (re)seeded, and the finiteness guard that says an orbit has escaped.
//
// Untagged, unlike the render loop in attractor/mapgen_js.go that drives it,
// because none of it touches the DOM and all of it is where the failure modes
// live: a transient that is too short draws the path to the attractor and not
// the attractor (Ikeda in a periodic window looked like a single dot for
// exactly that reason), and an escaped orbit uploads NaNs that blank the figure.
// It moved out of the js file when the Custom mode gained its iterate flavor,
// which lets a user type `x' = 2x` and must answer that with a reseed rather
// than a blank screen — behavior worth a native test instead of a browser.

// Orbits is where a map's trajectories currently are.
//
// It owns the staleness rule as well as the points. The render loop used to
// hold the points in a package global and ask the question itself —
//
//	if mapSeeded != mode || mapOrbitsN != orbits || len(mapState) != orbits {
//		seedMapState(mode, m)
//	}
//
// — which is three ways for the drawn cloud to belong to a system other than
// the one on screen, written at the call site, where the next caller would
// have had to remember all three. Ensure is that condition with nobody left to
// remember it.
//
// The zero value is ready to use and seeds on first Ensure.
type Orbits struct {
	p      [][3]float64 // one entry per orbit
	seeded string       // which mode p was seeded for
	n      int          // how many orbits p was seeded with
	gen    int          // which revision of a typed system p was seeded from
	seeds  int          // counts the seedings, so a cloud drawn from them knows it is stale
	from   [][3]float64 // where each orbit was seeded
	run    []int        // how many iterates of it since
}

// mapTransient is how many iterates to discard after seeding, so the drawn
// cloud is on the attractor rather than on the path to it. Cheap: this is a
// few thousand multiplies, once per reseed.
const mapTransient = 200

// Ensure makes the orbits be the ones mode and m describe, reseeding if they
// are not already — because the mode changed, because the ensemble size did,
// or because a typed system was edited underneath them.
func (o *Orbits) Ensure(mode string, m MapSys) {
	n := m.Count()
	if o.seeded == mode && o.n == n && len(o.p) == n && o.gen == m.gen {
		return
	}
	o.seed(mode, m, n)
}

// Invalidate forces the next Ensure to reseed. Called when a parameter changes,
// since a map's orbit is only meaningful for the parameters that produced it.
func (o *Orbits) Invalidate() { o.seeded = "" }

// N is how many orbits are live.
func (o *Orbits) N() int { return len(o.p) }

// At is where orbit i has got to.
func (o *Orbits) At(i int) [3]float64 { return o.p[i] }

// Set is how the render loop hands orbit i back.
func (o *Orbits) Set(i int, p [3]float64) { o.p[i] = p }

func (o *Orbits) seed(mode string, m MapSys, n int) {
	o.p = make([][3]float64, n)
	for i := range o.p {
		o.p[i] = m.Start(i, n)
		// Run the transient off the attractor's basin. An ensemble map is
		// area-preserving and has no attractor to settle onto, so it gets no
		// transient: every iterate is as valid as any other.
		if m.Seed == nil || m.Settles {
			for range mapTransient {
				p := o.p[i]
				nx, ny, nz := m.Step(p[0], p[1], p[2])
				if !Bounded(nx, ny, nz) {
					o.p[i] = m.Start(i, n)
					break
				}
				o.p[i] = [3]float64{nx, ny, nz}
			}
		}
	}
	o.from, o.run = append(o.from[:0], o.p...), make([]int, n)
	o.seeded, o.n, o.gen = mode, n, m.gen
	o.seeds++
}

// Next steps orbit i and returns where it is then. An orbit that escapes starts
// again. So does one of a map that wanders (MapSys.Wanders) when all of them
// have run trail iterates, so that a cloud of so many stands still.
func (o *Orbits) Next(i int, m MapSys, trail int) [3]float64 {
	p := o.p[i]
	if m.Wanders {
		o.run[i]++
		if o.run[i]*o.n > trail {
			p, o.run[i] = o.from[i], 1
		}
	}
	x, y, z := m.Step(p[0], p[1], p[2])
	if Bounded(x, y, z) {
		p = [3]float64{x, y, z}
	} else {
		p = m.Start(i, o.n)
	}
	o.p[i] = p
	return p
}

// Bounded reports whether an iterate is still a number and still on the
// figure. A map pushed out of its bounded regime by a parameter edit escapes
// to infinity, and uploading the NaNs that follow blanks the whole picture.
func Bounded(a, b, c float64) bool {
	const lim = 1e6
	return a == a && b == b && c == c &&
		a < lim && a > -lim && b < lim && b > -lim && c < lim && c > -lim
}

// ── the typed map ────────────────────────────────────────────────────────────

// CustomKey is the mode key the Custom equation editor draws under. It is
// the same key in both flavors: what changes is which registry the compiled
// system is published to.
const CustomKey = "custom"

// customGen counts revisions of the typed system, and rides along on the
// MapSys that MapFor hands out so Orbits.Ensure can see that the system it
// seeded from has been replaced.
//
// It replaces two hand-written invalidations. SetCustomMap and ClearCustomMap
// each used to reach into the orbit state and clear its mode when the typed
// system changed, which is the coupling that makes a package global a global:
// a third way to publish a typed system would have had to know to do it too,
// and a cloud drawn from equations the user has since edited looks exactly
// like a cloud drawn from the current ones. A built-in map never touches the
// counter, so its generation stays 0 and it is never reseeded for this reason.
var customGen atomic.Int64

// customMapSys holds the typed system when the Custom editor is in iterate
// flavor, and is nil the rest of the time.
//
// Deliberately NOT an entry in mapSystems. That table is the catalog of
// built-in maps: MapKeys drives both the render-loop registration and the test
// that every registered map is reachable from the catalog, and a system the
// user just typed has no catalog entry to be reachable from. Keeping it beside
// the table instead means IsMap, MapFor and therefore the Lyapunov readout's
// per-iterate branch all see a map — which is the question that matters — with
// nothing pretending a typed system is a built-in one.
//
// Atomic, because the scene and the readouts look it up from goroutines of
// their own while the equations are typed.
var customMapSys atomic.Pointer[MapSys]

// CustomMapIC is where a typed map starts.
//
// NOT the Custom mode's flow seed (0.1, 0.5, −0.6), which was the obvious
// choice and is wrong: measured, that point is outside Henon's basin. The most
// canonical map anyone would type escapes from it within three iterates, the
// escape guard hands back the initial condition, and the screen fills with the
// same few stray dots forever instead of an attractor. Every built-in map
// starts small and near the origin, and a typed one has the same reasons to.
var CustomMapIC = [3]float64{0.1, 0.1, 0}

// SetCustomMap publishes the typed iterate system. The orbit now belongs to
// the previous equations, and a half-changed cloud is a picture of neither
// system — the generation bump is what says so.
//
// stepNew makes the step, one for each lookup: a step keeps scratch, and a
// native rack's scene and readouts run the map from goroutines of their own.
func SetCustomMap(stepNew func() MapStep) {
	customMapSys.Store(&MapSys{stepNew: stepNew, IC: CustomMapIC, Orbits: 1, gen: int(customGen.Add(1))})
}

// ClearCustomMap withdraws it (flow flavor, or a parse error).
func ClearCustomMap() {
	customGen.Add(1)
	customMapSys.Store(nil)
}

// MapFor is the lookup every map consumer goes through: the built-in table
// first, then the typed system.
func MapFor(key string) (MapSys, bool) {
	if m, ok := mapSystems[key]; ok {
		return m, true
	}
	if key == CustomKey {
		if p := customMapSys.Load(); p != nil {
			m := *p
			m.Step = m.stepNew()
			return m, true
		}
	}
	return MapSys{}, false
}

// MapPoints iterates a map with no browser and returns n iterates, split
// evenly across the map's orbits the way the render loop splits its point
// budget. It returns nil for a key that is not a map: a built-in one, or the
// typed one while Custom is in iterate flavor (MapFor).
//
// The transient and the escape guard are the render loop's own: an orbit that
// escapes restarts from its seed rather than contributing NaNs.
func MapPoints(key string, n int) [][3]float64 {
	m, ok := MapFor(key)
	if !ok {
		return nil
	}
	orbits := m.Count()
	per := max(n/orbits, 1)
	var o Orbits
	o.Ensure(key, m)
	out := make([][3]float64, 0, per*orbits)
	for i := range orbits {
		p := o.At(i)
		for range per {
			nx, ny, nz := m.Step(p[0], p[1], p[2])
			if !Bounded(nx, ny, nz) {
				p = m.Start(i, orbits)
				nx, ny, nz = p[0], p[1], p[2]
			}
			p = [3]float64{nx, ny, nz}
			out = append(out, p)
		}
	}
	return out
}

// Seeds counts the times the orbits were seeded: a cloud of their iterates
// kept from before the last is of parameters no longer set.
func (o *Orbits) Seeds() int { return o.seeds }
