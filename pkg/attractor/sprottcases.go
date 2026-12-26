//go:build js && wasm && !canvasonly

package attractor

import "github.com/0magnet/chaosrack/pkg/dynamics"

// Render/panel half of the Sprott "simple chaotic flows" (J. C. Sprott, "Some
// simple chaotic flows", Phys. Rev. E 50, R647, 1994), cases B–S — the same
// set built as analog circuits at glensstuff.com. Each is a 3-term-ish
// dissipative flow integrated with the shared double-precision RK4 loop
// (integrate3D). The equations themselves live untagged in sprottdata.go so
// the native chaos guard covers them.
//
// The 4D Rössler hyperchaos (O. Rössler, "An equation for hyperchaos", Phys.
// Lett. A 71, 155, 1979) render loop lives here too; it carries a hidden
// fourth state w and plots the (x,y,z) projection.

// scanHold is the trail's own run of a held flow (dynamics.FlowHeld).
var scanHold dynamics.HoldRun

// integ3DMode tracks the mode whose IC last seeded integrate3D's x64 state.
var integ3DMode string

func init() {
	for i := range dynamics.SprottCases {
		c := dynamics.SprottCases[i]
		idx := i
		registerGenerate(c.Key, func() { generateSprottCase(idx) })
	}
}

// integrate3D advances a 3D flow with a fourth-order Runge–Kutta step, keeping
// the integrator state in double precision (x64,y64,z64) *across frames* and
// writing only float32 into the GPU vertex buffer. Double precision matters
// here: several of these systems (Sprott D, L, O and the Rabinovich–Fabrikant
// system that reuses this loop) sit on a thin/weakly-bounded attractor whose
// trajectory escapes to the divergence guard — rendering blank — once state is
// rounded to float32 every frame; in float64 it stays on the attractor. The
// float32 x,y,z globals are kept in sync for the rest of the pipeline.
//
// Under Euler (dynamics.SetIntegrator) it steps forward Euler instead, still
// in double precision.
func integrate3D(dt float64, deriv func(x, y, z float64) (float64, float64, float64)) {
	// Publish this mode's vector field to the flow registry (Model Out FLOW
	// sonification) — free coverage for every integrate3D system.
	dynamics.Capture(run.selectedMode, dt, deriv)
	if swarm.on {
		generateSwarm(dt, deriv)
		return
	}
	euler := dynamics.UsingEuler()
	held, holding := dynamics.FlowHeld(run.selectedMode)
	d := dt * float64(sim.speedScale)
	ic := dynamics.InitCondFor(run.selectedMode) // with the fallback the Euler loop reseeds to
	// Seed the double-precision state from the initial condition when this
	// mode first runs (resetAttractorState may not have run before the first
	// frame on initial page load, which would otherwise leave x64 at 0 and
	// strand systems whose origin is a fixed point).
	if integ3DMode != run.selectedMode {
		sim.x64, sim.y64, sim.z64 = float64(ic[0]), float64(ic[1]), float64(ic[2])
		integ3DMode = run.selectedMode
	}
	const lim = 1e4
	sub := effSubSteps(sim.speedSteps, sim.steps, frameBudgetCompiled)
	for i := scan.begin(run.selectedMode, sub, frameBudgetCompiled); i < sim.steps; i++ {
		if holding {
			sim.x64, sim.y64, sim.z64 = held(&scanHold, sim.x64, sim.y64, sim.z64, d, sub)
			scan.put(i, float32(sim.x64), float32(sim.y64), float32(sim.z64))
			continue
		}
		for range sub {
			if euler {
				dx, dy, dz := deriv(sim.x64, sim.y64, sim.z64)
				sim.x64, sim.y64, sim.z64 = sim.x64+d*dx, sim.y64+d*dy, sim.z64+d*dz
				if sim.x64 != sim.x64 || sim.x64 > lim || sim.x64 < -lim || sim.y64 > lim || sim.y64 < -lim || sim.z64 > lim || sim.z64 < -lim {
					sim.x64, sim.y64, sim.z64 = float64(ic[0]), float64(ic[1]), float64(ic[2])
				}
				continue
			}
			k1x, k1y, k1z := deriv(sim.x64, sim.y64, sim.z64)
			k2x, k2y, k2z := deriv(sim.x64+d/2*k1x, sim.y64+d/2*k1y, sim.z64+d/2*k1z)
			k3x, k3y, k3z := deriv(sim.x64+d/2*k2x, sim.y64+d/2*k2y, sim.z64+d/2*k2z)
			k4x, k4y, k4z := deriv(sim.x64+d*k3x, sim.y64+d*k3y, sim.z64+d*k3z)
			sim.x64 += d / 6 * (k1x + 2*k2x + 2*k3x + k4x)
			sim.y64 += d / 6 * (k1y + 2*k2y + 2*k3y + k4y)
			sim.z64 += d / 6 * (k1z + 2*k2z + 2*k3z + k4z)
			if sim.x64 != sim.x64 || sim.x64 > lim || sim.x64 < -lim || sim.y64 > lim || sim.y64 < -lim || sim.z64 > lim || sim.z64 < -lim {
				sim.x64, sim.y64, sim.z64 = float64(ic[0]), float64(ic[1]), float64(ic[2])
			}
		}
		scan.put(i, float32(sim.x64), float32(sim.y64), float32(sim.z64))
	}
	sim.x, sim.y, sim.z = float32(sim.x64), float32(sim.y64), float32(sim.z64)
	scan.upload(gpu.drawMode)
}

func generateSprottCase(idx int) {
	integrate3D(float64(dynamics.SprottDTs[idx]), dynamics.SprottCases[idx].Deriv)
}

