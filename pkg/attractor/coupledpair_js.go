//go:build js && wasm && !canvasonly

package attractor

// The Coupled Pair on the page (coupledpair.go): its knobs, and its path
// through the flows' own lines.

// coupledPage is the pair on the page.
var coupledPage = struct {
	pair  *CoupledPair
	knobs map[string]*float32
	last  float64 // when the last frame was, in milliseconds
}{knobs: coupledKnobs()}

func coupledKnobs() map[string]*float32 {
	out := map[string]*float32{}
	for _, k := range modelCoupledPair.Knobs {
		v := k.Def
		out[k.ID] = &v
	}
	return out
}

// generateCoupledPair draws the pair's frame.
func generateCoupledPair() {
	c := &coupledPage
	if c.pair == nil {
		c.pair = NewCoupledPair()
	}
	for id, v := range c.knobs {
		c.pair.Set(id, *v)
	}
	c.pair.Pace(sim.steps, float64(max(sim.speedSteps, 1))*float64(sim.speedScale))
	// No time at all for a second drawing of the same frame, a grid cell's, and
	// no more than a quarter of a second for one after a stall.
	since := max(frameNowMs-c.last, 0) / 1000
	dt := min(since, 0.25)
	c.last = frameNowMs
	if run.paused {
		dt = 0
	}
	opening.flatFollow(modelCoupledPair.Key)
	path := c.pair.Next(dt)
	sim.centerOffset, sim.centerReady = [3]float32{}, true
	r := float32(c.pair.Reach())
	gpu.setGradientRange(-r, r, -r, r, -r, r)
	gpu.uploadPath(path.Vertices, path.Lights)
	figureReadoutsWrite(c.pair)
}

// coupledVoiceRender is Model Out's pair at the panel's knobs.
func coupledVoiceRender(v *CoupledVoice, out *[3][]float32, n int, rate float64) {
	for id, x := range coupledPage.knobs {
		v.Set(id, *x)
	}
	v.Render(out, n, modelSpeed(), float64(modelOut.level)/100, rate)
}
