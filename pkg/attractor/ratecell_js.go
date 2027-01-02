//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/dom"
)

// The page's half of an angle with its speed in one cell (ratecell.go).

// angleFaces are the further displays of an angle, by its id.
var angleFaces = map[string][]js.Value{}

// angleHeld is a hand on the knob of slider: an angle then stops turning by itself.
func angleHeld(slider js.Value) {
	rate := AngleRate(slider.Get("id").String())
	if rate == "" {
		return
	}
	if el := dom.Doc.Call("getElementById", rate); el.Truthy() && dom.Num(el) != 0 {
		el.Set("value", "0")
		dom.Fire(el, "input")
	}
}

// angleCell has cell, with the knob of the angle slider in it, light where it points.
func angleCell(cell, slider js.Value) {
	id := slider.Get("id").String()
	slider.Set("step", "0.001") // it stands where it was turned to
	turnSpecs[id] = angleRing
	if dial := cell.Call("querySelector", ".value-dial"); dial.Truthy() {
		fullRing(dial, angleRing)
	}
	if f := knobRefresh[id]; f != nil {
		f()
	}
}

// rateRow gives cell the speed d, whose range is slider: the cap in the middle of its
// knob and the small one turn it, shown says it and its ↺ stops it. It is the small one.
func rateRow(cell js.Value, d *ControlDesc, slider, shown js.Value) js.Value {
	knob := controlhand.Knob{Lo: d.Min, Hi: d.Max, Step: d.Step, Sweep: knobSweep(d.ID), Taper: controlhand.Taper(d.ID)}
	set := func(v float64) {
		slider.Set("value", strconv.FormatFloat(knob.Held(v), 'g', -1, 64))
		dom.Fire(slider, "input")
	}
	step := func(up bool) { set(math.Round(knob.Nudged(dom.Num(slider), up, false)/d.Step) * d.Step) }
	home := func() { set(d.Def) }
	wheeled := func(el js.Value) {
		el.Call("addEventListener", "wheel", dom.FuncOf(func(_ js.Value, a []js.Value) any {
			a[0].Call("preventDefault")
			a[0].Call("stopPropagation")
			if n := wheelNotch(a[0]); n != 0 {
				step(n > 0)
			}
			return nil
		}), map[string]any{"passive": false})
		registerKnobHover(el, step)
	}

	holder := cell.Call("querySelector", ".knob.knobb")
	fine := moduleEl("span", "knob-fine", d.help())
	holder.Call("appendChild", fine)
	fine.Call("addEventListener", "pointerdown", dom.FuncOf(func(_ js.Value, a []js.Value) any {
		e := a[0]
		if !knobTakes(e, home) {
			return nil
		}
		e.Call("preventDefault")
		e.Call("stopPropagation")
		r := holder.Call("getBoundingClientRect")
		kb := &knobTurn{slider: slider, knobEl: fine, hub: touchHub(e, r.Get("width").Float())}
		kb.cx = r.Get("left").Float() + r.Get("width").Float()/2
		kb.cy = r.Get("top").Float() + r.Get("height").Float()/2
		kb.prevAng = math.Atan2(e.Get("clientY").Float()-kb.cy, e.Get("clientX").Float()-kb.cx)
		kb.left = dom.Num(slider)
		kb.turn = controlhand.KnobTurnStart(knob, kb.left, false)
		knobTurns[pointerOf(e)] = kb
		fine.Get("classList").Call("add", "knob-grab")
		return nil
	}))
	wheeled(fine)

	small := moduleEl("span", "stepknob", d.help())
	small.Call("setAttribute", "data-no-drag", "")
	ptr := dom.Doc.Call("createElement", "i")
	small.Call("appendChild", ptr)
	point := func() { turnPtr(ptr, knobAngleForValue(knob.Taper, dom.Num(slider), knob.Lo, knob.Hi, knob.Sweep)) }
	wheeled(small)
	held, from := false, 0.0
	dom.On(small, "pointerdown", func(_ js.Value, a []js.Value) any {
		if !knobTakes(a[0], home) {
			return nil
		}
		a[0].Call("preventDefault")
		a[0].Call("stopPropagation")
		small.Call("setPointerCapture", a[0].Get("pointerId"))
		held, from = true, a[0].Get("clientY").Float()
		return nil
	})
	dom.On(small, "pointermove", func(_ js.Value, a []js.Value) any {
		if y := a[0].Get("clientY").Float(); held && math.Abs(from-y) >= controlhand.StepDragPx {
			step(y < from)
			from = y
		}
		return nil
	})
	for _, ev := range []string{"pointerup", "pointercancel"} {
		dom.On(small, ev, func(js.Value, []js.Value) any {
			held = false
			return nil
		})
	}

	rst := moduleEl("button", "rst steprst", docf("reset-under", "label", d.Label))
	rst.Set("textContent", "↺")
	dom.On(rst, "click", func(js.Value, []js.Value) any {
		home()
		return nil
	})
	cell.Call("append", shown, small, rst)
	point()
	dom.On(slider, "input", func(js.Value, []js.Value) any {
		point()
		return nil
	})
	return small
}

// anglesTurn turns the angles of the model inside on by their speeds to this frame, as
// the rack's own are.
func (n *insideRack) anglesTurn() {
	since := min(max((frameNowMs-n.turnedAt)/1000, 0), 0.25)
	n.turnedAt = frameNowMs
	if run.paused {
		return
	}
	anglesAdvance(InsideAngles, n.rates, since, func(id string, v float64) { *n.knobs[id] = float32(v) })
	cubeCamera.turn(since)
}

// anglesAdvance turns the angles ids on by seconds at rates, and has put take each.
func anglesAdvance(ids [3]string, rates [3]float64, seconds float64, put func(id string, v float64)) {
	for i, rate := range rates {
		if rate == 0 {
			continue
		}
		id := ids[i]
		slider := dom.Doc.Call("getElementById", id)
		if !slider.Truthy() {
			continue
		}
		v := AngleTurned(dom.Num(slider), rate, seconds)
		put(id, v)
		// With no event: nothing but what shows it has to know of every frame.
		slider.Set("value", strconv.FormatFloat(v, 'f', 3, 64))
		text := AngleText(v)
		for _, el := range append([]js.Value{dom.Doc.Call("getElementById", id+"-led")}, angleFaces[id]...) {
			if el.Truthy() {
				el.Set("value", text)
			}
		}
		if f := knobRefresh[id]; f != nil {
			f()
		}
	}
}
