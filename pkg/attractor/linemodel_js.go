//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"slices"
	"strconv"
	"strings"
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

	// heard is what hears for it, nil for a model that never does and until it
	// is drawn, with the frame it was last given the sound in, its place in the
	// tap and what the keys had made of it as it was last built.
	heard       HeardLines
	heardAt     float64
	cursor      int
	builtHeld   string
	builtMoving bool
}

// listens reports whether the sound or the keys shape the model as its knobs
// stand.
func (m *lineModel) listens() bool {
	if m == nil || m.model.Heard == nil {
		return false
	}
	if m.heard == nil {
		m.heard, m.cursor = m.model.Heard(), tapUnjoined
	}
	return m.heard.Listens(panelKnobValues(m.model.Key))
}

// hear gives the model the frame's sound and keys, once.
func (m *lineModel) hear() {
	if m.heardAt == frameNowMs {
		return
	}
	dt := min(max(frameNowMs-m.heardAt, 0)/1000, 1)
	m.heardAt = frameNowMs
	m.heard.Keys(keys.sounding())
	if lineHeardBuf == nil {
		lineHeardBuf = make([]float32, tapDrainCap)
	}
	n := 0
	if tap.ready() {
		n = max(tap.readChan(&m.cursor, lineHeardBuf, tapChanSel(0)), 0)
	}
	if run.paused {
		return
	}
	m.heard.Hear(lineHeardBuf[:n], takensSourceRate(), dt)
}

// lineHeardBuf is a frame's sound on its way to a model.
var lineHeardBuf []float32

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
	far, lines := float32(0), m.lines
	if m.builtMoving {
		lines = m.heard.Still(panelKnobValues(m.model.Key), true)
	}
	for v := lines.Vertices; len(v) >= 3; v = v[3:] {
		far = max(far, v[0]*v[0]+v[1]*v[1]+v[2]*v[2])
	}
	return float32(math.Sqrt(float64(far)))
}

func (m *lineModel) generate() {
	now := js.Global().Get("performance").Call("now").Float()
	moved := m.built == nil || !slices.Equal(m.knobs, m.built)
	settled := m.draft && now-m.at >= surfaceSettleMs
	listens, moving, held := m.listens(), false, ""
	if listens {
		m.hear()
		knobs := panelKnobValues(m.model.Key)
		moving, held = m.heard.Moves(knobs), m.heard.Held(knobs)
	}
	rebuilt := moved || settled || (moving || m.builtMoving) && !run.paused || held != m.builtHeld
	if !rebuilt && gpu.staticGeomCached(glctx.Types.Line) {
		return
	}
	if rebuilt {
		// The first drawing is whole: nothing is moving yet.
		knobs := panelKnobValues(m.model.Key)
		m.draft = moved && m.built != nil && !moving
		switch {
		case moving:
			m.lines = m.heard.Lines(knobs)
		case listens:
			m.lines = m.heard.Still(knobs, m.draft)
		default:
			m.lines = m.model.Lines(knobs, m.draft)
		}
		m.builtMoving, m.builtHeld = moving, held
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

// equationsRun is what the Custom model can make of the Equation module's lines
// for a model that is no system of equations.
type equationsRun int

const (
	equationsRead    equationsRun = iota // nothing: they are to read
	equationsSurface                     // the second is F, a surface
	equationsShape                       // the first three are x, y and z of a shape
)

// line reports whether line i is one to edit.
func (r equationsRun) line(i int) bool {
	return r == equationsSurface && i == 1 || r == equationsShape && i < 3
}

// equationLines are the Equation module's four lines for a model that is no
// system of equations, as label and text, and what can be made of them; false
// for a model with none.
func equationLines(mode string) (lines [4][2]string, run equationsRun, ok bool) {
	m := ModelOf(mode)
	runnable := false
	switch {
	case mode == "polyhedron":
		lines, runnable = polyEquationLines()
	case m.Equation != nil:
		lines, runnable = m.Equation(panelKnobValues(mode)), m.Extent != nil
	case m.Shape == nil:
		return lines, equationsRead, false
	}
	if m.Shape != nil {
		if s, is := m.Shape(panelKnobValues(mode)); is {
			return shapeEquationLines(s, lines), equationsShape, true
		}
	}
	if runnable {
		run = equationsSurface
	}
	return lines, run, true
}

// equationLinesRefresh rewrites the Equation module's lines, if it is showing
// mode's: its knobs have moved.
func equationLinesRefresh(mode string) {
	lines, run, _ := equationLines(mode)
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
		inp.Set("disabled", !run.line(i))
	}
}

// shapeEquationLines are the Equation module's lines for a shape: x, y and z,
// and under them all that said said of it but its formula, which they are.
func shapeEquationLines(s ShapeEquation, said [4][2]string) [4][2]string {
	var rest []string
	for i, l := range said {
		switch {
		case i == 1 || l[1] == "":
		case len(rest) == 0:
			rest = append(rest, l[1])
		default:
			rest = append(rest, l[0]+": "+l[1])
		}
	}
	return [4][2]string{{"x =", s.Lines[0]}, {"y =", s.Lines[1]}, {"z =", s.Lines[2]}, {said[0][0], strings.Join(rest, "; ")}}
}
