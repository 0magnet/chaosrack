//go:build js && wasm && !canvasonly

package attractor

import "github.com/0magnet/chaosrack/pkg/quad"

// The Quad Embedding (quad.go) on the page: reading the tap, and drawing the
// trail through the attractors' own pipeline.

// quadMode is the model, its place in the tap, and its knobs.
type quadMode struct {
	*QuadEmbedding
	cursor int
	buf    [4][]float32
	last   float64 // when the last frame was, in milliseconds
	reach  float64 // what the camera is fitted to, 0 to fit it

	winF, lagF, roundF, xwF, ywF, zwF, turnF, viewF, lockF float32
}

var quadEmb = func() quadMode {
	q := quadMode{QuadEmbedding: NewQuadEmbedding(), cursor: tapUnjoined}
	for c := range q.buf {
		q.buf[c] = make([]float32, 4096)
	}
	for _, k := range modelQuad.Knobs {
		if f := q.field(k.ID); f != nil {
			*f = k.Def
		}
	}
	return q
}()

func (q *quadMode) field(id string) *float32 {
	switch id {
	case "quad-win":
		return &q.winF
	case "quad-lag":
		return &q.lagF
	case "quad-round":
		return &q.roundF
	case "quad-xw":
		return &q.xwF
	case "quad-yw":
		return &q.ywF
	case "quad-zw":
		return &q.zwF
	case "quad-turn":
		return &q.turnF
	case "quad-view":
		return &q.viewF
	case "quad-lock":
		return &q.lockF
	}
	return nil
}

// generate is the model's frame.
func (q *quadMode) generate() {
	for _, id := range QuadKnobs {
		if f := q.field(id); f != nil {
			q.Set(id, *f)
		}
	}
	q.Smooth = takensSmooth()
	q.SampleRate = takensSourceRate()
	for tap.ready() {
		n := tap.readFour(&q.cursor, q.buf)
		if n <= 0 {
			break
		}
		var fresh [4][]float32
		for c := range fresh {
			fresh[c] = q.buf[c][:n]
		}
		q.Push(fresh)
		if n < len(q.buf[0]) {
			break
		}
	}
	// No time at all for a second drawing of the same frame, a grid cell's.
	dt := max(frameNowMs-q.last, 0) / 1000
	q.last = frameNowMs

	// The figure's middle is the origin, whatever is playing.
	sim.centerOffset, sim.centerReady = [3]float32{}, true
	nv := q.Frame(dt, sim.vertBuf[:4*min(sim.steps, len(sim.vertBuf)/4)])
	gpu.soundUpload(sim.vertBuf[:4*nv], quad.Size)
	if reach := q.Reach(); reach != q.reach {
		q.reach = reach
		view.autoFitCamera()
	}
}

// armFit makes the next frame frame the camera on the figure.
func (q *quadMode) armFit() { q.reach = 0 }
