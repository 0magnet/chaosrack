package attractor

import (
	"github.com/0magnet/chaosrack/pkg/quad"
	"github.com/0magnet/chaosrack/pkg/takens"
)

// QuadEmbedding is the Quad Embedding (pkg/quad) at a panel's knobs, for the
// page (quad_js.go) and a native rack.
type QuadEmbedding struct {
	*quad.Embedding
	verts []float32
}

// NewQuadEmbedding is a Quad Embedding at the page's defaults.
func NewQuadEmbedding() *QuadEmbedding { return &QuadEmbedding{Embedding: quad.New()} }

// QuadKnobs are the Quad Embedding's knobs, by the page's ids.
var QuadKnobs = []string{
	"quad-win", "quad-lag", "quad-round", "quad-xw", "quad-yw", "quad-zw",
	"quad-turn", "quad-view", "quad-lock", "takens-smooth",
}

// Set turns knob id to v, reporting whether the Quad Embedding has it.
func (q *QuadEmbedding) Set(id string, v float32) bool {
	x := float64(v)
	switch id {
	case "quad-win":
		q.Turns = x
	case "quad-lag":
		q.Lag = x
	case "quad-round":
		q.Round = x
	case "quad-xw":
		q.Turn[0] = x
	case "quad-yw":
		q.Turn[1] = x
	case "quad-zw":
		q.Turn[2] = x
	case "quad-turn":
		q.Spin = x
	case "quad-view":
		q.View = x
	case "quad-lock":
		q.Lock = v > 0.5
	case "takens-smooth":
		q.Smooth = takens.Smooth(v)
	default:
		return false
	}
	return true
}

// Hear takes the next samples of the four signals.
func (q *QuadEmbedding) Hear(signals [4][]float32, rate int) {
	q.SampleRate = rate
	q.Push(signals)
}

// Reach is how far the figure goes from the middle, which the camera is
// fitted to.
func (q *QuadEmbedding) Reach() float64 { return quad.Reach(q.View) }

// FigureNext is the figure dt seconds after the last, its fourth dimension the
// place along the trail a trail-sourced gradient colors by.
func (q *QuadEmbedding) FigureNext(dt float64) Figure {
	if q.verts == nil {
		q.verts = make([]float32, 4*quadBudget)
	}
	n := q.Frame(dt, q.verts)
	fig := Figure{Kind: FigurePath, Points: make([][3]float64, n), Ages: make([]float32, n)}
	for i := range n {
		p := q.verts[4*i:]
		fig.Points[i] = [3]float64{float64(p[0]), float64(p[1]), float64(p[2])}
		fig.Ages[i] = p[3]
	}
	return fig
}

// quadBudget is a native Quad Embedding's point budget, the page's default.
const quadBudget = 20000
