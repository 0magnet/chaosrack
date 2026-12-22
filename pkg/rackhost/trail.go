package rackhost

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// trail is a flow integrated as the page integrates it: the last Trail
// points of its run, run on each frame from where the last frame ended, so
// the figure is redrawn by the motion along it rather than shown once. It
// runs on by Trail points a 60 Hz frame (attractor.TrailPace), so it moves
// along the figure at the same speed at any frame rate.
type trail struct {
	key     string
	intg    dynamics.Integrator // the one the run was started under
	x, y, z float64
	off     float64 // how far along x from the model's start this one begins
	pts     [][3]float64
	pace    attractor.TrailPace
	// exact runs on by every point a frame stands for, as a render must to
	// be the same each time (NewOffline). Live, a frame slower than 30 Hz
	// runs on at most a Trail past its window: the points between are
	// integrated only to be dropped, and the window is new either way.
	exact bool
	// params is the rack's constants, which the flow is run at.
	params *dynamics.ParamSet
}

// trailYieldSteps is how many steps a trail runs between two chances for
// another rack, or this one's speaker, to have the constants.
const trailYieldSteps = 256

// trailBudget is the most integration steps one frame does. The page's is
// 4,000,000 steps on a GPU's schedule; this one runs on the CPU between
// terminal frames, and a long Trail is cut short here rather than the frame
// held up: the run is as long as the budget allows.
const trailBudget = 200_000

// speedSteps is the Speed knob as the page applies it: a log10 setting, 0 for
// one step a point, whole sub-steps above 1, a shorter step below.
func speedSteps(logVal float64) (sub int, scale float64) {
	speed := math.Pow(10, logVal)
	if speed >= 1 {
		return int(speed + 0.5), 1
	}
	return 1, speed
}

// advance runs the flow key on, a trail n points long, at speed (the Speed
// knob's setting), for a frame that stands for frames 60 Hz frames
// (attractor.FramesElapsed). It reports false for a flow the rack cannot
// step, which is drawn from its fixed trajectory instead.
func (t *trail) advance(key string, n int, speed, frames float64) bool {
	return t.advanceIn(key, n, speed, frames, trailBudget)
}

// advanceIn is advance within budget integration steps.
func (t *trail) advanceIn(key string, n int, speed, frames float64, budget int) (ran bool) {
	t.params.Use(func() { ran = t.run(key, n, speed, frames, budget) })
	return ran
}

// run is advanceIn with the rack's constants in force.
func (t *trail) run(key string, n int, speed, frames float64, budget int) bool {
	dt, f, ok := dynamics.FlowFor(key)
	if !ok || dt <= 0 {
		return false
	}
	// A different integrator is, for a chaotic flow, a different trajectory:
	// start it again, as the page does when the INTG cell is turned.
	euler := dynamics.UsingEuler()
	fresh := false
	if key != t.key || t.intg != dynamics.CurrentIntegrator() {
		t.key, t.intg = key, dynamics.CurrentIntegrator()
		t.seed()
		fresh = true
	}
	sub, scale := speedSteps(speed)
	if n < 2 {
		n = 2
	}
	// The budget is spent on sub-steps first, as the page's effSubSteps does,
	// and then on the run's length.
	sub = max(min(sub, budget/n), 1)
	n = min(n, budget/sub)
	h := dt * scale
	// A trail started again, or of another length, has no window to run on
	// from: it is run a whole Trail.
	run := n
	if fresh || len(t.pts) != n {
		t.pace.Reset()
	} else {
		// What a dropped frame catches up on beyond a Trail is in the budget
		// too: past it the trail loses ground rather than hold the frame up.
		run = min(t.pace.Points(n, frames), max(n, budget/sub))
		if !t.exact {
			run = min(run, 2*n)
		}
	}
	if cap(t.pts) < n {
		t.pts = make([][3]float64, n)
	}
	t.pts = t.pts[:n]
	from, skip := attractor.TrailSlide(t.pts, run)
	steps := 0
	for i := from - skip; i < n; i++ {
		if steps += sub; steps >= trailYieldSteps {
			steps = 0
			t.params.Yield()
		}
		for range sub {
			if euler {
				dx, dy, dz := f(t.x, t.y, t.z)
				t.x, t.y, t.z = t.x+h*dx, t.y+h*dy, t.z+h*dz
				continue
			}
			t.x, t.y, t.z = dynamics.RK4(f, h, t.x, t.y, t.z)
		}
		if gone(t.x, t.y, t.z) {
			// A constant that throws the flow off its attractor: start it
			// again, as the page reseeds, rather than draw a line to nowhere.
			t.seed()
		}
		if i >= 0 {
			t.pts[i] = [3]float64{t.x, t.y, t.z}
		}
	}
	return true
}

func (t *trail) seed() {
	ic := dynamics.InitCondFor(t.key)
	t.x, t.y, t.z = float64(ic[0])+t.off, float64(ic[1]), float64(ic[2])
}

// gone is the page's test for a flow that has left: not a number, or past
// 1e4 on any axis.
func gone(x, y, z float64) bool {
	const lim = 1e4
	return math.IsNaN(x+y+z) || math.Abs(x) > lim || math.Abs(y) > lim || math.Abs(z) > lim
}
