//go:build js && wasm && !canvasonly

package attractor

import "github.com/0magnet/chaosrack/pkg/dynamics"

// generateClassic is THE render loop for every classic flow mode. Under RK4,
// the integrator in force by default, it is the shared double-precision loop
// every other flow runs through (integrate3D). Under Euler it is the page's
// original loop: forward-Euler at the mode's dt, speedSteps sub-steps per
// stored point, float32 state carried across frames. It replaced ten
// byte-identical per-mode copies — each classic file now contributes only its
// parameter vars and its deriv (registered in flowregistry.go), so the
// equations exist in exactly one place, shared with the audio integrator.
func generateClassic(mode string) {
	dtp, deriv, ok := dynamics.Classic(mode)
	if !ok {
		return
	}
	// The swarm is drawn by integrate3D under either integrator, and so is a
	// held flow, which is stepped by RK4 (dynamics.FlowSteered).
	_, _, held, _ := dynamics.FlowSteered(mode, nil)
	if swarm.on || held || !dynamics.UsingEuler() {
		if dt, f, ok := dynamics.FlowFor(mode); ok {
			integrate3D(dt, f)
			return
		}
	}
	sub := effSubSteps(sim.speedSteps, sim.steps, frameBudgetCompiled)
	for i := scan.begin(mode, sub, frameBudgetCompiled); i < sim.steps; i++ {
		dt := *dtp * sim.speedScale
		for range sub {
			dx, dy, dz := deriv(sim.x, sim.y, sim.z)
			sim.x, sim.y, sim.z = sim.x+dt*dx, sim.y+dt*dy, sim.z+dt*dz
			if diverged(sim.x, sim.y, sim.z) {
				sim.reseed()
			}
		}
		scan.put(i, sim.x, sim.y, sim.z)
	}
	// Where integrate3D takes over from, when the flow is held.
	sim.x64, sim.y64, sim.z64 = float64(sim.x), float64(sim.y), float64(sim.z)
	integ3DMode = mode
	scan.upload(gpu.drawMode)
}
