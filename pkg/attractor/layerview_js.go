//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"strconv"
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
	dom.RebuildInto(&layerView.arena, func() {
		for axis, id := range InsideAngles {
			d := moduleInside.control(id)
			rate := layerPartOf(d.Inner.Label, d.Inner)
			said := layerCell(layerPartOf(string("XYZ"[axis]), d), &rate, axis)
			angleFaces[id] = append(angleFaces[id], said)
		}
		for _, k := range LayerKnobs {
			var fore *layerPart
			if k.Of == InsideSize { // the rack's on both layers
				s := dom.Doc.Call("getElementById", "model-fore")
				fore = &layerPart{"fore", s.Get("title").String(), s, dom.Doc.Call("getElementById", "slider-value-fore"), 0.05, -1, 1,
					func() { controlHome(s) }}
			}
			layerCell(layerKnobPart(k), fore, -1)
		}
	})
}

// layerKnobPart is the knob k, whose slider and display are here alone.
func layerKnobPart(k LayerKnob) layerPart {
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
	return p
}

// layerCell is such a cell: outer's knob, with inner's on its shaft if there is one, and
// the buttons that put the end of axis to the viewer. It is outer's display.
func layerCell(outer layerPart, inner *layerPart, axis int) js.Value {
	cell := moduleEl("span", "pcell axcol vmcell on-layer", outer.help)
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
		box.Call("appendChild", layerEnds(axis))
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
	layerView.row.Call("appendChild", cell)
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
func layerEnds(axis int) js.Value {
	ends := moduleEl("span", "axnorm", "")
	of := [3][2]string{{"normalize-x-btn", "normalize-x-back-btn"}, {"normalize-y-btn", "normalize-y-back-btn"}, {"normalize-btn", "normalize-z-back-btn"}}[axis]
	for end, id := range of {
		b := moduleEl("button", "trio-btn", doc(id))
		lamp := moduleEl("i", "trio-lamp", "")
		lamp.Set("textContent", []string{"+", "−"}[end])
		b.Call("appendChild", lamp)
		dom.On(b, "click", func(js.Value, []js.Value) any {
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
