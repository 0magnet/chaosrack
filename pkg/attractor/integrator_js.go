//go:build js && wasm && !canvasonly

package attractor

import (
	"strings"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// Every flow's INTG position (dynamics/integrator.go): a labeled position
// after its constants, all of them turning the one integrator. Each is a
// parameter like any other, with its own hidden slider, so the slider input
// writes the value and starts the trajectory again as a constant does; what
// is left here is keeping them all, and Custom's own INTG cell, at the same
// setting.

func init() {
	for _, k := range dynamics.Keys() {
		paramLabels[k+dynamics.IntegratorSuffix] = dynamics.IntegratorNames
	}
}

// paramDocID is the manual's id for a parameter: its own, but for every
// flow's INTG position (p.intg), HOLD (p.hold) and LOOP (p.loop), which share
// one entry each. A flow that cannot be held says so instead (constanthelp.go).
func paramDocID(id string) string {
	if strings.HasSuffix(id, dynamics.IntegratorSuffix) {
		return "intg"
	}
	for _, s := range []string{dynamics.HoldSuffix, dynamics.HoldLoopSuffix} {
		if mode, ok := dynamics.SteerParam(id); ok && strings.HasSuffix(id, s) && dynamics.HoldRefusal(mode) == "" {
			return s[1:]
		}
	}
	return id
}

// syncingIntegrator guards syncIntegratorCells against its own events: each
// cell it moves answers with an input event of its own.
var syncingIntegrator bool

// syncIntegratorCells puts every built INTG cell, and Custom's, at the
// integrator in force. A cell not built yet is built from the value, which is
// already right.
func syncIntegratorCells() {
	if syncingIntegrator || !dom.Doc.Truthy() {
		return
	}
	syncingIntegrator = true
	defer func() { syncingIntegrator = false }()
	want := "0"
	if dynamics.UsingEuler() {
		want = "1"
	}
	ss := dom.Doc.Call("querySelectorAll", `input[type=range][id$="`+dynamics.IntegratorSuffix+`"]`)
	for i := range ss.Length() {
		s := ss.Index(i)
		if s.Get("value").String() != want {
			s.Set("value", want)
			dom.Fire(s, "input")
		}
	}
	custom.showIntegrator()
}

// isIntegratorParam reports whether id is a flow's INTG position.
func isIntegratorParam(id string) bool { return strings.HasSuffix(id, dynamics.IntegratorSuffix) }

// constantsOnly is ps less a flow's INTG, HOLD and LOOP: what a bifurcation
// sweeps and a modulation routes to, which a switch between two integrators or
// a hold on the flow is not. A Grid's views may still differ by them, and show
// them side by side.
func constantsOnly(ps []paramDef) []paramDef {
	for i, p := range ps {
		if isIntegratorParam(p.ID) {
			return ps[:i]
		}
	}
	return ps
}
