package effectchain

import "math"

const (
	modelSeconds = 1.0  // how long the model's loudness is remembered
	modelLeast   = 1e-3 // the loudness under which there is no model's signal
)

// model multiplies the sound by two of the running model's three signals, one
// on each side, each brought to its own full swing.
type model struct {
	fall  float64
	peak  [3]float64
	last  [3]float64
	there float64 // 1 with a signal, 0 where the model has none
	step  float64
}

func newModel(rate float64) *model {
	return &model{fall: math.Exp(-1 / (modelSeconds * rate)), step: 1 / (chainFadeSeconds * rate)}
}

func (m *model) start(_ *block) {
	clear(m.peak[:])
	m.there = 0
}

func (m *model) run(b *block) {
	// Switched off, the model may stop at once, before this has gone.
	hold := b.now[ModelOn] < 0.5
	// SIG goes round the pairs: x and y, y and z, z and x.
	for i := range b.n {
		pair := b.at(ModelSignals, i)
		first := max(0, 1-pair)
		second := max(0, 1-math.Abs(pair-1))
		third := max(0, pair-1)
		loud := 0.0
		for c := range m.peak {
			if !hold {
				m.last[c] = b.model[c][i]
			}
			v := math.Abs(m.last[c])
			m.peak[c] = max(v, m.peak[c]*m.fall)
			loud = max(loud, m.peak[c])
		}
		if loud > modelLeast {
			m.there = min(1, m.there+m.step)
		} else {
			m.there = max(0, m.there-m.step)
		}
		x := m.last[0] / max(m.peak[0], modelLeast)
		y := m.last[1] / max(m.peak[1], modelLeast)
		z := m.last[2] / max(m.peak[2], modelLeast)
		depth := b.at(ModelDepth, i) * m.there
		b.l[i] *= 1 + depth*(1.5*(first*x+second*y+third*z)-1)
		b.r[i] *= 1 + depth*(1.5*(first*y+second*z+third*x)-1)
	}
}
