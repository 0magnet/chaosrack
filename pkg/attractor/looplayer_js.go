//go:build js && wasm && !canvasonly

package attractor

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/looper"
)

// The Looper's layers as figures on the page (looplayer.go). Each layer has a
// tap of its own and, for every model, what that model remembers of the sound
// it has heard. A cell's pass swaps them in for the rack's and back out.

// loopEarsRest is how long a layer's tap stays open unread, in milliseconds.
const loopEarsRest = 2000

// loopEarRing is the sound a delay embedding keeps, and where it is in it.
type loopEarRing struct {
	ring      []float32
	w, cursor int
}

// loopEar is one layer's hearing.
type loopEar struct {
	tap           audioTap
	from          audiosrc.Source
	at            float64 // the frame it was last read in, in milliseconds
	takens, polar loopEarRing
	stereo        *stereoInst
	quad          quadMode
	surfaces      map[string]*surfaceMode
}

// loopHearing is every layer's.
type loopHearing struct {
	ear [looper.LayersMost]*loopEar
	// source is the layer's sound while a pass draws it, nil outside one.
	source audiosrc.Source
}

var loopEars loopHearing

// hear has the pass for model mode draw layer i, and gives back what puts the
// rack's own sound in its place again.
func (h *loopHearing) hear(mode string, i int) func() {
	if !loops.layers[i].out.Truthy() && !loops.ensureGraph() {
		return func() {}
	}
	if h.ear[i] == nil {
		h.ear[i] = &loopEar{
			takens: loopEarRing{cursor: tapUnjoined}, polar: loopEarRing{cursor: tapUnjoined},
			stereo: newStereoInst(), quad: quadMode{QuadEmbedding: NewQuadEmbedding(), cursor: tapUnjoined},
			surfaces: map[string]*surfaceMode{},
		}
	}
	e := h.ear[i]
	e.take(&loops.layers[i])
	e.swap(mode)
	source, inst := h.source, stereo
	h.source = e.from
	for _, id := range StereoKnobs {
		if f, now := e.stereo.field(id), inst.field(id); f != nil && now != nil {
			*f = *now
		}
	}
	stereo = e.stereo
	return func() {
		h.source, stereo = source, inst
		e.swap(mode)
	}
}

// swap changes the rack's hearing for the layer's, or back.
func (e *loopEar) swap(mode string) {
	tap, e.tap = e.tap, tap
	r := &e.takens
	emb.ring, emb.w, emb.cursor, r.ring, r.w, r.cursor = r.ring, r.w, r.cursor, emb.ring, emb.w, emb.cursor
	r = &e.polar
	polar.ring, polar.w, polar.cursor, r.ring, r.w, r.cursor = r.ring, r.w, r.cursor, polar.ring, polar.w, polar.cursor
	q := &e.quad
	quadEmb.QuadEmbedding, q.QuadEmbedding = q.QuadEmbedding, quadEmb.QuadEmbedding
	quadEmb.cursor, q.cursor, quadEmb.last, q.last = q.cursor, quadEmb.cursor, q.last, quadEmb.last
	if s := surfaceModes[mode]; s != nil {
		if e.surfaces[mode] == nil {
			e.surfaces[mode] = &surfaceMode{key: s.key, knobs: s.knobs, cursor: tapUnjoined, reach: s.reach, layer: true}
		}
		m := e.surfaces[mode]
		m.reach = s.reach // one camera for them all
		*s, *m = *m, *s
	}
}

// take brings the layer's sound in, once a frame, from a tap opened the first
// time.
func (e *loopEar) take(v *loopVoices) {
	if e.from == nil {
		e.from = audiosrc.NewTap(loops.ctx, v.ear)
		e.tap.src = e.from
		e.tap.ringL, e.tap.ringR = make([]float32, tapRingSize), make([]float32, tapRingSize)
		e.tap.ringA, e.tap.ringB = make([]float32, tapRingSize), make([]float32, tapRingSize)
		e.tap.scratch, e.tap.scratchR = make([]float32, 4096), make([]float32, 4096)
	}
	if e.at == frameNowMs {
		return
	}
	e.at = frameNowMs
	a := &e.tap
	for drained := 0; drained < tapDrainCap; {
		n := e.from.DrainStereo(a.scratch, a.scratchR)
		for i := range n {
			a.ringL[a.w%tapRingSize], a.ringR[a.w%tapRingSize] = a.scratch[i], a.scratchR[i]
			a.w++
		}
		if drained += n; n < len(a.scratch) {
			break
		}
	}
	// Its samples come before they are heard, as the rack's own do (pace).
	a.back = 0
	if at, now, heard := frameAudioAt(frameNowMs); heard {
		a.back = min(max(int(math.Round((now-at)*float64(e.from.SampleRate()))), 0), tapRingSize/4)
	}
}

// rest closes the taps nothing reads any more.
func (h *loopHearing) rest() {
	for _, e := range h.ear {
		if e == nil || e.from == nil || frameNowMs-e.at < loopEarsRest {
			continue
		}
		e.from.Close()
		e.from, e.tap = nil, audioTap{}
		e.takens, e.polar = loopEarRing{cursor: tapUnjoined}, loopEarRing{cursor: tapUnjoined}
		e.quad.cursor = tapUnjoined
		for _, s := range e.surfaces {
			s.cursor = tapUnjoined
		}
	}
}
