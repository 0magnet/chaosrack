//go:build js && wasm && !canvasonly

package attractor

import "github.com/0magnet/chaosrack/pkg/audiosrc"

// The Graphic Artist on the page: GraphicArtist (graphicartist.go) traced
// into the vertex buffer.

var ga = *NewGraphicArtist()

// gaFeeds are the page's generators, the rack's signal and the
// Mixer's sends from the bus, for the oscillators' sources.
var gaFeeds = GraphicArtistFeeds{
	Gen:   func(i int) audiosrc.GenVoice { return aud.fg().Voice(i) },
	Rack:  gaRackWindow,
	Sends: func(n int) (a, b []float32) { return aud.rackBus().ModWindow(n) },
}

// generateGraphicArtist traces one closed pass of the Lissajous wireframe into
// the vertex buffer, drifting a frame's worth. Called every frame from
// generateForMode, so it continuously renders like the attractors.
func generateGraphicArtist() {
	gaFeeds.SampleRate = float64(aud.activeAudioSource().SampleRate())
	ga.FeedsSet(gaFeeds)
	ga.Drift(1, sim.speedScale)
	vertices := sim.vertBuf[:sim.steps*4]
	invN := float32(1) / float32(sim.steps-1)
	ga.Trace(sim.steps, func(i int, x, y, z float64) {
		j := i * 4
		vertices[j], vertices[j+1], vertices[j+2], vertices[j+3] = float32(x), float32(y), float32(z), float32(i)*invN
	})
	gpu.uploadVerticesOnly(vertices, gpu.drawMode, sim.steps)
}

// gaRackWindow is the newest n samples of the rack's signal, as the XY scope
// snapshots it, or none while the rack has no signal.
func gaRackWindow(n int) (l, r []float32) {
	src := aud.activeAudioSource()
	if !src.Ready() {
		return nil, nil
	}
	l, r = make([]float32, n), make([]float32, n)
	src.TimeDomainStereo(l, r)
	return l, r
}