// hyperRosslerWarmup advances the state through the initial transient so the
// first rendered frame already lives on the adult attractor. This system
// expands SLOWLY: from the canonical IC the orbits keep growing for over a
// thousand time units before settling into the full ±270 figure (verified in
// float64 — by t=60 the trajectory is still a small juvenile spiral, which
// made autoFitCamera frame a tiny inner arc and the mode looked broken).
// 1.5M Euler steps at dt=0.001 is ~1500 time units — a few ms of wasm time.
func hyperRosslerWarmup() {
	dt := float64(dynamics.HyperDT)
	xf, yf, zf, wf := float64(sim.x), float64(sim.y), float64(sim.z), float64(dynamics.HyperW)
	// Track the attractor's real extent over the settled tail of the warmup:
	// the visible trail is only a short arc that ORBITS this structure, so
	// the camera and the (frozen) centering must frame the whole thing, not
	// the arc's momentary position.
	const nWarm = 1_500_000
	minX, maxX := 1e30, -1e30
	minY, maxY := 1e30, -1e30
	minZ, maxZ := 1e30, -1e30
	euler := dynamics.UsingEuler()
	for i := range nWarm {
		if euler {
			dx, dy, dz, dw := dynamics.HyperDeriv(xf, yf, zf, wf)
			xf, yf, zf, wf = xf+dt*dx, yf+dt*dy, zf+dt*dz, wf+dt*dw
		} else {
			s := dynamics.RK4x4(dynamics.HyperDeriv, dt, [4]float64{xf, yf, zf, wf})
			xf, yf, zf, wf = s[0], s[1], s[2], s[3]
		}
		// With divergent parameters the warmup itself blows up — bail
		// instead of marching through NaNs.
		if i%512 == 511 && !(xf > -1e6 && xf < 1e6 && yf > -1e6 && yf < 1e6 && zf > -1e6 && zf < 1e6) {
			return
		}
		if i > nWarm/3 {
			if xf < minX {
				minX = xf
			}
			if xf > maxX {
				maxX = xf
			}
			if yf < minY {
				minY = yf
			}
			if yf > maxY {
				maxY = yf
			}
			if zf < minZ {
				minZ = zf
			}
			if zf > maxZ {
				maxZ = zf
			}
		}
	}
	sim.x, sim.y, sim.z, dynamics.HyperW = float32(xf), float32(yf), float32(zf), float32(wf)
	if sim.centerHeld {
		sim.centerReady = true // framed already, and a knob has turned
		return
	}
	// Freeze centering on the structure's true middle and hand autoFitCamera
	// its true half-extent (both in display coordinates, i.e. ×dynamics.HyperScale).
	cx, cy, cz := (minX+maxX)/2, (minY+maxY)/2, (minZ+maxZ)/2
	sim.centerOffset = [3]float32{float32(cx) * dynamics.HyperScale, float32(cy) * dynamics.HyperScale, float32(cz) * dynamics.HyperScale}
	sim.centerReady, sim.centerHeld = true, true
	ext := maxX - cx
	for _, e := range []float64{maxY - cy, maxZ - cz} {
		if e > ext {
			ext = e
		}
	}
	view.fitOverride = float32(ext) * dynamics.HyperScale
	// Also set the camera DIRECTLY: boot/priming call autoFitCamera in orders
	// that can pair the one-shot override with the wrong invocation, and any
	// unpaired call would fit the momentary arc (or worse) instead of the
	// structure. Direct assignment has no ordering dependence.
	dist := fitDistFor(view.fitOverride)
	view.initDist = dist
	view.defaultDist = dist
	view.updateViewMatrix()
}

// hyperPrimed guards the first frame after a hash boot: a page loaded
// directly on #hyperrossler renders before any resetAttractorState, so the
// state would be the unseeded origin with w=0 — which DIVERGES, and the boot
// camera fit framed that garbage (the mode looked blank; the divergence
// guard then quietly reseeded onto a healthy orbit far too small on screen).
var hyperPrimed bool

func generateHyperRossler() {
	if !hyperPrimed {
		hyperPrimed = true
		ic := dynamics.InitCond["hyperrossler"]
		sim.x, sim.y, sim.z, dynamics.HyperW = ic[0], ic[1], ic[2], dynamics.HyperW0
		hyperRosslerWarmup() // also centers + fits the camera to the true extent
	}
	sub := effSubSteps(sim.speedSteps, sim.steps, frameBudgetCompiled)
	sys, _ := dynamics.FlowSteered4(run.selectedMode, &scanHold) // held or free, by the integrator in force
	for i := scan.begin(run.selectedMode, sub, frameBudgetCompiled); i < sim.steps; i++ {
		dt := float64(dynamics.HyperDT * sim.speedScale)
		for range sub {
			if sys.Euler {
				dx, dy, dz, dw := dynamics.HyperDeriv(float64(sim.x), float64(sim.y), float64(sim.z), float64(dynamics.HyperW))
				sim.x, sim.y, sim.z, dynamics.HyperW = sim.x+float32(dt*dx), sim.y+float32(dt*dy), sim.z+float32(dt*dz), dynamics.HyperW+float32(dt*dw)
			} else {
				s := sys.StepAt([4]float64{float64(sim.x), float64(sim.y), float64(sim.z), float64(dynamics.HyperW)}, 0, dt)
				sim.x, sim.y, sim.z, dynamics.HyperW = float32(s[0]), float32(s[1]), float32(s[2]), float32(s[3])
			}
			sim.checkDiverged()
		}
		scan.put(i, sim.x*dynamics.HyperScale, sim.y*dynamics.HyperScale, sim.z*dynamics.HyperScale)
	}
	scan.upload(gpu.drawMode)
}
