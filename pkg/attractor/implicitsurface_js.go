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

// Drawing the Gyroid and the Algebraic Surface (implicitsurface.go) on the
// page: rebuilt only when a knob has moved, coarsely while it is moving and
// in full once it has been still for surfaceSettleMs, as the Custom model's
// surface is.

// implicitModel is one of the two models' knobs and what was last built.
type implicitModel struct {
	model string
	knobs []float32
	built []float32
	draft bool    // what is on the GPU is the coarse drawing
	at    float64 // when a knob last moved, ms
	lines geom.Lines
}

func newImplicitModel(model string) *implicitModel {
	return &implicitModel{model: model, knobs: slices.Clone(ImplicitDefaults[model])}
}

var implicitModels = map[string]*implicitModel{
	"gyroid":    newImplicitModel("gyroid"),
	"algebraic": newImplicitModel("algebraic"),
}

// implicitParam is knob i of model, as its Parameters module lists it.
func implicitParam(model string, i int, label string, lo, hi, step float32) paramDef {
	return paramDef{ImplicitKnobs[model][i], label, &implicitModels[model].knobs[i], ImplicitDefaults[model][i], lo, hi, step}
}

// reach is how far the drawing goes from the center. A cube's corners reach
// √3 of its half width, which a camera fitted to its faces has out of sight.
func (m *implicitModel) reach() float32 {
	far := float32(0)
	for v := m.lines.Vertices; len(v) >= 3; v = v[3:] {
		far = max(far, v[0]*v[0]+v[1]*v[1]+v[2]*v[2])
	}
	return float32(math.Sqrt(float64(far)))
}

func (m *implicitModel) generate() {
	now := js.Global().Get("performance").Call("now").Float()
	moved := !slices.Equal(m.knobs, m.built)
	settled := m.draft && now-m.at >= surfaceSettleMs
	if !moved && !settled && gpu.staticGeomCached(glctx.Types.Line) {
		return
	}
	if moved || settled {
		// The first drawing is whole: nothing is moving yet.
		m.draft = moved && m.built != nil
		m.lines = implicitLines(m.model, m.knobs, m.draft)
		gpu.staticDirty = true
	}
	if moved {
		m.built, m.at = append(m.built[:0], m.knobs...), now
		m.refreshEquation()
	}
	gpu.uploadBuffersIndexed(m.lines.Vertices, m.lines.Indices, glctx.Types.Line)
}

// refreshEquation rewrites the Equation module's lines, if it is showing this
// model's.
func (m *implicitModel) refreshEquation() {
	for i, l := range implicitEquationLines(m.model, m.knobs) {
		inp := dom.Doc.Call("getElementById", "eqv-"+strconv.Itoa(i))
		if !inp.Truthy() || inp.Call("getAttribute", "data-model").String() != m.model {
			return
		}
		if lbl := inp.Get("previousSibling"); lbl.Truthy() && lbl.Get("textContent").String() != l[0] {
			lbl.Set("textContent", l[0])
		}
		if inp.Get("value").String() != l[1] {
			inp.Set("value", l[1])
		}
	}
}
