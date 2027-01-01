//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// The View module on the layer inside (InsideLayer): each of its cells has a second one in
// its place, which turns the same of the model inside, and that one is shown while LAYER
// is on inner. The View's own controls keep their ids and their meaning.

// layerPick names the two buttons at the View's title, which are LAYER's positions.
const layerPick = "layer-pick"

// layerView is the View's row of cells, once it has the second ones.
var layerView struct {
	row   js.Value
	built bool
	inner bool
	arena []js.Func
}

// layerFollow is LAYER turned.
func layerFollow() { bankPaging.follow() }

// layerKnobMount puts LAYER under the Monitor's screen.
func layerKnobMount() {
	grid := dom.Doc.Call("getElementById", "layer-bank")
	if !grid.Truthy() {
		return
	}
	insides.page().standardCell(grid, &layerSelect)
	grid.Call("appendChild", moduleEl("div", unitPlaceCls, doc("empty-place-control")))
	wireTrios()
	syncTriosIn(grid, ".trio")
}

// layerViewShow shows the knobs of the layer that is chosen.
func layerViewShow() {
	inner := insides.handed()
	if inner && !layerView.built {
		layerViewBuild()
	}
	if layerView.built && inner != layerView.inner {
		layerView.inner = inner
		layerView.row.Get("classList").Call("toggle", "on-inner", inner)
		scheduleDesignate()
	}
	syncTriosIn(dom.Doc, ".layer-pick>.trio") // 2 is dead with nothing inside
}

// layerPickMount puts the buttons at the View's title.
func layerPickMount() {
	knob := dom.Doc.Call("getElementById", "knob-x")
	if !knob.Truthy() {
		return
	}
	trioPrograms[layerPick] = trioProgram{
		keys:  []string{"1", "2"},
		help:  []string{doc("layer-pick=outer"), doc("layer-pick=inner")},
		drive: []string{InsideLayer},
		sets:  [][]string{{InsideLayer + "=outer"}, {InsideLayer + "=" + InsideLayerInner}},
		lit: func() int {
			if insides.handed() {
				return 1
			}
			return 0
		},
		idle: func(i int) bool { return i == 1 && !(insides.on && BankSourced(run.selectedMode)) },
	}
	trioDrivenBy = nil
	at := moduleEl("span", "layer-pick", "")
	at.Call("setAttribute", "data-param", layerPick)
	at.Call("setAttribute", "data-no-drag", "")
	at.Call("appendChild", trioColumn([]string{"1", "2"}))
	knob.Call("closest", ".sect").Call("appendChild", at)
	wireTrios()
}

// layerPart is a knob of such a cell: its control, the display that says it, and what it
// is when put back.
type layerPart struct {
	label, help   string
	slider, shown js.Value
	step, lo, hi  float64
	home          func()
}

// layerPartOf is the knob of the Inside module's control d.
func layerPartOf(label string, d *ControlDesc) layerPart {
	slider := dom.Doc.Call("getElementById", d.ID)
	return layerPart{label, d.help(), slider, dom.Doc.Call("getElementById", d.ID+"-led"), d.Step, d.Min, d.Max,
		func() { controlHome(slider) }}
}

// layerViewBuild makes the second cells, in the order of the View's own.
func layerViewBuild() {
	knob := dom.Doc.Call("getElementById", "knob-x")
	if !knob.Truthy() {
		return
	}
	layerView.row, layerView.built = knob.Call("closest", ".row"), true
	dom.RebuildInto(&layerView.arena, func() { layerCells(layerView.row, InsideLayerInner) })
}

// layerCells puts the View's cells for layer in row, in the order of its own.
func layerCells(row js.Value, layer string) {
	if layer == InsideLayerOuter {
		for axis, id := range layerTurnIDs {
			p := viewTurnPart(axis, id)
			rate := viewPart("ω", viewRates[axis], "slider-value-"+string("xyz"[axis]))
			viewTurns[axis].faces = append(viewTurns[axis].faces, layerCell(row, p, &rate, axis, layer))
		}
		layerCell(row, viewPart("X", "pan-x", "slider-value-panx"), nil, -1, layer)
		layerCell(row, viewPart("Y", "pan-y", "slider-value-pany"), nil, -1, layer)
		for axis := range viewTurns {
			viewTurnFollow(axis)
		}
		fore := forePart()
		layerCell(row, viewPart("Zoom", "camera-zoom", "slider-value-zoom"), &fore, -1, layer)
		return
	}
	for axis, id := range InsideAngles {
		d := moduleInside.control(id)
		rate := layerPartOf(d.Inner.Label, d.Inner)
		said := layerCell(row, layerPartOf(string("XYZ"[axis]), d), &rate, axis, layer)
		angleFaces[id] = append(angleFaces[id], said)
	}
	for _, k := range LayerKnobs {
		var fore *layerPart
		if k.Of == InsideSize { // the rack's on both layers
			p := forePart()
			fore = &p
		}
		layerCell(row, layerKnobPart(k), fore, -1, layer)
	}
}

