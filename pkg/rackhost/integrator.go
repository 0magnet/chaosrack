package rackhost

import (
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// customIntID is Custom's INTG position, whose settings run euler, rk4: the
// other way round from every other flow's, which run rk4, euler.
const customIntID = "custom-int-select"

// mirrorIntegrator turns every flow's INTG position to match id, which has
// just been set to v. They all turn the one integrator, and the scene writes
// each position into it in turn (flowValues): left apart, whichever was
// written last would win. Called with r.mu held.
func (r *Rack) mirrorIntegrator(id, v string) {
	var euler bool
	switch {
	case attractor.InsideKnobOf(id) != "": // the picture's own
		return
	case id == customIntID:
		euler = v == "0"
	case strings.HasSuffix(id, dynamics.IntegratorSuffix):
		euler = v == "1"
	default:
		return
	}
	for other, i := range r.byID {
		c := &r.ctls[i]
		switch {
		case other == id || attractor.InsideKnobOf(other) != "":
			continue
		case other == customIntID:
			c.Value = map[bool]string{true: "0", false: "1"}[euler]
		case strings.HasSuffix(other, dynamics.IntegratorSuffix):
			c.Value = map[bool]string{true: "1", false: "0"}[euler]
		default:
			continue
		}
		r.turn(c)
	}
	if euler {
		r.params.IntegratorSet(dynamics.EulerIntegrator)
	} else {
		r.params.IntegratorSet(dynamics.RK4Integrator)
	}
}
