//go:build js && wasm && !canvasonly

package attractor

import "github.com/0magnet/chaosrack/pkg/dynamics"

// registerNamedFlows gives each of dynamics.NamedFlows its generator.
func registerNamedFlows() {
	for _, f := range dynamics.NamedFlows {
		if f.Equations[3] != "" {
			registerGenerate(f.Key, func() { integrate4D(f.Key) })
			continue
		}
		deriv := f.Deriv()
		registerGenerate(f.Key, func() { integrate3D(f.StepNow(), deriv) })
	}
}

// integrate4D draws the trail of a registered flow of four variables, the first
// three of them as they are.
func integrate4D(mode string) {
	sys, ok := dynamics.FlowSteered4(mode, &scanHold)
	if !ok {
		return
	}
	if integ3DMode != mode {
		ic := dynamics.InitCondFor(mode)
		sim.x64, sim.y64, sim.z64 = float64(ic[0]), float64(ic[1]), float64(ic[2])
		sys.SetW(sys.W0)
		integ3DMode = mode
	}
	dt := sys.Dt() * float64(sim.speedScale)
	sub := effSubSteps(sim.speedSteps, sim.steps, frameBudgetCompiled)
	v := [4]float64{sim.x64, sim.y64, sim.z64, sys.W()}
	for i := scan.begin(mode, sub, frameBudgetCompiled); i < sim.steps; i++ {
		for range sub {
			v = sys.StepAt(v, 0, dt)
			if flow4Escaped(v) {
				ic := dynamics.InitCondFor(mode)
				v = [4]float64{float64(ic[0]), float64(ic[1]), float64(ic[2]), sys.W0}
			}
		}
		scan.put(i, float32(v[0]), float32(v[1]), float32(v[2]))
	}
	sim.x64, sim.y64, sim.z64 = v[0], v[1], v[2]
	sys.SetW(v[3])
	sim.x, sim.y, sim.z = float32(v[0]), float32(v[1]), float32(v[2])
	scan.upload(gpu.drawMode)
}

// flow4Escaped reports a state far off every figure, or no number at all.
func flow4Escaped(v [4]float64) bool {
	const far = 1e4
	for _, c := range v {
		if !(c > -far && c < far) {
			return true
		}
	}
	return false
}