// viewPart is the knob of the View's own control id, whose display is shown.
func viewPart(label, id, shown string) layerPart {
	s := dom.Doc.Call("getElementById", id)
	spec := specOf(s)
	return layerPart{label, s.Get("title").String(), s, dom.Doc.Call("getElementById", shown), spec.step, spec.lo, spec.hi,
		func() { controlHome(s) }}
}

// forePart is the View's FORE.
func forePart() layerPart {
	return viewPart("fore", "model-fore", "slider-value-fore")
}

// viewTurns are the View's angles as controls of their own, which its ring, no slider,
// is not: each stands where the view does, in degrees either way.
var viewTurns [3]struct {
	slider, shown js.Value
	faces         []js.Value
	turning       bool
}

var layerTurnIDs = [3]string{"layer-turn-x", "layer-turn-y", "layer-turn-z"}

// viewTurnPart is the knob of the view's angle on axis.
func viewTurnPart(axis int, id string) layerPart {
	t := &viewTurns[axis]
	t.slider, t.shown = moduleEl("input", "", doc("knob-"+string("xyz"[axis]))), moduleEl("input", "numin", "")
	t.slider.Set("type", "range")
	t.slider.Set("id", id)
	for at, v := range map[string]any{"min": -layerTurn, "max": layerTurn, "step": 0.001} {
		t.slider.Set(at, v)
	}
	t.shown.Set("type", "text")
	for _, e := range []js.Value{t.slider, t.shown} {
		e.Get("style").Set("display", "none")
	}
	turnSpecs[id] = angleRing
	to := func(deg float64) {
		rate := dom.Doc.Call("getElementById", viewRates[axis])
		if dom.Num(rate) != 0 {
			rate.Set("value", "0")
			dom.Fire(rate, "input")
		}
		if axis == 1 {
			clearAutoRotateFlag()
		}
		at := [3]float32{view.angleX, view.angleY, view.angleZ}[axis]
		t.turning = true
		addAngleAxis(axis, float32(deg*math.Pi/layerTurn)-at)
		t.turning = false
		viewTurnFollow(axis)
	}
	dom.On(t.slider, "input", func(js.Value, []js.Value) any { to(dom.Num(t.slider)); return nil })
	dom.On(t.shown, "change", func(js.Value, []js.Value) any {
		if v, err := strconv.ParseFloat(strings.TrimRight(strings.TrimSpace(t.shown.Get("value").String()), "°"), 64); err == nil {
			to(v)
		}
		return nil
	})
	rate := viewRates[axis]
	return layerPart{string("XYZ"[axis]), t.slider.Get("title").String(), t.slider, t.shown, 1, -layerTurn, layerTurn,
		func() { controlHome(dom.Doc.Call("getElementById", rate)); to(0) }}
}

// viewTurnFollow has the further ring of axis, if there is one, stand where the view does.
func viewTurnFollow(axis int) {
	t := &viewTurns[axis]
	if !t.slider.Truthy() || t.turning {
		return
	}
	deg := math.Remainder(float64([3]float32{view.angleX, view.angleY, view.angleZ}[axis])*layerTurn/math.Pi, 2*layerTurn)
	t.slider.Set("value", strconv.FormatFloat(deg, 'f', 3, 64))
	text := rotKnobs.led[axis].Get("textContent")
	t.shown.Set("value", text)
	for _, f := range t.faces {
		f.Set("value", text)
	}
	if f := knobRefresh[layerTurnIDs[axis]]; f != nil {
		f()
	}
}

// viewRates are the speeds of the view's angles.
var viewRates = [3]string{"rotation-controls-x", "rotation-controls-y", "rotation-controls-z"}

// layerKnobPart is the knob k, whose slider and display are here alone.
func layerKnobPart(k LayerKnob) layerPart {
	if p, made := layerKnobParts[k.ID]; made {
		return p
	}
	of := dom.Doc.Call("getElementById", k.Of)
	p := layerPart{label: k.Label, help: moduleInside.control(k.Of).help(), step: 1, lo: -layerTurn, hi: layerTurn, home: func() { controlHome(of) }}
	p.slider, p.shown = moduleEl("input", "", p.help), moduleEl("input", "numin", "")
	p.slider.Set("type", "range")
	p.slider.Set("id", k.ID)
	for at, v := range map[string]float64{"min": p.lo, "max": p.hi, "step": p.step} {
		p.slider.Set(at, v)
	}
	p.shown.Set("type", "text")
	for _, e := range []js.Value{p.slider, p.shown} {
		e.Get("style").Set("display", "none")
	}
	turning := false
	say := func() { p.shown.Set("value", strconv.FormatFloat(dom.Num(p.slider), 'f', 1, 64)) }
	follow := func() {
		if !turning {
			p.slider.Set("value", k.Turned(dom.Num(of)))
			say()
			dom.Fire(p.slider, "input")
		}
	}
	dom.On(p.slider, "input", func(js.Value, []js.Value) any {
		say()
		if v := k.Value(dom.Num(p.slider)); !turning && k.Turned(dom.Num(of)) != k.Turned(v) {
			turning = true
			setParamSlider(k.Of, v)
			turning = false
		}
		return nil
	})
	dom.On(p.shown, "change", func(js.Value, []js.Value) any {
		setParamSlider(k.ID, parseOr0(p.shown.Get("value").String()))
		return nil
	})
	dom.On(of, "input", func(js.Value, []js.Value) any { follow(); return nil })
	p.slider.Set("value", k.Turned(dom.Num(of)))
	say()
	layerKnobParts[k.ID] = p
	return p
}

