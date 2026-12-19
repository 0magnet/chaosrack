//go:build js && wasm && !canvasonly

package attractor

import "github.com/0magnet/chaosrack/pkg/dom"

// liss is the page's Lissajous beam (lissajou.go), whose ratios its knobs
// hold.
var liss = NewLissajousBeam()

// lissKeysOn is the KEYS switch: the beam draws the chord the keys hold.
var lissKeysOn bool

func (l *LissajousBeam) generateLissajou() {
	vertices := sim.vertBuf[:sim.steps*4]
	invN := float32(1) / float32(sim.steps-1)
	if lissKeysOn {
		l.Follow(true, keys.sounding())
	} else {
		l.Follow(false, nil)
	}
	l.Advance(sim.speedScale*float32(scan.frames), sim.speedSteps) // by time, as scanTrail runs a flow on
	for i := range sim.steps {
		j := i * 4
		vertices[j], vertices[j+1], vertices[j+2] = l.At(i, sim.steps)
		vertices[j+3] = float32(i) * invN
	}
	gpu.uploadVerticesOnly(vertices, gpu.drawMode, sim.steps)
}

// lissajouSwitches is the head's switches for the Lissajous model: KEYS.
func lissajouSwitches() []modelSwitch {
	return []modelSwitch{{legend: "keys", tip: doc("sw.lissajou.keys"),
		on: func() bool { return lissKeysOn },
		set: func(v bool) {
			if cb := dom.Doc.Call("getElementById", LissajousKeysID); cb.Truthy() {
				cb.Set("checked", v)
				dom.Fire(cb, "change")
			}
		}}}
}
