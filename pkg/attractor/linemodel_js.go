//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"slices"
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/geom"
	"github.com/0magnet/chaosrack/pkg/glctx"
)

// Drawing a model on the page from its descriptor alone: its Lines at its
// knobs, rebuilt only when a knob has moved, coarsely while it is moving and
// in full once it has been still for surfaceSettleMs, as the Custom model's
// surface is.

// lineModel is one such model's knobs and what was last built.
type lineModel struct {
	model *Model
	knobs []float32
	built []float32 // nil before the first drawing
	draft bool      // what is on the GPU is the coarse drawing
	at    float64   // when a knob last moved, ms
	lines geom.Lines
}

// lineModels are the models with Lines that have no variables of their own
// (paramValues), which are the ones with no generator of their own.
var lineModels = func() map[string]*lineModel {
	out := map[string]*lineModel{}
	for key, m := range modelsByKey {
		if m.Lines == nil || slices.ContainsFunc(m.Knobs, func(k ModelKnob) bool { return paramValues[k.ID] != nil }) {
			continue
		}
		lm := &lineModel{model: m, knobs: make([]float32, len(m.Knobs))}
		for i, k := range m.Knobs {
			lm.knobs[i] = k.Def
		}
		out[key] = lm
	}
	return out
}()

// reach is how far the drawing goes from the center. A cube's corners reach
// √3 of its half width, which a camera fitted to its faces has out of sight.
func (m *lineModel) reach() float32 {
	far := float32(0)
	for v := m.lines.Vertices; len(v) >= 3; v = v[3:] {
		far = max(far, v[0]*v[0]+v[1]*v[1]+v[2]*v[2])
	}
	return float32(math.Sqrt(float64(far)))
}

func (m *lineModel) generate() {
	now := js.Global().Get("performance").Call("now").Float()
	moved := m.built == nil || !slices.Equal(m.knobs, m.built)
	settled := m.draft && now-m.at >= surfaceSettleMs
	if !moved && !settled && gpu.staticGeomCached(glctx.Types.Line) {
		return
	}
	if moved || settled {
		// The first drawing is whole: nothing is moving yet.
		m.draft = moved && m.built != nil
		m.lines = m.model.Lines(panelKnobValues(m.model.Key), m.draft)
		gpu.staticDirty = true
	}
	if moved {
		m.built, m.at = slices.Clone(m.knobs), now
		equationLinesRefresh(m.model.Key)
	}
	gpu.uploadBuffersIndexed(m.lines.Vertices, m.lines.Indices, glctx.Types.Line)
}

// panelKnobValues are mode's parameters as its panel has them now, in order.
func panelKnobValues(mode string) []float64 {
	ps := attractorParams[mode]
	out := make([]float64, len(ps))
	for i, p := range ps {
		out[i] = float64(*p.Value)
	}
	return out
}

// equationLines are the Equation module's four lines for a model that is no
// system of equations, as label and text, and whether the second is a
// function the Custom model can run; false for a model with none.
func equationLines(mode string) (lines [4][2]string, runnable, ok bool) {
	m := ModelOf(mode)
	switch {
	case mode == "polyhedron":
		lines, runnable = polyEquationLines()
	case m.Equation != nil:
		lines, runnable = m.Equation(panelKnobValues(mode)), m.Extent != nil
	default:
		return lines, false, false
	}
	return lines, runnable, true
}

// equationLinesRefresh rewrites the Equation module's lines, if it is showing
// mode's: its knobs have moved.
func equationLinesRefresh(mode string) {
	lines, runnable, _ := equationLines(mode)
	for i, l := range lines {
		inp := dom.Doc.Call("getElementById", "eqv-"+strconv.Itoa(i))
		if !inp.Truthy() || inp.Call("getAttribute", "data-model").String() != mode {
			return
		}
		if lbl := inp.Get("previousSibling"); lbl.Truthy() && lbl.Get("textContent").String() != l[0] {
			lbl.Set("textContent", l[0])
		}
		if inp.Get("value").String() != l[1] {
			inp.Set("value", l[1])
		}
		inp.Set("disabled", i != 1 || !runnable)
	}
}