var layerKnobParts = map[string]layerPart{}

// layerCell is such a cell in row: outer's knob, with inner's on its shaft if there is
// one, and the buttons that put the end of axis of layer to the viewer. It is outer's
// display.
func layerCell(row js.Value, outer layerPart, inner *layerPart, axis int, layer string) js.Value {
	cell := moduleEl("span", "pcell axcol vmcell on-layer", outer.help)
	cell.Call("setAttribute", "data-layer", layer)
	cell.Call("setAttribute", "data-no-drag", "")
	cell.Call("setAttribute", "data-face", outer.slider.Get("id"))
	if outer.slider.Get("parentNode").IsNull() {
		cell.Call("append", outer.slider, outer.shown)
	}
	ring := layerKnob(outer, inner == nil).Call("querySelector", ".knob")
	var stack js.Value
	if inner != nil {
		stack = stackKnobs(ring, layerKnob(*inner, true))
	} else {
		stack = moduleEl("span", "knobstack", "")
		stack.Call("setAttribute", "data-no-drag", "")
		ring.Get("classList").Call("add", "knob-ring")
		stack.Call("appendChild", ring)
	}
	addAngleDial(stack)
	box := moduleEl("span", "axknob-box", "")
	box.Call("appendChild", stack)
	if axis >= 0 {
		cell.Get("classList").Call("add", "axrot")
		box.Call("appendChild", layerEnds(axis, layer))
	}

	col, top := moduleEl("span", "grp axstack", ""), moduleEl("span", "grp axrow toprow", "")
	said := layerSaid(top, outer, "rst")
	col.Call("append", top, box)
	if inner != nil {
		under := moduleEl("span", "cell-under", "")
		layerSaid(under, *inner, "rst rst-under")
		col.Call("appendChild", under)
	}
	cell.Call("appendChild", col)
	row.Call("appendChild", cell)
	return said
}

// layerSaid fills row with the label of p, its display and its reset.
func layerSaid(row js.Value, p layerPart, reset string) (said js.Value) {
	name := moduleEl("span", symClass("plabel", labelIsSym(p.label)), "")
	name.Set("textContent", p.label)
	said = moduleEl("input", "numin", p.help)
	said.Set("type", "text")
	said.Set("inputmode", "decimal")
	said.Set("value", p.shown.Get("value"))
	faceReads(p.slider, p.shown, said)
	wheelNudge(said, p.slider, p.step, p.lo, p.hi)
	rst := moduleEl("button", reset, docf("reset-under", "label", p.label))
	rst.Set("textContent", "↺")
	dom.On(rst, "click", func(js.Value, []js.Value) any { p.home(); return nil })
	row.Call("append", name, said, rst)
	return said
}

// layerKnob is a further knob of p's slider.
func layerKnob(p layerPart, fine bool) js.Value {
	id := p.slider.Get("id").String()
	first := knobRefresh[id]
	k := makeKnob(p.slider, js.Undefined(), fine, true, false)
	second := knobRefresh[id]
	knobRefresh[id] = func() {
		if first != nil {
			first()
		}
		second()
	}
	return k
}

// layerEnds are the + and − that put the model inside with the front or the back end of
// axis to the viewer, and still.
func layerEnds(axis int, layer string) js.Value {
	ends := moduleEl("span", "axnorm", "")
	of := [3][2]string{{"normalize-x-btn", "normalize-x-back-btn"}, {"normalize-y-btn", "normalize-y-back-btn"}, {"normalize-btn", "normalize-z-back-btn"}}[axis]
	for end, id := range of {
		b := moduleEl("button", "trio-btn", doc(id))
		lamp := moduleEl("i", "trio-lamp", "")
		lamp.Set("textContent", []string{"+", "−"}[end])
		b.Call("appendChild", lamp)
		dom.On(b, "click", func(js.Value, []js.Value) any {
			if layer == InsideLayerOuter {
				dom.Doc.Call("getElementById", id).Call("click")
				return nil
			}
			for i, rad := range NormalPose(axis, end == 1) {
				setParamSlider(InsideRates[i], 0)
				setParamSlider(InsideAngles[i], math.Remainder(float64(rad)*180/math.Pi, 360))
			}
			return nil
		})
		ends.Call("appendChild", b)
	}
	return ends
}

// layerSelect is LAYER, which stands under the Monitor's screen: what it turns over, the View
// and the bank, is on either side of it.
var layerSelect = ControlDesc{ID: InsideLayer, Label: "layer", IsSelect: true, SelectDef: InsideLayerOuter, PermaKey: "ivh", Options: []ControlOption{
	{Value: InsideLayerOuter, Text: "1 outer"}, {Value: InsideLayerInner, Text: "2 inner"},
}}
