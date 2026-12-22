//go:build js && wasm && !canvasonly

package attractor

import "github.com/0magnet/chaosrack/pkg/glctx"

// The Pitch Spiral (pitchspiral.go) on the page: reading the tap, and
// drawing the lines through the attractors' own pipeline, which gives it the
// camera, the gradient and Model Out.

// pitchSpiral is the model, and its place in the tap.
type pitchSpiral struct {
	PitchSpiral
	cursor int
	buf    []float32
	reach  float64 // what the camera is fitted to, 0 to fit it
}

var pspiral = pitchSpiral{PitchSpiral: *NewPitchSpiral(), cursor: tapUnjoined}

// pitchSpiralParams are the knobs as the Parameters module lists them.
var pitchSpiralParams = []paramDef{
	{"pitchspiral-chan", "src", &pspiral.chanF, 0, 0, float32(len(tapChanNames) - 1), 1},
	{"pitchspiral-top", "top", &pspiral.topF, -10, -60, 20, 1},
	{"pitchspiral-range", "rnge", &pspiral.rangeF, 40, 10, 100, 5},
	{"pitchspiral-avg", "avg", &pspiral.avgF, 2, 0, 10, 1},
	{"pitchspiral-link", "link", &pspiral.linkF, 4, 0, SpiralLinkMax, 1},
	{"pitchspiral-rise", "rise", &pspiral.riseF, 0.22, 0, 0.5, 0.01},
}

// generate is the model's frame.
func (p *pitchSpiral) generate() {
	if p.buf == nil {
		p.buf = make([]float32, 4096)
	}
	sr := takensSourceRate()
	for tap.ready() {
		n := tap.readChan(&p.cursor, p.buf, tapChanSel(p.chanF))
		if n <= 0 {
			break
		}
		p.Push(p.buf[:n], sr)
		if n < len(p.buf) {
			break
		}
	}
	p.Advance(1)

	// The figure's middle is the helix's, whatever is playing.
	sim.centerOffset, sim.centerReady = [3]float32{}, true
	v, o := sim.vertBuf, 0
	p.eachSegment(func(x, y, z, age float32) {
		if o+4 <= len(v) {
			v[o], v[o+1], v[o+2], v[o+3] = x, y, z, age
			o += 4
		}
	})
	o -= o % 8 // whole lines
	// Its lines are a figure's and not a beam's path: a long one is no dimmer.
	gpu.dwell.even = true
	gpu.uploadVerticesOnly(v[:o], glctx.Types.Lines, o/4)
	gpu.dwell.even = false
	r := float32(spiralSpine + spiralReach)
	h := float32(max(p.rise(), 0.01) * 4)
	gpu.setGradientRange(-r, r, -h, h, -r, r)
	if reach := p.Reach(); reach != p.reach {
		p.reach = reach
		view.fitOverride = float32(reach)
		view.autoFitCamera()
	}
}

// armFit makes the next frame frame the camera on the spiral.
func (p *pitchSpiral) armFit() { p.reach = 0 }
